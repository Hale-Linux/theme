// What plays, on one quiet line, with the three signs everybody knows.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Shapes
import org.kde.plasma.private.mpris as Mpris
import "../hale"

Item {
    id: playing

    implicitWidth: list.count > 0 ? list.itemAt(0)?.implicitWidth ?? 0 : 0
    implicitHeight: 28

    component Sign: MouseArea {
        id: sign

        required property string path
        property string name

        width: 32
        height: 28
        opacity: enabled ? 1 : 0.35
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        activeFocusOnTab: visible && enabled
        Accessible.role: Accessible.Button
        Accessible.name: name
        Accessible.onPressAction: clicked(null)
        Keys.onReturnPressed: clicked(null)
        Keys.onSpacePressed: clicked(null)

        Shape {
            anchors.centerIn: parent
            width: 16
            height: 16
            preferredRendererType: Shape.CurveRenderer
            ShapePath {
                strokeWidth: -1
                fillColor: sign.containsMouse || sign.activeFocus ? Look.ink.text : Look.ink.accentText
                PathSvg { path: sign.path }
            }
        }
    }

    Repeater {
        id: list

        model: Mpris.MultiplexerModel {}

        Row {
            id: player

            required property var model
            readonly property var control: model.container

            spacing: 4
            anchors.centerIn: parent
            visible: model.playbackStatus > Mpris.PlaybackStatus.Stopped

            Label {
                anchors.verticalCenter: parent.verticalCenter
                width: Math.min(implicitWidth, 360)
                elide: Text.ElideRight
                rightPadding: 12
                size: 15
                color: Look.ink.text2
                text: [player.model.track, player.model.artist || player.model.identity].filter(part => part).join(", ")
            }
            Sign {
                visible: player.model.canGoPrevious || player.model.canGoNext
                enabled: player.model.canGoPrevious
                name: Look.say("Önceki", "Previous")
                path: "M2 2.5h1.8v11H2z M14 2.5v11L5 8z"
                onClicked: player.control.Previous()
            }
            Sign {
                readonly property bool on: player.model.playbackStatus === Mpris.PlaybackStatus.Playing
                enabled: player.model.canControl
                name: on ? Look.say("Duraklat", "Pause") : Look.say("Sürdür", "Play")
                path: on ? "M3.5 2h3v12h-3z M9.5 2h3v12h-3z" : "M4 1.8v12.4L14 8z"
                onClicked: player.control.PlayPause()
            }
            Sign {
                visible: player.model.canGoPrevious || player.model.canGoNext
                enabled: player.model.canGoNext
                name: Look.say("Sonraki", "Next")
                path: "M14 2.5h-1.8v11H14z M2 2.5v11L11 8z"
                onClicked: player.control.Next()
            }
        }
    }
}
