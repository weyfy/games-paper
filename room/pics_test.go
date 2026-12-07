package room

import (
	"strings"
	"testing"
)

// The page shows the game's picture; the room serves /pics/<id>.svg and nothing else under /pics/.
func TestGamePictures(t *testing.T) {
	r, _ := newRoom(t, Config{})
	if page := call(r, req{path: "/"}).body; !strings.Contains(page, `src="/pics/seabattle.svg"`) {
		t.Error("the page shows no picture beside the game's name")
	}
	x := must(t, call(r, req{path: "/pics/seabattle.svg"}), 200)
	if ct := x.hdr.Get("Content-Type"); ct != "image/svg+xml" {
		t.Errorf("picture served as %q", ct)
	}
	if x.hdr.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(x.hdr.Get("Content-Security-Policy"), "default-src") {
		t.Errorf("the picture lacks the room's headers: %v", x.hdr)
	}
	if !strings.HasPrefix(x.body, "<svg") {
		t.Errorf("not an SVG: %.40q", x.body)
	}
	for _, p := range []string{"/pics/", "/pics/nothere.svg", "/pics/Sea.svg", "/pics/../room.css", "/pics/a/b.svg",
		"/pics/seabattle.svg/", "/pics/.svg", "/pics/seabattle.png"} {
		if x := call(r, req{path: p}); x.code == 200 {
			t.Errorf("%s: served", p)
		}
	}
}

func TestPicPath(t *testing.T) {
	for p, want := range map[string]bool{"/pics/seabattle.svg": true, "/pics/x1.svg": true, "/pics/1x.svg": false,
		"/pics/.svg": false, "/pics/a-b.svg": false, "/pics/a/b.svg": false, "/pic/a.svg": false,
		"/pics/" + strings.Repeat("a", 25) + ".svg": false} {
		if picPath(p) != want {
			t.Errorf("picPath(%q) = %v", p, !want)
		}
	}
}
