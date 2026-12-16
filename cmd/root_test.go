package cmd

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuffer is a bytes.Buffer that the server's goroutines can write to while
// the test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// run executes barcomic with args, answering any prompt from stdin, and
// returns what it wrote to each stream.
func run(t *testing.T, stdin string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut syncBuffer
	root := NewRootCmd(false, &out, &errOut)
	root.SetIn(strings.NewReader(stdin))
	root.SetArgs(args)
	err = root.ExecuteContext(t.Context())
	return out.String(), errOut.String(), err
}

// freePort returns a local port that nothing was listening on a moment ago.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// TestRootServes is the flag test for the root command. Each row starts a
// server on a free local port and reads what its flag changed off the running
// server. Every row passes --no-keystrokes, so a test run never types into the
// window the developer has focused.
func TestRootServes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		args       []string
		stdin      string
		https      bool
		wantStderr []string
	}{
		{
			name:       "an address serves http without the prompt",
			args:       []string{"--addr", "127.0.0.1"},
			wantStderr: []string{"Starting HTTP server"},
		},
		{
			name:       "--https serves https",
			args:       []string{"--addr", "127.0.0.1", "--https"},
			https:      true,
			wantStderr: []string{"Starting HTTPS server"},
		},
		{
			name:       "--interactive asks for the address",
			stdin:      "127.0.0.1\n",
			wantStderr: []string{"[?] Enter IP address"},
		},
		{
			name:       "--debug logs each barcode, untyped under --no-keystrokes",
			args:       []string{"--addr", "127.0.0.1", "--debug"},
			wantStderr: []string{`msg="received barcode"`, "barcode=759606096015", "typed=false"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			port := freePort(t)
			args := append([]string{"--port", port, "--no-keystrokes"}, tc.args...)

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var out, errOut syncBuffer
			root := NewRootCmd(false, &out, &errOut)
			root.SetIn(strings.NewReader(tc.stdin))
			root.SetArgs(args)
			done := make(chan error, 1)
			go func() { done <- root.ExecuteContext(ctx) }()

			scheme := "http"
			client := &http.Client{Timeout: 5 * time.Second}
			if tc.https {
				scheme = "https"
				// The certificate is self-signed, made fresh for this server
				client.Transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
			}
			base := scheme + "://127.0.0.1:" + port

			if got := waitForHealth(t, client, base, done); got != "OK" {
				t.Fatalf("GET /health = %q, want OK", got)
			}
			resp, err := client.Post(base+"/barcode", "text/plain", strings.NewReader("759606096015"))
			if err != nil {
				t.Fatalf("POST /barcode: %v", err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || string(body) != "759606096015" {
				t.Errorf("POST /barcode = %d %q, want 200 and the barcode", resp.StatusCode, body)
			}

			cancel()
			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Errorf("barcomic returned %v after the interrupt, want context.Canceled", err)
			}
			if out.String() != "" {
				t.Errorf("stdout = %q, want nothing", out.String())
			}
			for _, want := range tc.wantStderr {
				if !strings.Contains(errOut.String(), want) {
					t.Errorf("stderr does not contain %q:\n%s", want, errOut.String())
				}
			}
		})
	}
}

// waitForHealth polls /health until the server answers, and returns the body.
// It fails the test if barcomic exits first or never answers.
func waitForHealth(t *testing.T, client *http.Client, base string, done <-chan error) string {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			t.Fatalf("barcomic exited before serving: %v", err)
		default:
		}
		resp, err := client.Get(base + "/health")
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return strings.TrimSpace(string(body))
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("barcomic did not answer on %s within a minute", base)
	return ""
}

// The address and port are checked before the server starts, so each bad one
// fails without anything on stdout. None of these addresses reaches the DNS
// lookup barcomic falls back to for a host name.
func TestRootErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
	}{
		{name: "no address and no prompt", args: []string{"--interactive=false"}},
		{name: "port out of range", args: []string{"--addr", "127.0.0.1", "--port", "99999"}},
		{name: "port not a number", args: []string{"--addr", "127.0.0.1", "--port", "web"}},
		{name: "unknown flag", args: []string{"--no-such-flag"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stdout, _, err := run(t, "", append(tc.args, "--no-keystrokes")...)
			if err == nil {
				t.Fatal("barcomic returned no error")
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
		})
	}
}
