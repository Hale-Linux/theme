// The time, large, and the day below it.
import QtQuick
import org.kde.plasma.clock as PlasmaClock
import "../hale"

Column {
    id: time

    property int size: 128
    readonly property string hour: Qt.formatTime(clock.dateTime, Qt.locale(), Locale.ShortFormat)

    // Without "am" and "pm", as on other large clocks: the window tells morning from evening.
    function bare(full: string): string {
        const mark = [Qt.locale().amText, Qt.locale().pmText].find(text => text !== "" && full.includes(text));
        return mark === undefined ? full : full.replace(mark, "").trim();
    }

    PlasmaClock.Clock {
        id: clock
    }

    Text {
        anchors.horizontalCenter: parent.horizontalCenter
        text: time.bare(time.hour)
        textFormat: Text.PlainText
        color: Look.ink.text
        font.family: Look.type.heading
        font.pixelSize: time.size
        font.weight: Font.Medium
        font.letterSpacing: time.size * Look.type.tracking
        lineHeight: 1
        renderType: Text.NativeRendering // sharper than distance fields at this size
        Accessible.role: Accessible.StaticText
        Accessible.name: time.hour
    }
    Text {
        anchors.horizontalCenter: parent.horizontalCenter
        // The year is left out where the order of the words is known.
        text: {
            const name = Qt.locale().name;
            const form = name.startsWith("tr") ? "d MMMM dddd" : name === "en_US" ? "dddd, MMMM d" : name.startsWith("en") ? "dddd, d MMMM" : "";
            return form === "" ? Qt.formatDate(clock.dateTime, Qt.locale(), Locale.LongFormat) : clock.dateTime.toLocaleDateString(Qt.locale(), form);
        }
        textFormat: Text.PlainText
        color: Look.ink.text2
        font.family: Look.type.heading
        font.pixelSize: time.size >= 128 ? 26 : 22
        font.weight: Font.Medium
        Accessible.role: Accessible.StaticText
        Accessible.name: text
    }
}
