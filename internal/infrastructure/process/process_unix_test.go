//go:build !windows

package process

import (
	"bufio"
	"os/exec"
	"testing"
	"time"
)

func TestKillProcessTree_ForcesProcessThatIgnoresSIGTERM(t *testing.T) {
	cmd := exec.Command("sh", "-c", `trap "" TERM; echo ready; while :; do sleep 0.1; done`)
	SetProcAttr(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := bufio.NewReader(stdout).ReadString('\n'); err != nil {
		t.Fatalf("esperando a que el proceso instale el trap: %v", err)
	}

	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()

	if err := KillProcessTree(cmd); err != nil {
		t.Fatalf("KillProcessTree: %v", err)
	}
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("el proceso sigue vivo tras KillProcessTree")
	}

	if err := KillProcessTree(cmd); err != nil {
		t.Fatalf("matar un proceso ya terminado no deberia fallar: %v", err)
	}
}
