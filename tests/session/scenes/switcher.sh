# Alt+Tab with four windows, then with the pointer over one of them
start kwrite kwrite "$D/taşınma notları.txt"
start dolphin dolphin "$D"; sleep 6
start settings systemsettings kcm_keyboard
start kcalc kcalc; sleep 9
hands hold Alt wait 100 key Tab wait 300 key Tab wait 4500 release Alt & P=$!
sleep 2.5; shot open; wait $P
hands hold Alt wait 100 key Tab wait 500 move $((W / 2)) $((H / 2)) wait 100 move $((W / 2 + 20)) $((H / 2 + 10)) wait 3500 key Escape release Alt &
sleep 2.5; shot hover; sleep 2
