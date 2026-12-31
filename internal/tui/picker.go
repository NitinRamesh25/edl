package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/NitinRamesh25/edl/internal/edl"
)

type model struct {
	chapters  []edl.Chapter
	cursor    int
	editing   bool
	editBuf   string
	confirmed bool
	cancelled bool
}

func PickChapters(chapters []edl.Chapter) ([]edl.Chapter, bool, error) {
	copied := make([]edl.Chapter, len(chapters))
	copy(copied, chapters)

	m := model{chapters: copied}
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return nil, false, err
	}
	res := finalModel.(model)
	if res.cancelled {
		return nil, false, nil
	}
	return res.chapters, res.confirmed, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}

	if m.editing {
		switch keyMsg.String() {
		case "enter":
			trimmed := strings.TrimSpace(m.editBuf)
			if trimmed != "" {
				m.chapters[m.cursor].Title = trimmed
			}
			m.editing = false
		case "esc":
			m.editing = false
		case "backspace":
			if len(m.editBuf) > 0 {
				m.editBuf = m.editBuf[:len(m.editBuf)-1]
			}
		default:
			if text := keyMsg.Text; text != "" {
				m.editBuf += text
			}
		}
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.chapters)-1 {
			m.cursor++
		}
	case "space":
		if len(m.chapters) > 0 {
			m.chapters[m.cursor].Enabled = !m.chapters[m.cursor].Enabled
		}
	case "e":
		if len(m.chapters) > 0 {
			m.editing = true
			m.editBuf = m.chapters[m.cursor].Title
		}
	case "enter":
		m.confirmed = true
		return m, tea.Quit
	case "q", "ctrl+c", "esc":
		m.cancelled = true
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString("Select & rename YouTube chapters (↑/↓ move, space toggle, e edit, enter confirm, q cancel)\n\n")

	for i, c := range m.chapters {
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}
		check := "[x]"
		if !c.Enabled {
			check = "[ ]"
		}
		title := c.Title
		if m.editing && i == m.cursor {
			title = m.editBuf + "_"
		}
		fmt.Fprintf(&b, "%s %s %s %s\n", cursor, check, c.Timestamp, title)
	}

	return tea.NewView(b.String())
}
