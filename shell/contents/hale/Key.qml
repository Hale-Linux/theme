// A key on the keyboard. A box always means a key, never a button.
import QtQuick

Rectangle {
    id: cap

    property alias text: label.text

    implicitWidth: Math.max(implicitHeight, label.implicitWidth + 16)
    implicitHeight: 28
    radius: Look.radius
    color: Qt.tint(Look.ink.sheet, Look.ink.border)
    Accessible.role: Accessible.StaticText
    Accessible.name: text

    Rectangle {
        anchors { fill: parent; margins: 1; bottomMargin: 3 }
        radius: Look.radius - 1
        color: Look.ink.sheet
    }
    Label {
        id: label
        anchors { centerIn: parent; verticalCenterOffset: -1 }
        size: 13
        font.weight: Font.Medium
        Accessible.ignored: true
    }
}
