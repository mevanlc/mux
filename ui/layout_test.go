package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mevanlc/mux/tmux"
	"github.com/muesli/termenv"
)

func TestLayoutDimensions(t *testing.T) {
	sessions := []tmux.Session{
		{Name: "claude", WindowCount: 1, Created: time.Now().Add(-2 * time.Hour), Attached: true, Directory: "/Users/test/workspace/project1"},
		{Name: "dev-server", WindowCount: 2, Created: time.Now().Add(-24 * time.Hour), Attached: false, Directory: "/Users/test/workspace/project2"},
		{Name: "deploy", WindowCount: 1, Created: time.Now().Add(-48 * time.Hour), Attached: false, Directory: "/Users/test/workspace/project3"},
	}

	widths := []int{80, 120, 160, 200}
	heights := []int{20, 30, 40, 50}

	for _, w := range widths {
		for _, h := range heights {
			t.Run("", func(t *testing.T) {
				m := NewModel()
				m.width = w
				m.height = h
				m.sessions = sessions
				m.filtered = sessions
				m.cursor = 0

				output := m.viewMain()
				lines := strings.Split(output, "\n")

				t.Logf("w=%d h=%d => output lines=%d", w, h, len(lines))

				if len(lines) > h {
					t.Errorf("w=%d h=%d: output has %d lines, exceeds terminal height %d", w, h, len(lines), h)
					// Print first and last few lines for debugging
					for i, l := range lines {
						if i < 3 || i >= len(lines)-3 {
							t.Logf("  line %d (len=%d): %q", i, len(l), truncStr(l, 80))
						}
					}
				}
			})
		}
	}
}

func TestHorizontalLayoutDimensions(t *testing.T) {
	sessions := []tmux.Session{
		{Name: "claude", WindowCount: 1, Created: time.Now().Add(-2 * time.Hour), Attached: true, Directory: "/Users/test/workspace/project1"},
		{Name: "dev-server", WindowCount: 2, Created: time.Now().Add(-24 * time.Hour), Attached: false, Directory: "/Users/test/workspace/project2"},
		{Name: "deploy", WindowCount: 1, Created: time.Now().Add(-48 * time.Hour), Attached: false, Directory: "/Users/test/workspace/project3"},
	}

	widths := []int{80, 120, 160, 200}
	heights := []int{20, 30, 40, 50}

	for _, w := range widths {
		for _, h := range heights {
			t.Run("", func(t *testing.T) {
				m := NewModel(WithLayoutMode(LayoutHorizontal))
				m.width = w
				m.height = h
				m.sessions = sessions
				m.filtered = sessions
				m.cursor = 0

				output := m.viewMain()
				lines := strings.Split(output, "\n")

				if len(lines) > h {
					t.Errorf("w=%d h=%d: stacked output has %d lines, exceeds terminal height %d", w, h, len(lines), h)
				}
			})
		}
	}
}

func TestAutoLayoutSwitchesWithAspectRatio(t *testing.T) {
	m := NewModel()

	m.width = 100
	m.height = 50
	if !m.isStackedLayout() {
		t.Fatal("near-square terminal should stack the panels")
	}

	m.width = 320
	m.height = 90
	if m.isStackedLayout() {
		t.Fatal("16:9 terminal should place the panels side by side")
	}

	m.width = 25
	m.height = 9
	if m.isStackedLayout() {
		t.Fatal("equidistant aspect ratio should keep the side-by-side default")
	}
}

func TestParseLayoutMode(t *testing.T) {
	tests := []struct {
		value     string
		wantMode  LayoutMode
		wantValue string
	}{
		{"a", LayoutAuto, "auto"},
		{"auto", LayoutAuto, "auto"},
		{"h", LayoutHorizontal, "horizontal"},
		{"horizontal", LayoutHorizontal, "horizontal"},
		{"v", LayoutVertical, "vertical"},
		{"vertical", LayoutVertical, "vertical"},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			gotMode, gotValue, err := ParseLayoutMode(tt.value)
			if err != nil {
				t.Fatalf("ParseLayoutMode(%q): %v", tt.value, err)
			}
			if gotMode != tt.wantMode {
				t.Fatalf("mode = %v, want %v", gotMode, tt.wantMode)
			}
			if gotValue != tt.wantValue {
				t.Fatalf("value = %q, want %q", gotValue, tt.wantValue)
			}
		})
	}
}

