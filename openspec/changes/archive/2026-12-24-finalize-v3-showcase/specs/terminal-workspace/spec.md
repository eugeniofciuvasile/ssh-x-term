## ADDED Requirements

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
