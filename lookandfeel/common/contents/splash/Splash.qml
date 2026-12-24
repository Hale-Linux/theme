/*
    From the login to the desktop. The login screen ends with the sign of Hale standing still on an even ground, and this
    is the same picture: nothing moves or jumps until the desktop is there.

    It has only rectangles and no motion, so that it is there quickly; before it the window manager shows black. Which
    mood it is stands in the package (mood.js): KDE has chosen the package before the first picture, and may not know the
    colours yet.
*/
import QtQuick
import "tokens.js" as Tokens
import "mood.js" as Mood

Rectangle {
    id: root

    // ksplashqml counts here how far the session is.
    property int stage
    readonly property bool day: Mood.name === "day"
    readonly property var ink: day ? Tokens.day : Tokens.night

    // Size and place as in Place::sign of hale-greeter in the repository ui. The sign is drawn in a square of 64: the ring
    // is 46 wide with a line of 5, the line below 62 long and 5 thick.
    readonly property real size: height < 880 ? 97 : height < 1330 ? 121 : height < 1700 ? 169 : 241
    readonly property real ground: Math.floor(height * 0.47) + Math.floor(size / 2) + 1
    readonly property real unit: size / 46

    color: ink.sky

    Rectangle {
        x: Math.floor((root.width - width) / 2)
        y: root.ground
        width: Math.round(62 * root.unit)
        height: Math.round(5 * root.unit)
        color: root.ink.text
    }

    Rectangle {
        x: Math.round((root.width - width) / 2)
        y: root.ground - height
        width: root.size
        height: root.size
        radius: root.size / 2
        antialiasing: true
        color: "transparent"
        border.width: 5 * root.unit
        border.pixelAligned: false
        border.color: root.day ? root.ink.accent : root.ink.bronze
    }
}
