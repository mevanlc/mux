package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mevanlc/mux/tmux"
)

var sortChoices = [...]struct {
	by    tmux.SortBy
	label string
}{
	{tmux.SortByActivity, "Activity"},
	{tmux.SortByName, "Name"},
	{tmux.SortByDirectory, "Directory"},
}

type sortModel struct {
	options         tmux.SortOptions
	attachedFocused bool
}

func (m *sortModel) move(delta int) {
	index := len(sortChoices)
	if !m.attachedFocused {
		for i, choice := range sortChoices {
			if choice.by == m.options.By {
				index = i
				break
			}
		}
	}
	count := len(sortChoices) + 1
	index = (index + delta + count) % count
	m.attachedFocused = index == len(sortChoices)
	if !m.attachedFocused {
		m.options.By = sortChoices[index].by
	}
}

func (m Model) updateSort(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "up", "k", "left", "h":
		m.sortMod.move(-1)
	case "down", "j", "right", "l":
		m.sortMod.move(1)
	case "tab", "shift+tab":
		m.sortMod.attachedFocused = !m.sortMod.attachedFocused
	case " ":
		if m.sortMod.attachedFocused {
			m.sortMod.options.AttachedFirst = !m.sortMod.options.AttachedFirst
		}
	case "enter":
		m.mode = modeList
		if m.sortOptions != m.sortMod.options {
			m.sortOptions = m.sortMod.options
			_ = saveSortOptions(m.sortOptions)
			m.setSortedSessions(m.sessions)
			return m, m.refreshCurrentPreview()
		}
	case "esc":
		m.mode = modeList
	}
	return m, nil
}

func (m sortModel) View(width, height int) string {
	innerWidth := min(29, width-2)
	if innerWidth < 7 {
		return "Sort"
	}
	border := lipgloss.NewStyle().Foreground(colorPrimary)
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF"))
	focused := lipgloss.NewStyle().Foreground(colorCursor).Background(colorSelected)
	var choices []string
	for _, choice := range sortChoices {
		marker := "( )"
		selected := choice.by == m.options.By
		if selected {
			marker = "(●)"
		}
		style := labelStyle
		if selected && !m.attachedFocused {
			style = focused
		}
		choices = append(choices, "  "+style.Render(marker+" "+choice.label))
	}
	checkbox := "[ ] Attached first"
	if m.options.AttachedFirst {
		checkbox = "[x] Attached first"
	}
	checkboxStyle := labelStyle
	if m.attachedFocused {
		checkboxStyle = focused
	}
	checkbox = "  " + checkboxStyle.Render(checkbox)
	help := "  " + helpKeyStyle.Render("⏎") + helpStyle.Render(" apply       ") +
		helpKeyStyle.Render("esc") + helpStyle.Render(" cancel")
	rows := choices
	if height >= 11 {
		rows = append([]string{""}, choices...)
		rows = append(rows, "", checkbox, "", "", help)
	} else {
		rows = append(rows, checkbox, help)
	}

	lines := []string{border.Render("┌─ ") + inputLabelStyle.Render("Sort") +
		border.Render(" "+strings.Repeat("─", innerWidth-7)+"┐")}
	for _, row := range rows {
		lines = append(lines, border.Render("│")+padOrTruncate(row, innerWidth)+ansiReset+border.Render("│"))
	}
	lines = append(lines, border.Render("└"+strings.Repeat("─", innerWidth)+"┘"))
	return strings.Join(lines, "\n")
}
