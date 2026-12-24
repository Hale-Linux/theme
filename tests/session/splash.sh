# A scene for tests/session/run.sh of the repository desktop: the picture between login and desktop, night and day.
# plasmashell and KWin tell it their stages in a real login. In a test it goes through them by itself.
for mood in gece gunduz; do
    ksplashqml "org.halelinux.$mood.desktop" --test --nofork >"/logs/splash-$mood.log" 2>&1 &
    splash=$!
    for i in 1 2 3; do sleep 1; shot "splash-$mood-$i"; done
    kill $splash; wait $splash 2>/dev/null
    check "nothing is wrong with the picture of $mood" test -z "$(grep -iE 'qml:|error|fallback|not found' "/logs/splash-$mood.log")"
    sleep 1
done
