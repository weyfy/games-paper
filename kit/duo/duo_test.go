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
