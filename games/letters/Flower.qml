import QtQuick
import "../../shell"

// The misses of Letters and Letters for two, drawn as a daisy: one petal per miss allowed. Each miss drops one
// petal to the ground; the face in the middle smiles, looks worried at the last petal, closes its eyes when the
// last one fell, and laughs when the word is found. Own drawing, in the palette of docs/pictures.md.
// Colour off: white petals and grey leaves with ink outlines; the count reads from the shapes alone.
// Refresh (docs/refresh.md): each petal, each fallen petal and the face is its own item, so a miss draws only
// the petal that goes (black once, through Clean), the one that lands, and the face when its mood changes.
// Nothing runs while nothing changes.
Item {
    id: fl
    property int s: 600           // the width; the height is 1.15 times it
    property int petals: 8        // the misses allowed
    property int lost: 0          // the misses so far
    property bool won: false
    readonly property int still: Math.max(0, petals - lost) // the petals still on
    // calm, worry (one petal left), sad (none left), happy (found)
    readonly property string mood: won ? "happy" : still === 0 ? "sad" : still === 1 ? "worry" : "calm"
    width: s; height: Math.round(s * 1.15)

    readonly property int cx: Math.round(s / 2)
    readonly property int cy: Math.round(s * 0.40)
    readonly property int rc: Math.round(s * 0.13)          // the radius of the face
    readonly property int pl: Math.round(s * 0.23)          // a petal's length
    readonly property int pw: Math.round(Math.min(s * 0.12, 2 * Math.PI * (rc + pl / 2) / Math.max(petals, 1) * 0.8))
    readonly property int ground: height - Math.round(s * 0.06)
    readonly property int stroke: Math.max(3, Math.round(s * 0.008))

    // The stem and two leaves.
    Rectangle {
        x: fl.cx - Math.round(width / 2); y: fl.cy; width: Math.max(6, Math.round(fl.s * 0.035)); height: fl.ground - fl.cy
        color: Theme.good
    }
    Repeater {
        model: 2
        Item {
            x: fl.cx; y: Math.round(fl.ground - fl.s * (index === 0 ? 0.1 : 0.19))
            rotation: index === 0 ? -55 : 55
            Rectangle {
                x: -Math.round(width / 2); y: -height
                width: Math.round(fl.s * 0.08); height: Math.round(fl.s * 0.2); radius: width / 2; antialiasing: true
                color: Theme.goodFill; border.width: fl.stroke; border.color: Theme.ink
            }
        }
    }

    // The ground.
    Rectangle {
        x: Math.round(fl.s * 0.04); y: fl.ground; width: fl.s - 2 * x; height: fl.stroke * 2; radius: height / 2
        antialiasing: true; color: Theme.ink
    }

    // The petals, round the face. Petal k falls with miss k + 1.
    Repeater {
        model: fl.petals
        Item {
            x: fl.cx; y: fl.cy
            rotation: index * 360 / fl.petals
            readonly property bool gone: index < fl.lost
            Item {
                id: spot
                x: -Math.round(fl.pw / 2); y: -fl.rc - fl.pl + Math.round(fl.s * 0.015)
                width: fl.pw; height: fl.pl
                Rectangle {
                    anchors.fill: parent; radius: width / 2; antialiasing: true
                    visible: !parent.parent.gone
                    color: Theme.on ? Theme.rose : Theme.paper
                    border.width: fl.stroke; border.color: Theme.ink
                }
                Clean { look: spot.parent.gone ? "gone" : "here" }
            }
        }
    }

    // The fallen petals, on the ground left and right of the stem, in the order they fell: a small pile each side.
    readonly property real step: Math.min(0.11, 0.28 / Math.max(1, Math.ceil(petals / 2) - 1))
    Repeater {
        model: fl.petals
        Item {
            readonly property int side: index % 2 === 0 ? -1 : 1
            readonly property int j: Math.floor(index / 2)
            visible: index < fl.lost
            x: Math.round(fl.cx + side * (fl.s * 0.1 + j * fl.s * fl.step))
            y: Math.round(fl.ground - fl.pw * 0.3)
            rotation: side * [82, 74, 86, 78, 70][j % 5]
            Rectangle {
                x: -Math.round(width / 2); y: -Math.round(height / 2)
                width: Math.round(fl.pw * 0.6); height: Math.round(fl.pl * 0.6); radius: width / 2; antialiasing: true
                color: Theme.on ? Theme.rose : Theme.paper
                border.width: fl.stroke; border.color: Theme.ink
            }
        }
    }

    // The face.
    Rectangle {
        id: face
        x: fl.cx - fl.rc; y: fl.cy - fl.rc; width: 2 * fl.rc; height: width; radius: fl.rc; antialiasing: true
        color: Theme.on ? Theme.yellow : Theme.grey1
        border.width: fl.stroke; border.color: Theme.ink
        Canvas {
            id: faceDrawing
            anchors.fill: parent
            antialiasing: true
            readonly property string mood: fl.mood
            readonly property string look: mood + " " + width + "x" + height
            onLookChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset()
                g.scale(width, height)
                g.strokeStyle = Theme.ink; g.fillStyle = Theme.ink
                g.lineWidth = 0.07; g.lineCap = "round"; g.lineJoin = "round"
                const eye = (x) => {
                    g.beginPath()
                    if (mood === "sad") { g.moveTo(x - 0.08, 0.42); g.lineTo(x + 0.08, 0.42); g.stroke() }
                    else if (mood === "happy") { g.arc(x, 0.44, 0.08, Math.PI, 2 * Math.PI); g.stroke() }
                    else { g.arc(x, 0.40, 0.065, 0, 2 * Math.PI); g.fill() }
                }
                eye(0.34); eye(0.66)
                g.beginPath()
                if (mood === "happy") {
                    g.arc(0.5, 0.56, 0.22, 0, Math.PI); g.closePath(); g.fill()
                } else if (mood === "worry") {
                    g.arc(0.5, 0.68, 0.08, 0, 2 * Math.PI); g.stroke()
                } else if (mood === "sad") {
                    g.arc(0.5, 0.86, 0.2, 1.2 * Math.PI, 1.8 * Math.PI); g.stroke()
                } else {
                    g.arc(0.5, 0.5, 0.24, 0.18 * Math.PI, 0.82 * Math.PI); g.stroke()
                }
            }
        }
        Clean { look: fl.mood }
    }
}
