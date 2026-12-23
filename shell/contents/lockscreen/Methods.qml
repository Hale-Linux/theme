// The ways to unlock that the administrator allowed: password, card, face… Shown if there is a choice.
import QtQuick
import org.kde.kscreenlocker as ScreenLocker
import "../hale"

Row {
    id: methods

    spacing: 16

    Repeater {
        id: list
        model: ScreenLocker.AuthenticatorModel

        Word {
            id: method

            required property int type
            required property bool expectingPrompt
            required property bool showPrompt
            required property bool functional
            required property string tooltip

            readonly property bool current: authenticator.authenticator === type

            function apply(): void {
                Door.secret = expectingPrompt;
                Door.showPrompt = showPrompt;
            }

            visible: list.count > 1
            enabled: functional
            text: tooltip
            size: 15
            ink: current ? Look.ink.text : Look.ink.accentText
            onFunctionalChanged: if (!functional) {
                Door.say(Look.say("Bu yöntem çalışmıyor, başka birini seç", "This way does not work, choose another one"), true);
            }
            onTriggered: {
                authenticator.authenticator = type;
                Door.forget();
                apply();
            }
            Component.onCompleted: if (current) {
                apply();
            }
        }
    }
}
