package commands

import (
	"os"
	"os/exec"

	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/events"
)

// resolveShell returns the configured shell, or else the login shell.
func resolveShell(configured string) string {
	if configured != "" {
		return configured
	}
	if s := os.Getenv("SHELL"); s != "" {
		return s
	}
	return "/bin/sh"
}

// OpenShellCmd opens shell, or the login shell when it is empty, in dir.
func OpenShellCmd(shell, dir string) tea.Cmd {
	cmd := exec.Command(resolveShell(shell))
	cmd.Dir = dir
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return events.CmdComplete{Err: err} })
}
