# Plasma's settings: the start page, a page with choices in pictures, one with switches and lists
start settings systemsettings; P=$!; sleep 16; shot start
kill $P; start settings2 systemsettings kcm_lookandfeel; P=$!; sleep 18; shot look
kill $P; start settings3 systemsettings kcm_touchpad; P=$!; sleep 14; shot touchpad
kill $P; start settings4 systemsettings kcm_notifications; sleep 14
