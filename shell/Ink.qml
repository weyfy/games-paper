import QtQuick

// The screen's refresh mode for the area this item covers.
// First choice: AppLoad's DisplayMethodArea (net.asivery.ApploadUtils; on the tablet AppLoad maps it to
// xochitl's screen modes). Second: xochitl's own ScreenModeItem.
// In AppLoad's PC emulator DisplayMethodArea is a stub that only logs: `backend` then says "emulator".
// `method` is one of "", "UFast", "Fast", "Animate", "Content", "UI"; "" leaves the screen's normal mode.
Item {
    id: root
    property string method: ""
    property string backend: "none"
    property var item: null
    readonly property var apploadNames: ["UFast", "Fast", "Animate", "Content", "UI"]
    // xochitl's ScreenModeItem knows three modes; the nearest one for each name.
    readonly property var xochitlNames: ({ UFast: "Mono", Fast: "Mono", Animate: "Animation", Content: "Content", UI: "Content" })

    function apply() {
        if (!item) return
        item.visible = method !== ""
        if (method === "") return
        if (backend === "xochitl") item.mode = item[xochitlNames[method]]
        else item.displayMethod = apploadNames.indexOf(method)
    }
    onMethodChanged: apply()

    Component.onCompleted: {
        let emulator = false
        try {
            Qt.createQmlObject("import net.asivery.AppLoad 1.0\nimport QtQuick\nQtObject { property var e: AppLoadEmuOnly }", root, "EmuCheck").destroy()
            emulator = true
        } catch (e) {}
        try {
            item = Qt.createQmlObject("import net.asivery.ApploadUtils\nDisplayMethodArea { anchors.fill: parent; visible: false }", root, "Ink")
            backend = emulator ? "emulator" : "AppLoad"
        } catch (e) {
            for (const type of ["ScreenModeItem", "EPScreenModeItem"]) {
                try {
                    item = Qt.createQmlObject("import xofm.libs.epaper\n" + type + " { anchors.fill: parent; visible: false }", root, "Ink")
                    backend = "xochitl"
                    break
                } catch (e2) {}
            }
        }
        console.info("Ink: " + backend)
        apply()
    }
}
