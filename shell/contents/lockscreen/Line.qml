/*
    The line with the ring at its left end. Asleep it carries the name; awake the password is written
    on it and the line grows heavy below the field.
*/
import QtQuick
import org.kde.plasma.private.keyboardindicator as KeyboardIndicator
import "../hale"

Item {
    id: line

    property bool awake: false
    property int ringSize: 64
    signal wanted()

    implicitHeight: ringSize

    KeyboardIndicator.KeyState {
        id: capsLockKey
        key: Qt.Key_CapsLock
    }

    Horizon {
        anchors { left: parent.left; leftMargin: ring.width / 2; right: parent.right; top: parent.bottom; topMargin: -height }
    }
    Ring {
        id: ring
        anchors { left: parent.left; bottom: parent.bottom }
        size: line.ringSize
        phase: Door.phase
    }

    Item {
        id: field

        anchors { left: ring.right; leftMargin: 24; right: line.awake ? go.left : parent.right; rightMargin: line.awake ? 16 : 0; top: parent.top; bottom: parent.bottom }

        // Asleep: the state in words, and whose computer this is.
        Row {
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom; bottomMargin: 14 }
            spacing: 12
            opacity: line.awake && !Door.open ? 0 : 1
            Behavior on opacity { NumberAnimation { duration: Look.normal; easing.type: Easing.OutCubic } }

            Label {
                id: locked
                visible: !Door.open
                text: Look.say("Kilitli", "Locked")
                size: 18
                font.weight: Font.Medium
            }
            Label {
                width: Math.min(implicitWidth, parent.width - (locked.visible ? locked.width + parent.spacing : 0))
                text: kscreenlocker_userName
                size: 18
                color: Door.open ? Look.ink.text : Look.ink.text3
                elide: Text.ElideRight
            }
        }
        // Awake: the name above, the password on the line.
        Label {
            anchors { left: parent.left; right: parent.right; top: parent.top; topMargin: -4 }
            opacity: line.awake && !Door.open ? 1 : 0
            text: kscreenlocker_userName
            size: 16
            font.weight: Font.Medium
            color: Look.ink.text2
            elide: Text.ElideRight
            Behavior on opacity { NumberAnimation { duration: Look.normal; easing.type: Easing.OutCubic } }
        }
        Password {
            id: password
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            visible: !Door.open
            opacity: line.awake ? 1 : 0
            onWanted: line.wanted()
            Behavior on opacity { NumberAnimation { duration: Look.normal; easing.type: Easing.OutCubic } }
        }
        Rectangle { // weight speaks: here you write
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            height: Look.heavy
            color: Look.ink.accent
            opacity: line.awake && !Door.open ? 1 : 0
            Behavior on opacity { NumberAnimation { duration: Look.normal; easing.type: Easing.OutCubic } }
        }
    }
    Block {
        id: go
        anchors { right: parent.right; bottom: parent.bottom; bottomMargin: Look.line }
        enabled: line.awake && (Door.open || Door.typed !== "" || Door.plain)
        opacity: enabled ? 1 : 0
        visible: opacity > 0
        focus: Door.open
        text: Look.say("Kilidi aç", "Unlock")
        onTriggered: Door.answer()
        Behavior on opacity { NumberAnimation { duration: Look.quick; easing.type: Easing.OutCubic } }
    }

    Note {
        anchors { left: field.left; right: parent.right; top: parent.bottom; topMargin: 16 }
        awake: line.awake
        capsLock: capsLockKey.locked
    }
}
