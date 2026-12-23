/*
    Shut down, restart, sleep, log out: words standing on the line, the usual one filled.

    Loaded by ksmserver-logout-greeter 6.8.4 (logout-greeter/shutdowndlg.cpp), once per screen in one
    engine. It sets `sdtype`, `ShutdownType`, `maysd`, `canLogout`, `spdMethods`, `softwareUpdatePending`
    and the `rebootTo…` properties, and connects the signals below by name.
*/
pragma ComponentBehavior: Bound

import QtQuick
import org.kde.plasma.private.sessions
import "../hale"

Item {
    id: root

    signal logoutRequested()
    signal haltRequested()
    signal haltUpdateRequested()
    signal suspendRequested(int spdMethod)
    signal rebootRequested()
    signal rebootRequested2(int opt)
    signal rebootUpdateRequested()
    signal cancelRequested()
    signal lockScreenRequested()
    signal cancelSoftwareUpdateRequested()

    readonly property bool halting: sdtype === ShutdownType.ShutdownTypeHalt
    readonly property bool restarting: sdtype === ShutdownType.ShutdownTypeReboot
    readonly property bool choosing: sdtype === ShutdownType.ShutdownTypeDefault
    readonly property bool leaving: !halting && !restarting && !choosing
    readonly property bool here: Count.host === root

    function halt(): void {
        softwareUpdatePending ? haltUpdateRequested() : haltRequested();
    }
    function restart(): void {
        softwareUpdatePending ? rebootUpdateRequested() : rebootRequested();
    }
    function act(): void {
        if (root.restarting) {
            restart();
        } else if (root.leaving) {
            logoutRequested();
        } else {
            halt();
        }
    }

    implicitWidth: 1280
    implicitHeight: 720
    LayoutMirroring.enabled: Application.layoutDirection === Qt.RightToLeft
    LayoutMirroring.childrenInherit: true

    Component.onCompleted: {
        if (!Count.host) {
            Count.host = root;
            Count.running = !root.choosing;
        }
    }
    Component.onDestruction: if (root.here) {
        Count.host = null;
    }

    HoverHandler {
        onHoveredChanged: if (hovered && !root.here) {
            Count.host = root;
            root.Window.window?.requestActivate();
        }
    }
    Connections {
        target: Count
        enabled: root.here
        function onOver(): void {
            root.act();
        }
    }

    Rectangle {
        anchors.fill: parent
        color: Look.ink.sky
        opacity: 0.97
    }
    MouseArea {
        anchors.fill: parent
        onClicked: root.cancelRequested()
    }

    Loader {
        id: words
        anchors.fill: parent
        active: root.here
        focus: true
        sourceComponent: Choices {
            halting: root.halting
            restarting: root.restarting
            choosing: root.choosing
            others: sessions.count
            onHalt: root.halt()
            onRestart: root.restart()
            onLeave: root.logoutRequested()
            onSleep: root.suspendRequested(2)
            onHibernate: root.suspendRequested(4)
            onCancel: root.cancelRequested()
        }
    }
    SessionsModel {
        id: sessions
        includeUnusedSessions: false
        includeOwnSession: false
    }

    NumberAnimation on opacity {
        from: 0
        to: 1
        duration: Look.normal
        easing.type: Easing.OutCubic
    }
}
