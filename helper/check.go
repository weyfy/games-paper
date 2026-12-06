package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"gamespaper/kit"
)

// selfCheck starts every game with its defaults, saves it and loads the save again.
// install.sh runs it on the tablet ("entry --check"): it proves the helper runs on that processor.
// It writes no file and opens no connection.
func selfCheck(defs []kit.Def, out io.Writer) error {
	for i, d := range defs {
		t := time.Now()
		g, err := d.New(json.RawMessage("{}"), kit.Rand(uint64(i)+1, 7))
		if err != nil {
			return fmt.Errorf("%s: new game: %w", d.ID, err)
		}
		b, err := g.Save()
		if err != nil {
			return fmt.Errorf("%s: save: %w", d.ID, err)
		}
		if _, err := d.Load(b); err != nil {
			return fmt.Errorf("%s: load of its own save: %w", d.ID, err)
		}
		fmt.Fprintf(out, "%-10s ok  %4d ms\n", d.ID, time.Since(t).Milliseconds())
	}
	fmt.Fprintf(out, "all %d games ok\n", len(defs))
	return nil
}
