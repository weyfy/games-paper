import QtQuick

// The seat band of a game on two tablets (view.link: names, signs, wins, seat). One pill per person: sign,
// name, rounds won. The pill of the person whose turn it is is the turn sign: filled in the person's light
// colour (black with colour off), a heavy frame and a diamond. The sentence says it without pronouns:
// "Your turn", "Anna's turn", or the link's own text ("Anna is away").
Item {
    id: b
    property var app
    readonly property real u: app.u
    property var lk: null        // view.link of a together game
    property int turn: -1        // the seat whose turn it is; -1: nobody (placing, the end)
    property string text: ""     // a sentence of the page's own; else the turn
    readonly property var names: lk && lk.names ? lk.names : []
    readonly property var signs: lk && lk.signs ? lk.signs : [0, 1]
    readonly property var wins: lk && lk.wins ? lk.wins : [0, 0]
    readonly property int seat: lk ? lk.seat : 0
    // An ended table has no turn: the end card says why.
    readonly property int now: lk && lk.state === "ended" ? -1 : turn
    readonly property string sentence: text !== "" ? text
        : lk && lk.state === "away" ? lk.text
        : now < 0 || names.length < 2 ? "" : now === seat ? "Your turn" : names[now] + "'s turn"
    implicitHeight: Math.round(Theme.touch * u)
    Row {
        id: pills
        anchors.left: parent.left; anchors.verticalCenter: parent.verticalCenter
        spacing: Math.round(16 * b.u)
        Repeater {
            id: rep1; readonly property var items: b.names.length === 2 ? [b.seat, 1 - b.seat] : []
            model: items.length
            Rectangle {
                readonly property var modelData: rep1.items[index]
                id: pill
                readonly property int at: modelData
                readonly property bool current: b.now === at
                readonly property bool dark: current && !Theme.on
                height: Math.round(Theme.touch * b.u)
                width: Math.round(prow.implicitWidth + 56 * b.u)
                radius: Math.round(height / 2); antialiasing: true
                color: current ? (Theme.on ? Theme.seatFill(b.signs[at]) : Theme.ink) : Theme.paper
                border.width: current ? Theme.outline * 2 : Theme.line * 2; border.color: Theme.ink
                Row {
                    id: prow
                    anchors.centerIn: parent
                    spacing: Math.round(12 * b.u)
                    Sign {
                        visible: pill.current
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(34 * b.u); height: width; kind: "diamond"; colour: pill.dark ? Theme.paper : Theme.ink
                    }
                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(48 * b.u); height: width; radius: width / 2; antialiasing: true
                        color: Theme.on ? Theme.seatColour(b.signs[pill.at]) : Theme.paper
                        border.width: Theme.on ? 0 : Theme.line; border.color: Theme.ink
                        Sign { anchors.centerIn: parent; width: Math.round(parent.width * 0.62); height: width; kind: Theme.seatSigns[b.signs[pill.at]] || "dot"; colour: Theme.seatSignInk(b.signs[pill.at]) }
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(Theme.body * b.u)
                        color: pill.dark ? Theme.paper : Theme.ink
                        text: (b.names[pill.at] || "").length > 10 ? b.names[pill.at].slice(0, 10) + "…" : (b.names[pill.at] || "")
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(Theme.big * b.u)
                        color: pill.dark ? Theme.paper : Theme.ink
                        text: String(b.wins[pill.at] || 0)
                    }
                }
            }
        }
    }
    Label {
        anchors.left: pills.right; anchors.leftMargin: Math.round(28 * b.u)
        anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
        wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
        font.bold: true; font.pixelSize: Math.round(Theme.big * b.u); text: b.sentence
    }
}
