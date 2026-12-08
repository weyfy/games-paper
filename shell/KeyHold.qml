import QtQuick

// A card over the page holds the keys of a keyboard cover while `on`, as a Sheet does (Keyboard.qml): only buttons
// inside `holder` answer, every other key stops here, so a typed letter, digit or Backspace changes nothing in the
// game behind the card. When the card goes, the page gets its focus back. Put it inside the card:
//   KeyHold { holder: card; on: card.visible }
Item {
    id: h
    property Item holder: parent
    property bool on: false
    // Where the keys were each time the card took them, newest last. The keys go back to the newest one that shows
    // when the card goes: the rules opened over the card leave their hidden reader here, and the page comes after it.
    property var before: []
    function back() {
        for (let i = before.length - 1; i >= 0; i--) if (before[i] && before[i].visible) return before[i]
        return null
    }
    function hold() {
        const f = Window.activeFocusItem
        if (f && f !== h) before = before.filter(i => !!i && i !== f).concat([f]).slice(-4)
        Keyboard.take(holder)
        forceActiveFocus()
    }
    function release() {
        Keyboard.give(holder)
        const b = back()
        // The page is hidden (the rules over the card): its place stays for the next hold, or for the focus that
        // comes back here when the rules close (onActiveFocusChanged).
        if (!b) return
        if (activeFocus || !Window.activeFocusItem) b.forceActiveFocus()
        else {
            // A sheet opened from the card is still open: on close it gives the focus to the page, not to this card.
            for (const s of Keyboard.stack) if (s && s.focusBefore === h) s.focusBefore = b
        }
        before = []
    }
    onOnChanged: on ? hold() : release()
    // The focus came back to a card that has gone (the rules closed after the card went behind them): on to the page.
    onActiveFocusChanged: if (activeFocus && !on) Qt.callLater(() => {
        const b = h.activeFocus && !h.on ? h.back() : null
        if (b) { b.forceActiveFocus(); h.before = [] }
    })
    // Built already on (a page opened on a card): after the page has set its own focus.
    Component.onCompleted: if (on) Qt.callLater(() => { if (h.on && !h.activeFocus) h.hold() })
    Component.onDestruction: Keyboard.give(holder)
    Keys.onPressed: (e) => e.accepted = true
}
