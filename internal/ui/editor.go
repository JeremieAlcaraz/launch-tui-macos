package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) openEditorCmd() tea.Cmd {
	service, ok := m.selectedService()
	if !ok {
		return nil
	}

	name, args := resolveEditorCommand()
	if name == "" {
		return func() tea.Msg { return actionResultMsg{err: fmt.Errorf("no editor found (set $EDITOR)")} }
	}

	cmd := exec.Command(name, append(args, service.PlistPath)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		if err != nil {
			return actionResultMsg{err: fmt.Errorf("editor failed: %w", err)}
		}
		return actionResultMsg{message: fmt.Sprintf("Edited %s", service.Label)}
	})
}

func resolveEditorCommand() (string, []string) {
	if editor := strings.TrimSpace(os.Getenv("EDITOR")); editor != "" {
		parts := strings.Fields(editor)
		if len(parts) > 0 {
			return parts[0], parts[1:]
		}
	}

	for _, candidate := range []string{"nvim", "vim", "nano"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}

	return "", nil
}
