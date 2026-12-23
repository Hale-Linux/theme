// Every control of the Plasma style in one window: plasmawindowed org.halelinux.gallery
import QtQuick
import QtQuick.Layouts
import org.kde.ksvg as KSvg
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PC3
import org.kde.plasma.extras as Extras
import org.kde.plasma.plasmoid

PlasmoidItem {
    preferredRepresentation: fullRepresentation
    fullRepresentation: Rectangle {
        Layout.minimumWidth: 1300
        Layout.minimumHeight: 760
        color: Kirigami.Theme.backgroundColor
        RowLayout {
            anchors.fill: parent
            anchors.margins: 24
            spacing: 32
            Controls {
                Layout.preferredWidth: 380
                Layout.maximumWidth: 380
                Layout.fillHeight: true
            }
            Rows {
                Layout.preferredWidth: 380
                Layout.maximumWidth: 380
                Layout.fillHeight: true
            }
            ColumnLayout {
                Layout.fillWidth: true
                Layout.fillHeight: true
                Frames {
                    Layout.fillWidth: true
                }
                Lock {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    clip: true
                }
            }
        }
    }
}
