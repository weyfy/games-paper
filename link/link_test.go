package link

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
)

// Home addresses in these tests are built from their numbers. The public export refuses them as literal
// text, because a real one would be a house detail.
func v4(a, b, c, d byte) string { return netip.AddrFrom4([4]byte{a, b, c, d}).String() }

var (
	lan = v4(192, 168, 1, 5) // a device at home
	ten = v4(10, 0, 0, 2)    // another home range
	cgn = v4(100, 64, 0, 1)  // the shared carrier range: not a home address
)

func TestPrivate(t *testing.T) {
	yes := []string{"127.0.0.1", v4(10, 1, 2, 3), v4(172, 16, 0, 1), v4(172, 31, 255, 255), v4(192, 168, 0, 10),
		"169.254.1.1", "::1", "fd00::1", "fe80::1", "::ffff:c0a8:101"}
	no := []string{"8.8.8.8", cgn, v4(100, 127, 255, 254), "172.32.0.1", "192.0.2.10", "2001:db8::1",
		"0.0.0.0", "255.255.255.255", "224.0.0.1", "::"}
	for _, s := range yes {
		if !Private(netip.MustParseAddr(s)) {
			t.Errorf("%s is a home address", s)
		}
	}
	for _, s := range no {
		if Private(netip.MustParseAddr(s)) {
			t.Errorf("%s is not a home address", s)
		}
	}
	if Private(netip.Addr{}) {
		t.Error("the zero address is not private")
	}
}

func TestParseAddress(t *testing.T) {
	good := map[string]string{
		lan + ":8116":      lan + ":8116",
		"GamesRoom:8116":   "gamesroom:8116",
		"box.lan:80":       "box.lan:80",
		"[fd00::1]:8116":   "[fd00::1]:8116",
		ten + ":65535":     ten + ":65535",
		"[::ffff:a00:2]:1": ten + ":1",
	}
	for in, want := range good {
		got, err := ParseAddress(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q %v, want %q", in, got, err, want)
		}
	}
	bad := []string{"", lan, lan + ":", lan + ":0", lan + ":65536", lan + ":08116",
		lan + ":+80", "8.8.8.8:80", cgn + ":8116", "192.0.2.10:8116", "[2001:db8::1]:80",
		"[fe80::1%eth0]:80", "http://box:80", "box/x:80", "a_b:80", "-box:80", "box-:80", "a..b:80", ".box:80",
		"box:80/x", "box :80", "bo\x00x:80", "/etc/passwd:1", strings.Repeat("a", 64) + ":80",
		strings.Repeat("a.", 140) + "a:80", "box:80:90"}
	for _, in := range bad {
		if got, err := ParseAddress(in); err == nil {
			t.Errorf("%q was taken as %q", in, got)
		}
	}
}

func TestDialerRefusesOutsideAddresses(t *testing.T) {
	if privateOnly("tcp", "8.8.8.8:80", nil) == nil || privateOnly("tcp", cgn+":80", nil) == nil ||
		privateOnly("tcp", "nonsense", nil) == nil {
		t.Fatal("the dialer took an outside address")
	}
	if privateOnly("tcp", "127.0.0.1:80", nil) != nil || privateOnly("tcp6", "[fd00::2]:80", nil) != nil {
		t.Fatal("the dialer refused a home address")
	}
	if _, err := NewClient("8.8.8.8:80"); err == nil {
		t.Fatal("a client for an outside room")
	}
}

