import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PC3
import org.kde.plasma.extras as Extras

ColumnLayout {
    spacing: 12
    Extras.Heading {
        level: 2
        text: "Denetimler"
    }
    RowLayout {
        spacing: 12
        PC3.Button {
            text: "Yeniden başlat"
            icon.name: "system-reboot"
        }
        PC3.Button {
            text: "Basılı"
            checkable: true
            checked: true
        }
        PC3.Button {
            text: "Kapalı"
            enabled: false
        }
    }
    RowLayout {
        spacing: 12
        PC3.ToolButton {
            icon.name: "configure"
        }
        PC3.ToolButton {
            icon.name: "view-pin"
            checkable: true
            checked: true
        }
        PC3.ToolButton {
            text: "Kapat"
            icon.name: "window-close"
        }
        PC3.ComboBox {
            model: ["Türkçe (Q)", "İngilizce"]
        }
    }
    PC3.TextField {
        Layout.fillWidth: true
        text: "Işık ve ağırlık, şğıİ"
    }
    PC3.TextField {
        Layout.fillWidth: true
        placeholderText: "Parola"
        focus: true
        Component.onCompleted: forceActiveFocus()
    }
    Extras.SearchField {
        Layout.fillWidth: true
    }
    RowLayout {
        spacing: 16
        PC3.CheckBox {
            text: "Açık"
            checked: true
        }
        PC3.CheckBox {
            text: "Kapalı"
        }
        PC3.RadioButton {
            text: "Bu"
            checked: true
        }
        PC3.RadioButton {
            text: "Öteki"
        }
    }
    RowLayout {
        spacing: 16
        PC3.Switch {
            text: "Bluetooth"
            checked: true
        }
        PC3.Switch {
            text: "Uçak kipi"
        }
        PC3.Switch {
            enabled: false
            checked: true
        }
    }
    PC3.Slider {
        Layout.fillWidth: true
        from: 0
        to: 100
        value: 62
    }
    PC3.ProgressBar {
        Layout.fillWidth: true
        value: 0.4
    }
    PC3.ProgressBar {
        Layout.fillWidth: true
        indeterminate: true
    }
    RowLayout {
        spacing: 16
        PC3.BusyIndicator {
            running: true
        }
        PC3.BusyIndicator {
            running: true
            implicitWidth: 22
            implicitHeight: 22
        }
        PC3.BusyIndicator {
            running: true
            implicitWidth: 16
            implicitHeight: 16
        }
        PC3.SpinBox {
            value: 12
        }
    }
    PC3.TextArea {
        Layout.fillWidth: true
        Layout.preferredHeight: 70
        text: "Birden çok satır\nyazılan alan"
    }
    Item {
        Layout.fillHeight: true
    }
}
