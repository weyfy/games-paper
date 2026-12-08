import QtQuick

// The end card of a board game for two played on two devices (kit/duo): the result of this game, the games
// won so far, and Again, which asks the other player for another game with the sides swapped.
// Put it next to the game's own EndCard; it shows only for a linked game. After Again the card stays up and
// says that it waits for the other player. `line` is the bar's text for a linked game.
// At a table of two tablets (lk.together) it names the other person ("Anna wins") and Again goes through the
// lobby (EndCard, together): the room starts the next round, so the duo's own Again stays unused.
// The look is the EndCard's: the rosette for a win, kind words for a loss; at a table of two tablets the round
// goes on tonight's sheet by itself and the card says the evening's tally.
EndCard {
    id: de
    property var duo: null     // the view's "duo" part, or null
    property var lk: null      // the view's "link" part
    together: !!lk && !!lk.together
    readonly property string other: together && lk.with ? lk.with : ""
    otherName: other
    readonly property bool away: !!lk && lk.state === "away"
    readonly property string waiting: !duo || !duo.over ? ""
        : away ? (together ? lk.text : "The other player is away.")
        : together ? ""
        : duo.again && !duo.theyAgain ? "Waiting for the other player."
        : duo.theyAgain && !duo.again ? "The other player wants another game: tap Again." : ""
    readonly property string line: !duo ? ""
        : together ? (duo.over ? (duo.result === "win" ? "You win." : duo.result === "loss" ? other + " wins." : "Draw.") : "")
        : duo.status + (waiting !== "" ? " " + waiting : "")
    result: !duo || (lk && lk.state === "ended") ? "" : duo.result
    winWord: "You win"; lossWord: together ? other + " wins" : "They win"; drawWord: "Draw"
    againWaits: !!duo && !together && (away || (duo.again && !duo.theyAgain))
    text: !duo ? "" : together ? waiting
        : "Games: you " + duo.me + ", they " + duo.they + (duo.draws > 0 ? ", draws " + duo.draws : "") + "."
        + (waiting !== "" ? " " + waiting : "")
    onAgain: { app.act({ again: true }); looked = false }
}
