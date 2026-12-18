package sandbox

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const vmmExecutionControlTimeout = 2 * time.Second
const vmmExecutionBodyLimit = 4096
const vmmExecutionResponseLimit = 8192

// This component is deliberately not an advertised capability until the VMM,
// session lifecycle, and actual cold/warm KVM gates in ADR-0131 have passed.
type firecrackerVMControl struct {
	instanceID string
	version    string
	verify     func() error
	request    func(context.Context, string, string, []byte) (vmmExecutionResponse, error)
}

type vmmExecutionResponse struct {
	status    int
	body      []byte
	attempted bool // A PATCH write may have reached the peer, including partial writes.
}

type vmmExecutionPeer struct {
	socket string
	pid    int
	uid    uint32
	verify func() error
}

func newFirecrackerVMControl(socket, instanceID, version string, pid int, uid uint32, verify func() error) (firecrackerVMControl, error) {
	if !filepath.IsAbs(socket) || filepath.Base(socket) != "vmm.api" || !validJobInstanceID(instanceID) ||
		version != "1.16.2" || pid <= 1 || uint64(pid) > 1<<31-1 || verify == nil {
		return firecrackerVMControl{}, errors.New("invalid qualified VMM control target")
	}
	peer := vmmExecutionPeer{socket: socket, pid: pid, uid: uid, verify: verify}
	return firecrackerVMControl{instanceID: instanceID, version: version, verify: verify, request: peer.request}, nil
}

// setPaused never retries PATCH. An error after attempted=true must be handled
// by the owner as an unknown execution outcome, without a blind inverse write.
func (c firecrackerVMControl) setPaused(ctx context.Context, paused bool) (attempted bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, vmmExecutionControlTimeout)
	defer cancel()
	if c.verify == nil || c.request == nil || !validJobInstanceID(c.instanceID) || c.version != "1.16.2" {
		return false, errors.New("incomplete VMM execution control")
	}
	check := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := c.verify(); err != nil {
			return err
		}
		return ctx.Err()
	}
	if err = check(); err != nil {
		return false, err
	}
	state, err := c.state(ctx)
	if err != nil {
		return false, err
	}
	wanted, patch := "Running", []byte(`{"state":"Resumed"}`)
	if paused {
		wanted, patch = "Paused", []byte(`{"state":"Paused"}`)
	}
	if err = check(); err != nil {
		return false, err
	}
	if state == wanted {
		return false, nil
	}
	response, err := c.request(ctx, http.MethodPatch, "/vm", patch)
	attempted = response.attempted
	if err != nil {
		return attempted, err
	}
	if !attempted || response.status != http.StatusNoContent || len(response.body) != 0 {
		return attempted, errors.New("VMM execution transition was not acknowledged")
	}
	for {
		if err = check(); err != nil {
			return attempted, err
		}
		state, err = c.state(ctx)
		if err != nil {
			return attempted, err
		}
		if state == wanted {
			if err = check(); err != nil {
				return attempted, err
			}
			return attempted, nil
		}
		select {
		case <-ctx.Done():
			return attempted, ctx.Err()
		case <-time.After(2 * time.Millisecond):
		}
	}
}

