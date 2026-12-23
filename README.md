# a mux fork

This is a fork of [mux](https://github.com/lunemis/mux), a terminal UI for
previewing, managing, and switching between tmux sessions. See the
[upstream repository](https://github.com/lunemis/mux) for general installation
and usage documentation.

## about this fork

This fork adds:

- named tmux server selection with `-L` / `--socket`;
- responsive stacked and side-by-side layouts, with explicit layout overrides;
- keyboard- and mouse-adjustable panel splits that persist independently for
  each layout;
- mouse session selection, width-aware session rows, and clearer full-row
  selection highlighting; and
- more reliable AI CLI detection plus updated main-list keyboard help and
  behavior.

### named sockets

Use `-L NAME` or `--socket NAME` to select a tmux server, just like `tmux -L NAME`:

```bash
mux -L work
mux popup --socket work
mux status -L work
```

Browsing, previews, session actions, and attaching all use the selected server.
Popups open in the current tmux client and pass the socket selection to mux.
Attaching within the current server switches sessions; attaching to a different
server opens a nested client. Detach that client to return to the outer server.
`setup-keybind` also saves the socket selection in the generated binding.
Omitting the flag preserves tmux's normal socket selection.

### responsive layouts

The default `auto` mode chooses between a vertical, side-by-side layout and a
horizontal layout with the session list stacked above the preview. It uses the
terminal's aspect ratio, accounting for terminal cells being taller than they
are wide: near-square terminals stack the panels, while terminals closer to
16:9 keep them side by side.

Use `--layout` or `-l` to override the choice. The flag is case-insensitive and
accepts these values:

```text
auto       a   automatic
horizontal h   list above preview
vertical   v   list beside preview
```

For example:

```bash
mux -l vertical
mux popup --layout horizontal
```

The layout flag controls only panel orientation. It does not change the popup's
size.

Session previews expand tabs at eight-cell stops before clipping, keeping tabbed
shell output inside the panel borders while preserving its colors.

### adjustable panel splits

The session list initially receives 40% of the available width in vertical
layout or 40% of the available height in horizontal layout. Resize it one terminal
cell at a time with `Shift+Left`/`Shift+Up` to shrink it and
`Shift+Right`/`Shift+Down` to grow it. You can also drag the divider with the
left mouse button.

mux keeps separate split positions for horizontal and vertical layouts and
saves changes in `mux/config.json` under the operating system's user
configuration directory. Each panel is kept at least five cells wide or high
when the available space permits.

### mouse and selection behavior

Click a visible session row to select it and refresh its preview. The selected
session's background now spans the full list width, including the padding around
AI badges, which makes the active row unambiguous.

Mouse clicks select session rows only; window and pane rows still use keyboard
navigation.

Session rows show `name - current directory` using the active pane's working
directory, refreshed as it changes, with the home directory abbreviated to `~`.
The label uses the space remaining after the age, AI badge, and branch metadata.
When space is limited, names are
shortened at the end and paths at the beginning to retain the directory suffix.
Very narrow rows show the session name alone.

### session sorting

Press `s` to open the Sort dialog. Choose Activity (most recent first), Name,
or Directory (alphabetical, then most recent activity) with the arrow keys.
Use `Tab` to focus the
Attached first checkbox and `Space` to toggle it. Press `Enter` to apply
or `Esc` to cancel. Activity with attached sessions first is the default.
Applied options are saved in `mux/config.json`.

### AI detection and keyboard behavior

In addition to tmux's reported command and child-process arguments, mux checks
the pane process's executable name. This preserves detection when a supported
AI tool changes the command text reported by tmux. Detection remains
case-sensitive and recognizes `claude`, `codex`, `aider`, and `gemini`.

In the main session list, `a` attaches to the selected session, window, or pane
just like `Enter`. `Esc` quits just like `q` or `Ctrl+C`, including after a
filter has been applied with `Enter`. While the filter editor is open, `Esc`
clears the filter and returns to the list; it also retains its cancel behavior
in the create, rename, and confirmation overlays.

The on-screen help bar summarizes the arrow keys as navigation and highlights
shortcut letters within `attach`, `new`, `rename`, `sort`, and `quit`. The existing
`j`/`k`, expand/collapse, and `Enter` bindings remain available.

## building

Building requires Go 1.24.2 or newer. tmux is required at runtime; mux supports
Linux and macOS.

Install the latest tagged release of this fork with:

```bash
go install github.com/mevanlc/mux/cmd/mux@latest
```

Or build the current checkout:

```bash
make build
```

This creates `./mux`. Run `make install` to install it under
`$PREFIX/bin` (`/usr/local/bin` by default).

## license

This fork is distributed under the [MIT License](LICENSE).
