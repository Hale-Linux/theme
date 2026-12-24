# Plasma's settings: the start page, a page with choices in pictures, one with switches and lists
start settings systemsettings; P=$!; settle; shot start
for page in lookandfeel notifications; do
    kill $P; sleep 3 # the next one would hand over to it
    start "settings-$page" systemsettings "kcm_$page"; P=$!; settle; shot "$page"
done