func TestParsersRefuseHostileMessages(t *testing.T) {
	big := `{"game":"seabattle","opts":{"x":"` + strings.Repeat("a", MaxBody) + `"}}`
	cases := []struct {
		name string
		f    func([]byte) error
		in   string
	}{
		{"new empty", wrap(ParseNew), ``},
		{"new oversize", wrap(ParseNew), big},
		{"new unknown field", wrap(ParseNew), `{"game":"seabattle","file":"/etc/passwd"}`},
		{"new bad id", wrap(ParseNew), `{"game":"Sea battle"}`},
		{"new id with a path", wrap(ParseNew), `{"game":"../../bin"}`},
		{"new options array", wrap(ParseNew), `{"game":"seabattle","opts":[]}`},
		{"new options string", wrap(ParseNew), `{"game":"seabattle","opts":"x"}`},
		{"new big options", wrap(ParseNew), `{"game":"seabattle","opts":{"x":"` + strings.Repeat("a", MaxOpts) + `"}}`},
		{"new two objects", wrap(ParseNew), `{"game":"a"}{"game":"b"}`},
		{"new not json", wrap(ParseNew), `game=a`},
		{"join short", wrap(ParseJoin), `{"code":"12345"}`},
		{"join letters", wrap(ParseJoin), `{"code":"12a456"}`},
		{"join number", wrap(ParseJoin), `{"code":123456}`},
		{"join unicode digits", wrap(ParseJoin), `{"code":"١٢٣٤٥٦"}`},
		{"join newline", wrap(ParseJoin), `{"code":"123456\n"}`},
		{"act no number", wrap(ParseAct), `{"act":{"shot":1}}`},
		{"act negative", wrap(ParseAct), `{"n":-1,"act":{"shot":1}}`},
		{"act float", wrap(ParseAct), `{"n":1.5,"act":{"shot":1}}`},
		{"act huge", wrap(ParseAct), `{"n":99999999999999999999,"act":{"shot":1}}`},
		{"act null", wrap(ParseAct), `{"n":1,"act":null}`},
		{"act array", wrap(ParseAct), `{"n":1,"act":[1]}`},
		{"act seat", wrap(ParseAct), `{"n":1,"seat":1,"act":{"shot":1}}`},
		{"act command", wrap(ParseAct), `{"n":1,"act":{"shot":1},"cmd":"rm"}`},
		{"ticket seat 6", wrap(ParseTicket), `{"seat":6,"token":"` + strings.Repeat("a", 32) + `","game":"x"}`},
		{"ticket short token", wrap(ParseTicket), `{"seat":0,"token":"abc","game":"x"}`},
		{"ticket upper token", wrap(ParseTicket), `{"seat":0,"token":"` + strings.Repeat("A", 32) + `","game":"x"}`},
		{"ticket bad code", wrap(ParseTicket), `{"seat":0,"token":"` + strings.Repeat("a", 32) + `","game":"x","code":"1"}`},
		{"hello other", wrap(ParseHello), `{"room":"other","v":1,"games":[]}`},
		{"hello version", wrap(ParseHello), `{"room":"gamesroom","v":2,"games":[]}`},
		{"hello bad game", wrap(ParseHello), `{"room":"gamesroom","v":1,"games":[{"id":"A b","title":"x"}]}`},
		{"state seats 7", wrap(ParseState), `{"seq":1,"game":"x","seat":0,"seats":7,"peers":["here","here","here","here","here","here","here"],"n":0,"view":{}}`},
		{"state seat 3 of 3 seats", wrap(ParseState), `{"seq":1,"game":"x","seat":3,"seats":3,"peers":["here","here","here"],"n":0,"view":{}}`},
		{"state peers fewer than seats", wrap(ParseState), `{"seq":1,"game":"x","seat":0,"seats":6,"peers":["here","here"],"n":0,"view":{}}`},
		{"state seat out", wrap(ParseState), `{"seq":1,"game":"x","seat":1,"seats":1,"peers":["here"],"n":0,"view":{}}`},
		{"state peers count", wrap(ParseState), `{"seq":1,"game":"x","seat":0,"seats":2,"peers":["here"],"n":0,"view":{}}`},
		{"state peer word", wrap(ParseState), `{"seq":1,"game":"x","seat":0,"seats":1,"peers":["<b>"],"n":0,"view":{}}`},
		{"state ended word", wrap(ParseState), `{"seq":1,"game":"x","seat":0,"seats":1,"peers":["here"],"ended":"x","n":0,"view":{}}`},
		{"state view array", wrap(ParseState), `{"seq":1,"game":"x","seat":0,"seats":1,"peers":["here"],"n":0,"view":[]}`},
		{"state negative seq", wrap(ParseState), `{"seq":-1,"game":"x","seat":0,"seats":1,"peers":["here"],"n":0,"view":{}}`},
		{"state oversize", wrap(ParseState), `{"view":{"x":"` + strings.Repeat("a", MaxReply) + `"}}`},
		{"problem long", wrap(ParseProblem), `{"error":"` + strings.Repeat("a", 301) + `"}`},
	}
	for _, c := range cases {
		if c.f([]byte(c.in)) == nil {
			t.Errorf("%s: %q was taken", c.name, c.in[:min(len(c.in), 80)])
		}
	}
	// And the good ones pass.
	if r, err := ParseNew([]byte(`{"game":"seabattle"}`)); err != nil || string(r.Opts) != "{}" {
		t.Errorf("new: %v %s", err, r.Opts)
	}
	if _, err := ParseAct([]byte(`{"n":1,"act":{"shot":5}}`)); err != nil {
		t.Error(err)
	}
	if _, err := ParseState([]byte(`{"seq":3,"game":"seabattle","seat":1,"seats":2,"peers":["away","here"],"n":2,"view":{"a":1}}`)); err != nil {
		t.Error(err)
	}
	// A table of six (Poker): the last seat and its ticket.
	if _, err := ParseState([]byte(`{"seq":3,"game":"poker","seat":5,"seats":6,"peers":["here","away","left","waiting","here","here"],"n":2,"view":{"a":1}}`)); err != nil {
		t.Error(err)
	}
	if _, err := ParseTicket([]byte(`{"seat":5,"token":"` + strings.Repeat("a", 32) + `","game":"poker"}`)); err != nil {
		t.Error(err)
	}
}

