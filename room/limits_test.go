package room

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"testing"
	"time"

	"gamespaper/link"
)

func tableCount(r *Room) (tables, tokens int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.tables), len(r.tokens)
}

// One device that makes and leaves tables in a loop must not fill the room's memory (review S1).
// Each round, a second device joins, so the table does not go at once: it ends and waits for the
// second seat to see it ended. Ended tables count against the limit too; the oldest ended one goes first.
func TestEndedTablesStayBounded(t *testing.T) {
	for _, devices := range []int{1, 64} { // one device, then 64 devices that share the room's limit
		r, _ := newRoom(t, Config{})
		const rounds = 50_000
		most := 0
		for i := 0; i < rounds; i++ {
			from := fmt.Sprintf("[fd00::1:%x]:1", i%devices)
			x := must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"linked"}}`, remote: from}), 200)
			a, err := link.ParseTicket([]byte(x.body))
			if err != nil {
				t.Fatal(err)
			}
			if i%2 == 0 { // every other round a second device joins
				join(t, r, a.Code, "[fd00::51]:1")
			}
			must(t, call(r, req{path: "/api/leave", body: `{}`, token: a.Token, remote: from}), 200)
			n, k := tableCount(r)
			most = max(most, n)
			if n > r.cfg.MaxTables || k > 2*r.cfg.MaxTables {
				t.Fatalf("round %d: %d tables and %d tokens kept (limit %d tables)", i, n, k, r.cfg.MaxTables)
			}
		}
		n, k := tableCount(r)
		t.Logf("%d rounds of new, join and leave from %d address(es): at most %d tables; at the end %d tables, %d tokens",
			rounds, devices, most, n, k)
	}
}

// A table goes at once when every seat that was taken has left: nobody is left to tell (review S1).
func TestTableGoesWhenAllSeatsLeft(t *testing.T) {
	r, _ := newRoom(t, Config{})
	a := host(t, r, "")
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: a.Token}), 200)
	if n, k := tableCount(r); n != 0 || k != 0 {
		t.Fatalf("a table nobody sits at is kept: %d tables, %d tokens", n, k)
	}
	b := host(t, r, "")
	c := join(t, r, b.Code, "[fd00::30]:1")
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: b.Token}), 200)
	if st := look(t, r, c.Token); st.Ended != link.EndedLeft { // the other seat still sees why it ended
		t.Fatalf("%+v", st)
	}
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: c.Token, remote: "[fd00::30]:1"}), 200)
	if n, k := tableCount(r); n != 0 || k != 0 {
		t.Fatalf("both left, still kept: %d tables, %d tokens", n, k)
	}
}

// One device can not take every connection: others still get in (review N1).
func TestOneDeviceCanNotTakeAllConnections(t *testing.T) {
	r, _ := newRoom(t, Config{})
	ln, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	defer srv.Close()
	d := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}}
	var held []net.Conn
	defer func() {
		for _, c := range held {
			c.Close()
		}
	}()
	for i := 0; i < maxConns+8; i++ { // more than the room takes in all, each kept open and idle
		c, err := d.Dial("tcp", ln.Addr().String())
		if err != nil {
			break
		}
		held = append(held, c)
	}
	other := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{
		DialContext: (&net.Dialer{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 2)}}).DialContext}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	q, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+ln.Addr().String()+"/api/hello", nil)
	resp, err := other.Do(q)
	if err != nil {
		t.Fatalf("a second device does not get in while one holds %d connections: %v", len(held), err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	t.Logf("one device opened %d connections; another device got %d", len(held), resp.StatusCode)
}

// The room can be held to one network and refuse single addresses in it, such as a router that forwards
// outside traffic (review S4). Without the setting, every private address may play.
func TestAllowAndDeny(t *testing.T) {
	home := netip.MustParsePrefix(v4s(192, 168, 7, 0) + "/24")
	router := netip.MustParseAddr(v4s(192, 168, 7, 1))
	r, _ := newRoom(t, Config{Allow: []netip.Prefix{home}, Deny: []netip.Addr{router}})
	at := func(a, b, c, d byte) string {
		return netip.AddrPortFrom(netip.AddrFrom4([4]byte{a, b, c, d}), 5000).String()
	}
	must(t, call(r, req{path: "/api/hello", remote: at(192, 168, 7, 20)}), 200)
	must(t, call(r, req{path: "/api/hello", remote: "[::ffff:" + v4s(192, 168, 7, 21) + "]:5000"}), 200)
	must(t, call(r, req{path: "/api/hello", remote: at(192, 168, 7, 1)}), 403) // the router
	must(t, call(r, req{path: "/api/hello", remote: "[::ffff:" + v4s(192, 168, 7, 1) + "]:5000"}), 403)
	must(t, call(r, req{path: "/api/hello", remote: at(192, 168, 8, 20)}), 403) // another home network
	must(t, call(r, req{path: "/api/hello", remote: at(10, 0, 0, 2)}), 403)
	must(t, call(r, req{path: "/api/hello", remote: "[fd00::20]:1"}), 403)
	must(t, call(r, req{path: "/api/hello", remote: at(172, 17, 0, 1)}), 403) // a container network
	must(t, call(r, req{path: "/api/hello", remote: at(8, 8, 8, 8)}), 403)    // still never a public address

	open, _ := newRoom(t, Config{})
	for _, a := range []string{at(192, 168, 8, 20), at(10, 0, 0, 2), "[fd00::20]:1", at(172, 17, 0, 1)} {
		must(t, call(open, req{path: "/api/hello", remote: a}), 200)
	}
	must(t, call(open, req{path: "/api/hello", remote: at(8, 8, 8, 8)}), 403)
}

func v4s(a, b, c, d byte) string { return netip.AddrFrom4([4]byte{a, b, c, d}).String() }

// The flags of cmd/gamesroom read lists of networks and addresses.
func TestParseNets(t *testing.T) {
	p, err := ParseAllow(v4s(192, 168, 7, 0) + "/24," + v4s(10, 1, 0, 0) + "/16")
	if err != nil || len(p) != 2 || p[0].Bits() != 24 {
		t.Fatalf("%v %v", p, err)
	}
	d, err := ParseDeny(v4s(192, 168, 7, 1))
	if err != nil || len(d) != 1 {
		t.Fatalf("%v %v", d, err)
	}
	for _, bad := range []string{"", "x", "8.8.8.0/24", "0.0.0.0/0", v4s(192, 168, 7, 0) + "/33"} {
		if _, err := ParseAllow(bad); err == nil {
			t.Errorf("allow %q taken", bad)
		}
	}
	for _, bad := range []string{"", "x", v4s(192, 168, 7, 0) + "/24"} {
		if _, err := ParseDeny(bad); err == nil {
			t.Errorf("deny %q taken", bad)
		}
	}
}

// An ended table does not count against the limit of its address (P1's first fault): a device that ended four
// games starts a fifth at once, and the ended tables still tell their other seat why they ended. Open tables
// still count: a fifth open one is refused.
func TestEndedTablesDoNotCountPerAddress(t *testing.T) {
	r, _ := newRoom(t, Config{PerAddr: 4, MaxTables: 16})
	const me = "[fd00::77]:1"
	var others []link.Ticket
	for i := 0; i < 4; i++ {
		a := host(t, r, me)
		others = append(others, join(t, r, a.Code, fmt.Sprintf("[fd00::78:%d]:1", i)))
		must(t, call(r, req{path: "/api/leave", body: `{}`, token: a.Token, remote: me}), 200)
	}
	for i := 0; i < 4; i++ {
		host(t, r, me)
	}
	for _, o := range others {
		if st := look(t, r, o.Token); st.Ended != link.EndedLeft {
			t.Fatalf("an ended table went before its time: %+v", st)
		}
	}
	must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"linked"}}`, remote: me}), 429)
}

