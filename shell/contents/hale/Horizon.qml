// The line everything stands on: bright below the ring, fading towards its far end.
import QtQuick

Rectangle {
    id: line

    property color ink: Look.day ? Look.ink.text : Look.ink.ring

    function faint(alpha: real): color {
        return Qt.rgba(ink.r, ink.g, ink.b, alpha);
    }

    height: Look.line
    gradient: Gradient {
        orientation: Gradient.Horizontal
        GradientStop { position: 0; color: line.faint(0.92) }
        GradientStop { position: 0.34; color: line.faint(Look.day ? 0.42 : 0.30) }
        GradientStop { position: 1; color: line.faint(Look.day ? 0.24 : 0.13) }
    }
}
