// The one main action of a screen: a filled block that stands on the line.
import QtQuick

Rectangle {
    id: block

    property alias text: label.text
    property alias size: label.size
    signal triggered

    implicitWidth: label.implicitWidth + 36
    implicitHeight: 44
    topLeftRadius: Look.radius
    topRightRadius: Look.radius
    color: area.pressed ? Qt.tint(Look.ink.action, Qt.alpha(Look.ink.accent, 0.35)) : Look.ink.action
    opacity: enabled ? 1 : 0.45
    activeFocusOnTab: visible && enabled

    Accessible.role: Accessible.Button
    Accessible.name: text
    Accessible.focusable: true
    Accessible.defaultButton: true
    Accessible.onPressAction: block.triggered()
    Keys.onReturnPressed: block.triggered()
    Keys.onEnterPressed: block.triggered()
    Keys.onSpacePressed: block.triggered()

    Label {
        id: label
        anchors.centerIn: parent
        size: 15
        font.weight: Font.DemiBold
        color: Look.ink.onAction
        Accessible.ignored: true
    }
    Rectangle { // the horizon grows heavy below what has the focus
        visible: block.activeFocus
        anchors { left: parent.left; right: parent.right; top: parent.bottom; topMargin: Look.line - height }
        height: Look.heavy
        color: Look.ink.accent
    }
    MouseArea {
        id: area
        anchors.fill: parent
        cursorShape: Qt.PointingHandCursor
        onClicked: block.triggered()
    }
}
