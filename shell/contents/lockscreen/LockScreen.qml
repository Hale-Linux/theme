/*
    The lock screen: the sky with its halo, the time, and one line. The ring rests on the line, the
    password is written on it. Same composition as the login screen.

    Loaded by kscreenlocker_greet, once per screen, with the wallpaper behind it.
*/
pragma ComponentBehavior: Bound

import QtQuick
import org.kde.kscreenlocker as ScreenLocker
import org.kde.plasma.workspace.keyboardlayout as Keyboards
import "../hale"

Item {
    id: root

    // Asked for by the greeter.
    property string notification
    property bool viewVisible: false
    signal clearPassword()
    signal notificationRepeated()

    // Somebody is here: the field is open. Otherwise only the time and the closed ring are shown.
    property bool awake: false
    readonly property bool busy: Door.typed !== "" || Door.checking || Door.open || Keyboards.KWinVirtualKeyboard.visible
    readonly property bool roomy: height >= 860
    readonly property bool plain: wallpaper?.pluginName === "org.halelinux.wallpaper"

    implicitWidth: 1280
    implicitHeight: 720
    LayoutMirroring.enabled: Application.layoutDirection === Qt.RightToLeft
    LayoutMirroring.childrenInherit: true

    function wake(): void {
        root.awake = true;
        doze.restart();
    }

    onAwakeChanged: {
        if (awake) {
            Window.window?.requestActivate();
            authenticator.startAuthenticating();
        } else {
            authenticator.stopAuthenticating();
        }
    }
    onBusyChanged: if (busy) {
        wake();
    } else {
        doze.restart();
    }

    Timer {
        id: doze
        interval: 10000
        onTriggered: if (!root.busy) {
            root.awake = false;
        }
    }
    Timer { // the greeter ends a conversation that nobody asks for, and after waking it needs a moment to begin one
        interval: Door.asked ? 1000 : 250
        repeat: true
        running: root.awake && !authenticator.unlocked
        onTriggered: authenticator.startAuthenticating()
    }
    ScreenLocker.ActiveScreenMonitor {
        lockscreenState: ScreenLocker.LockscreenState
        window: root.Window.window
        onActiveChanged: if (!active) {
            root.awake = false;
        }
    }

    Connections {
        target: Door
        function onLeaving(): void {
            root.forceActiveFocus();
        }
    }

    Rectangle { // behind the wallpaper, if that is missing
        z: -2000
        anchors.fill: parent
        color: Look.ink.sky
    }
    Rectangle { // calms a picture the person chose; Hale's own sky needs none
        anchors.fill: parent
        visible: !root.plain
        color: Look.ink.sky
        opacity: root.awake ? 0.62 : 0.42
        Behavior on opacity { NumberAnimation { duration: Look.slow; easing.type: Easing.OutCubic } }
    }

    MouseArea {
        property bool moved: false // the first event only tells where the pointer is

        anchors.fill: parent
        hoverEnabled: true
        cursorShape: root.awake ? Qt.ArrowCursor : Qt.BlankCursor
        onPressed: root.wake()
        onPositionChanged: {
            if (moved) {
                root.wake();
            }
            moved = true;
        }
    }

    Item {
        id: page
        anchors.fill: parent

        Keys.onEscapePressed: {
            Door.forget();
            Keyboards.KWinVirtualKeyboard.active = false;
            root.awake = false;
        }
        Keys.onPressed: event => {
            root.wake();
            event.accepted = false;
        }

        Time {
            anchors.horizontalCenter: parent.horizontalCenter
            y: Math.round(parent.height * (root.roomy ? 0.235 : 0.2))
            size: root.roomy ? 128 : 92
            visible: config.alwaysShowClock && !(config.hideClockWhenIdle && !root.awake)
        }
        Line {
            anchors.horizontalCenter: parent.horizontalCenter
            y: Math.round(Math.min(parent.height * 5 / 6, parent.height - 168) - height)
            width: Math.min(root.roomy ? 560 : 460, parent.width - 48)
            ringSize: root.roomy ? 64 : 56
            awake: root.awake
            onWanted: root.wake()
        }
        Foot {
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            anchors.margins: root.width >= 1600 ? 40 : 28
            awake: root.awake
        }
        Loader {
            active: root.viewVisible
            source: "LockOsd.qml"
            anchors { horizontalCenter: parent.horizontalCenter; top: parent.top; topMargin: 48 }
        }

        NumberAnimation on opacity {
            from: 0
            to: 1
            duration: Look.slow
            easing.type: Easing.OutCubic
        }
    }
}
