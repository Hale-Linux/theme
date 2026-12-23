// A new person starts with the strip and the sky; both come from the desktop packages of Hale.
loadTemplate("org.halelinux.strip.layout");
if (panels().length === 0) { // nobody should start without a panel
    loadTemplate("org.kde.plasma.desktop.defaultPanel");
}
for (const desktop of desktopsForActivity(currentActivity())) {
    desktop.wallpaperPlugin = "org.halelinux.wallpaper";
}
