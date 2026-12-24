# two windows side by side, for the previews of the look-and-feel packages
cat > /shot/place.js <<'JS'
for (const w of workspace.windowList().filter(w => w.normalWindow)) {
    if (w.resourceClass.includes("dolphin")) w.frameGeometry = { x: 150, y: 130, width: 960, height: 640 };
    if (w.resourceClass.includes("kwrite")) w.frameGeometry = { x: 960, y: 300, width: 800, height: 560 };
}
JS
start dolphin dolphin --select "$D/Kira sözleşmesi.pdf"; sleep 7
start kwrite kwrite "$D/taşınma notları.txt"; sleep 6
script=$(gdbus call --session --dest org.kde.KWin --object-path /Scripting --method org.kde.kwin.Scripting.loadScript /shot/place.js previews | grep -o '[0-9]*')
gdbus call --session --dest org.kde.KWin --object-path "/Scripting/Script$script" --method org.kde.kwin.Script.run >/dev/null
sleep 3
