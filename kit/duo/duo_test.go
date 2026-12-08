package duo

import (
	"encoding/json"
	"testing"
)

func TestLinkedOptions(t *testing.T) {
	for opts, want := range map[string]bool{`{"mode":"linked"}`: true, `{"mode":"two"}`: false, `{}`: false, `[`: false, `"linked"`: false} {
		if linked(json.RawMessage(opts)) != want {
			t.Errorf("linked(%s) is not %v", opts, want)
		}
	}
	for data, want := range map[string]bool{`{"duo":{}}`: true, `{"mode":"two"}`: false, `[]`: false, `x`: false} {
		if isSave([]byte(data)) != want {
			t.Errorf("isSave(%s) is not %v", data, want)
		}
	}
}

// Pass takes {"mode":"linked"} and the keys it names, and nothing else (M7 of the 0.6.0 review).
func TestPassRefusesOtherKeys(t *testing.T) {
	two := Pass("dice", "goal")
	for opts, want := range map[string]string{
		`{"mode":"linked"}`:                         `{"mode":"two"}`,
		`{"mode":"linked","dice":"real"}`:           `{"dice":"real","mode":"two"}`,
		`{"mode":"linked","dice":"real","goal":50}`: `{"dice":"real","goal":50,"mode":"two"}`,
	} {
		got, err := two(json.RawMessage(opts))
		if err != nil || string(got) != want {
			t.Errorf("%s: %s, %v; want %s", opts, got, err, want)
		}
	}
	for _, opts := range []string{
		`{"mode":"linked","players":[{"colour":0,"tablet":true}]}`,
		`{"mode":"linked","dice":"real","seed":1}`,
		`{"mode":"linked","Dice":"real"}`,
		`{"mode":"two"}`,
		`{"dice":"real"}`,
		`{}`,
		`[]`,
	} {
		if got, err := two(json.RawMessage(opts)); err == nil {
			t.Errorf("%s passes as %s", opts, got)
		}
	}
}
