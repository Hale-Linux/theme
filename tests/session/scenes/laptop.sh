# the lock screen of a laptop: battery, sleep, another person, two keyboards; then the battery almost empty
copy=$HOME/.local/share/plasma/shells
mkdir -p "$copy"
# told PERCENT PLUGGED: there is nothing of it here, so a copy of the screen is told that there is
told() {
    cp -rL /usr/share/plasma/shells/org.halelinux.desktop "$copy/"
    sed -i "s/battery\.hasInternalBatteries/true/; s/battery\.percent/$1/g; s/battery\.pluggedIn/$2/g
        s/session\.can[[:alpha:]]*/true/; s/layout\.hasMultipleKeyboardLayouts/true/
        s/layout\.layoutNames\.longName/\"Türkçe (Q)\"/" "$copy/org.halelinux.desktop/contents/lockscreen/Foot.qml"
}
told 62 true
start greeter /usr/libexec/kscreenlocker_greet --testing; G=$!
quiet; shot rest # a movement would wake it
hands move 700 500 wait 100 move 720 520 wait 4500 & P=$!
sleep 2; shot awake; wait $P
kill $G; sleep 1
told 8 false
start greeter2 /usr/libexec/kscreenlocker_greet --testing
quiet; shot low
