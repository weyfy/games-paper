import QtQuick

// Colour test: every palette colour as a swatch, a 4 px line and text, on white and on light grey.
// It shows the raw colours, whatever the Colour setting is: look at it on the tablet to judge the panel.
Item {
    id: page
    property var app
    readonly property real u: app.u

    Bar {
        id: bar
        app: page.app; title: "Colour test"; width: parent.width
        status: "Colour is " + (Prefs.colour ? "on" : "off") + " in the games. This page always shows colour."
    }

    // No scrolling: upright the swatches stand in one column per panel, on its side in two, so the page fits.
    Item {
        id: field
        anchors.top: bar.bottom; anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right
        Row {
            id: content
            x: Math.round(24 * page.u); y: Math.round(24 * page.u)
            spacing: Math.round(24 * page.u)
            Repeater {
                model: [[Theme.paper, "On white"], [Theme.grey1, "On light grey"]]
                Rectangle {
                    id: panel
                    readonly property color ground: modelData[0]
                    width: Math.floor((field.width - 3 * 24 * page.u) / 2)
                    height: col.height + Math.round(40 * page.u)
                    color: ground
                    border.width: Theme.line; border.color: Theme.ink
                    Column {
                        id: col
                        x: Math.round(20 * page.u); y: Math.round(20 * page.u)
                        width: parent.width - 2 * x
                        spacing: Math.round(14 * page.u)
                        Label { font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: modelData[1] }
                        Grid {
                            id: swatches
                            columns: page.app.landscape ? 2 : 1
                            columnSpacing: Math.round(24 * page.u); rowSpacing: Math.round(14 * page.u)
                            readonly property int cellW: Math.floor((col.width - (columns - 1) * columnSpacing) / columns)
                            Repeater {
                                model: Theme.swatches
                                Item {
                                    width: swatches.cellW; height: Math.round(98 * page.u)
                                    Rectangle {
                                        id: sw
                                        width: Math.round(96 * page.u); height: Math.round(84 * page.u)
                                        anchors.verticalCenter: parent.verticalCenter
                                        color: modelData[1]
                                        border.width: 1; border.color: Theme.ink
                                    }
                                    Column {
                                        anchors.left: sw.right; anchors.leftMargin: Math.round(16 * page.u)
                                        anchors.right: parent.right
                                        anchors.verticalCenter: parent.verticalCenter
                                        spacing: Math.round(6 * page.u)
                                        Label {
                                            font.pixelSize: Math.round(Theme.small * page.u)
                                            text: modelData[0] + "  " + String(modelData[1]).toLowerCase()
                                        }
                                        Rectangle { width: parent.width; height: 4; color: modelData[1] }
                                        Label {
                                            width: parent.width; elide: Text.ElideRight
                                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                                            color: modelData[1]; text: "Text 123"
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
