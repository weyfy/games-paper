package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The scripts of tools/ meet a stand-in for docker here: a shell script first on PATH that writes each call to a
// log (each call ends with the byte 0x1e, as a script given to a container holds new lines) and answers
// "network inspect" with true only for the networks in STANDIN_INTERNAL. No container runs.

const standInDocker = `#!/bin/sh
printf '%s\036' "$*" >> "$STANDIN_LOG"
if [ "$1" = network ] && [ "$2" = inspect ]; then
  for a; do last=$a; done
  for n in $STANDIN_INTERNAL; do if [ "$n" = "$last" ]; then echo true; exit 0; fi; done
  case " $STANDIN_KNOWN " in *" $last "*) echo false; exit 0 ;; esac
  echo "Error: network $last not found" >&2; exit 1
fi
exit 0
`

// toolTree copies the named scripts of tools/ into a new tree with the files they look for and gives the tree.
func toolTree(t *testing.T, scripts ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range []string{"dist/pc/gamespaper/backend/entry", "games/chess/pieces/wK.png", "icon.png",
		"games/fourrow/tile-96.png", "shell/pics/colours-96.png", "games/pairs/art/a/1-152.png"} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range scripts {
		b, err := os.ReadFile(filepath.Join("..", "tools", s))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "tools"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "tools", s), b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// runTool runs one script of the tree with the stand-in and gives its exit code, its error output and the docker calls.
func runTool(t *testing.T, root string, env []string, args ...string) (int, string, []string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(standInDocker), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "calls")
	cmd := exec.Command("bash", append([]string{filepath.Join(root, "tools", args[0])}, args[1:]...)...)
	cmd.Env = append(append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "STANDIN_LOG="+log), env...)
	var errOut strings.Builder
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if x, ok := err.(*exec.ExitError); ok {
		code = x.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	return code, errOut.String(), strings.Split(strings.TrimSuffix(string(b), "\x1e"), "\x1e")
}

// runCall: the "docker run" call of a log, or "".
func runCall(calls []string) string {
	for _, c := range calls {
		if strings.HasPrefix(c, "run ") {
			return c
		}
	}
	return ""
}

// The emulator joins no network but none or an internal one: an outside way (bridge, host, a network of the host's
// own) is refused with exit 2 before any container runs.
func TestEmulatorNetworkOnlyNoneOrInternal(t *testing.T) {
	root := toolTree(t, "emulate.sh")
	env := []string{"STANDIN_INTERNAL=roomnet", "STANDIN_KNOWN=bridge host outnet roomnet"}
	for _, c := range []struct {
		network string
		ok      bool
	}{{"", true}, {"none", true}, {"roomnet", true}, {"bridge", false}, {"host", false}, {"outnet", false}, {"gone", false}} {
		code, errOut, calls := runTool(t, root, append(env, "GAMESPAPER_NETWORK="+c.network), "emulate.sh", "start")
		run := runCall(calls)
		if c.ok {
			want := c.network
			if want == "" {
				want = "none"
			}
			if code != 0 || !strings.Contains(run, "--network "+want+" ") {
				t.Errorf("network %q: exit %d, run %q, error %q; want exit 0 and a run with --network %s", c.network, code, run, errOut, want)
			}
		} else if code != 2 || run != "" {
			t.Errorf("network %q: exit %d, run %q; want exit 2 and no docker run", c.network, code, run)
		}
	}
}
