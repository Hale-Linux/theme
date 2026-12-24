# the clock says that the other half of the day has begun: everything has to follow while it is running
start dolphin dolphin "$D"; settle; shot before
hour() { date -d "$1 hours" +%H:%M:%S; }
if [[ $MOOD == night ]]; then
    rise=$(hour -2) fall=$(hour 6) want=org.halelinux.gunduz.desktop colours=HaleGunduz icons=Hale
else
    rise=$(hour 6) fall=$(hour -2) want=org.halelinux.gece.desktop colours=HaleGece icons=Hale-dark
fi
printf '[General]\nSource=Times\n\n[Times]\nSunriseStart=%s\nSunsetStart=%s\nTransitionDuration=60\n' "$rise" "$fall" > "$HOME/.config/knighttimerc"
kwriteconfig6 --notify --file kdeglobals --group KDE --key AutomaticLookAndFeel true
settle; settle
is() {
    local got
    got=$(kreadconfig6 --file kdeglobals --group "$1" --key "$2")
    [[ $got == "$3" ]] || missing "$2 is \"$got\" instead of \"$3\""
}
is KDE LookAndFeelPackage "$want"
is General ColorScheme "$colours"
is Icons Theme "$icons"
