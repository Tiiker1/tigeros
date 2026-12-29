package runner

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_TIGEROS_HELPER") != "1" {
		return
	}
	println("out=" + os.Getenv("MSG"))
	println("host_secret=" + os.Getenv("TIGEROS_TEST_HOST_SECRET"))
	println("has_path=" + boolStr(os.Getenv("PATH") != ""))
	os.Exit(0)
}

func TestRunProcessCapturesLogsAndAllowlistEnv(t *testing.T) {
	t.Setenv("TIGEROS_TEST_HOST_SECRET", "super-secret-value")

	exited := make(chan int, 1)
	r := New(func(id string, code int) {
		exited <- code
	})

	err := r.Start("a1", Spec{
		Command: []string{os.Args[0], "-test.run=TestHelperProcess"},
		Env: map[string]string{
			"GO_TIGEROS_HELPER": "1",
			"MSG":               "hi-there",
		},
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	if err := r.Start("a1", Spec{Command: []string{os.Args[0]}}); err != ErrAlreadyRunning {
		t.Fatalf("expected ErrAlreadyRunning while starting, got %v", err)
	}

	select {
	case code := <-exited:
		if code != 0 {
			t.Fatalf("exit code=%d want 0", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for helper exit")
	}

	logs := r.Logs("a1")
	if !strings.Contains(logs, "out=hi-there") {
		t.Fatalf("missing expected log output, logs=%q", logs)
	}
	if strings.Contains(logs, "host_secret=super-secret-value") {
		t.Fatalf("host secret leaked to child env, logs=%q", logs)
	}
	if !strings.Contains(logs, "host_secret=\n") && !strings.Contains(logs, "host_secret=\r\n") {
		t.Fatalf("expected empty host_secret in child, logs=%q", logs)
	}
	if !strings.Contains(logs, "has_path=yes") {
		t.Fatalf("expected PATH to be passed to child, logs=%q", logs)
	}
}

func boolStr(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func TestStartMissingExecutable(t *testing.T) {
	r := New(nil)
	err := r.Start("bad", Spec{Command: []string{"definitely-not-a-real-binary-tigeros-xyz"}})
	if err == nil {
		t.Fatal("expected error for missing executable")
	}
}

func TestStopNonRunningIsNoop(t *testing.T) {
	r := New(nil)
	if err := r.Stop("never-started"); err != nil {
		t.Fatalf("stop should be idempotent, got %v", err)
	}
}
