// One window: its picture on the line, icon and title below.
import QtQuick
import org.kde.kirigami as Kirigami
import org.kde.kwin as KWin
import org.kde.plasma.components as PlasmaComponents

MouseArea {
    id: item

    required property int index
    required property string caption
    required property var windowId
    required property bool minimized
    required property bool closeable
    required property var icon
    property int tall: 160
    property bool chosen: false
    signal activated()
    signal closed()

    readonly property real shape: picture.implicitHeight > 0 ? picture.implicitWidth / picture.implicitHeight : 1.6
    readonly property int pictureWidth: Math.round(Math.min(tall * shape, tall * 1.9))

    width: Math.max(pictureWidth, Math.round(tall * 0.9))
    height: parent?.height ?? 0
    hoverEnabled: true
    acceptedButtons: Qt.LeftButton | Qt.MiddleButton
    onClicked: mouse => mouse.button === Qt.MiddleButton ? item.closed() : item.activated()

    Accessible.role: Accessible.ListItem
    Accessible.name: caption
    Accessible.focused: chosen

    Item {
        width: item.pictureWidth
        height: Math.min(item.tall - 1, Math.round(item.pictureWidth / item.shape))
        x: Math.round((item.width - width) / 2)
        y: item.tall - 1 - height

        KWin.WindowThumbnail {
            id: picture
            anchors { fill: parent; margins: 1 }
            wId: item.windowId
            opacity: item.minimized ? 0.55 : 1
        }
        Rectangle { // windows and sheet have nearly the same colour
            anchors.fill: parent
            color: "transparent"
            radius: Kirigami.Units.cornerRadius
            border { width: 1; color: Kirigami.Theme.textColor }
            opacity: item.chosen ? 0.5 : item.containsMouse ? 0.34 : 0.16
        }
        PlasmaComponents.ToolButton {
            anchors { right: parent.right; top: parent.top; margins: 4 }
            visible: item.closeable && (item.containsMouse || hovered)
            icon.name: "window-close-symbolic"
            Accessible.name: i18ndc("kwin", "Close Window", "Close")
            onClicked: item.closed()
        }
    }
    Rectangle {
        y: item.tall + 1 - height
        width: parent.width
        height: 4
        visible: item.chosen
        color: Kirigami.Theme.focusColor
    }
    Kirigami.Icon {
        id: sign
        anchors { left: parent.left; bottom: parent.bottom }
        width: Kirigami.Units.iconSizes.smallMedium
        height: width
        source: item.icon
        opacity: item.minimized ? 0.55 : 1
    }
    Text {
        anchors { left: sign.right; leftMargin: 8; right: parent.right; verticalCenter: sign.verticalCenter }
        text: item.caption
        textFormat: Text.PlainText
        elide: Text.ElideRight
        font.family: Kirigami.Theme.defaultFont.family
        font.pointSize: Kirigami.Theme.defaultFont.pointSize
        font.weight: item.chosen ? Font.Medium : Font.Normal
        color: item.chosen ? Kirigami.Theme.textColor : Kirigami.Theme.disabledTextColor
        Accessible.ignored: true
    }
}
