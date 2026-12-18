// installed-api-probe checks a real packaged API process. The launcher is a
// protocol fixture that refuses jobs; this program does not qualify a KVM host.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	controlv1 "github.com/doiito/agent_sandbox/api/control/v1"
	"github.com/doiito/agent_sandbox/internal/otlp"
	"github.com/doiito/agent_sandbox/internal/sandbox"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

const apiUID = 65534
const privatePath = "/installed-api-private-path-sentinel"

func require(ok bool, message string) error {
	if !ok {
		return errors.New(message)
	}
	return nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type contractReport struct {
	UID        int               `json:"uid"`
	Operations int               `json:"operations"`
	Methods    int               `json:"methods"`
	SHA256     map[string]string `json:"sha256"`
}

func contracts(root string) (contractReport, error) {
	result := contractReport{UID: os.Geteuid(), SHA256: map[string]string{}}
	files := map[string][]byte{}
	for _, name := range []string{"docs/contracts/openapi.json", "docs/contracts/control.descriptor.pb", "docs/contracts/api/control/v1/control.proto"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return result, fmt.Errorf("cannot read installed contract %s: %w", name, err)
		}
		files[name] = data
		result.SHA256[name] = digest(data)
	}
	var document struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(files["docs/contracts/openapi.json"], &document); err != nil {
		return result, err
	}
	for _, path := range document.Paths {
		for method := range path {
			if strings.Contains(" get post put patch delete head options ", " "+method+" ") {
				result.Operations++
			}
		}
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(files["docs/contracts/control.descriptor.pb"], &set); err != nil {
		return result, err
	}
	names := map[string]bool{}
	for _, file := range set.File {
		for _, service := range file.Service {
			if file.GetPackage() == "sandbox.control.v1" && service.GetName() == "Control" {
				for _, method := range service.Method {
					names[method.GetName()] = true
				}
			}
		}
	}
	result.Methods = len(names)
	for _, method := range controlv1.Control_ServiceDesc.Methods {
		if !names[method.MethodName] {
			return result, errors.New("installed descriptor omits a compiled unary method")
		}
	}
	for _, method := range controlv1.Control_ServiceDesc.Streams {
		if !names[method.StreamName] {
			return result, errors.New("installed descriptor omits a compiled streaming method")
		}
	}
	if result.Operations != 50 || result.Methods != 50 || !names["PauseSession"] || !names["ResumeSession"] {
		return result, errors.New("installed contracts do not describe all 50 current operations")
	}
	return result, nil
}

type collector struct {
	mu          sync.Mutex
	counts      map[string]int
	metricNames map[string]bool
	unmatched   bool
	errors      []string
	secret      string
}

func (c *collector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(io.LimitReader(r.Body, (4<<20)+1))
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil || len(data) > 4<<20 || r.Method != "POST" || r.TLS == nil || len(r.TLS.VerifiedChains) == 0 || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		c.errors = append(c.errors, "invalid collector transport or envelope")
		w.WriteHeader(400)
		return
	}
	if bytes.Contains(data, []byte(c.secret)) || bytes.Contains(data, []byte(privatePath)) || bytes.Contains(data, []byte("BEGIN PRIVATE KEY")) {
		c.errors = append(c.errors, "sensitive sentinel reached collector")
		w.WriteHeader(400)
		return
	}
	var body map[string]any
	if json.Unmarshal(data, &body) != nil {
		c.errors = append(c.errors, "invalid OTLP JSON")
		w.WriteHeader(400)
		return
	}
	var signal, resourceKey, scopeKey, recordKey string
	switch r.URL.Path {
	case "/v1/metrics":
		signal, resourceKey, scopeKey, recordKey = "metrics", "resourceMetrics", "scopeMetrics", "metrics"
	case "/v1/logs":
		signal, resourceKey, scopeKey, recordKey = "logs", "resourceLogs", "scopeLogs", "logRecords"
	case "/v1/traces":
		signal, resourceKey, scopeKey, recordKey = "traces", "resourceSpans", "scopeSpans", "spans"
	default:
		c.errors = append(c.errors, "unexpected OTLP signal path")
		w.WriteHeader(404)
		return
	}
	for _, resource := range array(body[resourceKey]) {
		for _, scope := range array(object(resource)[scopeKey]) {
			for _, record := range array(object(scope)[recordKey]) {
				row := object(record)
				if signal == "metrics" {
					name, _ := row["name"].(string)
					if name == "" {
						c.errors = append(c.errors, "unnamed metric")
					}
					c.metricNames[name] = true
				} else if signal == "logs" && object(row["body"])["stringValue"] != "api.request.complete" {
					c.errors = append(c.errors, "unexpected API log event")
				} else if signal == "traces" && row["name"] != "api.request.complete" {
					c.errors = append(c.errors, "unexpected API span")
				}
				encoded, _ := json.Marshal(row)
				c.unmatched = c.unmatched || bytes.Contains(encoded, []byte("unmatched"))
				c.counts[signal]++
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, "{}")
}

func array(value any) []any           { result, _ := value.([]any); return result }
func object(value any) map[string]any { result, _ := value.(map[string]any); return result }

func (c *collector) snapshot() (map[string]int, bool, []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	counts := map[string]int{}
	for name, count := range c.counts {
		counts[name] = count
	}
	return counts, c.unmatched && c.metricNames["osv_sandbox_http_requests_total"], append([]string(nil), c.errors...)
}

func writeJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// The fixture can report unavailable readiness and pool state, but never runs a
// job or returns a fabricated successful VM result.
func serveLauncher(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
			var request struct {
				Protocol  string `json:"protocol"`
				Operation string `json:"operation"`
			}
			if json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&request) != nil || request.Protocol != "osv-sandbox-launcher/v1" {
				return
			}
			response := map[string]any{"protocol": request.Protocol}
			if request.Operation == "doctor" {
				response["doctor"] = sandbox.DoctorReport{Ready: false, Checks: []sandbox.DoctorCheck{{Name: "fixture-no-KVM", OK: false, Detail: "process validation only"}}}
			} else {
				response["error"], response["code"] = "execution unavailable in process fixture", "unavailable"
			}
			_ = json.NewEncoder(conn).Encode(response)
		}()
	}
}

