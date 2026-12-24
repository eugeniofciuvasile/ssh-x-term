package ui

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func launchWindow(c config.SSHConnection) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-c", c.ID)
	if wt, err := exec.LookPath("wt.exe"); err == nil {
		cmd = exec.Command(wt, "-w", "new", exe, "-c", c.ID)
	} else {
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE}
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
