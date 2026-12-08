import QtQuick

// Tonight's sheet (docs/play-together.md, "Tonight's sheet"): the rounds two people played this evening, on two
// tablets or on one shared tablet, with the time, the game, both names and the winner, and the tally. Back and
// Next open the evenings before (the last ten are kept). An evening runs until 06:00 by the tablet's clock.
// Rows of a fixed height, as many as fit, then pages; no finger scroll.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var evenings: app.records.evenings || []
    property int eve: 0
    readonly property int at: Math.min(eve, Math.max(0, evenings.length - 1))
    readonly property var ev: evenings.length > 0 ? evenings[at] : ({ label: "Tonight", rounds: [], tally: [], draws: 0 })
    property int pageNo: 0
    onAtChanged: pageNo = 0
    function title(id) { return app.titleOf(id) }
    function winner(r) { return r.win === "a" ? r.a : r.win === "b" ? r.b : "A draw" }
    readonly property string tallyText: {
        const t = (ev.tally || []).map(x => x.name + " " + x.wins)
        if (ev.draws) t.push((ev.draws === 1 ? "1 draw" : ev.draws + " draws"))
        return t.join(" · ")
    }

    Bar {
        id: bar; app: page.app; title: "Tonight's sheet"; width: parent.width; turn: -1
        Btn { u: page.u; quiet: true; text: "Names for one tablet"; onClicked: page.app.askPair() }
        Btn { u: page.u; quiet: true; text: "Records"; onClicked: page.app.openShell("records") }
    }
    readonly property int m: Math.round(60 * u)
    // The evening: its name and the tally, then Earlier and Later.
    Item {
        id: head
        x: page.m; y: bar.height + Math.round(30 * page.u)
        width: page.width - 2 * page.m; height: Math.max(headText.height, nav.height)
        Column {
            id: headText
            width: parent.width - nav.width - Math.round(24 * page.u)
            spacing: Math.round(8 * page.u)
            Label { font.bold: true; font.pixelSize: Math.round(Theme.title * page.u); text: page.ev.label }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: (page.ev.rounds || []).length === 0 ? "No rounds yet."
                    : ((page.ev.rounds.length === 1 ? "1 round" : page.ev.rounds.length + " rounds") + ". Won: " + page.tallyText)
            }
        }
        Row {
            id: nav
            anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Earlier"; enabled: page.at < page.evenings.length - 1; onClicked: page.eve = page.at + 1 }
            Btn { u: page.u; text: "Later"; enabled: page.at > 0; onClicked: page.eve = page.at - 1 }
        }
    }
    Item {
        id: field
        x: page.m; y: head.y + head.height + Math.round(36 * page.u)
        width: page.width - 2 * page.m; height: page.height - y - Math.round(40 * page.u)
        readonly property var rounds: page.ev.rounds || []
        readonly property int rowH: Math.round(110 * page.u)
        readonly property int pagerH: Math.round(Theme.touch * page.u) + Math.round(20 * page.u)
        function rowsIn(h) { return Math.max(1, Math.floor(h / rowH)) }
        readonly property bool paged: rounds.length > rowsIn(height)
        readonly property int per: rowsIn(paged ? height - pagerH : height)
        readonly property int pages: Math.max(1, Math.ceil(rounds.length / per))
        readonly property int pg: Math.min(page.pageNo, pages - 1)
        readonly property int timeW: Math.round(130 * page.u)
        readonly property int gameW: Math.round((width - timeW) * 0.36)
        readonly property int whoW: Math.round((width - timeW) * 0.40)
        Label {
            visible: field.rounds.length === 0
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "A round played together lands here by itself. On one shared tablet, tap who won on the end card."
        }
        Repeater {
            id: roundRep; readonly property var items: field.rounds.slice(field.pg * field.per, (field.pg + 1) * field.per)
            model: items.length
            Item {
                readonly property var modelData: roundRep.items[index]
                y: index * field.rowH
                width: field.width; height: field.rowH
                Row {
                    anchors.verticalCenter: parent.verticalCenter
                    Label { width: field.timeW; font.pixelSize: Math.round(Theme.body * page.u); text: modelData.at }
                    Label { width: field.gameW; elide: Text.ElideRight; font.bold: true
                        font.pixelSize: Math.round(Theme.body * page.u); text: page.title(modelData.game) }
                    Label { width: field.whoW; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.body * page.u); text: modelData.a + " and " + modelData.b }
                    Label { width: field.width - field.timeW - field.gameW - field.whoW; elide: Text.ElideRight
                        font.bold: modelData.win !== "draw"
                        font.pixelSize: Math.round(Theme.body * page.u); text: page.winner(modelData) }
                }
                Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: Theme.line; color: Theme.grey2 }
            }
        }
        Row {
            visible: field.paged
            anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: parent.bottom
            spacing: Math.round(32 * page.u)
            Btn { u: page.u; text: "Back"; enabled: field.pg > 0; onClicked: page.pageNo = field.pg - 1 }
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.body * page.u); text: "Page " + (field.pg + 1) + " of " + field.pages
            }
            Btn { u: page.u; text: "Next"; enabled: field.pg < field.pages - 1; onClicked: page.pageNo = field.pg + 1 }
        }
    }
}
