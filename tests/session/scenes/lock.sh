# the lock screen: at rest, awake, typing, checking, wrong, caps lock. The password check is pam-slow.
start greeter /usr/libexec/kscreenlocker_greet --testing
quiet; shot rest # a movement would wake it
hands move 700 500 wait 100 move 720 520 wait 4500 & P=$!
sleep 2; shot awake; wait $P
hands type 'yanlis parola' wait 4000 & P=$!
sleep 1.5; shot typed; wait $P
hands key Return wait 9000 & P=$!
sleep 0.8; shot checking; sleep 2.5; shot wrong; wait $P
hands move 600 500 code 58 wait 6000 & # caps lock
sleep 2; shot caps
