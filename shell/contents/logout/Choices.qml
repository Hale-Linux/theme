// The question, what will happen, and the line with the words.
import QtQuick
import "../hale"

FocusScope {
    id: page

    property bool halting: false
    property bool restarting: false
    property bool choosing: false
    property int others: 0
    readonly property bool leaving: !halting && !restarting && !choosing

    signal halt()
    signal restart()
    signal leave()
    signal sleep()
    signal hibernate()
    signal cancel()

    readonly property string title: {
        if (choosing) {
            return Look.say("Bilgisayar ne yapsın?", "What should the computer do?");
        }
        // A key has stopped the countdown: now it is a question.
        if (!Count.running && Count.seconds > 0) {
            return restarting ? Look.say("Bilgisayar yeniden başlasın mı?", "Restart the computer?")
                : leaving ? Look.say("Oturum kapansın mı?", "Log out?")
                : Look.say("Bilgisayar kapansın mı?", "Shut down the computer?");
        }
        return restarting ? Look.say("Bilgisayar yeniden başlıyor", "Restarting")
            : leaving ? Look.say("Oturum kapanıyor", "Logging out")
            : Look.say("Bilgisayar kapanıyor", "Shutting down");
    }

    readonly property string rest: Look.say("%1 saniye", Count.seconds === 1 ? "%1 second" : "%1 seconds").arg(Count.seconds)
    readonly property string soon: !Count.running ? ""
        : restarting ? Look.say("%1 sonra kendiliğinden yeniden başlar.", "It restarts by itself in %1.").arg(rest)
        : leaving ? Look.say("%1 sonra kendiliğinden kapanır.", "It closes by itself in %1.").arg(rest)
        : Look.say("%1 sonra kendiliğinden kapanır.", "It turns off by itself in %1.").arg(rest)

    // What is different this time, most important first.
    readonly property string warning: {
        if (others > 0 && !leaving) {
            return others === 1 ? Look.say("Başka biri de oturum açmış; kapatırsan kaydetmediklerini kaybedebilir.", "Someone else is logged in and may lose unsaved work.")
                                : Look.say("%1 kişi daha oturum açmış; kapatırsan kaydetmediklerini kaybedebilirler.", "%1 other people are logged in and may lose unsaved work.").arg(others);
        }
        if (halting || leaving) {
            return "";
        }
        if (softwareUpdatePending) {
            return Look.say("Yeniden başlarken güncellemeler kurulur.", "Updates are installed on the way.");
        }
        if (rebootToFirmwareSetup) {
            return Look.say("Yeniden başlayınca aygıt yazılımı ayarları açılır.", "After the restart the firmware settings open.");
        }
        if (rebootToBootLoaderMenu) {
            return Look.say("Yeniden başlayınca önyükleme menüsü açılır.", "After the restart the boot menu opens.");
        }
        if (rebootToBootLoaderEntry !== "") {
            return Look.say("Yeniden başlayınca %1 açılır.", "After the restart %1 starts.").arg(rebootToBootLoaderEntry);
        }
        return "";
    }

    focus: true
    Keys.onEscapePressed: page.cancel()
    Keys.onLeftPressed: move(LayoutMirroring.enabled ? 1 : -1)
    Keys.onRightPressed: move(LayoutMirroring.enabled ? -1 : 1)
    Keys.onPressed: event => {
        if (event.key !== Qt.Key_Return && event.key !== Qt.Key_Enter) {
            Count.stop();
        }
        event.accepted = false;
    }

    function move(step: int): void {
        Count.stop();
        const all = row.children.filter(item => item.visible && item.triggered);
        const now = all.findIndex(item => item.activeFocus);
        all[(now + step + all.length) % all.length].forceActiveFocus(Qt.TabFocusReason);
    }

    Item {
        id: group

        readonly property bool roomy: page.height >= 860

        anchors.horizontalCenter: parent.horizontalCenter
        width: Math.min(Math.max(560, row.x + row.width), page.width - 48)
        y: Math.round(Math.min(parent.height * 5 / 6, parent.height - 120))

        Text {
            id: title

            readonly property int size: group.roomy ? 44 : 32

            anchors { left: parent.left; bottom: detail.top; bottomMargin: 12 }
            text: page.title
            textFormat: Text.PlainText
            color: Look.ink.text
            font.family: Look.type.heading
            font.pixelSize: size
            font.weight: Font.DemiBold
            font.letterSpacing: size * Look.type.tracking
            Accessible.role: Accessible.Heading
            Accessible.name: text
        }
        Label {
            id: detail
            anchors { left: parent.left; right: parent.right; bottom: ring.top; bottomMargin: 40 }
            wrapMode: Text.WordWrap
            lineHeight: 1.3
            // One sentence per line, and room for both even without the seconds, so that nothing jumps.
            height: page.choosing || lineCount > 1 ? implicitHeight : 2 * implicitHeight
            text: [page.soon, page.warning || Look.say("Kaydetmediğin bir şey varsa programlar önce sorar.", "Programs with unsaved work ask first.")].filter(part => part).join("\n")
            size: 18
            color: Look.ink.text2
            Accessible.role: Accessible.StaticText
            Accessible.name: text
        }

        Horizon {
            anchors { left: ring.horizontalCenter; right: parent.right; bottom: parent.top }
        }
        Ring {
            id: ring
            anchors { left: parent.left; bottom: parent.top }
            size: 64
            rest: Count.running ? Count.seconds / Count.whole : -1

            Label {
                anchors.centerIn: parent
                visible: Count.running
                text: Count.seconds
                size: 22
                font.weight: Font.Medium
            }
        }
        Row {
            id: row
            anchors.bottom: parent.top
            x: ring.width + 28
            spacing: 32

            Block {
                anchors { bottom: parent.bottom; bottomMargin: Look.line }
                visible: maysd && (page.halting || page.choosing)
                focus: visible
                text: Look.say("Kapat", "Shut down")
                onTriggered: page.halt()
            }
            Block {
                anchors { bottom: parent.bottom; bottomMargin: Look.line }
                visible: maysd && page.restarting
                focus: visible
                text: Look.say("Yeniden başlat", "Restart")
                onTriggered: page.restart()
            }
            Block {
                anchors { bottom: parent.bottom; bottomMargin: Look.line }
                visible: canLogout && page.leaving
                focus: visible
                text: Look.say("Oturumu kapat", "Log out")
                onTriggered: page.leave()
            }
            Word {
                visible: maysd && page.choosing
                standing: true
                text: Look.say("Yeniden başlat", "Restart")
                onTriggered: page.restart()
            }
            Word {
                visible: page.choosing && spdMethods.SuspendState
                standing: true
                text: Look.say("Uyut", "Sleep")
                onTriggered: page.sleep()
            }
            Word {
                visible: page.choosing && spdMethods.HibernateState
                standing: true
                text: Look.say("Hazırda beklet", "Hibernate")
                onTriggered: page.hibernate()
            }
            Word {
                visible: page.choosing && canLogout
                standing: true
                text: Look.say("Oturumu kapat", "Log out")
                onTriggered: page.leave()
            }
            Word {
                standing: true
                focus: !maysd && !page.leaving
                text: Look.say("Vazgeç", "Cancel")
                onTriggered: page.cancel()
            }
        }
    }
}
