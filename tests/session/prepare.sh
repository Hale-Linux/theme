# Read by every scene: a home with the files of the drafts, and helpers.
printf 'XDG_DESKTOP_DIR="$HOME/Masaüstü"\nXDG_DOWNLOAD_DIR="$HOME/İndirilenler"\nXDG_DOCUMENTS_DIR="$HOME/Belgeler"\nXDG_MUSIC_DIR="$HOME/Müzik"\nXDG_PICTURES_DIR="$HOME/Resimler"\nXDG_VIDEOS_DIR="$HOME/Videolar"\n' > "$HOME/.config/user-dirs.dirs"
D=$HOME/Belgeler/Taşınma
mkdir -p "$D/Daire fotoğrafları" "$D/Sözleşmeler" "$HOME"/{Masaüstü,İndirilenler,Resimler,Müzik,Videolar}
while IFS='|' read -r name size when; do
    head -c "$size" /dev/zero > "$D/$name"; touch -d "$when" "$D/$name"
done <<'LIST'
Abonelik iptalleri.odt|22528|2026-12-23 21:40
Aidat dekontu.pdf|88064|2026-12-21 09:12
Eşya listesi.ods|41984|2026-12-22 18:30
Kira sözleşmesi.pdf|1258291|2026-12-03 11:05
Nakliye teklifi.pdf|318464|2026-12-19 16:20
Yeni daire planı.png|2516582|2026-12-14 20:55
LIST
cat > "$D/taşınma notları.txt" <<'TEXT'
Taşınma, 27 Aralık Pazar

Nakliyeci 10.00’da geliyor. Asansör anahtarını cumartesi yönetimden al.
Çıkmadan önce elektrik, su ve doğal gaz sayaçlarının fotoğrafını çek.

Abonelikler
Elektrik: yeni adres için başvuru yapıldı, eskisi pazartesi kapanıyor.
İnternet: nakil talebi açık, modem bizimle geliyor.
TEXT
props files "$D" "$HOME/Resimler"

missing() { echo "MISSING $*"; } # makes run.sh fail

/usr/libexec/hale/hale-mood || missing hale-mood # started by systemd in a real session

# start LOG COMMAND...: runs a program in the background and keeps what it writes
start() { local log=$1; shift; "$@" >"/shot/$log.log" 2>&1 & }

# settle: waits until everything has been drawn; busy build machines need a lot longer than idle ones.
# Without a screen KWin leaves out the last repaint now and then; a movement of the pointer brings it.
settle() { quiet; hands move 1 1 wait 200; sleep 1; }
quiet() { sleep 1.5; props settle; }

# at NAME X Y [ACTION]: brings the pointer there, clicks if asked to, takes the picture and presses Escape.
# The pointer leaves the screen when hands ends, so hands waits in the background.
at() {
    hands move $(($2 - 3)) "$3" wait 400 move "$2" "$3" wait 500 ${4:-} wait 7000 &
    local pid=$!
    sleep 4; shot "$1"; hands key Escape; wait $pid
}

settle # the strip comes a while after the panel is said to be there
