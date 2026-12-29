## Decisions

Render the icons in terminal cells using the same palette and pixel encoder
as the models. Cache only the symbol and terminal cursor phases. Retain the
previous 3D renderer behind an optional boolean setting, absent by default.

## Trade-offs

Compact screens keep text rows. ASCII symbols cover monochrome and plain
mode. The grid belongs to the 3D scene. The icon view keeps motion on
measured traffic lanes and a blinking terminal prompt.
