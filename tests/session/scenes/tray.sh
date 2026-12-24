# the sheets that open from the strip, and a tool tip
sleep 8
right=$((W - (W < 1600 ? 28 : 40))) line=$((H - 34)) # the word at the end of the strip ends there
at tip $((right - 91)) $line
at volume $((right - 91)) $line click
at more $((right - 61)) $line click
at notices $((right - 159)) $line click
at menu $((W / 4)) $((H / 3)) rightclick
