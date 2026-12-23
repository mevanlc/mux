package tmux

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const listFormat = "#{session_name}|#{session_windows}|#{session_created}|#{session_attached}|#{pane_current_path}|#{session_activity}|#{pane_current_command}|#{pane_pid}"

type SortBy string

const (
	SortByActivity  SortBy = "activity"
	SortByName      SortBy = "name"
	SortByDirectory SortBy = "directory"
)

type SortOptions struct {
	By            SortBy `json:"by"`
	AttachedFirst bool   `json:"attached_first"`
}

func DefaultSortOptions() SortOptions {
	return SortOptions{By: SortByActivity, AttachedFirst: true}
}

// SortSessions orders sessions in place according to the selected options.
func SortSessions(sessions []Session, options SortOptions) {
	slices.SortFunc(sessions, func(a, b Session) int {
		if options.AttachedFirst && a.Attached != b.Attached {
			if a.Attached {
				return -1
			}
			return 1
		}
		if options.By == SortByDirectory {
			if order := strings.Compare(strings.ToLower(a.Directory), strings.ToLower(b.Directory)); order != 0 {
				return order
			}
		}
		if options.By != SortByName {
			if order := b.Activity.Compare(a.Activity); order != 0 {
				return order
			}
		}
		if order := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
			return order
		}
		return strings.Compare(a.Name, b.Name)
	})
}

// ListSessions returns all tmux sessions sorted by attached status and recent activity.
func ListSessions() ([]Session, error) {
	out, err := output("list-sessions", "-F", listFormat)
	if err != nil {
		// tmux returns error when no server is running
		if strings.Contains(err.Error(), "exit status") {
			return nil, nil
		}
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, nil
	}

	sessions := make([]Session, 0, len(lines))
	for _, line := range lines {
		s, err := parseLine(line)
		if err != nil {
			continue
		}
		sessions = append(sessions, s)
	}

	SortSessions(sessions, DefaultSortOptions())

	return sessions, nil
}

func parseLine(line string) (Session, error) {
	parts := strings.SplitN(line, "|", 8)
	if len(parts) < 8 {
		return Session{}, fmt.Errorf("unexpected format: %s", line)
	}

	windows, _ := strconv.Atoi(parts[1])
	createdUnix, _ := strconv.ParseInt(parts[2], 10, 64)
	attached, _ := strconv.Atoi(parts[3])
	activityUnix, _ := strconv.ParseInt(parts[5], 10, 64)
	panePID, _ := strconv.Atoi(parts[7])

	activeCommand := resolveCommand(panePID, parts[6])
	gitInfo := LookupGitInfo(parts[4])

	return Session{
		Name:          parts[0],
		WindowCount:   windows,
		Created:       time.Unix(createdUnix, 0),
		Activity:      time.Unix(activityUnix, 0),
		Attached:      attached > 0,
		Directory:     parts[4],
		ActiveCommand: activeCommand,
		PanePID:       panePID,
		GitBranch:     gitInfo.Branch,
		IsWorktree:    gitInfo.IsWorktree,
	}, nil
}

// CreateSession creates a new detached tmux session with the given name.
func CreateSession(name string) error {
	return run("new-session", "-d", "-s", name)
}

// CreateSessionWithDir creates a new detached tmux session starting in the given directory.
func CreateSessionWithDir(name, dir string) error {
	return run("new-session", "-d", "-s", name, "-c", dir)
}

// KillSession destroys the tmux session with the given name.
func KillSession(name string) error {
	return run("kill-session", "-t", name)
}

// RenameSession renames a tmux session from oldName to newName.
func RenameSession(oldName, newName string) error {
	return run("rename-session", "-t", oldName, newName)
}
