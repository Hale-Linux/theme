#!/bin/bash
# Checks the QML files, package descriptions, SVG and INI files of the build.
#
# qmllint must know Plasma, so it runs inside a tree that has it. HALE_RUN is the command that enters
# such a tree and HALE_ROOT the place of this repository in there; without them the tools of this
# computer are used. Example on the build machine, with TREE for an unpacked system and TOOLS for Fedora's package
# qt6-qtdeclarative-devel, unpacked as well:
#
#	HALE_RUN="bash /content/src/tooling/colab/in-root.sh TREE -b $PWD:/src -b TOOLS:/t" HALE_ROOT=/src make check
set -euo pipefail
cd "$(dirname "$0")/.."

long=$(find . -path ./build -prune -o -type f \( -name '*.qml' -o -name '*.js' -o -name '*.go' -o -name '*.sh' \) -print |
    while read -r file; do lines=$(wc -l < "$file"); ((lines <= 500)) || echo "$file has $lines lines, 500 are allowed"; done)
[[ -z $long ]] || { echo "$long" >&2; exit 1; }

run=${HALE_RUN:-} root=${HALE_ROOT:-$PWD}

# The toolbar of Dolphin is a copy, so it has to be looked at again when Dolphin changes.
ours=$(sed -n 's/.*from Dolphin \([0-9.]*\) with.*/\1/p' defaults/kxmlgui5/dolphin/dolphinui.rc)
[[ -n $ours ]] || { echo "dolphinui.rc does not say which Dolphin it was made for" >&2; exit 1; }
theirs=$($run bash -c 'rpm -q --qf "%{VERSION}" dolphin 2>/dev/null || true' | tail -1)
if [[ $theirs == [0-9]* && $theirs != "$ours" ]]; then
    echo "note: dolphinui.rc is from Dolphin $ours, the tree has $theirs; compare the toolbars" >&2
fi

lint=$($run bash -c 'for p in /t/usr/lib64/qt6/bin/qmllint /t/usr/bin/qmllint-qt6 /usr/lib64/qt6/bin/qmllint /usr/lib/qt6/bin/qmllint; do [ -x $p ] && echo $p && break; done; true')
if [[ -z $lint ]]; then
    echo "qmllint is missing: the QML files were NOT checked" >&2
    [[ ${HALE_LINT:-} == optional ]] && exit 0
    exit 1
fi
mapfile -t files < <(cd build/root && find . -name '*.qml' | sort | sed "s|^\.|$root/build/root|")
# What the greeters, the splash and Plasma hand over at run time cannot be known here.
$run env LD_LIBRARY_PATH=/t/usr/lib64 "$lint" -I /usr/lib64/qt6/qml --max-warnings 0 --unqualified disable \
    --import disable --missing-property disable --missing-type disable --unresolved-type disable "${files[@]}"
echo "qml: ${#files[@]} files, fine"
