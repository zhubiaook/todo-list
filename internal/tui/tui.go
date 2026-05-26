package tui

import (
	"fmt"
	"strings"

	"demo/internal/store"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle   = lipgloss.NewStyle().Bold(true)
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("62")).Foreground(lipgloss.Color("230"))
	doneStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

type model struct {
	store   *store.Store
	cursor  int
	entries []entry
}

type entry struct {
	task store.Task
}

func newModel(s *store.Store) model {
	return model{store: s}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		case "j", "down":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case " ":
			if len(m.entries) > 0 {
				m.store.Toggle(m.entries[m.cursor].task.ID)
				m.rebuild()
			}
		case "d":
			if len(m.entries) > 0 {
				m.store.Delete(m.entries[m.cursor].task.ID)
				m.rebuild()
				if m.cursor >= len(m.entries) && m.cursor > 0 {
					m.cursor--
				}
			}
		}
	}
	return m, nil
}

func (m *model) rebuild() {
	tasks := m.store.List()
	m.entries = make([]entry, 0, len(tasks))
	for i := range tasks {
		if !tasks[i].Done {
			m.entries = append(m.entries, entry{task: tasks[i]})
		}
	}
	for i := range tasks {
		if tasks[i].Done {
			m.entries = append(m.entries, entry{task: tasks[i]})
		}
	}
}

func (m model) View() string {
	if len(m.entries) == 0 {
		return "No tasks yet. Use `todo add <title>` to create one.\n"
	}

	var b strings.Builder
	var doneStarted bool

	for i, e := range m.entries {
		if !e.task.Done && !doneStarted {
			// first pending entry
		}

		if e.task.Done && !doneStarted {
			if i > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(headerStyle.Render("Done") + "\n")
			doneStarted = true
		}

		if !e.task.Done && !doneStarted && i == 0 {
			b.WriteString(headerStyle.Render("Pending") + "\n")
		}

		b.WriteString(m.renderLine(i, e))
	}

	return b.String()
}

func (m model) renderLine(idx int, e entry) string {
	var line string
	if e.task.Done {
		line = fmt.Sprintf("  [x] %s", e.task.Title)
	} else {
		line = fmt.Sprintf("  [ ] %s", e.task.Title)
	}

	if idx == m.cursor {
		line = selectedStyle.Render(line)
	} else if e.task.Done {
		line = doneStyle.Render(line)
	}

	return line + "\n"
}

func Run(s *store.Store) error {
	m := newModel(s)
	m.rebuild()
	p := tea.NewProgram(m)
	_, err := p.Run()
	return err
}
