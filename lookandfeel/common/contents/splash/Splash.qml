/*
    From the login to the desktop: the ring closes, and nothing else.

    ksplashqml sets `stage` from 1 to 6 as the session starts and ends with 6, so the ring is whole at 5.
    The gap closes where the ring of Hale opens, up and to the right.
*/
import QtQuick
import QtQuick.Shapes
import "tokens.js" as Tokens

Rectangle {
    id: root

    property int stage
    readonly property var ink: Application.styleHints.colorScheme === Qt.ColorScheme.Light ? Tokens.day : Tokens.night
    readonly property real size: Math.round(Math.min(width, height) * 0.0889) // 96 of 1080
    readonly property real stroke: size / 32
    property real gap: 300 * (1 - Math.min(1, stage / 5))

    color: ink.sky

    Behavior on gap {
        NumberAnimation { duration: Tokens.motion.slow; easing.type: Easing.OutCubic }
    }

    Shape {
        anchors.centerIn: parent
        width: root.size
        height: root.size
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: root.ink.ring
            strokeWidth: root.stroke
            fillColor: "transparent"
            capStyle: root.gap > 0.5 ? ShapePath.RoundCap : ShapePath.FlatCap
            PathAngleArc {
                centerX: root.size / 2
                centerY: root.size / 2
                radiusX: (root.size - root.stroke) / 2
                radiusY: radiusX
                startAngle: Tokens.ring.openAt + root.gap / 2
                sweepAngle: 360 - root.gap
            }
        }
        NumberAnimation on opacity {
            from: 0
            to: 1
            duration: Tokens.motion.normal
        }
    }
}
