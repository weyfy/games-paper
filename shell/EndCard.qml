import QtQuick

// The end of a game: a card over the board with the result, then Again, Back to the list, Look at the board.
// `result` is "win", "loss" or "draw"; "" hides the card. The drawn sign (check, cross, equal) and the word
// carry the result without colour. "Look at the board" hides the card until the result changes.
// `together` (a game on two tablets, S13): Again asks the other tablet for the next round (the other person
// starts), Another game ends the table for both and goes to the list. Rules stays in the bar. A tap beside
// the card in its first second is ignored (it was meant for the board).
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
    signal again
    property bool looked: false
    onResultChanged: if (result === "") looked = false
    anchors.fill: parent
    z: 35
    // Together, Again asks the other tablet: the waiting card stands in while the question is open, and this
    // card comes back after a no, a take back or a question that ran out.
    readonly property bool asking: together && !!app.hall && ((!!app.hall.asked && app.hall.asked.game === app.gameId)
        || (app.hall.want !== "" && app.hall.want === app.gameId))
    property bool sent: false       // Again tapped, the question not shown yet: the card goes at once
    onAskingChanged: if (asking) sent = false
    Connections { target: card.app; function onNoticeTextChanged() { card.sent = false } } // the ask failed
    visible: result !== "" && !looked && !app.busy && !asking && !sent
    // A tap meant for the board in the second the card came does not throw the card away (O11).
    property double cameAt: 0
    onVisibleChanged: if (visible) cameAt = Date.now()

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
                Rectangle {
                    width: Math.round(120 * card.app.u); height: width; antialiasing: true; radius: width / 2
                    color: card.result === "win" ? Theme.goodFill : card.result === "loss" ? Theme.badFill : Theme.lastFill
                    border.width: Theme.outline; border.color: Theme.ink
                    Sign {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.5); height: width
                        kind: card.result === "win" ? "check" : card.result === "loss" ? "cross" : "equal"
                    }
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.bold: true; font.pixelSize: Math.round(72 * card.app.u)
                    text: card.result === "win" ? card.winWord : card.result === "loss" ? card.lossWord : card.drawWord
                }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap; visible: card.text !== ""
                font.pixelSize: Math.round(Theme.big * card.app.u); text: card.text
            }
            Flow {
                width: parent.width
                spacing: Math.round(20 * card.app.u)
                Btn {
                    u: card.app.u; text: "Again"; strong: true; enabled: !card.againWaits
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
