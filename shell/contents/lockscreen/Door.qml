/*
    What happens at the door: one conversation with the greeter for all screens, which share what is
    typed. Written against kscreenlocker 6.8.4 (greeter/pamauthenticators.h).

    `authenticator` and `kscreenlocker_userName` are set by the greeter. PAM asks, the person answers,
    and after a wrong answer PAM waits before it asks again. Whatever is typed in the meantime is kept
    and sent with the next question.
*/
pragma Singleton

import QtQuick
import org.kde.kscreenlocker as ScreenLocker
import org.kde.plasma.private.sessions
import "../hale"

Item {
    id: door

    property string typed        // the password so far, on every screen
    property string held         // submitted before PAM was ready to hear it
    property bool asked: false   // PAM waits for an answer
    property bool checking: false
    property bool failed: false  // the ring is broken for a moment
    property bool told: false    // the person knows about this failure already
    property string message      // below the line; `bad` if it reports a failure
    property bool bad: false
    property bool open: false    // nothing to type: a press is enough

    // Set by the list of methods, see Methods.qml.
    property bool secret: true
    property bool showPrompt: false

    readonly property string phase: checking ? "working" : failed ? "failed" : "idle"
    readonly property string question: authenticator.prompt || (showPrompt && authenticator.promptForSecret)
        || Look.say("Parola", "Password")
    readonly property bool plain: authenticator.prompt !== "" && authenticator.promptForSecret === ""

    signal cleared()
    signal leaving()

    function answer(): void {
        if (door.open) {
            leave();
            return;
        }
        if (door.typed === "" && !door.plain) {
            return;
        }
        door.checking = true;
        door.failed = false;
        say("", false);
        if (door.asked) {
            door.asked = false;
            authenticator.respond(door.typed);
        } else {
            door.held = door.typed;
        }
        door.clear();
    }

    // Qt can crash when it ends while a text field has the focus (QTBUG-55460).
    function leave(): void {
        door.leaving();
        Qt.quit();
    }

    function clear(): void {
        door.typed = "";
        door.cleared();
    }

    function forget(): void {
        door.held = "";
        door.checking = false;
        door.failed = false;
        clear();
        say("", false);
    }

    function say(text: string, bad: bool): void {
        door.message = text;
        door.bad = bad;
        if (text !== "") {
            quiet.restart();
        }
    }

    function refuse(): void {
        door.checking = false;
        door.failed = true;
        mend.restart();
        say(Look.say("Parola doğru değil", "Wrong password"), true);
    }

    // The greeter tells about its question before it can take the answer, so what was kept is sent a moment later.
    function asks(): void {
        door.asked = true;
        Qt.callLater(door.sendHeld);
    }

    function sendHeld(): void {
        if (door.asked && door.held !== "") {
            const held = door.held;
            door.held = "";
            door.asked = false;
            authenticator.respond(held);
        }
    }

    Connections {
        target: authenticator

        // Known at once; `failed` follows when PAM has waited. A kind other than 0 is a reader.
        function onLoginFailedDelayStarted(kind): void {
            if (Number(kind) === 0) {
                door.told = true;
                door.refuse();
            }
        }
        function onFailed(kind): void {
            if (Number(kind) !== 0) {
                return;
            }
            door.asked = false;
            if (!door.told) {
                door.refuse();
            }
            door.told = false;
            authenticator.startAuthenticating();
        }
        // The conversation is over, also when a dozing screen or another method ended it. The greeter drops its
        // question without a word, so an answer given now has to wait for the next one.
        function onStateChanged(): void {
            if (authenticator.state === ScreenLocker.Authenticators.Idle) {
                door.asked = false;
            }
        }
        function onSucceeded(): void {
            authenticator.stopAuthenticating();
            if (authenticator.hadPrompt || !door.secret) {
                door.leave();
            } else {
                door.checking = false;
                door.open = true;
            }
        }
        function onPromptChanged(): void {
            if (authenticator.prompt !== "") {
                door.asks();
            }
        }
        function onPromptForSecretChanged(): void {
            if (authenticator.promptForSecret !== "") {
                door.asks();
            }
        }
        function onInfoMessageChanged(): void {
            if (authenticator.infoMessage !== "") {
                door.say(authenticator.infoMessage, false);
            }
        }
        function onErrorMessageChanged(): void {
            if (authenticator.errorMessage !== "") {
                door.say(authenticator.errorMessage, true);
            }
        }
        function onNoninteractiveError(kind, method): void {
            door.say(method?.errorMessage || Look.say("Tanınmadı, yeniden dene", "Not recognised, try again"), true);
        }
    }

    // Nothing that was typed survives a sleep.
    SessionManagement {
        onAboutToSuspend: door.forget()
    }

    Timer { // nobody answers: a ring that never stops turning would be worse than typing again
        interval: 12000
        running: door.checking
        onTriggered: {
            authenticator.stopAuthenticating();
            door.forget();
            door.say(Look.say("Olmadı, bir daha dene", "That did not work, try again"), true);
        }
    }
    Timer {
        id: mend
        interval: 1400
        onTriggered: door.failed = false
    }
    Timer {
        id: quiet
        interval: 6000
        onTriggered: door.say("", false)
    }

    readonly property bool finger: authenticator.authenticatorTypes & ScreenLocker.Authenticator.Fingerprint
    readonly property bool card: authenticator.authenticatorTypes & ScreenLocker.Authenticator.Smartcard
}
