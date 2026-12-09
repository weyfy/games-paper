package crosstiles

import (
	"image"
	_ "image/png"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestPictureLook: the game's picture (tile.svg, its room copy and the drawn PNG files) has white tiles and lilac
// and mint squares: no fill of wood, sky, rose or red, and no pixel near those colours or near beige.
func TestPictureLook(t *testing.T) {
	allowed := map[string]bool{"#000": true, "#fff": true, "#b782cd": true, "#a1d87d": true, "none": true}
	fills := regexp.MustCompile(`fill="([^"]*)"`)
	for _, path := range []string{"tile.svg", "../../room/web/pics/crosstiles.svg"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fills.FindAllStringSubmatch(string(b), -1) {
			if !allowed[strings.ToLower(m[1])] {
				t.Errorf("%s: a fill %s; allowed are ink, paper, lilac and mint", path, m[1])
			}
		}
	}
	type rgb struct{ r, g, b int }
	banned := map[string]rgb{"wood": {0xe9, 0xc9, 0x8b}, "sky": {0x8b, 0xd0, 0xe5}, "rose": {0xff, 0xc0, 0xcb},
		"red": {0xb3, 0x3e, 0x39}, "beige": {0xf5, 0xf5, 0xdc}, "cream": {0xff, 0xfd, 0xd0}}
	for _, path := range []string{"tile-96.png", "tile-144.png"} {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		near := map[string]int{}
		bd := img.Bounds()
		for y := bd.Min.Y; y < bd.Max.Y; y++ {
			for x := bd.Min.X; x < bd.Max.X; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				if a < 0xf000 {
					continue
				}
				for name, c := range banned {
					dr, dg, db := int(r>>8)-c.r, int(g>>8)-c.g, int(b>>8)-c.b
					if dr*dr+dg*dg+db*db < 20*20 {
						near[name]++
					}
				}
			}
		}
		for name, n := range near {
			t.Errorf("%s: %d pixels of %s", path, n, name)
		}
	}
}
