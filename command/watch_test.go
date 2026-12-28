package command

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRunWatchCommand(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("requires sh")
	}

	out, err := runWatchCommand(5*time.Second, sh, "-c", "printf ok")
	if err != nil || out != "ok" {
		t.Fatalf("success: got %q, %v", out, err)
	}

	out, err = runWatchCommand(5*time.Second, sh, "-c", "printf failed >&2; exit 2")
	if err == nil || !strings.Contains(err.Error(), "exit status 2") || out != "failed" {
		t.Fatalf("failure: got %q, %v", out, err)
	}

	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("requires sleep")
	}
	out, err = runWatchCommand(time.Second, sh, "-c", "printf ready; exec sleep 10")
	if err == nil || err.Error() != "command timed out" || out != "ready" {
		t.Fatalf("timeout: got %q, %v", out, err)
	}
}
