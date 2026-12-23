package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mevanlc/mux/tmux"
)

const (
	indentWindow = 2
	indentPane   = 4
)

// renderListView renders the flattened tree (sessions + expanded windows + panes).
// Items must already be flattened by the caller via flatten().
func renderListView(items []listItem, cursor int, filter string, t *treeState, width, height int) string {
	innerWidth := width - 2 // border chars
	innerHeight := height - 2

	if len(items) == 0 {
		msg := "No tmux sessions found"
		if filter != "" {
			msg = fmt.Sprintf("No match: \"%s\"", filter)
		}
		lines := make([]string, innerHeight)
		mid := innerHeight / 2
		for i := range lines {
			if i == mid {
				lines[i] = padOrTruncate(centerText(msg, innerWidth), innerWidth)
			} else {
				lines[i] = strings.Repeat(" ", innerWidth)
			}
		}
		content := strings.Join(lines, "\n")
		return drawBorder(content, width, innerHeight)
	}

	offset := listViewportOffset(cursor, innerHeight)

	lines := make([]string, innerHeight)
	for i := 0; i < innerHeight; i++ {
		idx := i + offset
		if idx < len(items) {
			lines[i] = formatItemRow(items[idx], idx == cursor, innerWidth, t)
		} else {
			lines[i] = strings.Repeat(" ", innerWidth)
		}
	}

	content := strings.Join(lines, "\n")
	return drawBorder(content, width, innerHeight)
}

func listViewportOffset(cursor, innerHeight int) int {
	if innerHeight > 0 && cursor >= innerHeight {
		return cursor - innerHeight + 1
	}
	return 0
}

// hitTestSessionRow returns the item index whose visible session row contains
// the panel-local coordinates. Borders and window/pane child rows are not
// clickable.
func hitTestSessionRow(items []listItem, cursor, x, y, width, height int) int {
	innerWidth := width - 2
	innerHeight := height - 2
	if innerWidth <= 0 || innerHeight <= 0 || x <= 0 || x >= width-1 || y <= 0 || y >= height-1 {
		return -1
	}

	idx := listViewportOffset(cursor, innerHeight) + y - 1
	if idx < 0 || idx >= len(items) || items[idx].kind != itemSession {
		return -1
	}
	return idx
}

// renderSessionList preserves the legacy session-only renderer for tests and
// callers that don't need tree expansion. It wraps each session in a listItem
// and delegates to renderListView with an empty tree state.
func renderSessionList(sessions []tmux.Session, cursor int, filter string, width, height int) string {
	items := make([]listItem, len(sessions))
	for i := range sessions {
		items[i] = listItem{kind: itemSession, session: &sessions[i]}
	}
	state := newTreeState()
	return renderListView(items, cursor, filter, &state, width, height)
}

func formatItemRow(it listItem, selected bool, width int, t *treeState) string {
	switch it.kind {
	case itemWindow:
		expanded := t.isWindowExpanded(it.session.Name, it.window.Index)
		return formatWindowRow(it.window, expanded, selected, width)
	case itemPane:
		return formatPaneRow(it.pane, selected, width)
	default:
		expanded := t.isSessionExpanded(it.session.Name)
		return formatSessionRow(*it.session, expanded, selected, width)
	}
}

func formatSessionRow(s tmux.Session, expanded, selected bool, width int) string {
	row := layoutSessionRow(s, expanded, width)

	if selected {
		style := lipgloss.NewStyle().
			Bold(true).
			Foreground(colorCursor).
			Background(colorSelected)
		return renderSessionRow(row, style)
	}

	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF"))
	return renderSessionRow(row, style)
}

type sessionRowLayout struct {
	text      string
	width     int
	icon      string
	iconColor string
	iconStart int
}

