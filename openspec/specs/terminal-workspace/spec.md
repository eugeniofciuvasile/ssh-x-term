# Terminal workspace

## Purpose

Run independent SSH shells in tabs and tiled layouts.

## Requirements

### Requirement: Isolated panes

The workspace SHALL route late events by session owner even after panes are moved or closed.

Guide `README.md#tabs-and-panes` · Check `TestLiveTabsAndSplitRouting`

#### Scenario: A closed pane delivers delayed output
- **WHEN** a closed pane delivers delayed output
- **THEN** the replacement pane receives none of that output

### Requirement: Local layout commands

Layout and pane movement commands SHALL stay local while the workspace prefix is active.

Guide `docs/CONTROLS.md#workspace-commands` · Check `TestTileCommandsStayLocalAfterMove`

#### Scenario: The operator moves the focused pane and navigates to another one
- **WHEN** the operator moves the focused pane and navigates to another one
- **THEN** no management keystrokes reach the remote shell

### Requirement: Saved layouts

Workspace persistence SHALL retain layout and profile references without shell contents or passwords.

Guide `README.md#saved-workspaces` · Check `TestGridWorkspaceRestoreAllocatesFreshIDs`

#### Scenario: A saved grid is reopened
- **WHEN** a saved grid is reopened
- **THEN** fresh pane IDs are allocated for the new sessions

### Requirement: Terminal screen scrolling

A virtual terminal SHALL scroll visible rows in either direction without moving the cursor
when processing an explicit full-screen scroll command.

Guide `README.md#tabs-and-panes` · Check `TestTerminalScreenScroll`

#### Scenario: An application scrolls down
- **WHEN** the remote application scrolls the display down a row
- **THEN** the first row is blank, the previous content moves down and the cursor stays put

### Requirement: Remote terminal colors

SXT SHALL retain semicolon-separated RGB foreground and background colors in terminal panes.

Guide `COLOR_SUPPORT.md#remote-shell-colors` · Check `TestTerminalRGB`

#### Scenario: An application requests RGB text on black
- **WHEN** a program sets foreground and background RGB components and later resets the style
- **THEN** the pane emits both colors for the styled text and returns to the default style
