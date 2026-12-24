# questions for a password that come from KDE: a key for another computer, the wallet
start askpass ksshaskpass "deniz@sunucu's password: "; P=$!
sleep 5; shot ssh
kill $P; sleep 1
gdbus call --session --dest org.kde.kwalletd6 --object-path /modules/kwalletd6 --timeout 60 \
    --method org.kde.KWallet.open kdewallet 0 "Deniz" >/dev/null 2>&1 &
sleep 7; shot wallet
