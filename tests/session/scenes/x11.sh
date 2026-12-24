# Xwayland and the helpers for X11 programs start with the first such program, not before
tracer() { sed -n 's/^TracerPid:\s*//p' "/proc/$1/status" 2>/dev/null; }
running() { # other sessions of this computer have another tracer
    local pid
    for pid in $(pgrep --exact Xwayland); do [[ $(tracer "$pid") == "$(tracer self)" ]] && return 0; done
    return 1
}
sleep 5
running && missing "Xwayland runs although no X11 program does"
# Only startplasma would tell the programs of the session where Xwayland listens. KWin opens two places,
# the second one is for its own scripts.
display=$(find /tmp/.X11-unix -name 'X*' -printf '%T@ %f\n' | sort -n | tail -2 | sed -n '1s/.*X/:/p')
export DISPLAY=$display XAUTHORITY=$(find "$XDG_RUNTIME_DIR" -name 'xauth_*' | head -1)
QT_QPA_PLATFORM=xcb start kcalc kcalc; sleep 8; shot kcalc
running || missing "Xwayland did not start for an X11 program"
grep -q "start plasma-xembedsniproxy.service plasma-kaccess.service" /shot/systemctl.log 2>/dev/null ||
    missing "KWin did not start the helpers for X11 programs"
