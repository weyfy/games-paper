package main

import (
	"strings"
	"testing"
)

// Each long container of tools/ stops itself: the command inside it runs under timeout(1) with the limit of
// GAMESPAPER_TIME_LIMIT, or the script's default. That a test file over the limit ends the run with exit 124 shows
//
//	GAMESPAPER_TIME_LIMIT=5s tools/qml-test.sh tools/qmltest/limit/wait.qml
func TestToolsStopAfterATimeLimit(t *testing.T) {
	cases := []struct {
		script, def string
		args        []string
	}{
		{"qml-test.sh", "10m", []string{"tools/qmltest/tst_x.qml"}},
		{"make-art.sh", "20m", nil},
		{"make-pictures.sh", "60m", nil},
		{"emulate.sh", "2h", []string{"start"}},
	}
	for _, c := range cases {
		root := toolTree(t, c.script)
		for _, limit := range []string{"", "7s"} {
			want := c.def
			if limit != "" {
				want = limit
			}
			code, errOut, calls := runTool(t, root, []string{"GAMESPAPER_TIME_LIMIT=" + limit}, append([]string{c.script}, c.args...)...)
			run := runCall(calls)
			if code != 0 || run == "" {
				t.Errorf("%s: exit %d, error %q, no docker run", c.script, code, errOut)
				continue
			}
			// The limit is a value the container gets (inside the qml-test loop) or the head of its command.
			inside := strings.Contains(run, "timeout -k 30s "+want+" ") ||
				strings.Contains(run, "-e TIME_LIMIT="+want+" ") && strings.Contains(run, `timeout -k 30s "$TIME_LIMIT" `)
			if !inside {
				t.Errorf("%s, GAMESPAPER_TIME_LIMIT=%q: the container runs without the limit %s: %s", c.script, limit, want, run)
			}
		}
	}
}
