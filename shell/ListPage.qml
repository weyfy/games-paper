import QtQuick

// The list of games: tabs, and one tile per game of the open tab, in the order of games.list.
// No scrolling: when a tab holds more tiles than fit, it gets pages with Back and Next.
// Together (docs/play-together.md, S1): the lobby card, then the games both tablets play on two tablets.
// A tile of a game for two tablets carries the two-tablets sign in its corner.
Item {
    id: page
    property var app
    readonly property real u: app.u
    // The kind of each game: its tab and its tile's colour. This is the one place that sorts games into tabs.
    // A game without an entry shows under Board. pentest is a tool: Settings opens it.
    readonly property var kinds: ({ chess: "board", goban: "board", fourrow: "board", dots: "board",
        mill: "board", draughts: "board", reversi: "board", mancala: "board", fiverow: "board",
        backgammon: "board", seabattle: "board", codebreaker: "board",
        foxgeese: "board", konane: "board", honeycomb: "board",
        patience: "cards", ludo: "dice", yacht: "dice", snakes: "dice", dominoes: "dice", liarsdice: "dice",
        sudoku: "puzzle", nonogram: "puzzle", bridges: "puzzle", fifteen: "puzzle", pairs: "puzzle",
        sudokurace: "puzzle", deephalls: "puzzle",
        mines: "puzzle", pegs: "puzzle", knight: "puzzle", queens: "puzzle",
        pipes: "puzzle", galaxies: "puzzle", dominosa: "puzzle", tents: "puzzle",
        eights: "cards", sixtysix: "cards", rummy: "cards", gofish: "cards", war: "cards", torchdeck: "cards",
        oldmaid: "cards", cribbage: "cards", spite: "cards", hearts: "cards", skat: "cards", doppelkopf: "cards",
        canasta: "cards", mystery: "cards",
        market: "dice", poker: "cards",
        spider: "cards", freecells: "cards", golf: "cards", pyramid: "cards", yukon: "cards", clock: "cards",
        tenthousand: "dice", pig: "dice", hundred: "dice", ship: "dice", shutbox: "dice",
        words: "words", letters: "words", letterstwo: "words", crosstiles: "words", drawguess: "words", categories: "words",
        wordsteps: "words", folded: "words", dicesheets: "dice", racetrack: "board",
        conquest: "board", delta: "board", raid: "board", dicecup: "dice",
        pentest: "tool" })
    // Older kind names: a kind and its tab. "table" was the tab of table games, later "Cards and dice", now two
    // tabs, Cards and Dice: an old "table" or "cards" opens Cards. Each of the two fits one page, upright and on
    // its side (14 and 11 tiles; tests: listpage_test.go).
    readonly property var alias: ({ table: "cards" })
    // The tabs, left to right. Together is first; it lists games by the lobby, not by kind.
    readonly property var tabs: [
        { id: "together", title: "Together" },
        { id: "board", title: "Board" },
        { id: "cards", title: "Cards" },
        { id: "dice", title: "Dice" },
        { id: "puzzle", title: "Puzzles" },
        { id: "words", title: "Words" }]
    function kindOf(t) { const k = kinds[t.id] || "board"; return alias[k] || k }
    // The tab an old saved tab name opens: "table" the cards tab, "tool" the board tab.
    readonly property string tab: {
        const t = alias[Prefs.listTab] || Prefs.listTab
        return tabs.some(x => x.id === t) ? t : "board"
    }
    property int pageNo: 0
    onTabChanged: pageNo = 0
    readonly property var hall: app.hall
    readonly property bool on: hall.state === "on"
    // Games for two tablets: this tablet's; with others here, only those someone else has too (M6).
    readonly property var pairGames: {
        const mine = hall.games || []
        const ps = app.others.filter(p => p.old === "")
        if (!on || ps.length === 0) return mine
        return mine.filter(g => ps.some(p => (p.games || []).indexOf(g) >= 0))
    }
    function twoTablets(t) { return (t.ways || []).indexOf("tablets") >= 0 }
    readonly property var shown: tab === "together" ? app.games.filter(t => pairGames.indexOf(t.id) >= 0)
        : app.games.filter(t => kindOf(t) === tab)
    // A tap: while someone is here to play with, a game for two tablets opens its sheet on "Two tablets" (M8).
    function tapGame(t) {
        if (tab === "together" || (twoTablets(t) && app.partnersFor(t.id).length > 0)) app.openWay(t.id, "tablets")
        else app.open(t.id)
    }

    readonly property int m: Math.round(40 * u)
    Rectangle {
        id: head
        width: parent.width; height: Math.round((Theme.touch + 60) * page.u)
        Label {
            anchors.left: parent.left; anchors.leftMargin: Math.round(48 * page.u); anchors.verticalCenter: parent.verticalCenter
            font.family: Theme.serif; font.bold: true; font.pixelSize: Math.round(72 * page.u); text: "Games"
        }
        Row {
            anchors.right: parent.right; anchors.rightMargin: Math.round(32 * page.u); anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; quiet: true; text: "Records"; onClicked: page.app.openShell("records") }
            Btn { u: page.u; quiet: true; text: "Rules"; onClicked: page.app.openShell("rules") }
            Btn { u: page.u; quiet: true; text: "Settings"; onClicked: settings.open() }
            Btn { u: page.u; quiet: true; text: "Turn"; onClicked: page.app.rotate() }
            Btn { u: page.u; quiet: true; text: "Redraw"; keys: "Ctrl+L"; everywhere: true; onClicked: page.app.redraw() }
            Btn { u: page.u; quiet: true; text: "Close"; onClicked: page.app.closeApp() }
        }
        Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: Theme.line; color: Theme.ink }
    }
    // The tabs: the open one is filled. Together shows the number of connected tablets (M7).
    Row {
        id: tabRow
        x: page.m; y: head.height + page.m
        spacing: Math.round(16 * page.u)
        readonly property int w: Math.floor((page.width - 2 * page.m - (page.tabs.length - 1) * spacing) / page.tabs.length)
        Repeater {
            model: page.tabs
            TabBtn {
                u: page.u; width: tabRow.w
                text: modelData.title; on: page.tab === modelData.id
                count: modelData.id === "together" ? page.app.togetherCount : 0
                onClicked: Prefs.listTab = modelData.id
            }
        }
    }
    LobbyCard {
        id: lobbyCard
        app: page.app
        visible: page.tab === "together"
        x: page.m; y: tabRow.y + tabRow.height + page.m
        width: page.width - 2 * page.m
    }
    // The tiles of the open tab: as many rows as fit, then pages.
    Item {
        id: field
        x: page.m; y: (lobbyCard.visible ? lobbyCard.y + lobbyCard.height : tabRow.y + tabRow.height) + page.m
        width: page.width - 2 * page.m; height: page.height - y - page.m
        readonly property int cols: page.app.landscape ? 3 : 2
        readonly property int tileH: Math.round(230 * page.u)
        // The gap between tiles narrows from 32 to 24 only when that saves a page turn; tiles keep their size.
        function rowsWith(h, g) { return Math.max(1, Math.floor((h + g) / (tileH + g))) }
        function pagesWith(g) {
            const n = page.shown.length
            if (n <= cols * rowsWith(height, g)) return 1
            return Math.ceil(n / (cols * rowsWith(height - Math.round(Theme.touch * page.u) - g, g)))
        }
        readonly property int gap: pagesWith(Math.round(24 * page.u)) < pagesWith(Math.round(32 * page.u))
            ? Math.round(24 * page.u) : Math.round(32 * page.u)
        readonly property int tileW: Math.floor((width - (cols - 1) * gap) / cols)
        readonly property int pagerH: Math.round(Theme.touch * page.u) + gap
        function rowsIn(h) { return rowsWith(h, gap) }
        readonly property bool paged: page.shown.length > cols * rowsIn(height)
        readonly property int perPage: cols * rowsIn(paged ? height - pagerH : height)
        readonly property int pages: Math.max(1, Math.ceil(page.shown.length / perPage))
        readonly property int at: Math.min(page.pageNo, pages - 1)

        Label {
            visible: page.shown.length === 0
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.tab === "together" ? "No game here plays on both tablets. Update Games on both." : "No games of this kind in this copy of the app."
        }
        Repeater {
            model: page.shown.slice(field.at * field.perPage, (field.at + 1) * field.perPage)
            Rectangle {
                id: tile
                readonly property string kind: page.kindOf(modelData)
                x: (index % field.cols) * (field.tileW + field.gap)
                y: Math.floor(index / field.cols) * (field.tileH + field.gap)
                width: field.tileW; height: field.tileH
                readonly property int bandW: Math.round(34 * page.u)
                radius: Math.round(20 * page.u); antialiasing: true
                color: tap.pressed ? Theme.pressed : Theme.paper
                // The kind's colour: a band at the left edge that follows the round corners
                // (white when colour is off; the tab names the kind). The frame is drawn last, on top of the band.
                Rectangle {
                    visible: Theme.on && !tap.pressed
                    width: tile.bandW + tile.radius; height: parent.height
                    radius: tile.radius; antialiasing: true
                    color: Theme.kindFill(tile.kind)
                    Rectangle { x: tile.bandW; width: tile.radius; height: parent.height; color: Theme.paper }
                    Rectangle { x: tile.bandW; width: Theme.line; height: parent.height; color: Theme.ink }
                }
                Rectangle {
                    anchors.fill: parent; radius: tile.radius; antialiasing: true
                    color: "transparent"; border.width: Theme.outline; border.color: Theme.ink
                }
                // The game's picture (docs/pictures.md), 144 px at its own size. Its drawing starts 12 px inside, so
                // y 20 puts its top edge level with the title's.
                GamePic { id: pic; x: tile.bandW + Math.round(18 * page.u); y: Math.round(20 * page.u)
                    size: Math.round(144 * page.u); gameId: modelData.shell || modelData.id; title: modelData.title }
                // A saved game: a small pill under the picture (the blurb's three lines keep the right side).
                Rectangle {
                    visible: !!modelData.saved
                    width: Math.round(savedText.implicitWidth + 28 * page.u); height: Math.round(40 * page.u)
                    x: pic.x + Math.floor((pic.width - width) / 2); y: pic.y + pic.height + Math.round(6 * page.u)
                    radius: Math.round(height / 2); antialiasing: true
                    color: tap.pressed ? Theme.pressed : Theme.paper
                    border.width: Theme.line; border.color: tap.pressed ? Theme.paper : Theme.ink
                    Label {
                        id: savedText
                        anchors.centerIn: parent
                        font.pixelSize: Math.round(Theme.small * page.u); text: "Saved"
                        color: tap.pressed ? Theme.paper : Theme.ink
                    }
                }
                // The text: the title (beside the two-tablets sign; a long name takes a second line, never cut),
                // the blurb in the lines left, and at the foot the record line ("Won 2", "Best 41 moves").
                readonly property string record: (page.app.records.lines || {})[modelData.id] || ""
                Column {
                    id: words
                    anchors.left: pic.right; anchors.right: parent.right; anchors.top: parent.top
                    anchors.margins: Math.round(32 * page.u); anchors.leftMargin: Math.round(22 * page.u)
                    spacing: Math.round(8 * page.u)
                    Label {
                        id: name
                        width: parent.width - (page.twoTablets(modelData) ? Math.round(64 * page.u) : 0)
                        wrapMode: Text.Wrap; maximumLineCount: 2; font.bold: true
                        font.pixelSize: Math.round(Theme.big * page.u); text: modelData.title
                        color: tap.pressed ? Theme.paper : Theme.ink
                    }
                    Label {
                        // What is left under the title, minus the record line: whole lines only.
                        readonly property int lineH: Math.ceil(Theme.small * page.u * 1.2)
                        readonly property int room: tile.height - Math.round(32 * page.u) - name.height - words.spacing
                            - (tile.record !== "" ? lineH + Math.round(20 * page.u) : Math.round(8 * page.u)) // a two-line title with a record line leaves no whole line (open)
                        visible: maximumLineCount > 0
                        width: parent.width; wrapMode: Text.Wrap; maximumLineCount: Math.max(0, Math.min(3, Math.floor(room / lineH)))
                        elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * page.u); text: modelData.blurb
                        color: tap.pressed ? Theme.paper : Theme.ink
                    }
                }
                Label {
                    visible: tile.record !== ""
                    anchors.left: words.left; anchors.right: words.right; anchors.bottom: parent.bottom
                    anchors.bottomMargin: Math.round(16 * page.u)
                    elide: Text.ElideRight; font.bold: true
                    font.pixelSize: Math.round(Theme.small * page.u); text: tile.record
                    color: tap.pressed ? Theme.paper : Theme.ink
                }
                // The two-tablets sign, top right.
                WaySign {
                    visible: page.twoTablets(modelData)
                    x: parent.width - width - Math.round(20 * page.u); y: Math.round(18 * page.u)
                    width: Math.round(60 * page.u); height: width; kind: "tablets"
                    colour: tap.pressed ? Theme.paper : Theme.ink
                    fill: tap.pressed ? Theme.pressed : Theme.paper
                }
                MouseArea { id: tap; anchors.fill: parent; onClicked: page.tapGame(modelData) }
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
    function openSettings() { settings.open() }
    SettingsSheet { id: settings; app: page.app }
}
