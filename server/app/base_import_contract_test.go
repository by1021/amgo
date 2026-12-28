package app

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestProjectDocumentationAndDataContract(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	dataDir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "state.json"), []byte("{\"ok\":true}"), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(t.TempDir(), "amgo.sha256")
	run := func(args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "AMGO_DATA_DIR="+dataDir)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v failed: %v\n%s", args, err, output)
		}
	}
	run("bash", "scripts/verify-project-data.sh", "snapshot", manifest)
	run("bash", "scripts/verify-project-data.sh", "verify", manifest)

	second := filepath.Join(t.TempDir(), "amgo.sha256")
	run("bash", "scripts/verify-project-data.sh", "snapshot", second)
	first, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	later, err := os.ReadFile(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(later) {
		t.Fatal("project .amgo manifest changed while verification ran")
	}
}

func TestAmgoBuildVersionAndHealthContract(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	tmp := t.TempDir()
	binary := filepath.Join(tmp, "amgo")
	build := exec.Command("go", "build", "-o", binary, "./cli/cmd")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	version := exec.Command(binary, "--version")
	if output, err := version.Output(); err != nil || !strings.Contains(string(output), "amgo version:") {
		t.Fatalf("version check failed: err=%v output=%s", err, output)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	cmd := exec.Command(binary, "-foreground", "-no-relayer", "-addr", addr)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "HOME="+tmp)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	_ = stdout // retain the pipe so the child cannot block on inherited output.
	client := &http.Client{Timeout: 300 * time.Millisecond}
	url := fmt.Sprintf("http://%s/health", addr)
	var body string
	for i := 0; i < 40; i++ {
		resp, requestErr := client.Get(url)
		if requestErr == nil {
			body = readSmallBody(resp)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK && strings.TrimSpace(body) != "" {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("health check did not become ready at %s", url)
}

func TestAmgoServesWebShell(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	tmp := t.TempDir()
	binary := filepath.Join(tmp, "amgo")
	build := exec.Command("go", "build", "-o", binary, "./cli/cmd")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	cmd := exec.Command(binary, "-foreground", "-no-relayer", "-addr", addr)
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "HOME="+tmp)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	client := &http.Client{Timeout: 300 * time.Millisecond}
	url := fmt.Sprintf("http://%s/", addr)
	for i := 0; i < 40; i++ {
		resp, requestErr := client.Get(url)
		if requestErr == nil {
			body := readSmallBody(resp)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK && strings.Contains(body, "<!doctype html>") {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("amgo web shell did not become ready at %s", url)
}

func readSmallBody(resp *http.Response) string {
	scanner := bufio.NewScanner(resp.Body)
	if scanner.Scan() {
		return scanner.Text()
	}
	return ""
}
