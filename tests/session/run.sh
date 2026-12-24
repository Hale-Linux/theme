#!/bin/bash
# Starts a session of Plasma without a screen, plays scenes in it and saves pictures of what a person
# would see. Fails if a scene misses something or if one of our files caused a message in the logs.
#
# usage: run.sh night|day OUT_DIR SCENE... [-- options for shot.sh]
#        run.sh night build/pictures windows lock -- -s 1366x768
#
# HALE_TREE is an unpacked system with Plasma and this theme installed (make install DESTDIR=...),
# HALE_SHOT the script shot.sh of Hale's tooling. One session after another on the same tree.
set -euo pipefail
here=$(dirname "$(realpath "$0")")
shot=${HALE_SHOT:-/content/scripts/shot.sh}
usage() { sed -n '2,/^set/{/^#/s/^# \?//p}' "$0" >&2; exit 64; }

mood=${1:-} out=${2:-}
[[ $mood == night || $mood == day ]] && [[ -n $out && -n ${3:-} ]] || usage
shift 2
[[ -d ${HALE_TREE:-}/usr/share/hale/xdg ]] || { echo "run.sh: HALE_TREE has no theme of Hale in it" >&2; exit 1; }
[[ -r $shot ]] || { echo "run.sh: $shot is missing" >&2; exit 1; }
scenes=()
while [[ $# -gt 0 && $1 != -- ]]; do
    [[ -r $here/scenes/$1.sh ]] || { echo "run.sh: there is no scene \"$1\"" >&2; exit 64; }
    scenes+=("$1"); shift
done
[[ ${1:-} == -- ]] && shift

work=$(mktemp -d)
trap 'rm -r "$work"' EXIT
mkdir -p "$out" "$work/mood" "$work/tests/bin"
out=$(realpath "$out")
cp -r "$here/prepare.sh" "$here/scenes" "$here/pam-slow" "$here/systemctl" "$work/tests/"
(cd "$here/../.." && CGO_ENABLED=0 go build -o "$work/tests/bin/" ./tests/hands ./tests/props)
chmod -R a+rX "$work"

# The mood is fixed, whatever the time is. A person's own choice is stronger than our defaults, and so is
# this directory, which stands before them.
printf '[KDE]\nAutomaticLookAndFeel=false\n' > "$work/mood/kdeglobals"
if [[ $mood == day ]]; then
    {
        sed '/^\[General\]/,/^$/d' "$HALE_TREE/usr/share/color-schemes/HaleGunduz.colors"
        printf '\n[General]\nColorScheme=HaleGunduz\n[Icons]\nTheme=Hale\n'
        printf '[KDE]\nLookAndFeelPackage=org.halelinux.gunduz.desktop\nAutomaticLookAndFeel=false\n'
    } > "$work/mood/kdeglobals"
    printf '[Mouse]\ncursorTheme=breeze_cursors\n' > "$work/mood/kcminputrc"
fi
export HALE_XDG=/mood:/usr/share/hale/xdg:/etc/xdg:/usr/share/kde-settings/kde-profile/default/xdg

session=(-r "$HALE_TREE" -d 3 -b "$work/mood:/mood" -b "$work/tests:/tests"
    -b "$work/tests/pam-slow:/etc/pam.d/kde" -b "$work/tests/systemctl:/usr/bin/systemctl")
# What the session's manager would hand to every program.
while IFS= read -r line; do
    session+=(-e "$line")
done < <(grep -E '^[A-Z_]+=' "$HALE_TREE/usr/lib/environment.d/60-hale.conf" | grep -v '^XDG_CONFIG_DIRS=')

# Messages that name a file of this repository.
ours='org\.halelinux\.desktop/contents/(hale|lockscreen|logout|layouts)|look-and-feel/org\.halelinux|tabbox/hale|desktoptheme/hale|color-schemes/Hale|kxmlgui5/dolphin|share/hale/'
bad=0
for scene in "${scenes[@]}"; do
    printf 'export MOOD=%s PATH=$PATH:/tests/bin\n. /tests/prepare.sh\n. /tests/scenes/%s.sh\ntrue\n' "$mood" "$scene" > "$work/scene.sh"
    echo "== $scene, $mood"
    rm -f "$out/$scene-$mood.png"
    bash "$shot" "${session[@]}" -p "$work/scene.sh" "$@" "$out/$scene-$mood.png" > "$work/log" 2>&1 || true
    # The last picture is taken after everything else, so it tells more than the exit code of proot.
    if [[ ! -s $out/$scene-$mood.png ]]; then
        tail -15 "$work/log"
        bad=1
    fi
    logs=$(sed -n 's/^logs: \([^ ]*\).*/\1/p' "$work/log" | tail -1)
    [[ -d $logs ]] || { bad=1; continue; }
    grep -h '^RESULT' "$logs/session.log" || true
    if grep -h '^MISSING' "$logs/session.log"; then
        bad=1
    fi
    if grep -hE "$ours" "$logs"/*.log | grep -v '^dbus-daemon' | sort -u | head -20 | grep .; then
        echo "run.sh: these messages come from our files (scene $scene, logs in $logs)" >&2
        bad=1
    fi
done
exit "$bad"
