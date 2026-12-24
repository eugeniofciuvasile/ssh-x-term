//go:build !windows

package ui

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
)

// Pass the profile ID and optional policy path as arguments. Never build shell
// strings from host labels, credentials or the user's configuration.
func launchWindow(profile []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if os.Getenv("TMUX") != "" {
		args := []string{"new-window", "-n", "SXT"}
		if socket := os.Getenv("SSH_AUTH_SOCK"); socket != "" {
			args = append(args, "-e", "SSH_AUTH_SOCK="+socket)
		}
		args = append(args, "--", exe)
		return exec.Command("tmux", append(args, profile...)...).Run()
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
		args := append(launcher[1:], exe)
		cmd := exec.Command(program, append(args, profile...)...)
		if err := cmd.Start(); err != nil {
			return err
		}
		go cmd.Wait()
		return nil
	}
	return errors.New("no supported terminal found")
}
