/*
    The ring. Thin and closed at rest, partly heavy and turning while something is going on, broken
    after a failure. With `rest` between 0 and 1 the heavy part shows what is left of a time instead.
*/
import QtQuick
import QtQuick.Shapes
import "ring.js" as Path

Item {
    id: ring

    property string phase: "idle" // idle, working or failed
    property real rest: -1
    property real size: 64
    property real stroke: 3
    property color ink: Look.ink.ring

    readonly property bool turning: phase === "working" && visible && !Look.still

    implicitWidth: size
    implicitHeight: size

    Shape {
        anchors.fill: parent
        preferredRendererType: Shape.CurveRenderer
        ShapePath {
            strokeColor: ring.phase === "failed" ? Look.ink.red : ring.ink
            strokeWidth: ring.stroke
            fillColor: "transparent"
            capStyle: ShapePath.FlatCap
            PathSvg {
                path: ring.phase === "failed" ? Path.broken(ring.size, ring.stroke) : Path.closed(ring.size, ring.stroke)
            }
        }
        opacity: ring.rest >= 0 ? 0.4 : 1
    }
    Shape {
        id: weight
        anchors.fill: parent
        visible: ring.phase === "working"
        preferredRendererType: Shape.CurveRenderer
        ShapePath {
            strokeWidth: -1
            fillColor: ring.ink
            PathSvg { path: Path.heavy(ring.size, ring.stroke) }
        }
    }
    Shape {
        anchors.fill: parent
        visible: ring.rest > 0
        preferredRendererType: Shape.CurveRenderer
        ShapePath {
            strokeWidth: -1
            fillColor: ring.ink
            PathSvg { path: Path.part(ring.size, ring.stroke * 2, Math.min(0.9999, ring.rest)) }
        }
    }

    // Thirty steps a second look smooth and cost half of a full animation.
    Timer {
        interval: 33
        repeat: true
        running: ring.turning
        triggeredOnStart: true
        onTriggered: weight.rotation = Date.now() % (Look.ring.turnSeconds * 1000) / (Look.ring.turnSeconds * 1000) * 360
        onRunningChanged: if (!running) {
            weight.rotation = 0;
        }
    }
}
