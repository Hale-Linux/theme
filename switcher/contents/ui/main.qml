/*
    Alt+Tab: the open windows stand on one line, which grows heavy below the chosen one.

    KWin 6.8.4 (src/tabbox/switcheritem.h) hands over `model`, `currentIndex` and `screenGeometry`. The
    sheet exists only while it is shown.
*/
import QtQuick
import org.kde.kwin as KWin
import org.kde.plasma.core as PlasmaCore

KWin.TabBoxSwitcher {
    id: switcher

    Instantiator {
        active: switcher.visible
        delegate: PlasmaCore.Dialog {
            location: PlasmaCore.Types.Floating
            flags: Qt.ToolTip | Qt.X11BypassWindowManagerHint
            visible: true
            x: switcher.screenGeometry.x + Math.round((switcher.screenGeometry.width - width) / 2)
            y: switcher.screenGeometry.y + Math.round((switcher.screenGeometry.height - height) / 2)

            mainItem: Windows {
                box: switcher
            }

            // Without a handler Qt ends the compositor when the graphics card restarts.
            onSceneGraphError: () => {}
        }
    }
}
