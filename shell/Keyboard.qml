pragma Singleton
import QtQuick

// Who takes the keys of a keyboard cover. A button's key (Btn.keys) is a shortcut of the whole window, so it
// would answer behind a sheet. While a sheet or the rules are open, they hold the keys: only buttons inside the
// holder answer, and the holder's focus takes every other key, so nothing reaches the page behind it. A stack:
// when the top one closes, the one under it holds the keys again.
QtObject {
    property var stack: []
    readonly property Item holder: {
        const s = stack.filter(i => !!i)
        return s.length ? s[s.length - 1] : null
    }
    function take(item) { stack = stack.filter(i => !!i && i !== item).concat([item]) }
    function give(item) { if (stack.indexOf(item) >= 0) stack = stack.filter(i => !!i && i !== item) }
    // True when item's keys may answer: nothing holds the keys, or item stands inside the holder.
    function allows(item) {
        const h = holder
        if (!h) return true
        for (let p = item; p; p = p.parent) if (p === h) return true
        return false
    }
}
