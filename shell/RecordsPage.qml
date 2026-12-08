import QtQuick

// Records (docs/play-together.md, "Records"): a row of stamps for the last two weeks, one per day a game was
// finished, then each game with a record: won and lost against the tablet per level, won and lost alone, the
// best result. As many rows as fit, then pages with Back and Next; no finger scroll. Clear records asks once.
// Everything here comes from the helper's records file in the app's own data folder (helper/records.go).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var rec: app.records
    readonly property var games: rec.games || []
    property int pageNo: 0

    function levelText(g, l) {
        const n = g.top > 0 ? Levels.name(l.level, g.top) : ""
        const parts = []
        if (l.w) parts.push("won " + l.w)
        if (l.l) parts.push("lost " + l.l)
        if (l.d) parts.push("drawn " + l.d)
        return (n ? l.level + " · " + n : "Level " + l.level) + ": " + parts.join(", ")
    }
    function detail(g) {
        const out = []
        for (const l of g.vs || []) out.push(levelText(g, l))
        if (g.won || g.lost) {
            const p = []
            if (g.won) p.push("won " + g.won)
            if (g.lost) p.push("lost " + g.lost)
            out.push("Alone: " + p.join(", "))
        }
        if (g.best) out.push("Best: " + g.best)
        return out.join("   ")
    }

    Bar {
        id: bar; app: page.app; title: "Records"; width: parent.width; turn: -1
        Btn { u: page.u; quiet: true; text: "Tonight"; onClicked: page.app.openShell("tonight") }
        Btn { u: page.u; quiet: true; text: "Clear records"; visible: page.games.length > 0; onClicked: ask.open() }
    }
    readonly property int m: Math.round(60 * u)
    // The stamps: 14 days, oldest left. A finished game that day: a filled stamp with a check; else an empty ring.
    Column {
        id: stampBox
        x: page.m; y: bar.height + Math.round(30 * page.u)
        width: page.width - 2 * page.m
        spacing: Math.round(14 * page.u)
        Label { font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: "The last two weeks" }
        Row {
            id: stampRow
            readonly property int gap: Math.round(10 * page.u)
            readonly property int w: Math.floor((stampBox.width - 13 * gap) / 14)
            spacing: gap
            Repeater {
                id: stampRep; readonly property var items: page.rec.stamps || []
                model: items.length
                Column {
                    readonly property var modelData: stampRep.items[index]
                    width: stampRow.w
                    spacing: Math.round(6 * page.u)
                    Rectangle {
                        anchors.horizontalCenter: parent.horizontalCenter
                        width: Math.min(stampRow.w, Math.round(84 * page.u)); height: width; radius: width / 2
                        antialiasing: true
                        color: modelData ? (Theme.on ? Theme.yellow : Theme.grey1) : Theme.paper
                        border.width: modelData ? Theme.outline : Theme.line; border.color: Theme.ink
                        Sign {
                            visible: modelData
                            anchors.centerIn: parent; width: Math.round(parent.width * 0.55); height: width
                            kind: "check"
                        }
                    }
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        font.pixelSize: Math.round(Theme.small * page.u * 0.8)
                        text: (page.rec.days || [])[index] || ""
                    }
                }
            }
        }
        Rectangle { width: parent.width; height: Theme.line; color: Theme.ink }
    }
    // The games with a record: rows of a fixed height, as many as fit, then pages.
    Item {
        id: field
        x: page.m; y: stampBox.y + stampBox.height + Math.round(30 * page.u)
        width: page.width - 2 * page.m; height: page.height - y - Math.round(40 * page.u)
        readonly property int rowH: Math.round(180 * page.u)
        readonly property int gap: Math.round(20 * page.u)
        readonly property int pagerH: Math.round(Theme.touch * page.u) + gap
        function rowsIn(h) { return Math.max(1, Math.floor((h + gap) / (rowH + gap))) }
        readonly property bool paged: page.games.length > rowsIn(height)
        readonly property int per: rowsIn(paged ? height - pagerH : height)
        readonly property int pages: Math.max(1, Math.ceil(page.games.length / per))
        readonly property int at: Math.min(page.pageNo, pages - 1)
        Label {
            visible: page.games.length === 0
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "No records yet. Finish a game and it shows here: wins against the tablet per level, and your best results."
        }
        Repeater {
            id: gameRep; readonly property var items: page.games.slice(field.at * field.per, (field.at + 1) * field.per)
            model: items.length
            Rectangle {
                readonly property var modelData: gameRep.items[index]
                y: index * (field.rowH + field.gap)
                width: field.width; height: field.rowH
                radius: Math.round(20 * page.u); antialiasing: true
                color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                GamePic { id: pic; x: Math.round(18 * page.u); y: Math.round((parent.height - height) / 2)
                    size: Math.round(144 * page.u); gameId: modelData.id; title: modelData.title }
                Column {
                    anchors.left: pic.right; anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
                    anchors.leftMargin: Math.round(24 * page.u); anchors.rightMargin: Math.round(28 * page.u)
                    spacing: Math.round(8 * page.u)
                    Label { width: parent.width; elide: Text.ElideRight; font.bold: true
                        font.pixelSize: Math.round(Theme.big * page.u); text: modelData.title }
                    Label { width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * page.u); text: page.detail(modelData) }
                }
            }
        }
        Row {
            visible: field.paged
            anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: parent.bottom
            spacing: Math.round(32 * page.u)
            Btn { u: page.u; text: "Back"; enabled: field.at > 0; onClicked: page.pageNo = field.at - 1 }
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.body * page.u); text: "Page " + (field.at + 1) + " of " + field.pages
            }
            Btn { u: page.u; text: "Next"; enabled: field.at < field.pages - 1; onClicked: page.pageNo = field.at + 1 }
        }
    }
    // Clear asks once. Tonight's sheet stays: it is the two players' list, not this tablet's records.
    Sheet {
        id: ask
        app: page.app
        title: "Clear records?"
        okText: "Clear"
        onOk: { page.pageNo = 0; page.app.recordsDo({ do: "clear" }) }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "This clears every game's wins, losses and best results on this tablet, and the stamps. Tonight's sheet stays."
        }
    }
}
