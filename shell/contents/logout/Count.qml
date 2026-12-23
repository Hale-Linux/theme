// The time that is left before the requested thing happens, shared by the screens. Any key stops it.
pragma Singleton

import QtQuick

Item {
    id: count

    readonly property int whole: 30
    property int seconds: whole
    property alias running: timer.running
    property Item host // the screen that shows the words; the others are only darkened

    signal over()

    function stop(): void {
        timer.stop();
    }

    Timer {
        id: timer
        interval: 1000
        repeat: true
        onTriggered: {
            count.seconds -= 1;
            if (count.seconds <= 0) {
                stop();
                count.over();
            }
        }
    }
}
