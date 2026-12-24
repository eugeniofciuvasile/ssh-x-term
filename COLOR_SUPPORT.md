# Terminal appearance and alignment

Choose a palette under **Hosts → , → General → Theme**. Left and right preview, Enter saves and
Esc discards. Ctrl+T on Hosts cycles the palette and saves immediately. The palette applies to
the workspace. A remote application controls its own escape sequences.

The [palette registry](internal/ui/theme/palettes.go) provides 13 dark and seven light choices.
Lip Gloss selects a color profile for the output terminal. Color availability can vary between
terminal emulators, tmux and redirected output. Focus indicators and textual status labels
remain useful when colors are unavailable.

## Remote shell colors

Terminal panes retain standard, bright and 256-color attributes and RGB foreground
and background colors in semicolon-separated SGR sequences. A palette change only
changes the workspace chrome. Remote programs choose their own colors. The terminal
emulator and any outer multiplexer determine the colors that reach the display.

## Fixing uneven dividers

The same icon can occupy different numbers of cells in a terminal and a multiplexer. The default
safe mode normalizes common presentation selectors and joined icons in display labels. Use plain
mode to replace application borders with ASCII and escape non-ASCII labels. Unicode mode
preserves the original presentation. These choices do not rewrite stored names, input
credentials or remote output.

```sh
SXT_GLYPHS=plain sxt
SXT_THEME=paper sxt
SXT_REDUCED_MOTION=1 sxt
```

Use Settings to make these preferences persistent. Environment values take precedence at
startup. The [controls guide](docs/CONTROLS.md) explains the settings file.

## Renderer contract

Use the shared [theme primitives](internal/ui/theme/theme.go) for clipping, alignment and
keyboard hints. Measure cells rather than bytes. Pass untrusted labels through `theme.Label` and
keep raw text for actual operations. A panel includes its borders in the assigned dimensions. A
popup overlays the completed frame and preserves the command area.

Exercise widths around 72 columns for the file browser and 106 columns for host details. Check
light and dark colors, glyph modes, combining text and resize transitions. Run
`go test ./internal/ui/...` for the layout and input fixtures.
