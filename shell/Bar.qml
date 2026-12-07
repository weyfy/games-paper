import QtQuick

// The top line of a game: Back, the title, a status text, then the page's own buttons (children), Rules,
// Turn and Redraw. At a table of two tablets (app.together) the name band (shell/PairBand.qml) stands under
// the line, in every game at the same place: the bar grows by it, so a page that lays out from bar.height
// moves down with it. `turn` and `bandText` tell the band whose turn it is and a line of the page's own.
Rectangle {
    id: bar
    property var app
    property string title: ""
    property string status: ""
    default property alias extra: extraRow.data
    // The seat to move at a together table; -2: read it from the view (duo.mine, myTurn), -1: nobody.
    property int turn: -2
    property string bandText: ""
    readonly property var lk: app.together
    // While this tablet asks for this game (shell/WaitCard.qml), the status of the game under the card says
    // nothing: "Your turn" there would be about the old game, not the one being asked for.
    readonly property bool asking: !!app.hall && app.gameId !== ""
        && ((!!app.hall.asked && app.hall.asked.game === app.gameId) || (app.hall.want !== "" && app.hall.want === app.gameId))
    readonly property int viewTurn: {
        const v = app.view, l = lk
        if (!v || !l || l.state === "ended" || l.over) return -1
        if (v.duo) return v.duo.over ? -1 : v.duo.mine ? l.seat : 1 - l.seat
        if (v.result || v.over === true || v.phase === "over" || v.phase === "end") return -1
        if (v.myTurn === true) return l.seat
        if (v.myTurn === false) return 1 - l.seat
        return -1
    }
    readonly property int lineH: Math.round((Theme.touch + 40) * app.u)
    color: Theme.paper
    height: lineH + (band.visible ? band.height + Math.round(24 * app.u) : 0)
    Item {
        id: line
        width: parent.width; height: bar.lineH
        Btn {
            id: back
            u: bar.app.u; text: "‹ Games"; quiet: true; keys: "Backspace"
            anchors.left: parent.left; anchors.leftMargin: Math.round(24 * bar.app.u); anchors.verticalCenter: parent.verticalCenter
            onClicked: bar.app.back()
        }
        Column {
            anchors.left: back.right; anchors.leftMargin: Math.round(28 * bar.app.u)
            anchors.right: tools.left; anchors.rightMargin: Math.round(16 * bar.app.u)
            anchors.verticalCenter: parent.verticalCenter
            Label { width: parent.width; elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.big * bar.app.u); text: bar.title }
            // A long status takes a second line rather than losing its end.
            Label { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight; visible: text !== ""; font.pixelSize: Math.round(Theme.small * bar.app.u); text: bar.asking ? "" : bar.status }
        }
        Row {
            id: tools
            anchors.right: parent.right; anchors.rightMargin: Math.round(24 * bar.app.u); anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(16 * bar.app.u)
            Row { id: extraRow; spacing: Math.round(16 * bar.app.u) }
            Btn { u: bar.app.u; quiet: true; text: "Rules"; visible: bar.app.gameId !== ""; onClicked: bar.app.showRules(bar.app.gameId) }
            Btn { u: bar.app.u; quiet: true; text: "Turn"; onClicked: bar.app.rotate() }
            Btn { u: bar.app.u; quiet: true; text: "Redraw"; keys: "Ctrl+L"; onClicked: bar.app.redraw() }
        }
    }
    PairBand {
        id: band
        app: bar.app
        visible: !!bar.lk
        x: Math.round(24 * bar.app.u); y: bar.lineH
        width: parent.width - 2 * x
        height: Math.round(Theme.touch * bar.app.u)
        lk: bar.lk
        turn: bar.turn === -2 ? bar.viewTurn : bar.turn
        text: bar.lk && (bar.lk.state === "away" || bar.lk.state === "ended") ? "" : bar.bandText
    }
    Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: Theme.line; color: Theme.ink }
}
