# Hale theme

Makes Plasma 6.8 and the programs on it look and behave like Hale, through the extension points KDE
offers. No packaged file is changed.

| directory | becomes | what it is |
|---|---|---|
| `tools/` | | Go programs that write the parts that follow from `tokens.json` |
| `defaults/xdg/` | `/usr/share/hale/xdg/` | Hale's defaults for KDE programs |
| `lookandfeel/` | `/usr/share/plasma/look-and-feel/org.halelinux.{gece,gunduz}.desktop/` | the two moods |

Colours, sizes and the ring are defined in the brand repository. `tools/tokens/tokens.json` is a copy;
`make check` compares the two when the repositories lie side by side.

KDE programs read defaults in this order, the first one wins: `~/.config`, `/etc/hale/xdg` (for the
owner of the computer), `/usr/share/hale/xdg` (this repository), `/etc/xdg`, Fedora's defaults.

## Building

Needs Go 1.27.

    make build                       # writes build/root
    make check                       # formatting, linting and tests
    make install DESTDIR=/some/tree  # copies files, starts nothing
