package pairs

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The card pictures (games/pairs/art/<set>/, docs/pictures.md): one drawing per picture the helper deals and the
// card back, each drawn by tools/make-pictures.sh at every size the cards show, in colour and grey, from the
// current source. Page.qml names the pictures in the helper's order.
var artSizes = []int{152, 184, 232, 280}

func TestArtIsComplete(t *testing.T) {
	all, _ := filepath.Glob("art/*")
	var sets []string
	for _, d := range all {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			sets = append(sets, d)
		}
	}
	if len(sets) == 0 {
		t.Fatal("no picture set in art/")
	}
	page, err := os.ReadFile("Page.qml")
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range sets {
		name := filepath.Base(set)
		svgs, _ := filepath.Glob(filepath.Join(set, "*.svg"))
		var faces []string
		for _, s := range svgs {
			if filepath.Base(s) != "back.svg" {
				faces = append(faces, s)
			}
		}
		if len(faces) != Shapes {
			t.Errorf("%s: %d pictures, want %d (Shapes)", name, len(faces), Shapes)
		}
		hashes, err := os.ReadFile(filepath.Join("art", name+".sha256"))
		if err != nil {
			t.Errorf("%s: no hash file; run tools/make-pictures.sh", name)
		}
		re := regexp.MustCompile(`^(\d\d)-([a-z]+)\.svg$`)
		for i, s := range faces {
			m := re.FindStringSubmatch(filepath.Base(s))
			if m == nil || m[1] != fmt.Sprintf("%02d", i) {
				t.Errorf("%s: %s is not named %02d-<name>.svg", name, filepath.Base(s), i)
				continue
			}
			if !bytes.Contains(page, []byte(`"`+m[2]+`"`)) {
				t.Errorf("%s: Page.qml does not name %q", name, m[2])
			}
		}
		for _, s := range append(faces, filepath.Join(set, "back.svg")) {
			src, err := os.ReadFile(s)
			if err != nil {
				t.Errorf("%v", err)
				continue
			}
			if !bytes.Contains(src, []byte(`viewBox="0 0 96 96"`)) {
				t.Errorf("%s: the view box is not 0 0 96 96", s)
			}
			sum := sha256.Sum256(src)
			if !strings.Contains(string(hashes), hex.EncodeToString(sum[:])+"  "+filepath.Base(s)+"\n") {
				t.Errorf("%s: changed after its PNG files were drawn; run tools/make-pictures.sh", s)
			}
			base := strings.TrimSuffix(s, ".svg")
			for _, z := range artSizes {
				for _, p := range []string{fmt.Sprintf("%s-%d.png", base, z), fmt.Sprintf("%s-%d-grey.png", base, z)} {
					if bad := pngCheck(p, z); bad != "" {
						t.Errorf("%s: %s", p, bad)
					}
				}
			}
		}
	}
}

// pngCheck: "" when the file is a PNG of size x size with image chunks only (no time, no text).
func pngCheck(path string, size int) string {
	ok := map[string]bool{"IHDR": true, "PLTE": true, "tRNS": true, "IDAT": true, "IEND": true,
		"gAMA": true, "cHRM": true, "sRGB": true, "sBIT": true, "bKGD": true, "pHYs": true}
	data, err := os.ReadFile(path)
	if err != nil {
		return err.Error()
	}
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) || len(data) < 24 {
		return "not a PNG"
	}
	if w, h := binary.BigEndian.Uint32(data[16:20]), binary.BigEndian.Uint32(data[20:24]); int(w) != size || int(h) != size {
		return fmt.Sprintf("size %dx%d, want %d", w, h, size)
	}
	for i := 8; i+8 <= len(data); {
		n := int(binary.BigEndian.Uint32(data[i : i+4]))
		if k := string(data[i+4 : i+8]); !ok[k] {
			return "chunk " + k
		}
		i += 12 + n
	}
	return ""
}