func run(root, fixtures, work string) (map[string]any, error) {
	result := map[string]any{"passed": false, "actual_KVM": false, "launcher_is_protocol_fixture": true}
	if os.Geteuid() != 0 || !filepath.IsAbs(root) || !filepath.IsAbs(work) {
		return result, errors.New("probe requires root and explicit absolute validation paths")
	}
	if err := os.Mkdir(work, 0o755); err != nil {
		return result, err
	}
	parentContracts, err := contracts(root)
	if err != nil {
		return result, err
	}
	self, err := os.Executable()
	if err != nil {
		return result, err
	}
	child := exec.Command(self, "-contracts-only", "-root", root)
	child.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: apiUID, Gid: apiUID}}
	data, err := child.Output()
	if err != nil {
		return result, fmt.Errorf("nonroot installed contract reader: %w", err)
	}
	var nonroot contractReport
	if json.Unmarshal(data, &nonroot) != nil || nonroot.UID != apiUID || nonroot.Operations != 50 || nonroot.Methods != 50 {
		return result, errors.New("nonroot installed contract reader returned an invalid report")
	}
	for name, sum := range parentContracts.SHA256 {
		if nonroot.SHA256[name] != sum {
			return result, errors.New("contract bytes changed across credentials")
		}
	}
	result["contracts"] = nonroot
	apiPath := filepath.Join(root, "bin/osv-sandboxd")
	apiBytes, err := os.ReadFile(apiPath)
	if err != nil {
		return result, err
	}
	apiSHA256 := digest(apiBytes)
	identity := make([]byte, 24)
	if _, err = rand.Read(identity); err != nil {
		return result, err
	}
	token := hex.EncodeToString(identity)
	certificate, err := tls.LoadX509KeyPair(filepath.Join(fixtures, "server.crt"), filepath.Join(fixtures, "server.key"))
	if err != nil {
		return result, err
	}
	clientCertificate, err := tls.LoadX509KeyPair(filepath.Join(fixtures, "client.crt"), filepath.Join(fixtures, "client.key"))
	if err != nil {
		return result, err
	}
	ca, err := os.ReadFile(filepath.Join(fixtures, "ca.crt"))
	if err != nil {
		return result, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return result, errors.New("invalid fixture CA")
	}
	collectorListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return result, err
	}
	defer collectorListener.Close()
	receiver := &collector{counts: map[string]int{}, metricNames: map[string]bool{}, secret: token}
	collectorServer := &http.Server{Handler: receiver, ReadHeaderTimeout: 5 * time.Second}
	go collectorServer.Serve(tls.NewListener(collectorListener, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{certificate}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots}))
	defer collectorServer.Close()
	for _, name := range []string{"server.crt", "server.key", "client.crt", "client.key", "ca.crt"} {
		data, err := os.ReadFile(filepath.Join(fixtures, name))
		if err != nil {
			return result, err
		}
		path := filepath.Join(work, name)
		if err = os.WriteFile(path, data, 0o600); err != nil {
			return result, err
		}
		if err = os.Chown(path, apiUID, apiUID); err != nil {
			return result, err
		}
	}
	socket := filepath.Join(work, "launcher.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return result, err
	}
	defer listener.Close()
	if err = os.Chmod(socket, 0o600); err != nil {
		return result, err
	}
	if err = os.Chown(socket, apiUID, apiUID); err != nil {
		return result, err
	}
	go serveLauncher(listener)
	address, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return result, err
	}
	apiAddress := address.Addr().String()
	_ = address.Close()
	configBytes, err := os.ReadFile(filepath.Join(root, "config/config.production.json.template"))
	if err != nil {
		return result, err
	}
	var config sandbox.Config
	if err = json.Unmarshal(configBytes, &config); err != nil {
		return result, err
	}
	config.Listen, config.LauncherSocket, config.AuthPolicyPath = apiAddress, socket, filepath.Join(work, "auth.json")
	config.AuditLogPath, config.RunRoot = filepath.Join(work, "audit.jsonl"), filepath.Join(work, "run")
	config.TLS = &sandbox.TLSConfig{CertFile: filepath.Join(work, "server.crt"), KeyFile: filepath.Join(work, "server.key"), ClientCAFile: filepath.Join(work, "ca.crt")}
	config.OTLP = &otlp.Config{Endpoint: "https://" + collectorListener.Addr().String(), IntervalMS: 1000, TimeoutMS: 5000,
		CAFile: filepath.Join(work, "ca.crt"), ClientCertFile: filepath.Join(work, "client.crt"), ClientKeyFile: filepath.Join(work, "client.key")}
	if !config.Production || config.VMExecutionControl {
		return result, errors.New("candidate production or execution-control defaults changed")
	}
	if err = writeJSON(config.AuthPolicyPath, sandbox.AuthPolicyFile{Protocol: "osv-sandbox-auth/v1", Tenants: []sandbox.TenantPolicy{{ID: "installed-api-probe", TokenSHA256: digest([]byte(token)), AllowedEntrypoints: []string{"/bin/true"}, RequestsPerSecond: 1000, Burst: 1000, MaxConcurrent: 2}}}); err != nil {
		return result, err
	}
	configPath := filepath.Join(work, "config.json")
	if err = writeJSON(configPath, config); err != nil {
		return result, err
	}
	if _, err = sandbox.LoadConfig(configPath); err != nil {
		return result, err
	}
	logfile, err := os.OpenFile(filepath.Join(work, "api.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return result, err
	}
	defer logfile.Close()
	api := exec.Command(apiPath, "-require-production=true", "-config", configPath)
	api.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: apiUID, Gid: apiUID}}
	api.Stdout, api.Stderr = logfile, logfile
	if err = api.Start(); err != nil {
		return result, err
	}
	waited := false
	done := make(chan error, 1)
	go func() { done <- api.Wait() }()
	defer func() {
		if !waited {
			_ = api.Process.Kill()
			<-done
		}
	}()
	clientTLS := &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots, Certificates: []tls.Certificate{clientCertificate}}
	request := func(client *http.Client, method, path, authorization string, want, major int) error {
		r, err := http.NewRequest(method, "https://"+apiAddress+path, nil)
		if err != nil {
			return err
		}
		if authorization != "" {
			r.Header.Set("Authorization", "Bearer "+authorization)
		}
		response, err := client.Do(r)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		_, err = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
		if err != nil {
			return err
		}
		return require(response.StatusCode == want && response.ProtoMajor == major, "actual API HTTP status or protocol differs")
	}
	h1Transport := &http.Transport{TLSClientConfig: clientTLS.Clone(), TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}}
	defer h1Transport.CloseIdleConnections()
	h1 := &http.Client{Transport: h1Transport, Timeout: 5 * time.Second}
	deadline := time.Now().Add(15 * time.Second)
	for {
		if err = request(h1, "GET", "/healthz", token, 200, 1); err == nil {
			break
		}
		select {
		case <-done:
			waited = true
			return result, errors.New("packaged API exited before readiness")
		default:
		}
		if time.Now().After(deadline) {
			return result, fmt.Errorf("packaged API startup: %w", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	statusBytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", api.Process.Pid))
	if err != nil || !strings.Contains(string(statusBytes), fmt.Sprintf("Uid:\t%d\t%d\t%d\t%d", apiUID, apiUID, apiUID, apiUID)) {
		return result, errors.New("actual API does not have four nonroot UIDs")
	}
	h2Transport := &http.Transport{TLSClientConfig: clientTLS.Clone(), ForceAttemptHTTP2: true}
	defer h2Transport.CloseIdleConnections()
	h2 := &http.Client{Transport: h2Transport, Timeout: 5 * time.Second}
	for _, row := range []struct {
		client             *http.Client
		method, path, auth string
		status, major      int
	}{
		{h1, "GET", "/metrics", token, 200, 1}, {h2, "GET", "/healthz", token, 200, 2},
		{h2, "GET", "/readyz", token, 503, 2}, {h2, "GET", "/metrics", "", 401, 2},
		{h2, "GET", privatePath, token, 404, 2}, {h2, "POST", "/healthz", token, 405, 2},
	} {
		if err = request(row.client, row.method, row.path, row.auth, row.status, row.major); err != nil {
			return result, err
		}
	}
	connection, err := grpc.NewClient(apiAddress, grpc.WithTransportCredentials(credentials.NewTLS(clientTLS.Clone())), grpc.WithNoProxy())
	if err != nil {
		return result, err
	}
	defer connection.Close()
	client := controlv1.NewControlClient(connection)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	authorized := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
	if _, err = client.PrometheusMetrics(ctx, &controlv1.PrometheusMetricsRequest{}); status.Code(err) != codes.Unauthenticated {
		return result, errors.New("protected native RPC accepted missing bearer token")
	}
	health, err := client.Health(authorized, &controlv1.HealthRequest{})
	if err != nil || health.GetStatus() != "ok" {
		return result, fmt.Errorf("installed native health: %w", err)
	}
	ready, err := client.Readiness(authorized, &controlv1.ReadinessRequest{})
	if err != nil || ready.GetStatus() != "not-ready" {
		return result, errors.New("fixture readiness was incorrectly promoted")
	}
	metrics, err := client.PrometheusMetrics(authorized, &controlv1.PrometheusMetricsRequest{})
	if err != nil || !strings.Contains(metrics.GetText(), "osv_sandbox_http_requests_total") {
		return result, errors.New("installed native metrics unavailable")
	}
	unknown := "/sandbox.control.v1.Control/PrivateUnimplementedSentinel"
	if err = connection.Invoke(authorized, unknown, &controlv1.TransportEmpty{}, &controlv1.TransportEmpty{}); status.Code(err) != codes.Unimplemented || strings.Contains(err.Error(), "PrivateUnimplementedSentinel") {
		return result, errors.New("native unknown-method status or privacy changed")
	}
	deadline = time.Now().Add(15 * time.Second)
	for {
		counts, valid, problems := receiver.snapshot()
		if len(problems) > 0 {
			return result, errors.New("independent collector rejected API data")
		}
		if counts["metrics"] > 0 && counts["logs"] > 0 && counts["traces"] > 0 && valid {
			break
		}
		if time.Now().After(deadline) {
			return result, errors.New("independent collector did not observe all three API signals")
		}
		time.Sleep(50 * time.Millisecond)
	}
	before, _, _ := receiver.snapshot()
	if err = request(h1, "GET", privatePath, token, 404, 1); err != nil {
		return result, err
	}
	if err = api.Process.Signal(syscall.SIGTERM); err != nil {
		return result, err
	}
	select {
	case err = <-done:
		waited = true
		if err != nil {
			return result, fmt.Errorf("actual API did not stop cleanly: %w", err)
		}
	case <-time.After(15 * time.Second):
		return result, errors.New("actual API did not drain and exit")
	}
	counts, valid, problems := receiver.snapshot()
	if !valid || len(problems) > 0 || counts["logs"] <= before["logs"] || counts["traces"] <= before["traces"] {
		return result, errors.New("final HTTP observation was not drained to collector")
	}
	logs, err := os.ReadFile(filepath.Join(work, "api.log"))
	if err != nil {
		return result, err
	}
	if bytes.Contains(logs, []byte(token)) || bytes.Contains(logs, []byte("BEGIN PRIVATE KEY")) {
		return result, errors.New("API diagnostics disclosed credentials")
	}
	result["passed"], result["actual_API_uid"], result["same_TLS_listener_HTTP_major_versions"] = true, apiUID, []int{1, 2}
	apiBytes, err = os.ReadFile(apiPath)
	if err != nil || digest(apiBytes) != apiSHA256 {
		return result, errors.New("actual API bytes changed during process validation")
	}
	result["actual_packaged_API_SHA256"] = apiSHA256
	result["OTLP_record_counts"], result["graceful_final_observation_drained"] = counts, true
	result["cases"] = []string{"installed-rest-contracts-nonroot", "installed-grpc-contracts-nonroot", "installed-api-mtls-HTTP1-HTTP2-native-grpc", "installed-api-OTLP-three-signals-and-drain"}
	return result, nil
}

func main() {
	root := flag.String("root", "", "actual installed candidate root")
	fixtures := flag.String("fixtures", "", "disposable mTLS fixture directory")
	work := flag.String("work", "", "new root-owned validation directory")
	output := flag.String("output", "", "new nonsecret result file")
	readContracts := flag.Bool("contracts-only", false, "child mode: read installed contracts")
	flag.Parse()
	if *readContracts {
		value, err := contracts(*root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_ = json.NewEncoder(os.Stdout).Encode(value)
		return
	}
	result, err := run(*root, *fixtures, *work)
	if err != nil {
		result["error"] = err.Error()
	}
	data, encodeErr := json.MarshalIndent(result, "", "  ")
	file, openErr := os.OpenFile(*output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if openErr == nil {
		_, openErr = file.Write(append(data, '\n'))
		closeErr := file.Close()
		if openErr == nil {
			openErr = closeErr
		}
	}
	if err != nil || encodeErr != nil || openErr != nil {
		fmt.Fprintln(os.Stderr, "installed API probe failed; inspect private result and API diagnostics")
		os.Exit(1)
	}
	fmt.Println("INSTALLED_API_PROCESS_PASS")
}
