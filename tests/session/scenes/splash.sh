# from the login to the desktop: the sign of the login screen, which stands still
start splash ksplashqml --nofork; P=$!
stage() { gdbus call --session --dest org.kde.KSplash --object-path /KSplash --method org.kde.KSplash.setStage "$1" >/dev/null; }
sleep 3; shot three
stage ksmserver; sleep 1; shot four
kill $P