func layoutSessionRow(s tmux.Session, expanded bool, width int) sessionRowLayout {
	chevron := "▶"
	if expanded {
		chevron = "▼"
	}

	status := "○"
	if s.Attached {
		status = "*"
	}

	ago := timeAgo(s.Created)

	icon, iconColor := commandIconPlain(s.ActiveCommand)
	branch := ""
	if s.GitBranch != "" {
		branch = " " + s.GitBranch
	}

	rowWidth := max(0, width)
	prefix := fmt.Sprintf("%s %s ", chevron, status)
	age := " " + ago
	suffix := age
	if icon != "" {
		suffix += " " + icon
	}
	suffix += branch
	labelWidth := max(0, rowWidth-lipgloss.Width(prefix)-lipgloss.Width(suffix))
	label := formatSessionLabel(s, labelWidth)
	text := padOrTruncate(prefix+label+suffix, rowWidth)

	return sessionRowLayout{
		text:      text,
		width:     rowWidth,
		icon:      icon,
		iconColor: iconColor,
		iconStart: lipgloss.Width(prefix) + labelWidth + lipgloss.Width(age) + 1,
	}
}

func formatSessionLabel(s tmux.Session, width int) string {
	const separator = " - "
	if s.Directory == "" || width < 12 {
		return padOrTruncate(truncateWithEllipsis(s.Name, width), width)
	}

	available := width - len(separator)
	directory := abbreviateHome(s.Directory)
	pathWidth := lipgloss.Width(directory)
	// Keep room for a recognizable directory suffix even when the name is long.
	reservedPathWidth := min(pathWidth, 10, available/2)
	name := truncateWithEllipsis(s.Name, available-reservedPathWidth)
	pathSpace := available - lipgloss.Width(name)
	path := directory
	if pathWidth > pathSpace {
		cut := pathWidth - pathSpace + 3
		path = ansi.TruncateLeft(path, cut, "...")
		if overflow := lipgloss.Width(path) - pathSpace; overflow > 0 {
			path = ansi.TruncateLeft(directory, cut+overflow, "...")
		}
	}
	return padOrTruncate(name+separator+path, width)
}

func renderSessionRow(row sessionRowLayout, style lipgloss.Style) string {
	iconEnd := row.iconStart + lipgloss.Width(row.icon)
	if row.iconColor == "" || row.icon == "" || iconEnd > row.width ||
		ansi.Cut(row.text, row.iconStart, iconEnd) != row.icon {
		return style.Render(row.text)
	}

	beforeIcon := ansi.Cut(row.text, 0, row.iconStart)
	afterIcon := ansi.Cut(row.text, iconEnd, row.width)
	iconStyle := style.Foreground(lipgloss.Color(row.iconColor))
	return style.Render(beforeIcon) + iconStyle.Render(row.icon) + style.Render(afterIcon)
}

func formatWindowRow(w *tmux.Window, expanded, selected bool, width int) string {
	chevron := "▶"
	if expanded {
		chevron = "▼"
	}
	marker := " "
	if w.Active {
		marker = "*"
	}

	name := w.Name
	if len(name) > maxSessionNameDisplay {
		name = name[:maxSessionNameDisplay-3] + "..."
	}

	text := fmt.Sprintf("%s%s %s %d:%s", strings.Repeat(" ", indentWindow), chevron, marker, w.Index, name)
	row := padOrTruncate(text, width)

	if selected {
		return lipgloss.NewStyle().
			Bold(true).
			Foreground(colorCursor).
			Background(colorSelected).
			Render(row)
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#9CA3AF")).
		Render(row)
}

func formatPaneRow(p *tmux.Pane, selected bool, width int) string {
	marker := " "
	if p.Active {
		marker = "*"
	}
	cmd := p.Command
	if len(cmd) > maxSessionNameDisplay {
		cmd = cmd[:maxSessionNameDisplay-3] + "..."
	}

	text := fmt.Sprintf("%s%s %d %s", strings.Repeat(" ", indentPane), marker, p.Index, cmd)
	row := padOrTruncate(text, width)

	if selected {
		return lipgloss.NewStyle().
			Bold(true).
			Foreground(colorCursor).
			Background(colorSelected).
			Render(row)
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		Render(row)
}

// commandIconPlain returns the raw icon and its color for known AI CLIs.
// Returns empty strings for non-AI commands.
func commandIconPlain(cmd string) (icon string, color string) {
	if tool, ok := tmux.LookupAITool(cmd); ok {
		return tool.Icon, tool.Color
	}
	return "", ""
}

func centerText(s string, width int) string {
	pad := (width - len(s)) / 2
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + s
}

func timeAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%3ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%3dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%3dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%3dd", int(d.Hours()/24))
	}
}
