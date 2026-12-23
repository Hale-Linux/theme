// The windows on their line, as large as the screen allows, scrolled so that the chosen one is seen.
import QtQuick
import org.kde.kirigami as Kirigami

FocusScope {
    id: page

    required property var box // the KWin.TabBoxSwitcher
    readonly property rect screen: box.screenGeometry
    readonly property int tall: Math.round(Math.min(screen.height * 0.17, screen.width * 0.11))
    readonly property int gap: 20
    readonly property int current: box.currentIndex

    function move(step: int): void {
        if (list.count > 0) {
            box.currentIndex = (current + step + list.count) % list.count;
        }
    }

    // Keeps the chosen window inside the sheet, with a piece of its neighbour.
    function reveal(): void {
        const item = list.itemAt(current);
        if (item) {
            const from = item.x - 60, to = item.x + item.width + 60 - view.width;
            view.contentX = Math.max(0, Math.min(view.contentWidth - view.width, Math.max(to, Math.min(from, view.contentX))));
        }
    }

    width: Math.min(Math.max(row.width, empty.visible ? empty.implicitWidth : 0), Math.round(screen.width * 0.9)) + 28
    height: row.height + 26
    focus: true
    Kirigami.Theme.inherit: false
    Kirigami.Theme.colorSet: Kirigami.Theme.Window

    onCurrentChanged: reveal()
    onWidthChanged: reveal()
    Keys.onLeftPressed: move(-1)
    Keys.onRightPressed: move(1)
    Keys.onUpPressed: move(-1)
    Keys.onDownPressed: move(1)

    Flickable {
        id: view

        anchors { fill: parent; margins: 14; bottomMargin: 12 }
        contentWidth: row.width
        interactive: contentWidth > width
        clip: interactive

        Row {
            id: row

            spacing: page.gap
            height: page.tall + 12 + caption.height

            Repeater {
                id: list
                model: page.box.model
                onItemAdded: page.reveal()

                WindowOnLine {
                    tall: page.tall
                    chosen: index === page.current
                    onActivated: page.box.model.activate(index)
                    onClosed: page.box.model.close(index)
                }
            }
        }
        Rectangle { // the line: thin below all of them
            z: -1
            y: page.tall - 1
            width: Math.max(row.width, view.width)
            height: 2
            color: Kirigami.Theme.textColor
            opacity: 0.24
        }
        Kirigami.Icon { // the captions are as high as this
            id: caption
            visible: false
            height: Kirigami.Units.iconSizes.smallMedium
        }
    }
    Text {
        id: empty
        anchors.centerIn: parent
        visible: list.count === 0
        text: i18ndc("kwin", "@info:placeholder no entries in the task switcher", "No open windows")
        textFormat: Text.PlainText
        font: Kirigami.Theme.defaultFont
        color: Kirigami.Theme.disabledTextColor
    }
}
