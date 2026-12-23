import QtQuick
import QtQuick.Layouts
import org.kde.ksvg as KSvg
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PC3
import org.kde.plasma.extras as Extras

ColumnLayout {
    spacing: 12
    PC3.TabBar {
        Layout.fillWidth: true
        PC3.TabButton {
            text: "Aygıtlar"
        }
        PC3.TabButton {
            text: "Uygulamalar"
        }
    }
    PC3.ScrollView {
        Layout.fillWidth: true
        Layout.preferredHeight: 190
        PC3.ScrollBar.vertical.policy: PC3.ScrollBar.AlwaysOn
        ListView {
            id: list
            model: ["Ev ağı", "Kütüphane", "İşyeri", "Şömine Kafe", "Telefon", "Misafir", "Yazıcı", "Garaj"]
            currentIndex: 1
            clip: true
            highlight: Extras.Highlight {}
            highlightMoveDuration: 0
            delegate: PC3.ItemDelegate {
                required property string modelData
                required property int index
                width: list.width
                text: modelData
                icon.name: "network-wireless"
                highlighted: ListView.isCurrentItem
            }
        }
    }
    Repeater {
        model: ["normal", "hover", "selected", "selected+hover"]
        KSvg.FrameSvgItem {
            required property string modelData
            Layout.fillWidth: true
            Layout.preferredHeight: 30
            imagePath: "widgets/viewitem"
            prefix: modelData
            PC3.Label {
                anchors.centerIn: parent
                text: parent.modelData
            }
        }
    }
    RowLayout {
        Repeater {
            model: ["normal", "hover", "focus", "attention", "minimized"]
            KSvg.FrameSvgItem {
                required property string modelData
                Layout.preferredWidth: 60
                Layout.preferredHeight: 40
                imagePath: "widgets/tasks"
                prefix: modelData
                PC3.Label {
                    anchors.centerIn: parent
                    font: Kirigami.Theme.smallFont
                    text: parent.modelData
                }
            }
        }
    }
    RowLayout {
        Repeater {
            model: ["normal", "hover", "active"]
            KSvg.FrameSvgItem {
                required property string modelData
                Layout.preferredWidth: 48
                Layout.preferredHeight: 28
                imagePath: "widgets/pager"
                prefix: modelData
            }
        }
        Repeater {
            model: ["up-arrow", "down-arrow", "left-arrow", "right-arrow"]
            KSvg.SvgItem {
                required property string modelData
                Layout.preferredWidth: 16
                Layout.preferredHeight: 16
                imagePath: "widgets/arrows"
                elementId: modelData
            }
        }
    }
    Extras.PlaceholderMessage {
        Layout.fillWidth: true
        iconName: "network-wireless-disconnected"
        text: "Ağ bulunamadı"
        explanation: "Kablosuz ağ kapalı."
    }
    Item {
        Layout.fillHeight: true
    }
}
