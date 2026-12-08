package link_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gamespaper/link"
)

// The lobby view labels a person on another version of the lobby: the older one asks that person's tablet to be
// updated, the newer one this tablet. A person on the same version has no label.
func TestHallLabelsOtherVersionsInTheLobby(t *testing.T) {
	link.FastRetries(t)
	p := func(id int, name string, proto int) string {
		return fmt.Sprintf(`{"id":%d,"name":%q,"sign":%d,"state":"here","proto":%d,"games":["seabattle"]}`, id, name, id-1, proto)
	}
	lobby := `{"seq":1,"me":1,"people":[` + p(1, "Anna", link.LobbyProto) + `,` + p(2, "Ben", link.LobbyProto-1) + `,` +
		p(3, "Cleo", link.LobbyProto+1) + `,` + p(4, "Dan", link.LobbyProto) + `],"asks":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch q.URL.Path {
		case "/api/hello":
			fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
		case "/api/lobby/enter":
			fmt.Fprintf(w, `{"token":%q,"lobby":%s}`, key1, lobby)
		default:
			fmt.Fprint(w, lobby)
		}
	}))
	defer srv.Close()
	h := link.NewHall(link.Settings{Address: strings.TrimPrefix(srv.URL, "http://"), Name: "Anna", Key: key1}, []string{"seabattle"})
	if err := h.Connect(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10 && len(h.View().People) == 0; i++ {
		hstep(t, h)
	}
	old := map[string]string{}
	for _, x := range h.View().People {
		old[x.Name] = x.Old
	}
	want := map[string]string{
		"Anna": "",
		"Ben":  "Ben's Games is an older version. Update it to play together.",
		"Cleo": "Games on this tablet is an older version. Update it to play together.",
		"Dan":  "",
	}
	if len(old) != len(want) {
		t.Fatalf("people %v", old)
	}
	for n, w := range want {
		if old[n] != w {
			t.Errorf("%s: label %q, want %q", n, old[n], w)
		}
	}
}

// A question taken back while its send was stopped is remembered for backLife only: with the clock past it, the
// hall's next new look at the lobby (here: Anna leaves) forgets it.
func TestHallForgetsATakenBackQuestionAfterItsLife(t *testing.T) {
	_, anna, ben, _ := stopAskThenLook(t)
	noQuestion(t, anna, ben)
	if n := ben.BackedCount(); n != 1 {
		t.Fatalf("%d questions remembered as taken back, want 1", n)
	}
	link.ShiftClock(t, link.BackLife+time.Second)
	if leave := anna.Leave(); leave != nil {
		leave()
	}
	hallUntil(t, ben, "Ben sees Anna leave", func(v link.HallView) bool { return len(v.People) == 1 })
	if n := ben.BackedCount(); n != 0 {
		t.Fatalf("%d questions remembered as taken back after their life", n)
	}
}
