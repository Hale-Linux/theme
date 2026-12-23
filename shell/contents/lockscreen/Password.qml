// The password on the line. Always has the focus, so that the first key already counts.
import QtQuick
import "../hale"

Item {
    id: field

    property bool shown: false
    signal wanted()

    implicitHeight: 40

    function takeFocus(): void {
        input.forceActiveFocus();
    }

    Label {
        anchors { left: parent.left; leftMargin: 5; baseline: input.baseline }
        visible: input.text === "" && input.preeditText === ""
        text: Door.checking ? Look.say("Çalışıyor", "Working") : Door.question
        size: 18
        color: Look.ink.text3
    }
    TextInput {
        id: input
        anchors { left: parent.left; right: eye.visible ? eye.left : parent.right; rightMargin: 12; bottom: parent.bottom; bottomMargin: 10 }
        focus: true
        clip: true
        color: Look.ink.text
        selectionColor: Look.ink.selection
        selectedTextColor: Look.ink.text
        font.family: Look.type.text
        font.pixelSize: hidden ? 26 : 18
        font.letterSpacing: hidden ? 3 : 0
        verticalAlignment: TextInput.AlignBottom
        activeFocusOnPress: true
        cursorVisible: activeFocus && field.opacity > 0
        maximumLength: 512

        readonly property bool hidden: echoMode === TextInput.Password && text !== ""
        echoMode: Door.plain || field.shown ? TextInput.Normal : TextInput.Password
        passwordCharacter: "•"
        passwordMaskDelay: 0
        inputMethodHints: Qt.ImhNoAutoUppercase | Qt.ImhNoPredictiveText | Qt.ImhSensitiveData | (Door.plain ? Qt.ImhNone : Qt.ImhHiddenText)

        Accessible.role: Accessible.EditableText
        Accessible.name: Door.question
        Accessible.passwordEdit: !Door.plain

        Component.onCompleted: text = Door.typed
        onTextEdited: {
            Door.typed = text;
            field.wanted();
        }
        onAccepted: {
            // The first press of Enter on a sleeping screen only wakes it.
            if (field.opacity > 0) {
                field.shown = false;
                Door.answer();
            }
            field.wanted();
        }

        Connections {
            target: Door
            function onTypedChanged(): void {
                if (input.text !== Door.typed) {
                    input.text = Door.typed;
                }
            }
            function onCleared(): void {
                field.shown = false;
                input.text = "";
                input.forceActiveFocus();
            }
        }

        cursorDelegate: Item { // the field gives it the height of the font; the dots need a large one
            width: 2
            visible: input.cursorVisible
            Rectangle {
                anchors.verticalCenter: parent.verticalCenter
                width: 2
                height: 22
                color: Look.ink.accent
            }
        }
    }
    Word {
        id: eye
        anchors { right: parent.right; baseline: input.baseline }
        visible: Door.typed !== "" && !Door.plain
        text: field.shown ? Look.say("Gizle", "Hide") : Look.say("Göster", "Show")
        size: 14
        activeFocusOnTab: false
        onTriggered: {
            field.shown = !field.shown;
            input.forceActiveFocus();
        }
    }
}
