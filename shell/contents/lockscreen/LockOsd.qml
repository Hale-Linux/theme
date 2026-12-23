// Volume and brightness while locked. The greeter looks for "onScreenDisplay" and sets its properties.
import QtQuick
import org.kde.kirigami as Kirigami
import org.kde.ksvg as KSvg
import org.kde.plasma.workspace.osd
import "../hale"

KSvg.FrameSvgItem {
    id: osd

    property alias timeout: item.timeout
    property alias osdValue: item.osdValue
    property alias osdMaxValue: item.osdMaxValue
    property string osdAdditionalText
    property alias icon: item.icon
    property alias showingProgress: item.showingProgress

    function show(): void {
        osd.opacity = 1;
        osd.visible = true;
        away.restart();
    }

    objectName: "onScreenDisplay"
    visible: false
    width: item.width + margins.left + margins.right
    height: item.height + margins.top + margins.bottom
    imagePath: "dialogs/background"
    Kirigami.Theme.inherit: false
    Kirigami.Theme.colorSet: Kirigami.Theme.Window

    OsdItem {
        id: item
        anchors.centerIn: parent
    }
    SequentialAnimation {
        id: away
        PauseAnimation { duration: osd.timeout }
        NumberAnimation { target: osd; property: "opacity"; to: 0; duration: Look.quick }
        PropertyAction { target: osd; property: "visible"; value: false }
    }
}