// G-4: one address that makes and ends tables fast does not push out another player's "ended" answer before
// EndedKeep (the review's probe: 40 rounds from one address, and the other table answered 410). It holds at
// most PerAddr+1 ended tables, and a full room drops the maker's own ended tables first.
func TestChurnKeepsOthersEndedAnswer(t *testing.T) {
	r, _ := newRoom(t, Config{})
	tk := host(t, r, addrN(5))
	jt := join(t, r, tk.Code, addrN(6))
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: tk.Token, remote: addrN(5)}), 200)
	for range 40 {
		a := host(t, r, addrN(9))
		join(t, r, a.Code, addrN(10))
		must(t, call(r, req{path: "/api/leave", body: `{}`, token: a.Token, remote: addrN(9)}), 200)
	}
	st := state(t, must(t, call(r, req{path: "/api/view?since=0", token: jt.Token, remote: addrN(6)}), 200))
	if st.Ended != link.EndedLeft {
		t.Fatalf("the other table's answer: %+v", st)
	}
	r.mu.Lock()
	n := 0
	for x := range r.tables {
		if x.ended != "" && x.seats[0].addr == ipN(9) {
			n++
		}
	}
	r.mu.Unlock()
	if n > r.cfg.PerAddr+1 {
		t.Fatalf("one address holds %d ended tables, at most %d", n, r.cfg.PerAddr+1)
	}
	// A full room: the maker's own ended tables go before another's.
	tables := func() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.tables) }
	for i := 0; tables() < r.cfg.MaxTables; i++ {
		host(t, r, addrN(40+i/r.cfg.PerAddr)) // open tables of other devices
	}
	for range 10 {
		a := host(t, r, addrN(9))
		join(t, r, a.Code, addrN(10))
		must(t, call(r, req{path: "/api/leave", body: `{}`, token: a.Token, remote: addrN(9)}), 200)
	}
	if st := state(t, must(t, call(r, req{path: "/api/view?since=0", token: jt.Token, remote: addrN(6)}), 200)); st.Ended != link.EndedLeft {
		t.Fatalf("in a full room the other table's answer: %+v", st)
	}
}