func wrap[T any](f func([]byte) (T, error)) func([]byte) error {
	return func(b []byte) error { _, err := f(b); return err }
}

// seedToken is a well-formed token (32 hex digits) for the fuzz seeds.
var seedToken = strings.Repeat("0123456789abcdef", 2)

// FuzzParse feeds random bytes to every parser: none may crash, and what they take keeps the limits.
func FuzzParse(f *testing.F) {
	for _, s := range []string{`{"game":"seabattle","opts":{"mode":"linked"}}`, `{"code":"123456"}`, `{"n":1,"act":{"shot":5}}`,
		`{"seq":3,"game":"seabattle","seat":1,"seats":2,"peers":["away","here"],"n":2,"view":{"a":1}}`,
		`{"seat":0,"token":"` + seedToken + `","game":"seabattle","code":"000001"}`,
		`{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`, `{"error":"no"}`,
		`{"link":{"v":1,"game":"seabattle","address":"127.0.0.1:8116","seat":1,"token":"` + seedToken + `","n":4,"intent":"join"}}`,
		lan + ":8116", "[fd00::1]:80", "", "\xff", `{"n":1e400}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if r, err := ParseNew(b); err == nil && (!ValidGame(r.Game) || len(r.Opts) > MaxOpts) {
			t.Fatalf("new took %q", b)
		}
		if r, err := ParseJoin(b); err == nil && !ValidCode(r.Code) {
			t.Fatalf("join took %q", b)
		}
		if r, err := ParseAct(b); err == nil && (r.N < 1 || r.N > MaxActs || len(r.Act) > MaxOpts) {
			t.Fatalf("act took %q", b)
		}
		if r, err := ParseTicket(b); err == nil && (r.Seat < 0 || r.Seat >= MaxSeats || !ValidToken(r.Token)) {
			t.Fatalf("ticket took %q", b)
		}
		ParseHello(b)
		ParseProblem(b)
		if s, err := ParseState(b); err == nil && (s.Seats < 1 || s.Seats > MaxSeats || len(s.Peers) != s.Seats || s.Seat >= s.Seats) {
			t.Fatalf("state took %q", b)
		}
		if a, err := ParseAddress(string(b)); err == nil {
			if _, _, err := net.SplitHostPort(a); err != nil {
				t.Fatalf("address %q gave %q", b, a)
			}
		}
		if r, err := Load(b, seabattle.Def(), Settings{}); err == nil {
			if r.seat < 0 || r.seat >= MaxSeats || r.n < 0 || r.n > MaxActs {
				t.Fatalf("load took %q", b)
			}
		}
		Wants(b)
	})
}

func TestHostileSaves(t *testing.T) {
	tok := strings.Repeat("0a", 16)
	good := `{"link":{"v":1,"game":"seabattle","address":"127.0.0.1:8116","seat":1,"token":"` + tok + `","n":4,"intent":"join"}}`
	r, err := Load([]byte(good), seabattle.Def(), Settings{})
	if err != nil || r.phase != phPlay || r.seat != 1 || r.n != 4 || !r.since0 {
		t.Fatalf("a good save: %v %+v", err, r)
	}
	if b, _ := r.Save(); string(b) != good {
		t.Fatalf("save round trip:\n%s\n%s", b, good)
	}
	bad := []string{
		strings.Replace(good, `"v":1`, `"v":2`, 1),
		strings.Replace(good, `"seabattle"`, `"other"`, 1),
		strings.Replace(good, `127.0.0.1:8116`, `8.8.8.8:80`, 1),
		strings.Replace(good, `127.0.0.1:8116`, `/etc/passwd`, 1),
		strings.Replace(good, `"seat":1`, `"seat":6`, 1),
		strings.Replace(good, `"seat":1`, `"seat":-1`, 1),
		strings.Replace(good, `"n":4`, `"n":-4`, 1),
		strings.Replace(good, `"n":4`, `"n":1e9`, 1),
		strings.Replace(good, tok, "../../x", 1),
		strings.Replace(good, `"join"`, `"exec"`, 1),
		strings.Replace(good, `"intent"`, `"cmd":"x","intent"`, 1),
		good + good,
		`{"link":null}`, `{"link":[]}`, `[]`, `"x"`, ``, strings.Repeat(" ", MaxBody+1),
		`{"link":{"v":1,"game":"seabattle","address":"127.0.0.1:8116","seat":0,"token":"` + tok + `","n":0,"intent":"join","x":` + strings.Repeat("[", 3000) + `}}`,
	}
	for _, b := range bad {
		if _, err := Load([]byte(b), seabattle.Def(), Settings{}); err == nil {
			t.Errorf("a bad save was taken: %.80s", b)
		}
	}
	// A save without a token is a game that never started: it loads as ended.
	r, err = Load([]byte(strings.Replace(good, tok, "", 1)), seabattle.Def(), Settings{})
	if err != nil || r.phase != phEnded {
		t.Fatalf("%v %+v", err, r)
	}
}

func TestSettingsFile(t *testing.T) {
	t.Setenv("GAMESPAPER_ROOM", "")
	dir := t.TempDir()
	if s := LoadSettings(dir); s.Address != "" {
		t.Fatal("no file, but an address")
	}
	if err := SaveSettings(dir, Settings{Address: "8.8.8.8:80"}); err == nil {
		t.Fatal("an outside address was saved")
	}
	if err := SaveSettings(dir, Settings{Address: "Box.lan:8116", Start: "http://" + lan + ":8099/games/start"}); err != nil {
		t.Fatal(err)
	}
	if s := LoadSettings(dir); s.Address != "box.lan:8116" || s.Start == "" {
		t.Fatalf("%+v", s)
	}
	t.Setenv("GAMESPAPER_ROOM", "127.0.0.1:9")
	if s := LoadSettings(dir); s.Address != "127.0.0.1:9" {
		t.Fatalf("the environment did not win: %+v", s)
	}
	t.Setenv("GAMESPAPER_ROOM", "")
	f := filepath.Join(dir, settingsFile)
	for _, b := range []string{`{"address":"8.8.8.8:80"}`, `{"address":"x","cmd":"rm"}`, `not json`, `{"address":"` + lan + `:80","start":"` + strings.Repeat("a", 300) + `"}`,
		strings.Repeat("{", 5000)} {
		os.WriteFile(f, []byte(b), 0o600)
		if s := LoadSettings(dir); s.Address != "" && s.Start != "" {
			t.Errorf("hostile settings were taken: %+v from %.60s", s, b)
		} else if s.Address == "8.8.8.8:80" {
			t.Error("an outside address was taken")
		}
	}
	// A link is not followed, and a fifo does not block.
	os.Remove(f)
	other := filepath.Join(t.TempDir(), "elsewhere.json")
	os.WriteFile(other, []byte(`{"address":"`+lan+`:80"}`), 0o600)
	os.Symlink(other, f)
	if s := LoadSettings(dir); s.Address != "" {
		t.Fatal("the settings followed a link")
	}
}

func TestWants(t *testing.T) {
	if !Wants([]byte(`{"link":"host"}`)) || Wants([]byte(`{"mode":"tablet"}`)) || Wants([]byte(`[1]`)) || Wants(nil) ||
		Wants([]byte(`{"link":"`+strings.Repeat("a", MaxBody)+`"}`)) {
		t.Fatal("Wants")
	}
}

func TestStartRefusesBadOptions(t *testing.T) {
	set := Settings{Address: "127.0.0.1:9"}
	for _, o := range []string{`{"link":"spy"}`, `{"link":"join"}`, `{"link":"join","code":"12"}`, `{"link":"host","opts":[1]}`,
		`{"link":"host","path":"/x"}`, `{"link":"host","opts":{"x":"` + strings.Repeat("a", MaxOpts) + `"}}`} {
		if _, err := Start(seabattle.Def(), json.RawMessage(o), set); err == nil {
			t.Errorf("%.60s was taken", o)
		}
	}
	if _, err := Start(seabattle.Def(), json.RawMessage(`{"link":"host"}`), Settings{}); err == nil || !strings.Contains(err.Error(), "room address") {
		t.Errorf("no address: %v", err)
	}
	if _, err := Start(seabattle.Def(), json.RawMessage(`{"link":"join","code":"123456"}`), set); err != nil {
		t.Error(err)
	}
	// A game without its own view check can not be linked: its views would reach the page unchecked.
	plain := kit.Def{ID: "seabattle"}
	if _, err := Start(plain, json.RawMessage(`{"link":"join","code":"123456"}`), set); err == nil {
		t.Error("a game without CheckView was linked")
	}
}

// step runs one network step of a Remote, as the helper does.
func step(t *testing.T, r *Remote) bool {
	t.Helper()
	job := r.Think()
	if job == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if apply := job(ctx); apply != nil {
		apply()
	}
	return true
}

func linkOf(t *testing.T, r *Remote) linkView {
	t.Helper()
	m := r.View().(map[string]json.RawMessage)
	var lv linkView
	if err := json.Unmarshal(m["link"], &lv); err != nil {
		t.Fatal(err)
	}
	return lv
}

func fastBackoff(t *testing.T) {
	old := backoff
	backoff = []time.Duration{0, time.Millisecond, time.Millisecond, time.Millisecond, time.Millisecond, time.Millisecond}
	t.Cleanup(func() { backoff = old })
}

func freePort(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	a := ln.Addr().String()
	ln.Close()
	return a
}

// No room: the helper tries a few times, then waits for a tap; Try again starts over.
func TestNoRoomGoesOfflineThenRetries(t *testing.T) {
	fastBackoff(t)
	r, err := Start(seabattle.Def(), json.RawMessage(`{"link":"host"}`), Settings{Address: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	if lv := linkOf(t, r); lv.State != "connecting" {
		t.Fatalf("%+v", lv)
	}
	steps := 0
	for step(t, r) {
		steps++
		if steps > 20 {
			t.Fatal("no end to the tries")
		}
	}
	if steps != len(backoff) {
		t.Errorf("%d tries, want %d", steps, len(backoff))
	}
	lv := linkOf(t, r)
	if lv.State != "offline" || !strings.Contains(lv.Text, "Games card") {
		t.Fatalf("%+v", lv)
	}
	if r.Think() != nil {
		t.Fatal("offline, yet the helper keeps trying: that drains the battery")
	}
	if err := r.Act(json.RawMessage(`{"shot":1}`)); err == nil {
		t.Fatal("a move while offline was queued")
	}
	if err := r.Act(json.RawMessage(`{"link":"retry"}`)); err != nil || r.phase != phHello || r.Think() == nil {
		t.Fatalf("retry: %v %s", err, r.phase)
	}
	if err := r.Act(json.RawMessage(`{"link":"end"}`)); err != nil || linkOf(t, r).State != "ended" {
		t.Fatal("end without a table")
	}
	if err := r.Act(json.RawMessage(`{"link":"rm"}`)); err == nil {
		t.Fatal("an unknown link action was taken")
	}
}

// The room is off; the helper taps the switch page once, which starts the room, then makes the table.
func TestTapStartsTheRoom(t *testing.T) {
	fastBackoff(t)
	roomAddr := freePort(t)
	var started atomic.Bool
	var roomSrv *http.Server
	sw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method != http.MethodPost || q.URL.Path != "/games/on" || q.Header.Get("Origin") != "http://"+q.Host {
			http.Error(w, "no", 403)
			return
		}
		if started.CompareAndSwap(false, true) {
			ln, err := net.Listen("tcp", roomAddr)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			roomSrv = &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				switch q.URL.Path {
				case "/api/hello":
					w.Write([]byte(`{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`))
				case "/api/new":
					w.Write([]byte(`{"seat":0,"token":"` + strings.Repeat("ab", 16) + `","game":"seabattle","code":"123456"}`))
				default:
					http.Error(w, `{"error":"no"}`, 404)
				}
			})}
			go roomSrv.Serve(ln)
		}
		w.Write([]byte("<p>Done.</p>"))
	}))
	defer sw.Close()
	defer func() {
		if roomSrv != nil {
			roomSrv.Close()
		}
	}()
	r, err := Start(seabattle.Def(), json.RawMessage(`{"link":"host"}`), Settings{Address: roomAddr, Start: sw.URL + "/games/on"})
	if err != nil {
		t.Fatal(err)
	}
	if !linkOf(t, r).Start {
		t.Fatal("the view does not say the helper can start the room")
	}
	step(t, r) // hello: refused
	if r.phase != phStart || linkOf(t, r).State != "starting" {
		t.Fatalf("phase %s", r.phase)
	}
	step(t, r) // tap and wait for the room
	if r.phase != phOpen || !started.Load() {
		t.Fatalf("phase %s", r.phase)
	}
	step(t, r) // new table
	if r.phase != phPlay || r.token == "" {
		t.Fatalf("phase %s", r.phase)
	}
}

func TestTapRefusesOddAddresses(t *testing.T) {
	ctx := context.Background()
	for _, u := range []string{"https://" + lan + "/x", "http://8.8.8.8/x", "http://u:p@" + lan + "/x", "http://" + lan + "/x?a=1",
		"file:///etc/passwd", "http://" + lan + "/" + strings.Repeat("a", 200)} {
		if err := Tap(ctx, u); err == nil {
			t.Errorf("%s was tapped", u)
		}
	}
}

func TestClientLimitsReplies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/api/hello":
			w.Write([]byte(strings.Repeat(" ", MaxReply+10)))
		case "/api/new":
			http.Redirect(w, q, "http://8.8.8.8/", http.StatusFound)
		default:
			w.WriteHeader(500)
			w.Write([]byte(`{"error":"` + strings.Repeat("x", 400) + `"}`))
		}
	}))
	defer srv.Close()
	c, err := NewClient(strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.Hello(ctx); err == nil || !strings.Contains(err.Error(), "too much") {
		t.Errorf("an oversize reply: %v", err)
	}
	var re *RoomError
	if _, err := c.New(ctx, "seabattle", nil); !errors.As(err, &re) || re.Status != http.StatusFound {
		t.Errorf("a redirect was followed: %v", err)
	}
	if _, err := c.View(ctx, 0); !errors.As(err, &re) || len(re.Text) > 300 {
		t.Errorf("a long refusal was shown: %v", err)
	}
}
