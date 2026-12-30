//go:build !windows

package process

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

const (
	termGracePeriod  = 3 * time.Second
	exitPollInterval = 50 * time.Millisecond
)

func SetProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

// KillProcessTree pide un cierre ordenado al grupo y regresa cuando ya no
// queda ningun proceso; si alguno ignora SIGTERM, lo fuerza con SIGKILL.
// Otra goroutine debe estar en cmd.Wait: un zombie sin recolectar sigue
// contando como vivo.
func KillProcessTree(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}

	pgid := cmd.Process.Pid
	err := syscall.Kill(-pgid, syscall.SIGTERM)
	for deadline := time.Now().Add(termGracePeriod); err == nil && time.Now().Before(deadline); {
		time.Sleep(exitPollInterval)
		err = syscall.Kill(-pgid, 0)
	}
	if err == nil {
		err = syscall.Kill(-pgid, syscall.SIGKILL)
	}
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
