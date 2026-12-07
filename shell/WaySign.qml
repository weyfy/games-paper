import QtQuick

// The signs of the ways to play, drawn from rounded rectangles (no font icons; colour is never the only sign):
// "tablet"  one tablet with a pen dot: against the tablet;
// "two"     two heads over one tablet: two people, one tablet;
// "tablets" two tablets overlapping: two tablets (also the small sign in a list tile's corner).
Item {
    id: s
    property string kind: "tablet"
    property color colour: Theme.ink
    property color fill: Theme.paper
    readonly property real w: Math.min(width, height)
    readonly property int stroke: Math.max(2, Math.round(w * 0.07))
    implicitWidth: 120; implicitHeight: 120

    // One tablet: a portrait slab with a screen line and a dot for the pen.
    Rectangle {
        radius: Math.round(width * 0.14); antialiasing: true; color: s.fill; border.width: s.stroke; border.color: s.colour
        visible: s.kind === "tablet"
        anchors.centerIn: parent; width: Math.round(s.w * 0.62); height: Math.round(s.w * 0.84)
        Rectangle { x: Math.round(parent.width * 0.2); y: Math.round(parent.height * 0.3); width: Math.round(parent.width * 0.6); height: s.stroke; color: s.colour }
        Rectangle { x: Math.round(parent.width * 0.2); y: Math.round(parent.height * 0.48); width: Math.round(parent.width * 0.42); height: s.stroke; color: s.colour }
        Rectangle {
            anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(parent.height * 0.68)
            width: Math.round(s.w * 0.14); height: width; radius: width / 2; antialiasing: true; color: s.colour
        }
    }
    // Two heads with shoulders, a landscape tablet between them.
    Item {
        visible: s.kind === "two"
        anchors.fill: parent
        Repeater {
            model: 2
            Item {
                x: Math.round(index === 0 ? s.w * 0.04 : s.w * 0.6); y: Math.round(s.w * 0.08)
                width: Math.round(s.w * 0.36); height: Math.round(s.w * 0.5)
                Rectangle {
                    anchors.horizontalCenter: parent.horizontalCenter
                    width: Math.round(parent.width * 0.52); height: width; radius: width / 2; antialiasing: true; color: s.colour
                }
                Rectangle {
                    anchors.bottom: parent.bottom; width: parent.width; height: Math.round(parent.height * 0.42)
                    radius: Math.round(height / 2); antialiasing: true; color: s.colour
                }
            }
        }
        Rectangle {
        radius: Math.round(width * 0.14); antialiasing: true; color: s.fill; border.width: s.stroke; border.color: s.colour
            anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(s.w * 0.62)
            width: Math.round(s.w * 0.7); height: Math.round(s.w * 0.32)
        }
    }
    // Two tablets: the back one up and left, the front one down and right, both drawn whole.
    Item {
        visible: s.kind === "tablets"
        anchors.fill: parent
        Rectangle { radius: Math.round(width * 0.14); antialiasing: true; color: s.fill; border.width: s.stroke; border.color: s.colour; x: Math.round(s.w * 0.06); y: Math.round(s.w * 0.04); width: Math.round(s.w * 0.5); height: Math.round(s.w * 0.68) }
        Rectangle {
        radius: Math.round(width * 0.14); antialiasing: true; color: s.fill; border.width: s.stroke; border.color: s.colour
            x: Math.round(s.w * 0.42); y: Math.round(s.w * 0.26); width: Math.round(s.w * 0.5); height: Math.round(s.w * 0.68)
            Rectangle {
                anchors.centerIn: parent
                width: Math.round(s.w * 0.12); height: width; radius: width / 2; antialiasing: true; color: s.colour
            }
        }
    }
}
