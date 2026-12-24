package components

import (
	"fmt"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

func (s *SCPManager) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Handle input modes first - route ALL input modes to handleInputMode
	switch s.inputMode {
	case ModeSearch, ModeCreateFile, ModeRename, ModeChangeDir, ModeConfirmDelete:
		return s.handleInputMode(msg)
	}

	// Normal mode key handling
	switch msg.String() {
	case "esc":
		if s.filtered {
			s.clearFilter()
			return s, nil
		}
		s.Close()
		return s, nil
	case "tab", "shift+tab":
		s.clearFilter()
		s.activePanel = 1 - s.activePanel
		return s, nil
	case "pgup", "pgdown", "home", "end":
		p := s.getActivePanel()
		step := max(1, s.height-6)
		switch msg.String() {
		case "home":
			p.SelectedIdx = 0
		case "end":
			p.SelectedIdx = max(0, len(p.Files)-1)
		case "pgup":
			p.SelectedIdx = max(0, p.SelectedIdx-step)
		case "pgdown":
			p.SelectedIdx = max(0, min(len(p.Files)-1, p.SelectedIdx+step))
		}
		return s, nil
	case "up", "k":
		panel := s.getActivePanel()
		if panel.SelectedIdx > 0 {
			panel.SelectedIdx--
			// Auto-scroll logic handled in view
		}
		return s, nil

	case "down", "j":
		panel := s.getActivePanel()
		if panel.SelectedIdx < len(panel.Files)-1 {
			panel.SelectedIdx++
			// Auto-scroll logic handled in view
		}
		return s, nil

	case "enter":
		// Enter directory
		return s, s.enterDirectory()

	case "backspace", "h":
		// Go up one directory
		return s, s.goUpDirectory()

	case "n":
		// Create new file
		s.inputMode = ModeCreateFile
		s.inputBuffer = ""
		s.status = "Create file (use / for directories): "
		return s, nil

	case "r":
		// Rename file
		panel := s.getActivePanel()
		if panel.SelectedIdx >= 0 && panel.SelectedIdx < len(panel.Files) {
			s.inputMode = ModeRename
			s.inputBuffer = panel.Files[panel.SelectedIdx].Name
			s.status = "Rename to: "
		}
		return s, nil

	case "d", "x":
		// Delete file - show confirmation first
		panel := s.getActivePanel()
		if panel.SelectedIdx >= 0 && panel.SelectedIdx < len(panel.Files) {
			file := panel.Files[panel.SelectedIdx]
			s.deleteTarget = &file
			s.inputMode = ModeConfirmDelete
			typeStr := "file"
			if file.IsDir {
				typeStr = "directory"
			}
			s.status = fmt.Sprintf("Delete %s '%s'? (y/n): ", typeStr, file.Name)
		}
		return s, nil

	case "c":
		// Change directory - cd command
		s.inputMode = ModeChangeDir
		s.inputBuffer = ""
		s.status = "Change directory (absolute path): "
		return s, nil

	case "/":
		s.clearFilter()
		s.originalFiles = s.getActivePanel().Files
		s.filtered = true
		s.inputMode = ModeSearch
		s.inputBuffer = ""
		s.status = "Filter  "
		return s, nil
	case "ctrl+l":
		// Refresh current panel
		if s.activePanel == 0 {
			return s, s.listLocalFiles()
		}
		return s, s.listRemoteFiles()
	}

	return s, nil
}

// Helper functions

func (s *SCPManager) getActivePanel() *Panel {
	if s.activePanel == 0 {
		return &s.localPanel
	}
	return &s.remotePanel
}

// handleInputMode handles key input when in search, create, or rename mode
func (s *SCPManager) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Special handling for delete confirmation
	if s.inputMode == ModeConfirmDelete {
		return s.handleDeleteConfirmation(msg)
	}

	switch msg.String() {
	case "esc":
		if s.inputMode == ModeSearch {
			s.clearFilter()
		}
		s.inputMode = ModeNormal
		s.inputBuffer = ""
		s.deleteTarget = nil
		s.status = "Connected"
		return s, nil
	case "ctrl+f":
		if s.inputMode == ModeSearch && s.inputBuffer != "" {
			return s, s.startRecursive()
		}
		return s, nil
	case "enter":
		// Execute the action based on mode
		switch s.inputMode {
		case ModeSearch:
			return s.executeSearch()
		case ModeCreateFile:
			return s.executeCreateFile()
		case ModeRename:
			return s.executeRename()
		case ModeChangeDir:
			return s.executeChangeDir()
		}
		return s, nil

	case "backspace":
		_, size := utf8.DecodeLastRuneInString(s.inputBuffer)
		s.inputBuffer = s.inputBuffer[:len(s.inputBuffer)-size]
	case "ctrl+u":
		s.inputBuffer = ""
	case "up", "ctrl+p", "down", "ctrl+n":
		if s.inputMode == ModeSearch {
			p := s.getActivePanel()
			step := 1
			if msg.Type == tea.KeyUp || msg.Type == tea.KeyCtrlP {
				step = -1
			}
			p.SelectedIdx = max(0, min(len(p.Files)-1, p.SelectedIdx+step))
		}
		return s, nil
	default:
		if msg.Type != tea.KeyRunes && msg.Type != tea.KeySpace {
			return s, nil
		}
		if msg.Type == tea.KeySpace {
			s.inputBuffer += " "
		} else {
			s.inputBuffer += string(msg.Runes)
		}
	}
	if s.inputMode == ModeSearch {
		s.cancelSearch()
		s.status = "Filter  "
		panel := s.getActivePanel()
		panel.Files = nil
		panel.SelectedIdx = 0
		for _, file := range s.originalFiles {
			if fuzzyMatch(s.inputBuffer, file.Name) {
				panel.Files = append(panel.Files, file)
			}
		}
	}
	return s, nil
}
