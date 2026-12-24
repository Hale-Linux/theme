# what comes and goes by itself: volume, brightness, keyboard layout, a notice with choices
osd() { gdbus call --session --dest org.kde.plasmashell --object-path /org/kde/osdService --method "org.kde.osdService.$*" >/dev/null; }
# A picture takes longer than the display stays.
hold() {
    local name=$1; shift
    (for _ in $(seq 12); do gdbus call --session --dest org.kde.plasmashell --object-path /org/kde/osdService --method "org.kde.osdService.$1" "${@:2}" >/dev/null; sleep 0.4; done) &
    sleep 1; shot "$name"; wait $!
}
hold warm-up volumeChanged 62 # the first one has to be loaded
hold volume volumeChanged 62
hold muted volumeChanged 0
hold brightness brightnessChanged 35
hold layout showText input-keyboard-symbolic "Türkçe Q"
notify-send -a "Yazılım" -i system-software-update -A now="Şimdi yeniden başlat" -A later="Sonra" \
    "Güncelleme hazır" "Bir sonraki açılışta kurulacak." >/dev/null &
sleep 2; hands move 1 1 wait 200; sleep 0.5; shot notice
