package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"gamespaper/link"
)

// setSettings is "entry --set DIR key=value ...", run by install.sh on the tablet: it changes the named fields
// of room.json and keeps the others (the device key above all, so a new install keeps this tablet's place).
// Keys: room (host:port), start (the switch page's button address), name, label.
func setSettings(dir string, args []string, w io.Writer) error {
	s := link.LoadSettings(dir)
	for _, a := range args {
		k, v, ok := strings.Cut(a, "=")
		if !ok {
			return fmt.Errorf("%q is not key=value", a)
		}
		switch k {
		case "room":
			x, err := link.ParseAddress(v)
			if err != nil {
				return err
			}
			s.Address = x
		case "start":
			if len(v) > 200 || !strings.HasPrefix(v, "http://") {
				return errors.New("start wants a plain http address")
			}
			s.Start = v
		case "name":
			n, err := link.CleanName(v)
			if err != nil {
				return err
			}
			s.Name = n
		case "label":
			if !link.ValidLabel(v) {
				return errors.New("a room label has 1 to 30 letters, digits, spaces, dots, apostrophes or hyphens")
			}
			s.Label = v
		default:
			return fmt.Errorf("unknown setting %q", k)
		}
	}
	if err := link.SaveSettings(dir, s); err != nil {
		return err
	}
	got := link.LoadSettings(dir)
	fmt.Fprintf(w, "room %q, start %q, name %q, label %q, device key kept: %v\n", got.Address, got.Start, got.Name,
		got.Label, got.Key != "")
	return nil
}
