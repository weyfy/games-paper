package kit

import (
	"strings"
	"testing"
)

func TestDecodeStrict(t *testing.T) {
	var v struct {
		A int `json:"a"`
	}
	for _, bad := range []string{`{"a":1,"b":2}`, `{"a":1} {"a":2}`, `{"a":"x"}`, `[`, strings.Repeat(" ", MaxSave+1)} {
		if err := Decode([]byte(bad), &v); err == nil {
			t.Errorf("accepted %.30q", bad)
		}
	}
	if err := Decode([]byte(` {"a":7} `), &v); err != nil || v.A != 7 {
		t.Fatalf("good input: %v %v", v, err)
	}
	if err := Decode(nil, &v); err != nil {
		t.Fatalf("empty input means defaults: %v", err)
	}
}
