// Command native-execution-kvm exercises typed protobuf against the isolated
// production API and its real VM owner. It never implements a VMM substitute.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	controlv1 "github.com/doiito/agent_sandbox/api/control/v1"
	"github.com/doiito/agent_sandbox/internal/sandbox"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func main() {
	root := flag.String("root", "", "isolated fixture root")
	mode := flag.String("expected-mode", "", "cold or warm")
	flag.Parse()
	if err := run(*root, *mode); err != nil {
		fmt.Fprintln(os.Stderr, "native execution KVM probe failed:", err)
		os.Exit(1)
	}
}

func run(root, mode string) error {
	if filepath.Dir(root) != "/var/lib" || !strings.HasPrefix(filepath.Base(root), "osv-offline-validation-20261030-") ||
		filepath.Clean(root) != root || mode != "cold" && mode != "warm" {
		return errors.New("invalid isolated fixture")
	}
	config, err := sandbox.LoadConfig(filepath.Join(root, "config.production.json"))
	if err != nil || !config.Production || !config.VMExecutionControl || config.Backend != "firecracker-linux" {
		return errors.New("fixture is not an opt-in production Linux target")
	}
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(root, name)) }
	ca, err := read("tls/ca.crt")
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return errors.New("fixture CA invalid")
	}
	cert, err := tls.LoadX509KeyPair(filepath.Join(root, "tls/client.crt"), filepath.Join(root, "tls/client.key"))
	if err != nil {
		return err
	}
	conn, err := grpc.NewClient(config.Listen, grpc.WithNoProxy(), grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS13, ServerName: "localhost", RootCAs: roots, Certificates: []tls.Certificate{cert},
	})))
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	owner, err := read("secrets/token")
	if err != nil {
		return err
	}
	foreign, err := read("secrets/token-b")
	if err != nil {
		return err
	}
	a := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+strings.TrimSpace(string(owner)))
	b := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+strings.TrimSpace(string(foreign)))
	client := controlv1.NewControlClient(conn)
	cases := []string{}
	check := func(name string, ok bool) error {
		if !ok {
			return fmt.Errorf("case %s failed", name)
		}
		cases = append(cases, name)
		return nil
	}
	cap, err := client.Capabilities(a, &controlv1.CapabilitiesRequest{})
	if err != nil {
		return err
	}
	if err := check("signed-opt-in-capability", cap.GetArtifactAuthenticated() && cap.GetFeatures().GetPauseResume() && !cap.GetFeatures().GetSnapshots()); err != nil {
		return err
	}
	create := &controlv1.CreateSessionRequest{Body: &controlv1.SessionCreateRequestInput{
		Backend: proto.String("firecracker-linux"), ArtifactManifestSha256: proto.String(cap.GetArtifactManifestSha256()),
		MemoryMib: proto.Int64(128), Vcpus: proto.Int64(1), TtlMs: proto.Int64(60000),
	}}
	info, err := client.CreateSession(a, create)
	if err != nil {
		return err
	}
	id := info.GetId()
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		_, _ = client.DeleteSession(metadata.AppendToOutgoingContext(cleanup, "authorization", "Bearer "+strings.TrimSpace(string(owner))), &controlv1.DeleteSessionRequest{Id: proto.String(id)})
	}()
	if err := check("actual-route-and-owner", id != "" && info.GetStartupMode() == mode && info.GetState() == "running"); err != nil {
		return err
	}
	paused, err := client.PauseSession(a, &controlv1.PauseSessionRequest{Id: proto.String(id)})
	if err != nil {
		return err
	}
	if err := check("pause-confirmed", paused.GetId() == id && paused.GetState() == "paused" && paused.GetLeaseRevision() == info.GetLeaseRevision()+1); err != nil {
		return err
	}
	current, err := client.GetSession(a, &controlv1.GetSessionRequest{Id: proto.String(id)})
	if err != nil {
		return err
	}
	if err := check("paused-info-preserves-lifetime", current.GetState() == "paused" && current.GetMaxExpiresAt() == info.GetMaxExpiresAt()); err != nil {
		return err
	}
	repeated, err := client.PauseSession(a, &controlv1.PauseSessionRequest{Id: proto.String(id)})
	if err != nil {
		return err
	}
	if err := check("idempotent-pause-revision", repeated.GetLeaseRevision() == paused.GetLeaseRevision()); err != nil {
		return err
	}
	_, err = client.PauseSession(b, &controlv1.PauseSessionRequest{Id: proto.String(id)})
	if err := check("foreign-owner-not-found", status.Code(err) == codes.NotFound); err != nil {
		return err
	}
	_, err = client.CreateSession(a, create)
	if err := check("paused-owner-retains-tenant-capacity", status.Code(err) == codes.ResourceExhausted); err != nil {
		return err
	}
	renewed, err := client.SetSessionTimeout(a, &controlv1.SetSessionTimeoutRequest{Id: proto.String(id), Body: &controlv1.SessionTimeoutRequestInput{TtlMs: proto.Uint64(30000)}})
	if err != nil {
		return err
	}
	if err := check("paused-timeout-version", renewed.GetState() == "paused" && renewed.GetLeaseRevision() > paused.GetLeaseRevision() && renewed.GetMaxExpiresAt() == info.GetMaxExpiresAt()); err != nil {
		return err
	}
	resumed, err := client.ResumeSession(a, &controlv1.ResumeSessionRequest{Id: proto.String(id)})
	if err != nil {
		return err
	}
	if err := check("resume-confirmed", resumed.GetState() == "running" && resumed.GetLeaseRevision() == renewed.GetLeaseRevision()+1); err != nil {
		return err
	}
	run, err := client.RunSessionCommand(a, &controlv1.RunSessionCommandRequest{Id: proto.String(id), Body: &controlv1.SessionCommandRequestInput{
		Entrypoint: proto.String("/bin/sh"), Args: &controlv1.SessionCommandRequestInputArgs{Values: []string{"-c", "printf grpc-after-resume"}}, TimeoutMs: proto.Int64(3000),
	}})
	if err != nil {
		return err
	}
	if err := check("fresh-command-vsock-after-resume", run.GetSessionId() == id && run.GetResult().GetProtocolOk() && run.GetResult().GetState() == "succeeded" && strings.Contains(run.GetResult().GetOutput(), "grpc-after-resume")); err != nil {
		return err
	}
	if _, err := client.PauseSession(a, &controlv1.PauseSessionRequest{Id: proto.String(id)}); err != nil {
		return err
	}
	started := time.Now()
	if _, err := client.DeleteSession(a, &controlv1.DeleteSessionRequest{Id: proto.String(id)}); err != nil {
		return err
	}
	if err := check("idle-paused-close-bounded", time.Since(started) < 2*time.Second); err != nil {
		return err
	}
	_, err = client.ResumeSession(a, &controlv1.ResumeSessionRequest{Id: proto.String(id)})
	if err := check("closed-owner-cannot-resume", status.Code(err) == codes.NotFound); err != nil {
		return err
	}
	report := map[string]any{"passed": true, "suite": "native-execution-grpc-real-kvm/v1", "expected_mode": mode,
		"session_id": id, "cases": cases, "case_count": len(cases), "actual_protobuf_TLS": true, "performance_gate_evidence": false}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, "results/native-execution-grpc.json"), append(data, '\n'), 0o600); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"passed": true, "cases": len(cases)})
}
