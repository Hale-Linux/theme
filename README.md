# Hale theme

Makes Plasma 6.8 and the programs on it look and behave like Hale, through the extension points KDE
offers. No packaged file is changed.

| here | becomes | what it is |
|---|---|---|
| `tools/` | | Go programs that write what follows from `tokens.json`: colour schemes, the Plasma style, the themes of the text editor, GTK colours, the first sizes of windows |
| `lookandfeel/` | `/usr/share/plasma/look-and-feel/org.halelinux.{gece,gunduz}.desktop` | the two moods, with the sign of Hale as start screen, the same still picture with which the login screen ends |
| `shell/` | `/usr/share/plasma/shells/org.halelinux.desktop` | the shell package: lock screen and end of the session; the rest falls back to Plasma's |
| `switcher/` | `/usr/share/kwin/tabbox/hale` | Alt+Tab |
| `style/`, `tools/style/` | `/usr/share/plasma/desktoptheme/hale` | sheets, buttons, lines, sliders, tray; the colours come from the scheme |
| `defaults/xdg/` | `/usr/share/hale/xdg` | settings of KDE programs |
| `defaults/skel/` | `/etc/skel` | what KDE only reads from the home directory: places, views, sizes; a change reaches new people only |
| `defaults/kxmlgui5/` | `/usr/share/kxmlgui5` | Dolphin's toolbar, a copy; `make check` says when Dolphin has changed |
| `defaults/fontconfig`, `flatpak` | `/etc/fonts`, `/usr/share/hale/flatpak` | smooth text without coloured edges, colours for Flatpaks |
| `cmd/hale-mood` | `/usr/libexec/hale/hale-mood` | tells the terminal, GTK 4 and the setting `color-scheme` of GNOME about day and night (KDE sets that one too, sometimes a step late), with the colours of the person's design if there is one, colours the line around windows and makes every window take it over at once, and lets the page for wallpapers find those of Hale; two user units start it, a third one for the instructions below |

Colours, sizes and the ring are defined in the brand repository. `tools/tokens/tokens.json` is a copy;
`make check` compares the two when the repositories lie side by side.

## Settings

KDE programs read defaults in this order, the first one wins: `~/.config`, `/etc/hale/xdg` (for the
owner of the computer), `/usr/share/hale/xdg` (this repository), `/etc/xdg`, Fedora's defaults.
`/usr/lib/environment.d/60-hale.conf` sets that up.

An update brings a new `/usr`, but nothing that was copied out of it. What has to be copied all the same is kept up to
date, unless a person has changed it:

* Plasma copies the values of a look into `~/.config/kdedefaults` when the look is put on, and reads only them from then on.
  Before each session `hale-mood looks` takes there what is different in the look now. It leaves a value alone that is not
  the one Hale brought before, because somebody can put on a part of a look only; the notes about that are in
  `~/.local/state/hale/look-values`.
* KDE keeps a list of all applications in `~/.cache` and sees by the dates of files whether it is still right. In an
  installed Hale everything in `/usr` is from 1970. So `hale-mood looks` throws the list away before the first session of
  another version, and KDE makes a new one; the version is noted in `~/.local/state/hale/release`.
* When a new version of Plasma or of a program needs other settings, it brings an instruction for that, a file in
  `/usr/share/kconf_update`. KDE looks for new ones by the dates of these files too, so it never finds any. Hence
  `hale-instructions.service` compares their Ids with KDE's own notes in `~/.config/kconf_updaterc` at every login, and
  gives KDE the files that have new ones. That is after the start of the window manager, which some instructions ask about
  shortcuts, and before the rest of Plasma, which waits 10 seconds at most. What 0.2 to 0.2.2 had counts as done, see
  `cmd/hale-mood/first/kconf_updaterc`, and for somebody new everything does.
* The rights that all Flatpaks have in common lie in `/var/lib/flatpak/overrides/global`, which is a link into `/usr`.
  `flatpak override` puts a file in its place. Up to 0.2.1 it was a copy; `hale-flatpak.service` turns it into the link.

## Night, day, or by the clock

A person chooses in the installer. Without a choice it is night and stays so. The first start of the computer writes
the choice into `~/.config/kdeglobals` before the first login, and nothing else is needed: before it shows its first
picture, Plasma reads the look from there and makes colours, icons, pointer and start screen from it.

| choice | group `[KDE]` |
|---|---|
| night | `AutomaticLookAndFeel=false`, `LookAndFeelPackage=org.halelinux.gece.desktop` |
| day | `AutomaticLookAndFeel=false`, `LookAndFeelPackage=org.halelinux.gunduz.desktop` |
| by the clock | `AutomaticLookAndFeel=true` |

With the last one Plasma finds out at the login whether it is night, with the hours of `defaults/xdg/knighttimerc`.
Night or day chosen later ends the clock for good. By hand:

    plasma-apply-lookandfeel -a org.halelinux.gece.desktop      # or gunduz
    kwriteconfig6 --file kdeglobals --group KDE --key AutomaticLookAndFeel true

## The design of a person

`hale-design` (repository design) makes a look of its own from a few colours. It uses `tools/scheme`, `tools/gtk`,
`tools/ink` and `tools/qml`, and puts the results under the same names into the home folder, where KDE looks first:
`HaleGece` and `HaleGunduz`, `org.halelinux.gece.desktop` and `gunduz`. So whatever switches between day and night
does not have to know about designs.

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

## Licence

GPL-3.0-or-later, see `LICENSE`.
