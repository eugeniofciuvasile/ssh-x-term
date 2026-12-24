//go:build !windows

package ui

import (
	"errors"
	"os"
	"os/exec"
	"runtime"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// Pass only the profile ID to a new SXT instance. Do not construct shell
// strings from host labels, credentials or the user's configuration.
func launchWindow(c config.SSHConnection) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if os.Getenv("TMUX") != "" {
		args := []string{"new-window", "-n", "SXT"}
		if socket := os.Getenv("SSH_AUTH_SOCK"); socket != "" {
			args = append(args, "-e", "SSH_AUTH_SOCK="+socket)
		}
		return exec.Command("tmux", append(args, "--", exe, "-c", c.ID)...).Run()
	}
	if runtime.GOOS != "darwin" && os.Getenv("DISPLAY") == "" &&
		os.Getenv("WAYLAND_DISPLAY") == "" {
		return errors.New("no graphical display or tmux session")
	}
	for _, launcher := range [][]string{
		{"x-terminal-emulator", "-e"},
		{"kitty"},
		{"wezterm", "start", "--"},
		{"gnome-terminal", "--"},
		{"konsole", "-e"},
		{"alacritty", "-e"},
		{"xterm", "-e"},
	} {
		program, err := exec.LookPath(launcher[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(program, append(launcher[1:], exe, "-c", c.ID)...)
		if err := cmd.Start(); err != nil {
			return err
		}
		go cmd.Wait()
		return nil
	}
	return errors.New("no supported terminal found")
}
