/*
    From the login to the desktop. The login screen leaves a thin ring that stands on the horizon; here they become
    the sign of Hale, in the same place: the ring gets its weight and the horizon draws in to the line below it. The
    last piece of the ring closes as the session starts.

    ksplashqml sets `stage` from 1 to 6 and ends with 6, so the ring is whole at 5. Which mood it is stands in the
    package (mood.js): KDE has chosen the package before the first picture, and may not know the colours yet.
*/
import QtQuick
import QtQuick.Shapes
import "tokens.js" as Tokens
import "mood.js" as Mood

Rectangle {
    id: root

    property int stage
    readonly property bool day: Mood.name === "day"
    readonly property var ink: day ? Tokens.day : Tokens.night

    // The size and place of the ring of the login screen, see hale-greeter in the repository ui.
    readonly property real size: height < 880 ? 97 : height < 1330 ? 121 : height < 1700 ? 169 : 241
    readonly property real ground: Math.floor(height * 0.47) + Math.floor(size / 2) + 1

    // The sign is drawn in a square of 64: the ring is 46 wide with a line of 5, the line below 62 long and 5 thick.
    readonly property real unit: size / 46
    // From what the login screen shows (0) to the sign (1).
    property real sign: 0
    readonly property real stroke: 1.5 + (5 * unit - 1.5) * sign
    property real gap: 250 * (1 - Math.min(1, stage / 5))

    color: ink.sky

    Behavior on gap {
        NumberAnimation { duration: Tokens.motion.slow; easing.type: Easing.OutCubic }
    }
    Behavior on sign {
        NumberAnimation { duration: Tokens.motion.slow * 2; easing.type: Easing.InOutCubic }
    }
    Component.onCompleted: sign = 1

    Rectangle {
        anchors.horizontalCenter: parent.horizontalCenter
        y: root.ground
        width: Math.round(root.width + (62 * root.unit - root.width) * root.sign)
        height: Math.max(1, Math.round(5 * root.unit * root.sign))
        color: root.ink.text
        opacity: 0.35 + 0.65 * root.sign
    }

    Shape {
        x: Math.round((root.width - root.size) / 2)
        y: root.ground - root.size
        width: root.size
        height: root.size
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: root.day ? root.ink.accent : root.ink.bronze
            strokeWidth: root.stroke
            fillColor: "transparent"
            capStyle: ShapePath.FlatCap
            PathAngleArc {
                centerX: root.size / 2
                centerY: root.size / 2
                radiusX: (root.size - root.stroke) / 2
                radiusY: radiusX
                startAngle: Tokens.ring.openAt + root.gap / 2
                sweepAngle: 360 - root.gap
            }
        }
    }
}
