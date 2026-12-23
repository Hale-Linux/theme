// Running text. Figures have equal widths; markup is never interpreted.
import QtQuick

Text {
    property int size: 16

    color: Look.ink.text
    textFormat: Text.PlainText
    font.family: Look.type.text
    font.pixelSize: size
    font.features: ({ "tnum": 1 })
}