func TestParseLayoutModeRejectsInvalidValue(t *testing.T) {
	if _, _, err := ParseLayoutMode("diagonal"); err == nil {
		t.Fatal("ParseLayoutMode should reject invalid values")
	}
}

func TestForcedHorizontalOverridesAutoLayout(t *testing.T) {
	m := NewModel(WithLayoutMode(LayoutHorizontal))
	m.width = 320
	m.height = 90

	if !m.isStackedLayout() {
		t.Fatal("forced horizontal layout should stack the panels in a 16:9 terminal")
	}
}

func TestForcedVerticalOverridesAutoLayout(t *testing.T) {
	m := NewModel(WithLayoutMode(LayoutVertical))
	m.width = 100
	m.height = 50

	if m.isStackedLayout() {
		t.Fatal("forced vertical layout should place the panels side by side in a near-square terminal")
	}
}

func TestSessionNameUsesAvailableRowWidth(t *testing.T) {
	name := "very-long-session-name-that-fits-here"
	row := formatSessionRow(tmux.Session{Name: name, Created: time.Now()}, false, false, 60)

	if !strings.Contains(row, name) {
		t.Fatalf("session name should not be capped when row has space: %q", row)
	}
	if got := ansi.StringWidth(row); got != 60 {
		t.Fatalf("row width = %d, want 60", got)
	}
}

func TestSessionNameTruncatesToNarrowRowWidth(t *testing.T) {
	name := "very-long-session-name-that-does-not-fit"
	row := formatSessionRow(tmux.Session{Name: name, Created: time.Now()}, false, false, 24)

	if strings.Contains(row, name) {
		t.Fatalf("session name should truncate in a narrow row: %q", row)
	}
	if !strings.Contains(row, "...") {
		t.Fatalf("truncated session name should include ellipsis: %q", row)
	}
	if got := ansi.StringWidth(row); got != 24 {
		t.Fatalf("row width = %d, want 24", got)
	}
}

func TestSessionLabelShowsCurrentDirectory(t *testing.T) {
	t.Setenv("HOME", "/home/test-user")
	tests := []struct {
		name      string
		directory string
		width     int
		want      string
	}{
		{"cx-1218-090018-32622", "/some/project", 50, "cx-1218-090018-32622 - /some/project"},
		{"cx-1218-090018-32622", "/some/project", 26, "cx-1218-09... - ...project"},
		{"cx-1218-090018-32622", "/some/project", 11, "cx-1218-..."},
		{"cx", "/abcd/界xyz", 12, "cx - ...xyz"},
		{"cx", "/home/test-user/project", 30, "cx - ~/project"},
		{"cx", "/home/test-user", 12, "cx - ~"},
		{"cx", "/home/test-user-other/project", 40, "cx - /home/test-user-other/project"},
		{"cx", "", 20, "cx"},
	}
	for _, tt := range tests {
		label := formatSessionLabel(tmux.Session{Name: tt.name, Directory: tt.directory}, tt.width)
		if got := strings.TrimRight(label, " "); got != tt.want {
			t.Errorf("label at width %d = %q, want %q", tt.width, got, tt.want)
		}
		if got := ansi.StringWidth(label); got != tt.width {
			t.Errorf("label width = %d, want %d", got, tt.width)
		}
	}
}

func TestSelectedSessionRowHighlightsFullWidthWithAIIcon(t *testing.T) {
	oldProfile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() {
		lipgloss.SetColorProfile(oldProfile)
	})

	row := formatSessionRow(tmux.Session{
		Name:          "claude-session",
		Directory:     "/tmp/project",
		Created:       time.Now(),
		ActiveCommand: "claude",
		GitBranch:     "feature-branch",
	}, false, true, 60)

	if got := ansi.StringWidth(row); got != 60 {
		t.Fatalf("selected row width = %d, want 60", got)
	}
	if !strings.Contains(ansi.Strip(row), "claude-session - /tmp/project") {
		t.Fatalf("selected row should include the current directory: %q", row)
	}
	if got := strings.Count(row, ansiReset); got < 3 {
		t.Fatalf("selected row should reapply its background around the colored icon; got %d styled segments: %q", got, row)
	}
}

