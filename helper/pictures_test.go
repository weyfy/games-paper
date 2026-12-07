package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The sizes at which the shell shows a picture (GamePic.qml): each PNG is drawn at the size it is shown.
var pictureSizes = []int{96, 144}

// The PNG chunks a picture may hold: image and colour chunks only, no time and no text.
var pictureChunks = map[string]bool{"IHDR": true, "PLTE": true, "tRNS": true, "IDAT": true, "IEND": true,
	"gAMA": true, "cHRM": true, "sRGB": true, "sBIT": true, "bKGD": true, "pHYs": true}

// pngProblems returns what is wrong with the PNG at path: its size is not size x size, or it holds a chunk
// outside pictureChunks.
func pngProblems(path string, size int) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{err.Error()}
	}
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) || len(data) < 24 {
		return []string{"not a PNG"}
	}
	var bad []string
	if w, h := binary.BigEndian.Uint32(data[16:20]), binary.BigEndian.Uint32(data[20:24]); w != uint32(size) || h != uint32(size) {
		bad = append(bad, "size "+strconv.Itoa(int(w))+"x"+strconv.Itoa(int(h))+"; want "+strconv.Itoa(size)+"x"+strconv.Itoa(size))
	}
	for i := 8; i+8 <= len(data); {
		n := int(binary.BigEndian.Uint32(data[i : i+4]))
		if kind := string(data[i+4 : i+8]); !pictureChunks[kind] {
			bad = append(bad, "chunk "+kind)
		}
		i += 12 + n
	}
	return bad
}

// pictureProblems checks one picture: svg is its source, prefix the start of its PNG names, hash the file
// with the sha256 of the source the PNG files were drawn from.
func pictureProblems(svg, prefix, hash string) []string {
	src, err := os.ReadFile(svg)
	if err != nil {
		return []string{"no picture: " + err.Error()}
	}
	var bad []string
	if !bytes.Contains(src, []byte(`viewBox="0 0 96 96"`)) {
		bad = append(bad, svg+": the view box is not 0 0 96 96")
	}
	sum := sha256.Sum256(src)
	stored, err := os.ReadFile(hash)
	if err != nil || !strings.HasPrefix(string(stored), hex.EncodeToString(sum[:])+" ") {
		bad = append(bad, svg+": changed after its PNG files were drawn; run tools/make-pictures.sh")
	}
	for _, s := range pictureSizes {
		for _, p := range []string{prefix + "-" + strconv.Itoa(s) + ".png", prefix + "-" + strconv.Itoa(s) + "-grey.png"} {
			for _, b := range pngProblems(p, s) {
				bad = append(bad, p+": "+b)
			}
		}
	}
	return bad
}

// Every game of games.list has its picture, drawn at each size from the current source, and the room has a copy.
func TestEveryGameHasPicture(t *testing.T) {
	list, err := os.ReadFile("../games.list")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(list), "\n") {
		id := strings.TrimSpace(line)
		if id == "" || strings.HasPrefix(id, "#") {
			continue
		}
		dir := "../games/" + id + "/"
		for _, b := range pictureProblems(dir+"tile.svg", dir+"tile", dir+"tile.sha256") {
			t.Errorf("%s: %s", id, b)
		}
	}
	for _, b := range pictureProblems("../tools/pics/colours.svg", "../shell/pics/colours", "../tools/pics/colours.sha256") {
		t.Errorf("colour test: %s", b)
	}
}

// Every picture source, also of a game not in this copy's list, is drawn and copied to the room.
func TestPicturesAreCurrent(t *testing.T) {
	svgs, err := filepath.Glob("../games/*/tile.svg")
	if err != nil || len(svgs) == 0 {
		t.Fatalf("no pictures: %v", err)
	}
	for _, svg := range svgs {
		id := filepath.Base(filepath.Dir(svg))
		dir := filepath.Dir(svg) + "/"
		for _, b := range pictureProblems(svg, dir+"tile", dir+"tile.sha256") {
			t.Errorf("%s: %s", id, b)
		}
		src, _ := os.ReadFile(svg)
		if room, err := os.ReadFile("../room/web/pics/" + id + ".svg"); err != nil || !bytes.Equal(room, src) {
			t.Errorf("%s: room/web/pics/%s.svg is not a copy of its tile.svg; run tools/make-pictures.sh", id, id)
		}
	}
}

// The check finds a wrong size, a text chunk and a changed source.
func TestPictureProblems(t *testing.T) {
	dir := t.TempDir()
	png := func(w, h uint32, kinds ...string) []byte {
		b := []byte("\x89PNG\r\n\x1a\n")
		ihdr := make([]byte, 13)
		binary.BigEndian.PutUint32(ihdr[0:], w)
		binary.BigEndian.PutUint32(ihdr[4:], h)
		chunk := func(kind string, body []byte) {
			b = binary.BigEndian.AppendUint32(b, uint32(len(body)))
			b = append(b, kind...)
			b = append(b, body...)
			b = append(b, 0, 0, 0, 0)
		}
		chunk("IHDR", ihdr)
		for _, k := range kinds {
			chunk(k, []byte("x"))
		}
		chunk("IEND", nil)
		return b
	}
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	svg := []byte(`<svg viewBox="0 0 96 96"></svg>`)
	sum := sha256.Sum256(svg)
	write("tile.svg", svg)
	write("tile.sha256", []byte(hex.EncodeToString(sum[:])+"  tile.svg\n"))
	for _, s := range pictureSizes {
		write("tile-"+strconv.Itoa(s)+".png", png(uint32(s), uint32(s), "IDAT"))
		write("tile-"+strconv.Itoa(s)+"-grey.png", png(uint32(s), uint32(s), "IDAT"))
	}
	p := filepath.Join(dir, "tile")
	if bad := pictureProblems(p+".svg", p, p+".sha256"); len(bad) != 0 {
		t.Fatalf("a good picture has problems: %v", bad)
	}
	write("tile-96.png", png(95, 96, "IDAT", "tEXt"))
	write("tile.svg", []byte(`<svg viewBox="0 0 96 96"><g/></svg>`))
	bad := strings.Join(pictureProblems(p+".svg", p, p+".sha256"), "\n")
	for _, want := range []string{"size 95x96", "chunk tEXt", "changed after"} {
		if !strings.Contains(bad, want) {
			t.Errorf("no %q in:\n%s", want, bad)
		}
	}
}
