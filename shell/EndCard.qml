import QtQuick

// The end of a game: a card over the board with the result, then Again, Back to the list, Look at the board.
// `result` is "win", "loss" or "draw"; "" hides the card. The drawn sign (check, cross, equal) and the word
// carry the result without colour. "Look at the board" hides the card until the result changes.
// `together` (a game on two tablets, S13): Again asks the other tablet for the next round (the other person
// starts), Another game ends the table for both and goes to the list. Rules stays in the bar. A tap beside
// the card in its first second is ignored (it was meant for the board).
// Records (helper/records.go): when the card comes, it tells the helper (app.ended), which counts the game once,
// reads against what it was played and answers (app.endInfo); the card waits for that answer (or 0.7 s), so it
// draws once. A win shows the rosette (Rosette.qml: one star per level of the tablet beaten), "New best" where
// a best fell, and "Try level N?" after a win below the top level. A loss shows kind plain words, no rosette.
// Two people on this tablet: one tap puts the round on tonight's sheet (TonightPage.qml).
// `extra` (optional): a Component the card shows under its text, as wide as the text, e.g. a game's rows
// of counts. Without it the card is as before.
Item {
    id: card
    property var app
    property string result: ""
    property string text: ""        // one line under the result word, e.g. the score
    property string winWord: "You win"
    property string lossWord: "You lose"
    property string drawWord: "Draw"
    property int facing: 0          // table games: the card turns to the winner's side (degrees)
    property bool together: false
    property bool againWaits: false // Again was sent and waits for the other player: the button rests grey
    property string otherName: ""   // the other person's name in a game on two tablets
    property Component extra: null  // the game's own lines under the text (a Column); null: none
    signal again
    property bool looked: false
    // The helper's reading of this end (message 106), and the short wait for it.
    readonly property var info: app.endInfo && app.endInfo.game === app.gameId && app.endInfo.result !== "" ? app.endInfo : null
    property bool waited: false
    readonly property string shown: info ? info.result : result // the helper reads a table's winner from the seats
    // "1 mistake", "3 mistakes": the best with its unit (the helper's units, helper/records.go).
    function amount(n, unit) {
        const one = { "moves": "move", "guesses": "guess", "misses": "miss", "turns": "turn", "points": "point",
                      "pegs left": "peg left", "mistakes": "mistake" }
        return n + " " + (n === 1 && one[unit] ? one[unit] : unit)
    }
    function report() {
        waited = false
        app.ended({ game: app.gameId, result: result, top: Levels.top, together: together,
            me: String(app.hall.name || ""), other: String(otherName || "") })
        waitTimer.restart()
    }
    Timer { id: waitTimer; interval: 700; onTriggered: card.waited = true }
    onResultChanged: { if (result === "") { looked = false; waited = false; waitTimer.stop() } else report() }
    Component.onCompleted: if (result !== "") report()
    readonly property int next: info && info.next > 0 ? info.next : 0
    readonly property var tonight: app.records.evenings && app.records.evenings.length > 0 ? app.records.evenings[0] : null
    readonly property string tally: !tonight || tonight.rounds.length === 0 ? ""
        : "Tonight: " + tonight.tally.map(x => x.name + " " + x.wins).join(", ") + (tonight.draws > 0 ? ", draws " + tonight.draws : "")
    readonly property var pair: [app.records.pair && app.records.pair[0] ? app.records.pair[0] : "Player 1",
        app.records.pair && app.records.pair[1] ? app.records.pair[1] : "Player 2"]
    readonly property string kind: shown === "loss" ? (info && info.vs ? "The tablet won this one. Good game: the next one may be yours."
        : "Good game. The next one may be yours.") : ""
    anchors.fill: parent
    z: 35
    // Together, Again asks the other tablet: the waiting card stands in while the question is open, and this
    // card comes back after a no, a take back or a question that ran out.
    readonly property bool asking: together && !!app.hall && ((!!app.hall.asked && app.hall.asked.game === app.gameId)
        || (app.hall.want !== "" && app.hall.want === app.gameId))
    property bool sent: false       // Again tapped, the question not shown yet: the card goes at once
    onAskingChanged: if (asking) sent = false
    Connections { target: card.app; function onNoticeTextChanged() { card.sent = false } } // the ask failed
    visible: result !== "" && (!!info || waited) && !looked && !app.busy && !asking && !sent
    // A tap meant for the board in the second the card came does not throw the card away (O11).
    property double cameAt: 0
    onVisibleChanged: if (visible) cameAt = Date.now()
    KeyHold { holder: card; on: card.visible } // a typed key changes nothing in the game behind the card

    // Below the bar only: a tap on "‹ Games", Rules or New reaches its button at once.
    MouseArea {
        anchors.fill: parent; anchors.topMargin: Math.round((Theme.touch + 40) * card.app.u)
        onClicked: if (Date.now() - card.cameAt >= 1000) card.looked = true
    }
    Rectangle {
        anchors.centerIn: parent
        rotation: card.facing
        width: Math.round(Math.min((card.facing % 180 === 0 ? parent.width : parent.height) - 80 * card.app.u, 1100 * card.app.u))
        height: Math.round(col.implicitHeight + 90 * card.app.u)
        color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
        radius: Math.round(18 * card.app.u); antialiasing: true
        MouseArea { anchors.fill: parent }
        Column {
            id: col
            x: Math.round(45 * card.app.u); y: Math.round(45 * card.app.u)
            width: parent.width - 2 * x
            spacing: Math.round(30 * card.app.u)
            Row {
                spacing: Math.round(28 * card.app.u)
                width: parent.width
                Rosette {
                    id: rosette
                    visible: card.shown === "win"
                    width: Math.round(200 * card.app.u); height: Math.round(240 * card.app.u)
                    stars: card.info && card.info.vs ? card.info.stars : 0
                }
                Rectangle {
                    visible: card.shown !== "win"
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(120 * card.app.u); height: width; antialiasing: true; radius: width / 2
                    color: card.shown === "loss" ? Theme.badFill : Theme.lastFill
                    border.width: Theme.outline; border.color: Theme.ink
                    Sign {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.5); height: width
                        kind: card.shown === "loss" ? "cross" : "equal"
                    }
                }
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.width - x
                    spacing: Math.round(12 * card.app.u)
                    Label {
                        width: parent.width; wrapMode: Text.Wrap
                        font.bold: true; font.pixelSize: Math.round(72 * card.app.u)
                        text: card.shown === "win" ? card.winWord : card.shown === "loss" ? card.lossWord : card.drawWord
                    }
                    // What the rosette's stars say, in words; or the new best.
                    Label {
                        width: parent.width; wrapMode: Text.Wrap
                        visible: text !== ""
                        font.bold: !!card.info && card.info.newBest
                        font.pixelSize: Math.round(Theme.big * card.app.u)
                        text: !card.info ? ""
                            : card.info.newBest ? "New best: " + card.amount(card.info.best, card.info.unit)
                            : card.shown === "win" && card.info.vs ? "Level " + Levels.label(card.info.level) + " beaten"
                            : card.info.best > 0 && card.shown === "win" ? "Best so far: " + card.amount(card.info.best, card.info.unit) : ""
                    }
                }
            }
            // The game's own lines (a ranking, the score), then the kind words after a loss.
            Label {
                width: parent.width; wrapMode: Text.Wrap; visible: card.text !== ""
                font.pixelSize: Math.round(Theme.big * card.app.u); text: card.text
            }
            Loader {
                width: parent.width; visible: card.extra !== null
                active: card.extra !== null; sourceComponent: card.extra
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap; visible: card.kind !== ""
                font.pixelSize: Math.round(Theme.big * card.app.u); text: card.kind
            }
            // Two people on this tablet: who won goes on tonight's sheet with one tap; the tally follows.
            Column {
                width: parent.width; spacing: Math.round(14 * card.app.u)
                visible: !!card.info && card.info.shared && card.info.noted === ""
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * card.app.u); text: "For tonight's sheet: who won?" }
                Flow {
                    width: parent.width; spacing: Math.round(14 * card.app.u)
                    Btn { u: card.app.u; quiet: true; text: card.pair[0]; onClicked: card.app.tonight({ do: "round", game: card.app.gameId, win: "a" }) }
                    Btn { u: card.app.u; quiet: true; text: card.pair[1]; onClicked: card.app.tonight({ do: "round", game: card.app.gameId, win: "b" }) }
                    Btn { u: card.app.u; quiet: true; text: "A draw"; onClicked: card.app.tonight({ do: "round", game: card.app.gameId, win: "draw" }) }
                    Btn { u: card.app.u; quiet: true; text: "Names …"; onClicked: card.app.askPair() }
                }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                visible: text !== ""
                font.pixelSize: Math.round(Theme.body * card.app.u)
                text: !card.info || (!card.together && !(card.info.shared && card.info.noted !== "")) ? "" : card.tally
            }
            Flow {
                width: parent.width
                spacing: Math.round(20 * card.app.u)
                Btn {
                    u: card.app.u; strong: true; visible: card.next > 0 && !card.together
                    text: "Try level " + card.next + (Levels.name(card.next) !== "" ? " · " + Levels.name(card.next) : "") + "?"
                    onClicked: { card.app.nextLevel = card.next; card.looked = true; card.again() }
                }
                Btn {
                    u: card.app.u; text: "Again"; strong: card.next === 0; enabled: !card.againWaits
                    onClicked: {
                        if (card.together) { card.sent = true; card.app.lobby({ do: "again", game: card.app.gameId }); return }
                        card.looked = true
                        card.again()
                    }
                }
                Btn { u: card.app.u; text: card.together ? "Another game" : "Back to the list"; onClicked: card.app.back() }
                Btn { u: card.app.u; text: "Look at the board"; quiet: true; onClicked: card.looked = true }
            }
        }
    }
}
