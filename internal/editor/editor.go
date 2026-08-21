package editor

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			PaddingLeft(1)

	footerStyle = lipgloss.NewStyle().
			Faint(true).
			PaddingLeft(1)
)

type Model struct {
	textarea textarea.Model
	name     string
	width    int
	height   int
	saved    bool
}

func New(name string, initialContent string) Model {
	ta := textarea.New()

	ta.SetValue(initialContent)
	ta.Focus()

	ta.Prompt = "│ "
	ta.CharLimit = 0

	return Model{
		textarea: ta,
		name:     name,
	}
}

func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		m.textarea.SetWidth(msg.Width)
		m.textarea.SetHeight(msg.Height - 4)

	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+s":
			m.saved = true
			return m, tea.Quit

		case "ctrl+q":
			m.saved = false
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd

	m.textarea, cmd = m.textarea.Update(msg)

	return m, cmd
}

func (m Model) View() string {

	if m.width == 0 {
		return ""
	}

	title := titleStyle.Render(
		fmt.Sprintf("remindme · %s", m.name),
	)

	footer := footerStyle.Render(
		"Ctrl+S Save    Ctrl+Q Quit",
	)

	content := m.textarea.View()

	availableHeight := m.height - 3

	lines := strings.Split(content, "\n")

	if len(lines) < availableHeight {
		for len(lines) < availableHeight {
			lines = append(lines, "")
		}
	}

	content = strings.Join(lines, "\n")

	return title + "\n" +
		content + "\n" +
		footer
}

func (m Model) Content() string {
	return m.textarea.Value()
}

func (m Model) Saved() bool {
	return m.saved
}

func Run(name string, initialContent string) (string, bool, error) {

	model := New(name, initialContent)

	finalModel, err := tea.NewProgram(
		model,
		tea.WithAltScreen(),
	).Run()

	if err != nil {
		return "", false, err
	}

	m := finalModel.(Model)

	return m.Content(), m.Saved(), nil
}
