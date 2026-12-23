package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/mevanlc/mux/tmux"
)

func TestSortModalApplyCancelAndRestore(t *testing.T) {
	withTempSettingsDir(t)
	path := mustSettingsPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"split_sizes":{"horizontal":0.3}}`), 0644); err != nil {
		t.Fatal(err)
	}
	m := NewModel()
	m.width, m.height = 80, 24
	if m.sortOptions != tmux.DefaultSortOptions() {
		t.Fatalf("legacy settings should use default sorting: %+v", m.sortOptions)
	}
	m.filterText = "project"
	now := time.Now()
	updated, _ := m.Update(sessionsLoadedMsg{sessions: []tmux.Session{
		{Name: "alpha", Directory: "/project/a", Activity: now},
		{Name: "zeta", Directory: "/project/z", Activity: now.Add(-time.Minute), Attached: true},
		{Name: "other", Directory: "/elsewhere", Activity: now},
	}})
	m = updated.(Model)
	if m.currentSessionName() != "zeta" {
		t.Fatal("attached session should be selected first")
	}
	press := func(key tea.KeyMsg) {
		t.Helper()
		updated, _ := m.Update(key)
		m = updated.(Model)
	}
	open := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}
	press(open)
	view := ansi.Strip(m.View())
	for _, label := range []string{"Sort", "(●) Activity", "( ) Name", "( ) Directory", "[x] Attached first", "⏎ apply       esc cancel"} {
		if !strings.Contains(view, label) {
			t.Errorf("sort modal missing %q: %s", label, view)
		}
	}
	press(tea.KeyMsg{Type: tea.KeyDown})
	press(tea.KeyMsg{Type: tea.KeyTab})
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != modeList || m.sortOptions != tmux.DefaultSortOptions() || loadSettings().Sort != tmux.DefaultSortOptions() {
		t.Fatal("cancel should discard all pending changes")
	}
	press(open)
	press(tea.KeyMsg{Type: tea.KeyDown})
	press(tea.KeyMsg{Type: tea.KeyTab})
	press(tea.KeyMsg{Type: tea.KeySpace})
	press(tea.KeyMsg{Type: tea.KeyEnter})
	options := tmux.SortOptions{By: tmux.SortByName, AttachedFirst: false}
	if m.mode != modeList || m.sortOptions != options {
		t.Fatalf("apply should commit sorting: %+v", m.sortOptions)
	}
	if len(m.filtered) != 2 || m.filtered[0].Name != "alpha" || m.currentSessionName() != "zeta" {
		t.Fatalf("apply should preserve filter and selection while reordering: %+v", m.filtered)
	}
	restored := NewModel()
	if restored.sortOptions != options || restored.sideBySideSplit != 0.3 {
		t.Fatalf("reopened model should restore sort and split options: %+v", restored.sortOptions)
	}
	updated, _ = m.Update(sessionsLoadedMsg{sessions: []tmux.Session{
		{Name: "zeta", Directory: "/project/z", Activity: now, Attached: true},
		{Name: "alpha", Directory: "/project/a", Activity: now.Add(-time.Minute)},
	}})
	m = updated.(Model)
	if m.filtered[0].Name != "alpha" || m.currentSessionName() != "zeta" {
		t.Fatal("refresh should preserve applied sort and selection")
	}
}
