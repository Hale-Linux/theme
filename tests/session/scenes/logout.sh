# the end of a session: all choices, another one chosen, shutting down, the countdown stopped by a key
start kwrite kwrite "$D/taşınma notları.txt"; settle
# There is no logind here, so a copy of the screen is told that the computer can do everything.
copy=$HOME/.local/share/plasma/shells
mkdir -p "$copy" && cp -rL /usr/share/plasma/shells/org.halelinux.desktop "$copy/"
sed -i 's/\bmaysd\b/true/g; s/spdMethods.SuspendState/true/; s/spdMethods.HibernateState/true/' "$copy"/org.halelinux.desktop/contents/logout/*.qml
ask() { gdbus call --session --dest org.kde.LogoutPrompt --object-path /LogoutPrompt --method "org.kde.LogoutPrompt.$1" >/dev/null; }
start logout /usr/libexec/ksmserver-logout-greeter; P=$!
sleep 3; ask promptAll; sleep 6; shot all
hands key Right wait 200 key Right wait 4000 & sleep 1; shot moved
kill $P; sleep 1
start logout2 /usr/libexec/ksmserver-logout-greeter
sleep 3; ask promptShutDown; sleep 6; shot shutdown
hands key Right wait 4000 & sleep 1; shot stopped
