import QtQuick

// The rule book, from the list: one tile per game with its picture (96 px, docs/pictures.md) and its name,
// after the page "Playing together"; each opens that game's rules (RulesPage.qml). Three tiles in a row upright,
// four in landscape; as many rows as fit, then pages (as the list).
Item {
    id: page
    property var app
    readonly property real u: app.u
    property int pageNo: 0
    // The entries: the lobby's own page first, then every game of the list.
    readonly property var entries: [{ id: "", title: "Playing together" }].concat(page.app.games)

    Bar {
        id: bar
        app: page.app; title: "Rules"; width: parent.width
        status: "Tap a game to read its rules."
    }
    Item {
        id: field
        readonly property int margin: Math.round(40 * page.u)
        x: margin; y: bar.height + margin
        width: page.width - 2 * margin; height: page.height - y - margin
        readonly property int cols: page.app.landscape ? 4 : 3
        readonly property int gap: Math.round(24 * page.u)
        readonly property int tileW: Math.floor((width - (cols - 1) * gap) / cols)
        readonly property int pad: Math.round(16 * page.u)
        readonly property int picSize: Math.round(96 * page.u)
        readonly property int tileH: picSize + 2 * pad
        readonly property int pagerH: Math.round(Theme.touch * page.u) + gap
        function rowsIn(h) { return Math.max(1, Math.floor((h + gap) / (tileH + gap))) }
        readonly property bool paged: page.entries.length > cols * rowsIn(height)
        readonly property int perPage: cols * rowsIn(paged ? height - pagerH : height)
        readonly property int pages: Math.max(1, Math.ceil(page.entries.length / perPage))
        readonly property int at: Math.min(page.pageNo, pages - 1)

        Repeater {
            model: page.entries.slice(field.at * field.perPage, (field.at + 1) * field.perPage)
            Rectangle {
                id: tile
                x: (index % field.cols) * (field.tileW + field.gap)
                y: Math.floor(index / field.cols) * (field.tileH + field.gap)
                width: field.tileW; height: field.tileH
                radius: Math.round(20 * page.u); antialiasing: true
                color: tap.pressed ? Theme.pressed : Theme.paper
                border.width: Theme.outline; border.color: Theme.ink
                GamePic {
                    visible: modelData.id !== ""
                    x: field.pad; y: field.pad; size: field.picSize
                    gameId: modelData.id; title: modelData.title
                }
                WaySign {
                    visible: modelData.id === ""
                    x: field.pad + Math.round(12 * page.u); y: field.pad + Math.round(12 * page.u)
                    width: field.picSize - 2 * Math.round(12 * page.u); height: width; kind: "tablets"
                    colour: tap.pressed ? Theme.paper : Theme.ink
                    fill: tap.pressed ? Theme.pressed : Theme.paper
                }
                Label {
                    x: field.pad + field.picSize + Math.round(20 * page.u)
                    width: tile.width - x - field.pad
                    y: Math.round((tile.height - height) / 2)
                    wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: modelData.title
                    color: tap.pressed ? Theme.paper : Theme.ink
                }
                MouseArea {
                    id: tap; anchors.fill: parent
                    onClicked: modelData.id === "" ? page.app.openShell("together") : page.app.showRules(modelData.id)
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
}
