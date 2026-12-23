// What a person should know right now, below the line: caps lock, a wrong password, other ways in.
import QtQuick
import org.kde.plasma.private.accessibility
import "../hale"

Item {
    id: note

    property bool awake: false
    property bool capsLock: false

    implicitHeight: 28

    AccessibilityStatus {
        id: accessibility
    }

    Row {
        spacing: 16
        opacity: note.awake || Door.bad ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: Look.normal; easing.type: Easing.OutCubic } }

        Label {
            anchors.verticalCenter: parent.verticalCenter
            visible: text !== ""
            text: Door.message
            size: 15
            font.weight: Door.bad ? Font.Medium : Font.Normal
            color: Door.bad ? Look.ink.red : Look.ink.text2
            Accessible.role: Accessible.AlertMessage
            Accessible.name: text
        }
        Label {
            anchors.verticalCenter: parent.verticalCenter
            visible: note.capsLock
            text: Look.say("Büyük harf kilidi açık", "Caps lock is on")
            size: 15
            color: Look.ink.orange
            Accessible.role: Accessible.AlertMessage
            Accessible.name: text
        }
        Label {
            anchors.verticalCenter: parent.verticalCenter
            visible: accessibility.slowKeysEnabled
            text: Look.say("Yavaş tuşlar açık", "Slow keys are on")
            size: 15
            color: Look.ink.text2
        }
        Label {
            anchors.verticalCenter: parent.verticalCenter
            visible: (Door.finger || Door.card) && Door.message === "" && !note.capsLock
            text: Door.finger ? Look.say("Parmağını okutarak da açabilirsin", "Or touch the fingerprint reader")
                              : Look.say("Kartını okutarak da açabilirsin", "Or insert your card")
            size: 15
            color: Look.ink.text3
        }
        Methods {
            anchors.verticalCenter: parent.verticalCenter
        }
    }
}