func TestListPreviewSameHeight(t *testing.T) {
	sessions := []tmux.Session{
		{Name: "claude", WindowCount: 1, Created: time.Now(), Attached: true, Directory: "/Users/test/project"},
		{Name: "dev", WindowCount: 1, Created: time.Now(), Attached: false, Directory: "/Users/test/dev"},
	}

	width := 120
	height := 30

	listWidth := width * 2 / 5
	previewWidth := width - listWidth
	contentHeight := height - 3

	listOut := renderSessionList(sessions, 0, "", listWidth, contentHeight)
	item := &listItem{kind: itemSession, session: &sessions[0]}
	previewOut := renderPreview(item, "", previewWidth, contentHeight, nil)

	listLines := strings.Count(listOut, "\n") + 1
	previewLines := strings.Count(previewOut, "\n") + 1

	t.Logf("list lines=%d, preview lines=%d, contentHeight=%d", listLines, previewLines, contentHeight)

	if listLines != previewLines {
		t.Errorf("height mismatch: list=%d preview=%d", listLines, previewLines)
	}
}

func TestDrawBorderResetsBeforeRightBorder(t *testing.T) {
	out := drawBorder("\x1b[1mhello", 12, 1)
	lines := strings.Split(out, "\n")
	if len(lines) != 3 {
		t.Fatalf("drawBorder returned %d lines, want 3", len(lines))
	}

	contentIndex := strings.Index(lines[1], "\x1b[1mhello")
	resetIndex := strings.LastIndex(lines[1], ansiReset)
	if contentIndex < 0 || resetIndex < contentIndex {
		t.Fatalf("content line does not reset before right border: %q", lines[1])
	}
}

func TestSessionListScrolling(t *testing.T) {
	// Create more sessions than can fit in a small viewport
	sessions := make([]tmux.Session, 20)
	for i := range sessions {
		sessions[i] = tmux.Session{
			Name:        fmt.Sprintf("session-%02d", i),
			WindowCount: 1,
			Created:     time.Now(),
		}
	}

	width := 60
	height := 10 // innerHeight = 8, so only 8 sessions visible

	// Cursor at 0: first session should be visible
	out := renderSessionList(sessions, 0, "", width, height)
	if !strings.Contains(out, "session-00") {
		t.Error("cursor=0: expected session-00 to be visible")
	}

	// Cursor at 15: should scroll so session-15 is visible
	out = renderSessionList(sessions, 15, "", width, height)
	if !strings.Contains(out, "session-15") {
		t.Error("cursor=15: expected session-15 to be visible")
	}
	// session-00 should be scrolled out
	if strings.Contains(out, "session-00") {
		t.Error("cursor=15: expected session-00 to be scrolled out")
	}

	// Cursor at last session
	out = renderSessionList(sessions, 19, "", width, height)
	if !strings.Contains(out, "session-19") {
		t.Error("cursor=19: expected session-19 to be visible")
	}
}

func TestSessionRowHitTestAccountsForScrolling(t *testing.T) {
	sessions := make([]tmux.Session, 10)
	items := make([]listItem, len(sessions))
	for i := range sessions {
		sessions[i].Name = fmt.Sprintf("session-%02d", i)
		items[i] = listItem{kind: itemSession, session: &sessions[i]}
	}

	// The four-row viewport starts at item 4 when the cursor is on item 7.
	if got := hitTestSessionRow(items, 7, 38, 1, 40, 6); got != 4 {
		t.Fatalf("hit item = %d, want 4", got)
	}
}

func TestSessionRowHitTestRejectsChildRows(t *testing.T) {
	session := tmux.Session{Name: "session"}
	window := tmux.Window{Index: 0, Name: "window"}
	items := []listItem{
		{kind: itemSession, session: &session},
		{kind: itemWindow, session: &session, window: &window},
	}

	if got := hitTestSessionRow(items, 0, 38, 2, 40, 6); got != -1 {
		t.Fatalf("hit item = %d, want -1 for child row", got)
	}
}

func truncStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
