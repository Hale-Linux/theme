import QtQuick
import QtQuick.Layouts
import org.kde.ksvg as KSvg
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PC3
import org.kde.plasma.extras as Extras

ColumnLayout {
    spacing: 48
    Repeater {
        model: ["dialogs/background", "widgets/tooltip", "widgets/background", "widgets/translucentbackground"]
        KSvg.FrameSvgItem {
            id: sheet
            required property string modelData
            Layout.fillWidth: true
            Layout.margins: 24
            Layout.preferredHeight: 96
            imagePath: modelData
            KSvg.FrameSvgItem {
                z: -1
                anchors.fill: parent
                anchors.leftMargin: -margins.left
                anchors.topMargin: -margins.top
                anchors.rightMargin: -margins.right
                anchors.bottomMargin: -margins.bottom
                imagePath: sheet.modelData
                prefix: "shadow"
            }
            KSvg.FrameSvgItem {
                anchors {
                    left: parent.left
                    right: parent.right
                    top: parent.top
                }
                height: 36
                imagePath: "widgets/plasmoidheading"
                prefix: "header"
                PC3.Label {
                    anchors.centerIn: parent
                    text: sheet.modelData
                }
            }
        }
    }
}