func (c firecrackerVMControl) state(ctx context.Context) (string, error) {
	response, err := c.request(ctx, http.MethodGet, "/", nil)
	if err != nil {
		return "", err
	}
	if response.status != http.StatusOK || len(response.body) > vmmExecutionBodyLimit {
		return "", errors.New("invalid VMM instance response")
	}
	var info struct {
		AppName string `json:"app_name"`
		ID      string `json:"id"`
		State   string `json:"state"`
		Version string `json:"vmm_version"`
	}
	decoder := json.NewDecoder(bytes.NewReader(response.body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&info); err != nil {
		return "", errors.New("invalid VMM instance JSON")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return "", errors.New("VMM instance response contains trailing data")
	}
	if info.AppName != "Firecracker" || info.ID != c.instanceID || info.Version != c.version ||
		(info.State != "Running" && info.State != "Paused") {
		return "", errors.New("VMM instance identity, version or live state changed")
	}
	return info.State, nil
}

func (p vmmExecutionPeer) request(ctx context.Context, method, path string, body []byte) (response vmmExecutionResponse, err error) {
	if method != http.MethodGet || path != "/" || len(body) != 0 {
		if method != http.MethodPatch || path != "/vm" ||
			!bytes.Equal(body, []byte(`{"state":"Paused"}`)) && !bytes.Equal(body, []byte(`{"state":"Resumed"}`)) {
			return response, errors.New("unsupported VMM control request")
		}
	}
	if p.pid <= 1 || uint64(p.pid) > 1<<31-1 || p.verify == nil || !filepath.IsAbs(p.socket) || filepath.Base(p.socket) != "vmm.api" {
		return response, errors.New("invalid VMM control peer")
	}
	if err = ctx.Err(); err != nil {
		return response, err
	}
	parentPath := filepath.Dir(p.socket)
	fd, err := syscall.Open(parentPath, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return response, errors.New("cannot open VMM control directory")
	}
	parent := os.NewFile(uintptr(fd), "VMM control directory")
	defer parent.Close()
	// A pinned directory also avoids sockaddr_un's short path limit.
	dialPath := fmt.Sprintf("/proc/self/fd/%d/vmm.api", fd)
	socket, err := os.Lstat(dialPath)
	if err != nil || socket.Mode()&os.ModeSocket == 0 {
		return response, errors.New("VMM control target is not a direct socket")
	}
	verify := func() error {
		opened, openErr := parent.Stat()
		current, pathErr := os.Lstat(parentPath)
		peerPath, socketErr := os.Lstat(dialPath)
		if openErr != nil || pathErr != nil || socketErr != nil || !current.IsDir() ||
			!os.SameFile(opened, current) || !os.SameFile(socket, peerPath) || peerPath.Mode()&os.ModeSocket == 0 {
			return errors.New("VMM control directory or socket identity changed")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := p.verify(); err != nil {
			return err
		}
		return ctx.Err()
	}
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "unix", dialPath)
	if err != nil {
		return response, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if deadline, ok := ctx.Deadline(); ok {
		if err = conn.SetDeadline(deadline); err != nil {
			return response, err
		}
	}
	unix, ok := conn.(*net.UnixConn)
	if !ok {
		return response, errors.New("VMM control connection is not Unix")
	}
	control, err := unix.SyscallConn()
	if err != nil {
		return response, err
	}
	var peer *syscall.Ucred
	var peerErr error
	if err = control.Control(func(fd uintptr) {
		peer, peerErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return response, err
	}
	if peerErr != nil || peer == nil || peer.Pid != int32(p.pid) || peer.Uid != p.uid {
		return response, errors.New("VMM control peer generation identity mismatch")
	}
	if err = verify(); err != nil {
		return response, err
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://vmm"+path, bytes.NewReader(body))
	if err != nil {
		return response, err
	}
	req.Close = true
	req.Header.Set("Content-Type", "application/json")
	response.attempted = method == http.MethodPatch
	if err = req.Write(conn); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return response, err
	}
	limited := &io.LimitedReader{R: conn, N: vmmExecutionResponseLimit + 1}
	raw, err := http.ReadResponse(bufio.NewReaderSize(limited, 1024), req)
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return response, err
	}
	defer raw.Body.Close()
	response.status = raw.StatusCode
	response.body, err = io.ReadAll(io.LimitReader(raw.Body, vmmExecutionBodyLimit+1))
	if ctx.Err() != nil {
		return response, ctx.Err()
	}
	if err != nil {
		return response, err
	}
	if limited.N == 0 || len(response.body) > vmmExecutionBodyLimit || len(raw.TransferEncoding) != 0 || raw.Header.Get("Content-Encoding") != "" {
		return response, errors.New("VMM control response exceeds the supported bounded format")
	}
	if err = verify(); err != nil {
		return response, err
	}
	return response, nil
}
