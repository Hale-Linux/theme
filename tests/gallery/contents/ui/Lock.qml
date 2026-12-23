// The parts of the lock and log out screens, in every state. The import is the installed package.
import QtQuick
import "file:///usr/share/plasma/shells/org.halelinux.desktop/contents/hale" as Hale

Rectangle {
    id: page
    implicitWidth: 900
    implicitHeight: 320
    color: Hale.Look.ink.sky

    Row {
        x: 40
        y: 40
        spacing: 56
        Hale.Ring {}
        Hale.Ring { phase: "working" }
        Hale.Ring { phase: "failed" }
        Hale.Ring { rest: 1 }
        Hale.Ring { rest: 0.63 }
        Hale.Ring { rest: 0.1 }
    }
    Hale.Horizon {
        x: 40
        y: 200
        width: 560
    }
    Hale.Block {
        x: 300
        y: 156
        text: "Kapat"
    }
    Hale.Word {
        x: 420
        y: 164
        text: "Yeniden başlat"
    }
    Hale.Word {
        x: 60
        y: 164
        text: "Vazgeç"
        focus: true
    }
    Hale.Key {
        x: 60
        y: 230
        text: "Caps Lock"
    }
    Hale.Key {
        x: 160
        y: 230
        text: "Esc"
    }
}
