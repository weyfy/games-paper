package main

import (
	"io"
	"testing"

	"gamespaper/link"
)

// install.sh --name and --room-label change their fields and keep the device key.
func TestSetSettingsKeepsTheKey(t *testing.T) {
	dir := t.TempDir()
	key := link.NewKey()
	if err := link.SaveSettings(dir, link.Settings{Address: "room.example:8116", Key: key, Name: "Anna"}); err != nil {
		t.Fatal(err)
	}
	if err := setSettings(dir, []string{"name=Ben", "label=the box"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	s := link.LoadSettings(dir)
	if s.Key != key || s.Name != "Ben" || s.Label != "the box" || s.Address != "room.example:8116" {
		t.Fatalf("%+v", s)
	}
	for _, bad := range [][]string{{"name=<b>"}, {"label=a\"b"}, {"room=8.8.8.8:53"}, {"start=file:///x"}, {"key=" + key},
		{"name"}, {"name=ABCDEFGHIJKLM"}} {
		if setSettings(dir, bad, io.Discard) == nil {
			t.Errorf("took %q", bad)
		}
	}
	if s2 := link.LoadSettings(dir); s2 != s {
		t.Fatalf("a refused change changed %+v", s2)
	}
}
