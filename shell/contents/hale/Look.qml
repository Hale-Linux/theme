/*
    Colours, times and language of the lock and log out screens.

    These screens stand between a person and the computer, so they use nothing but Qt, Plasma and the
    values in tokens.js, which tools/halegen writes from the design tokens.
*/
pragma Singleton

import QtQuick
import org.kde.kirigami as Kirigami
import "tokens.js" as Tokens

QtObject {
    readonly property bool day: Application.styleHints.colorScheme === Qt.ColorScheme.Light
    readonly property var ink: day ? Tokens.day : Tokens.night
    readonly property var type: Tokens.type
    readonly property var ring: Tokens.ring
    readonly property int line: Tokens.line.rest
    readonly property int heavy: Tokens.line.focus
    readonly property int radius: Tokens.radius

    // Nothing moves when the system asks for calm.
    readonly property bool still: Kirigami.Units.longDuration <= 1
    readonly property int quick: still ? 0 : Tokens.motion.quick
    readonly property int normal: still ? 0 : Tokens.motion.normal
    readonly property int slow: still ? 0 : Tokens.motion.slow

    readonly property bool turkish: String(Qt.locale().uiLanguages[0] ?? "").startsWith("tr")

    function say(turkishText: string, englishText: string): string {
        return turkish ? turkishText : englishText;
    }
}
