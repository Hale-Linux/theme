// The lower edge: the keyboard at the left, what plays in the middle, sleep and battery at the right.
import QtQuick
import org.kde.plasma.private.battery
import org.kde.plasma.private.sessions
import org.kde.plasma.workspace.components as Workspace
import org.kde.plasma.workspace.keyboardlayout as Keyboards
import "../hale"

Item {
    id: foot

    property bool awake: false

    implicitHeight: 28

    SessionManagement {
        id: session
    }
    BatteryControlModel {
        id: battery
    }
    Workspace.KeyboardLayoutSwitcher {
        id: layout
        acceptedButtons: Qt.NoButton
    }

    Row {
        anchors { left: parent.left; verticalCenter: parent.verticalCenter }
        spacing: 24
        opacity: foot.awake ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: Look.normal; easing.type: Easing.OutCubic } }

        Word {
            visible: layout.hasMultipleKeyboardLayouts
            text: layout.layoutNames.longName
            Accessible.description: Look.say("Klavye düzenini değiştir", "Change the keyboard layout")
            onTriggered: layout.keyboardLayout.switchToNextLayout()
        }
        Word {
            visible: Keyboards.KWinVirtualKeyboard.available
            text: Keyboards.KWinVirtualKeyboard.visible ? Look.say("Ekran klavyesini gizle", "Hide the on-screen keyboard")
                                                        : Look.say("Ekran klavyesi", "On-screen keyboard")
            onTriggered: {
                if (Keyboards.KWinVirtualKeyboard.visible) {
                    Keyboards.KWinVirtualKeyboard.active = false;
                } else {
                    Door.cleared(); // gives the field the focus the keyboard writes to
                    Keyboards.KWinVirtualKeyboard.forceActivate();
                }
            }
        }
    }

    Loader {
        anchors.centerIn: parent
        active: config.showMediaControls
        source: "Playing.qml"
    }

    Row {
        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
        spacing: 24

        Word {
            visible: foot.awake && session.canSwitchUser
            text: Look.say("Başka kişi", "Someone else")
            onTriggered: session.switchUser()
        }
        Word {
            visible: foot.awake && session.canSuspend
            text: Look.say("Uyut", "Sleep")
            onTriggered: session.suspend()
        }
        Label {
            anchors.verticalCenter: parent.verticalCenter
            visible: battery.hasInternalBatteries
            text: {
                const level = Look.say("Pil %%1", "Battery %1%").arg(battery.percent);
                return battery.pluggedIn && battery.percent < 100 ? Look.say("%1, doluyor", "%1, charging").arg(level) : level;
            }
            size: 15
            color: battery.percent <= 10 && !battery.pluggedIn ? Look.ink.red : Look.ink.text2
        }
    }
}
