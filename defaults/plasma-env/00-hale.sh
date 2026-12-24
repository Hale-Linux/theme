# Read by startplasma before the other files in this directory. The same as in
# /usr/lib/environment.d/60-hale.conf, for sessions whose login program does not read that directory.
case ":${XDG_CONFIG_DIRS}:" in
*:/usr/share/hale/xdg:*) ;;
*) XDG_CONFIG_DIRS=/etc/hale/xdg:/usr/share/hale/xdg:/etc/xdg:/usr/share/kde-settings/kde-profile/default/xdg ;;
esac
export XDG_CONFIG_DIRS QSG_DISTANCEFIELD_ANTIALIASING="${QSG_DISTANCEFIELD_ANTIALIASING:-gray}"
