import QtQuick

// A letter pad for a name (Settings: this tablet's name). The field above the keys shows the name with a drawn
// caret. A name has 1 to 12 letters, digits, spaces or hyphens; letters include the accented Latin ones (the
// "àé" page). A word starts with a capital, the rest is small: Shift turns the next letter. The helper checks
// the name again (link.CleanName); this pad only keeps what can be right.
Column {
    id: k
    property real u: 1
    property string text: ""
    property int max: 12
    property string page: "abc" // abc, accents, digits
    property bool shift: false
    readonly property bool upper: (text === "" || /[ -]$/.test(text)) !== shift
    spacing: Math.round(14 * u)

    function put(c) {
        if (text.length >= max) return
        if ((c === " " || c === "-") && (text === "" || /[ -]$/.test(text))) return
        text += c
        shift = false
    }
    readonly property var rows: page === "digits" ? ["1234567890"]
        : page === "accents" ? ["àáâäãåæç", "èéêëìíîï", "ñòóôöõøœ", "ùúûüýÿßš"]
        : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]

    // The field: the name, then the caret.
    Rectangle {
        width: parent.width; height: Math.round(Theme.touch * k.u)
        radius: Math.round(10 * k.u); antialiasing: true
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        Row {
            anchors.left: parent.left; anchors.leftMargin: Math.round(24 * k.u); anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(4 * k.u)
            Label { anchors.verticalCenter: parent.verticalCenter; font.bold: true; font.pixelSize: Math.round(Theme.big * k.u); text: k.text }
            Rectangle { anchors.verticalCenter: parent.verticalCenter; width: Math.round(4 * k.u); height: Math.round(56 * k.u); color: Theme.ink }
        }
        Label {
            anchors.right: parent.right; anchors.rightMargin: Math.round(24 * k.u); anchors.verticalCenter: parent.verticalCenter
            font.pixelSize: Math.round(Theme.small * k.u); color: Theme.grey3; text: k.text.length + " of " + k.max
        }
    }
    readonly property int keyW: Math.floor((width - 9 * Math.round(14 * u)) / 10)
    // The keys. Their letters change in place (Shift, capitals after a space, the abc/àé/123 pages): the keys
    // draw from black once when that happens (shell/Clean.qml, docs/refresh.md), so no ghost of the other
    // letters stays. A letter typed with the same keys showing changes only the field above.
    Item {
        width: parent.width; height: keys.height
        Column {
            id: keys
            width: parent.width
            spacing: k.spacing
            Repeater {
                model: k.rows
                Row {
                    spacing: Math.round(14 * k.u)
                    Repeater {
                        model: modelData.split("")
                        Btn {
                            u: k.u; width: k.keyW
                            text: k.upper ? modelData.toUpperCase() : modelData
                            onClicked: k.put(k.upper ? modelData.toUpperCase() : modelData)
                        }
                    }
                }
            }
            Row {
                spacing: Math.round(14 * k.u)
                Btn { u: k.u; quiet: true; width: Math.round(k.keyW * 1.5); text: "Shift"; on: k.shift; visible: k.page !== "digits"; onClicked: k.shift = !k.shift }
                Btn { u: k.u; quiet: true; width: Math.round(k.keyW * 1.3); text: k.page === "abc" ? "àé" : "abc"; onClicked: k.page = k.page === "abc" ? "accents" : "abc" }
                Btn { u: k.u; quiet: true; width: Math.round(k.keyW * 1.3); text: k.page === "digits" ? "abc" : "123"; onClicked: k.page = k.page === "digits" ? "abc" : "digits" }
                Btn { u: k.u; quiet: true; width: Math.round(k.keyW * 2.2); text: "Space"; onClicked: k.put(" ") }
                Btn { u: k.u; quiet: true; width: k.keyW; text: "-"; onClicked: k.put("-") }
                Btn { u: k.u; quiet: true; width: Math.round(k.keyW * 1.6); text: "Delete"; onClicked: { k.text = k.text.slice(0, -1); k.shift = false } }
            }
        }
        Clean { look: k.page + (k.upper ? "A" : "a") }
    }
}
