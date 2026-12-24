# Hale theme

Makes Plasma 6.8 and the programs on it look and behave like Hale, through the extension points KDE
offers. No packaged file is changed.

| here | becomes | what it is |
|---|---|---|
| `tools/` | | Go programs that write what follows from `tokens.json`: colour schemes, the Plasma style, the themes of the text editor, GTK colours, the first sizes of windows |
| `lookandfeel/` | `/usr/share/plasma/look-and-feel/org.halelinux.{gece,gunduz}.desktop` | the two moods, with the closing ring as start screen |
| `shell/` | `/usr/share/plasma/shells/org.halelinux.desktop` | the shell package: lock screen and end of the session; the rest falls back to Plasma's |
| `switcher/` | `/usr/share/kwin/tabbox/hale` | Alt+Tab |
| `style/`, `tools/style/` | `/usr/share/plasma/desktoptheme/hale` | sheets, buttons, lines, sliders, tray; the colours come from the scheme |
| `defaults/xdg/` | `/usr/share/hale/xdg` | settings of KDE programs |
| `defaults/skel/` | `/etc/skel` | what KDE only reads from the home directory: places, views, sizes |
| `defaults/kxmlgui5/` | `/usr/share/kxmlgui5` | Dolphin's toolbar, a copy; `make check` says when Dolphin has changed |
| `defaults/fontconfig`, `flatpak` | `/etc/fonts`, `/usr/share/hale/flatpak` | smooth text without coloured edges, colours for Flatpaks |
| `cmd/hale-mood` | `/usr/libexec/hale/hale-mood` | tells the terminal and GTK 4 about day and night; two user units start it |

Colours, sizes and the ring are defined in the brand repository. `tools/tokens/tokens.json` is a copy;
`make check` compares the two when the repositories lie side by side.

## Settings

KDE programs read defaults in this order, the first one wins: `~/.config`, `/etc/hale/xdg` (for the
owner of the computer), `/usr/share/hale/xdg` (this repository), `/etc/xdg`, Fedora's defaults.
`/usr/lib/environment.d/60-hale.conf` sets that up.

Day and night follow the clock (`defaults/xdg/knighttimerc`). By hand:

    plasma-apply-lookandfeel -a org.halelinux.gece.desktop      # or gunduz; turns the clock off
    kwriteconfig6 --file kdeglobals --group KDE --key AutomaticLookAndFeel true

## Building

Needs Go 1.27, for the check of the QML files also qmllint and Plasma's modules.

    make build                       # writes build/root
    make check                       # formatting, linting and tests
    make install DESTDIR=/some/tree  # copies files, starts nothing

`make check` can use an unpacked system for what this computer does not have:

| | |
|---|---|
| `HALE_RUN`, `HALE_ROOT` | a command that runs something inside that system, and where this repository is seen there |
| `HALE_TREE` | its directory: every setting in `defaults/xdg` must be known to a program in there |
| `HALE_LINT=optional` | do not fail without qmllint |

`tests/session/run.sh` starts Plasma without a screen in such a tree, plays scenes, saves pictures and
fails when a log names one of our files:

    HALE_TREE=/some/tree tests/session/run.sh night build/pictures windows lock logout -- -s 1366x768

The pictures in the look-and-feel packages come from the scenes `previews` (1920x1080 as `fullscreenpreview.jpg`,
600x337 as `preview.png`) and `splash` (its middle, `splash.png`).
