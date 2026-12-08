package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A Canvas paints again only when what it shows changes (docs/refresh.md): it names what it shows in one string,
// `look` (its kind, its colour, its size), and repaints on onLookChanged and nowhere else. No repaint comes from a
// timer, from onWidthChanged or from another signal, so a page at rest paints nothing and a turn of the tablet
// paints each drawing once. canvasKept names each kept case ("file: Canvas id" or "file: line") and why: only the
// pen's own line, which paints each piece of a stroke as the pen moves. A stale entry fails too.
var canvasKept = map[string]string{
	"shell/PenPad.qml: Canvas live": "the line under the pen: each pen move paints its piece at once",
	"shell/PenPad.qml: function wipeNow() { segs = []; wipe = true; dirty = false; requestPaint() }":           "the pen's line goes when the view has its strokes",
	"shell/PenPad.qml: live.segs.push([lx, ly, lx, ly, pad.colour, pad.thick]); live.requestPaint()":           "the pen touches down: its dot paints at once",
	"shell/PenPad.qml: live.segs.push([lx, ly, x, y, pad.colour, pad.thick]); live.requestPaint()":             "the pen moves: its piece paints at once",
	"games/pentest/Page.qml: Canvas canvas":                                                                    "the pen test's sheet: each pen move paints its piece at once",
	"games/pentest/Page.qml: function clearAll() { segs = []; wipe = true; page.strokes = 0; requestPaint() }": "Clear wipes the sheet",
	"games/pentest/Page.qml: canvas.requestPaint()":                                                            "the pen moves: its piece paints at once",
}

var (
	canvasElement = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.])Canvas\s*\{`)
	canvasLook    = regexp.MustCompile(`(?m)^\s*(?:readonly\s+)?property\s+string\s+look\s*:`)
	canvasOnLook  = regexp.MustCompile(`(?m)^\s*onLookChanged\s*:\s*requestPaint\(\)\s*$`)
	canvasID      = regexp.MustCompile(`(?m)^\s*id\s*:\s*(\w+)`)
)

// canvasProblems lists the faults of one QML file; kept entries it used go into used.
func canvasProblems(name, src string, kept map[string]string, used map[string]bool) []string {
	var out []string
	keep := func(key string) bool {
		if _, ok := kept[key]; ok {
			used[key] = true
			return true
		}
		return false
	}
	for _, at := range canvasElement.FindAllStringIndex(src, -1) {
		own := ownText(block(src[at[1]-1:]))
		id := "?"
		if m := canvasID.FindStringSubmatch(own); m != nil {
			id = m[1]
		}
		if keep(name + ": Canvas " + id) {
			continue
		}
		if !canvasLook.MatchString(own) || !canvasOnLook.MatchString(own) {
			out = append(out, name+": Canvas "+id+" has no `property string look` with `onLookChanged: requestPaint()`")
		}
	}
	for _, line := range strings.Split(src, "\n") {
		if !strings.Contains(line, "requestPaint(") || canvasOnLook.MatchString(line) {
			continue
		}
		if l := strings.TrimSpace(line); !keep(name + ": " + l) {
			out = append(out, name+": repaints outside onLookChanged: "+l)
		}
	}
	return out
}

func TestCanvasPaintsOnlyWhenItsLookChanges(t *testing.T) {
	used := map[string]bool{}
	n := 0
	for _, root := range []string{"../shell", "../games"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".qml") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if canvasElement.Match(b) {
				n++
			}
			for _, e := range canvasProblems(filepath.ToSlash(strings.TrimPrefix(p, "../")), string(b), canvasKept, used) {
				t.Error(e)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n < 10 {
		t.Fatalf("found %d QML files with a Canvas: the walk missed the screen", n)
	}
	for key := range canvasKept {
		if !used[key] {
			t.Errorf("canvasKept: %q is no longer in the source; remove the entry", key)
		}
	}
}

func TestCanvasCheckSeesRepaints(t *testing.T) {
	src := `Item {
    Canvas {
        id: good
        readonly property string look: kind + width
        onLookChanged: requestPaint()
        onPaint: { }
    }
    Canvas {
        id: bad
        onWidthChanged: requestPaint()
    }
    Timer { onTriggered: good.requestPaint() }
    component Dot: Canvas { property string look: "x"; onPaint: { } }
}`
	got := canvasProblems("x.qml", src, map[string]string{}, map[string]bool{})
	want := []string{
		"x.qml: Canvas bad has no `property string look` with `onLookChanged: requestPaint()`",
		"x.qml: Canvas ? has no `property string look` with `onLookChanged: requestPaint()`",
		"x.qml: repaints outside onLookChanged: onWidthChanged: requestPaint()",
		"x.qml: repaints outside onLookChanged: Timer { onTriggered: good.requestPaint() }",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
