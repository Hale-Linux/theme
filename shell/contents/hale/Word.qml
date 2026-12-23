// Coloured text that can be clicked. A line below it says that it has the focus; a word that stands on
// the horizon makes the horizon heavy instead.
import QtQuick

Item {
    id: word

    property alias text: label.text
    property alias size: label.size
    property color ink: Look.ink.accentText
    property bool standing: false
    signal triggered

    implicitWidth: label.implicitWidth
    implicitHeight: standing ? 46 : label.implicitHeight + 8
    baselineOffset: label.y + label.baselineOffset
    activeFocusOnTab: visible && enabled

    Accessible.role: Accessible.Button
    Accessible.name: text
    Accessible.focusable: true
    Accessible.onPressAction: word.triggered()
    Keys.onReturnPressed: word.triggered()
    Keys.onEnterPressed: word.triggered()
    Keys.onSpacePressed: word.triggered()

    Label {
        id: label
        anchors { verticalCenter: parent.verticalCenter; verticalCenterOffset: word.standing ? -1 : 0 }
        size: 15
        font.weight: Font.Medium
        color: area.containsMouse || word.activeFocus ? Look.ink.text : word.ink
        Accessible.ignored: true
    }
    Rectangle {
        visible: word.activeFocus
        anchors { left: label.left; right: label.right }
        y: word.standing ? word.height - height : label.y + label.height + 1
        height: word.standing ? Look.heavy : Look.line
        color: Look.ink.accent
    }
    MouseArea {
        id: area
        anchors { fill: parent; margins: word.standing ? 0 : -8; leftMargin: -12; rightMargin: -12 }
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: word.triggered()
    }
}
