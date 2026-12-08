import QtQuick

// The rules of one game (games/<id>/rules.md), shown in pages: no scrolling on e-ink. Back and Next turn the
// pages; a page breaks only between sentences, and a heading never ends a page. The reader runs no timer.
// main.qml opens it over the game (app.showRules) and pauses the game while it is open. Format: docs/development.md.
Rectangle {
    id: reader
    property var app
    property string gameId: ""
    readonly property real u: app.u
    color: Theme.paper

    property string title: ""
    property var blocks: []   // {kind: "h" | "p" | "li", text}
    property var pages: []    // each page: a list of blocks; a long paragraph may run on over pages
    property int at: 0
    property bool missing: false

    readonly property int bodySize: Math.round(Theme.big * u)
    readonly property int headSize: Math.round(Theme.title * u)
    readonly property int gap: Math.round(22 * u)        // between paragraphs
    readonly property int headGap: Math.round(40 * u)    // above a heading that does not start the page
    readonly property int indent: Math.round(56 * u)     // a list line: the dot, then the text
    readonly property int textW: Math.min(Math.round(1400 * u), width - 2 * Math.round(80 * u))

    function gameTitle(id) {
        for (const g of app.games) if (g.id === id) return g.title
        return id
    }

    // Plain paragraphs, "- " list lines and "## " headings; line 1 "# " is the title. Lines of one
    // paragraph join with a space; an empty line ends it.
    function parse(text) {
        const out = []
        let para = null
        for (const raw of String(text).replace(/\r/g, "").split("\n")) {
            const line = raw.trim()
            if (line === "") { para = null; continue }
            if (line.startsWith("## ")) { out.push({ kind: "h", text: line.slice(3).trim() }); para = null }
            else if (line.startsWith("# ")) { if (title === "") title = line.slice(2).trim(); para = null }
            else if (line.startsWith("- ")) { para = { kind: "li", text: line.slice(2).trim() }; out.push(para) }
            else if (para && para.kind === "p") para.text += " " + line
            else { para = { kind: "p", text: line }; out.push(para) }
        }
        return out
    }

    // The sentences of a paragraph, each with its stop and the space after it.
    function sentences(text) {
        return text.match(/[^.!?]+(?:[.!?]+|$)\s*/g) || [text]
    }

    function heightOf(kind, text) {
        meas.width = kind === "li" ? textW - indent : textW
        meas.font.bold = kind === "h"
        meas.font.pixelSize = kind === "h" ? headSize : bodySize
        meas.text = text
        return Math.ceil(meas.implicitHeight)
    }
    function spaceAbove(kind, first) { return first ? 0 : kind === "h" ? headGap : gap }

    function paginate() {
        const room = Math.max(pageArea.height, 4 * bodySize)
        const result = []
        let page = [], used = 0
        function flush() { if (page.length) result.push(page); page = []; used = 0 }
        function fits(kind, text) { return used + spaceAbove(kind, page.length === 0) + heightOf(kind, text) <= room }
        function put(kind, text, cont) {
            used += spaceAbove(kind, page.length === 0) + heightOf(kind, text)
            page.push({ kind: kind, text: text, cont: !!cont })
        }
        for (let i = 0; i < blocks.length; i++) {
            const b = blocks[i]
            if (b.kind === "h") {
                // A heading stays with the first sentence after it.
                const next = blocks[i + 1]
                const first = next ? sentences(next.text)[0] : ""
                const need = spaceAbove("h", page.length === 0) + heightOf("h", b.text)
                    + (next ? gap + heightOf(next.kind, first) : 0)
                if (used + need > room) flush()
                put("h", b.text)
                continue
            }
            if (fits(b.kind, b.text)) { put(b.kind, b.text); continue }
            // Too long for the rest of the page: as many whole sentences as fit, the rest on the next page.
            let rest = sentences(b.text), cont = false
            while (rest.length) {
                let n = 0
                while (n < rest.length && fits(b.kind, rest.slice(0, n + 1).join("").trim())) n++
                if (n === 0 && page.length === 0) n = 1 // one sentence taller than a page: show it anyway
                if (n === 0) { flush(); continue }
                put(b.kind, rest.slice(0, n).join("").trim(), cont)
                rest = rest.slice(n); cont = true
                if (rest.length) flush()
            }
        }
        flush()
        pages = result.length ? result : [[]]
        at = Math.min(at, pages.length - 1)
    }

    // build.sh packs games/<id>/rules.md as games/<id>/Rules.qml: an object whose `text` is the file.
    // Qt 6 reads no qrc file by XMLHttpRequest. The path is relative to this file, like the game pages:
    // AppLoad puts the app under its own qrc prefix. No file, or an empty one: "No rules written yet."
    function load() {
        title = ""; blocks = []; pages = [[]]; at = 0; missing = false
        if (gameId === "") return
        let text = ""
        const c = Qt.createComponent(Qt.resolvedUrl("../games/" + gameId + "/Rules.qml"))
        if (c.status === Component.Ready) {
            const o = c.createObject(null)
            if (o) { text = String(o.text || ""); o.destroy() }
        }
        blocks = parse(text)
        missing = blocks.length === 0
        if (title === "") title = gameTitle(gameId)
        Qt.callLater(paginate)
    }

    onGameIdChanged: load()
    onTextWChanged: if (blocks.length) Qt.callLater(paginate)
    Connections { target: pageArea; function onHeightChanged() { if (reader.blocks.length) Qt.callLater(reader.paginate) } }
    Connections { target: Prefs; function onSmoothChanged() { if (reader.blocks.length) Qt.callLater(reader.paginate) } }

    // Takes every tap and key, so nothing reaches the game below.
    MouseArea { anchors.fill: parent }
    Item {
        id: keys
        focus: true
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Right || e.key === Qt.Key_Space) reader.at = Math.min(reader.at + 1, reader.pages.length - 1)
            else if (e.key === Qt.Key_Left) reader.at = Math.max(reader.at - 1, 0)
            // Escape closes; Backspace does nothing here, as on every page without letters (helper/keys_test.go).
            else if (e.key === Qt.Key_Escape) reader.app.closeRules()
            e.accepted = true
        }
    }
    // While open the rules hold the keys (Keyboard.qml): the page's buttons behind them do not answer.
    onVisibleChanged: if (visible) { Keyboard.take(reader); keys.forceActiveFocus() } else Keyboard.give(reader)
    Component.onCompleted: if (visible) { Keyboard.take(reader); keys.forceActiveFocus() }
    Component.onDestruction: Keyboard.give(reader)

    // The measure: the same type and width as the text on the page, never shown.
    Label { id: meas; visible: false; wrapMode: Text.Wrap; lineHeight: 1.15 }

    // ---- the top line: Close, the title ----
    Rectangle {
        id: head
        width: parent.width; height: Math.round((Theme.touch + 40) * reader.u)
        color: Theme.paper
        Btn {
            id: closeBtn
            u: reader.u; quiet: true
            text: reader.app.gameId !== "" ? "Back to the game" : "Close"
            anchors.left: parent.left; anchors.leftMargin: Math.round(24 * reader.u); anchors.verticalCenter: parent.verticalCenter
            onClicked: reader.app.closeRules()
        }
        GamePic { id: headPic; x: closeBtn.x + closeBtn.width + Math.round(28 * reader.u); y: Math.floor((head.height - height) / 2)
            size: Math.round(96 * reader.u); gameId: reader.gameId; title: reader.title }
        Label {
            anchors.left: headPic.right; anchors.leftMargin: Math.round(20 * reader.u)
            anchors.right: redrawBtn.left; anchors.rightMargin: Math.round(16 * reader.u)
            anchors.verticalCenter: parent.verticalCenter
            elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.big * reader.u)
            text: "Rules: " + reader.title
        }
        Btn {
            id: redrawBtn
            u: reader.u; quiet: true; text: "Redraw"
            anchors.right: parent.right; anchors.rightMargin: Math.round(24 * reader.u); anchors.verticalCenter: parent.verticalCenter
            onClicked: reader.app.redraw()
        }
        Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: Theme.line; color: Theme.ink }
    }

    // ---- the page ----
    Item {
        id: pageArea
        anchors.top: head.bottom; anchors.bottom: foot.top
        anchors.topMargin: Math.round(50 * reader.u); anchors.bottomMargin: Math.round(30 * reader.u)
        x: Math.round((parent.width - reader.textW) / 2); width: reader.textW

        Label {
            visible: reader.missing
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: reader.bodySize
            text: "No rules written yet."
        }
        Column {
            Repeater {
                model: reader.pages[reader.at] || []
                Item {
                    width: reader.textW
                    readonly property int above: reader.spaceAbove(modelData.kind, index === 0)
                    height: above + txt.implicitHeight
                    Label {
                        visible: modelData.kind === "li" && !modelData.cont
                        y: parent.above; x: Math.round(8 * reader.u)
                        font.pixelSize: reader.bodySize; font.bold: true; lineHeight: 1.15
                        text: "•"
                    }
                    Label {
                        id: txt
                        y: parent.above
                        x: modelData.kind === "li" ? reader.indent : 0
                        width: parent.width - x
                        wrapMode: Text.Wrap; lineHeight: 1.15
                        font.bold: modelData.kind === "h"
                        font.pixelSize: modelData.kind === "h" ? reader.headSize : reader.bodySize
                        text: modelData.text
                    }
                }
            }
        }
    }

    // ---- the bottom line: Back, page x of y, Next ----
    Item {
        id: foot
        anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(40 * reader.u)
        x: pageArea.x; width: reader.textW; height: Math.round(Theme.touch * 1.25 * reader.u)
        Rectangle { y: -Math.round(20 * reader.u); width: parent.width; height: Theme.line; color: Theme.ink }
        Btn {
            anchors.left: parent.left; anchors.bottom: parent.bottom
            u: reader.u; textSize: Theme.big; text: "‹ Back"
            width: Math.round(Math.max(implicitWidth, 300 * reader.u)); height: parent.height
            enabled: reader.at > 0
            onClicked: reader.at = reader.at - 1
        }
        Label {
            anchors.centerIn: parent
            font.pixelSize: Math.round(Theme.big * reader.u)
            text: "page " + (reader.at + 1) + " of " + reader.pages.length
        }
        Btn {
            anchors.right: parent.right; anchors.bottom: parent.bottom
            u: reader.u; textSize: Theme.big; text: "Next ›"; strong: true
            width: Math.round(Math.max(implicitWidth, 300 * reader.u)); height: parent.height
            enabled: reader.at < reader.pages.length - 1
            onClicked: reader.at = reader.at + 1
        }
    }
}
