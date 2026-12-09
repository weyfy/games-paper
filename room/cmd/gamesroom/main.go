// gamesroom: the game room for linked games of the app Games. Run it on any Linux machine in the home
// network, or in Docker; tablets and browsers in the same network connect to it.
//
//	gamesroom [-listen :8116] [-host name]... [-allow 192.0.2.0/24,...] [-deny 192.0.2.1,...]
//	          [-lobby-allow 192.0.2.22,192.0.2.25] [-lobby-per-address 2]
//
// It writes no file. It answers only devices with home network addresses (private ranges); -allow narrows
// that to some networks, -deny refuses single addresses (a router that forwards traffic from outside).
// -lobby-allow names the devices that may use the lobby (playing together by name); the others still play
// with a code. -lobby-per-address limits the lobby places of one address.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"gamespaper/games/canasta"
	"gamespaper/games/categories"
	"gamespaper/games/chess"
	"gamespaper/games/codebreaker"
	"gamespaper/games/conquest"
	"gamespaper/games/cribbage"
	"gamespaper/games/crosstiles"
	"gamespaper/games/delta"
	"gamespaper/games/dicesheets"
	"gamespaper/games/dominoes"
	"gamespaper/games/doppelkopf"
	"gamespaper/games/dots"
	"gamespaper/games/draughts"
	"gamespaper/games/drawguess"
	"gamespaper/games/eights"
	"gamespaper/games/fiverow"
	"gamespaper/games/folded"
	"gamespaper/games/fourrow"
	"gamespaper/games/foxgeese"
	"gamespaper/games/goban"
	"gamespaper/games/gofish"
	"gamespaper/games/hearts"
	"gamespaper/games/honeycomb"
	"gamespaper/games/hundred"
	"gamespaper/games/konane"
	"gamespaper/games/letterstwo"
	"gamespaper/games/liarsdice"
	"gamespaper/games/mancala"
	"gamespaper/games/market"
	"gamespaper/games/mill"
	"gamespaper/games/mystery"
	"gamespaper/games/oldmaid"
	"gamespaper/games/pig"
	"gamespaper/games/poker"
	"gamespaper/games/racetrack"
	"gamespaper/games/raid"
	"gamespaper/games/reversi"
	"gamespaper/games/rummy"
	"gamespaper/games/seabattle"
	"gamespaper/games/ship"
	"gamespaper/games/shutbox"
	"gamespaper/games/sixtysix"
	"gamespaper/games/skat"
	"gamespaper/games/spite"
	"gamespaper/games/sudokurace"
	"gamespaper/games/tenthousand"
	"gamespaper/games/war"
	"gamespaper/games/wordsteps"
	"gamespaper/kit"
	"gamespaper/room"
)

type names []string

func (n *names) String() string     { return strings.Join(*n, ",") }
func (n *names) Set(v string) error { *n = append(*n, v); return nil }

func main() {
	listen := flag.String("listen", ":8116", "address and port to listen on")
	var hosts names
	flag.Var(&hosts, "host", "a name the room answers to, besides addresses and home names (repeat)")
	allow := flag.String("allow", "", "only these home networks may play, comma-separated (default: every private address)")
	deny := flag.String("deny", "", "these addresses may never play, comma-separated")
	lobbyAllow := flag.String("lobby-allow", "", "only these addresses may use the lobby, comma-separated (default: every address that may play)")
	lobbyPer := flag.Int("lobby-per-address", 2, "lobby places of one address")
	flag.Parse()
	logger := log.New(os.Stderr, "gamesroom: ", 0)
	cfg := config()
	cfg.Hosts, cfg.Log = hosts, logger
	var err error
	if *allow != "" {
		if cfg.Allow, err = room.ParseAllow(*allow); err != nil {
			fmt.Fprintln(os.Stderr, "gamesroom:", err)
			os.Exit(2)
		}
	}
	if *deny != "" {
		if cfg.Deny, err = room.ParseDeny(*deny); err != nil {
			fmt.Fprintln(os.Stderr, "gamesroom:", err)
			os.Exit(2)
		}
	}
	if *lobbyAllow != "" {
		if cfg.LobbyAllow, err = room.ParseDeny(*lobbyAllow); err != nil {
			fmt.Fprintln(os.Stderr, "gamesroom: -lobby-allow:", err)
			os.Exit(2)
		}
	}
	if *lobbyPer < 1 || *lobbyPer > 8 {
		fmt.Fprintln(os.Stderr, "gamesroom: -lobby-per-address wants 1 to 8")
		os.Exit(2)
	}
	cfg.LobbyPerAddr = *lobbyPer
	r := room.New(cfg)
	ln, err := room.Listen(*listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gamesroom:", err)
		os.Exit(1)
	}
	srv := r.Server()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		r.Close() // ends every table, so held requests answer at once
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	logger.Printf("listening on %s; allow %q, deny %q, lobby-allow %q, lobby-per-address %d", ln.Addr(), *allow, *deny, *lobbyAllow, *lobbyPer)
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Println(err)
		os.Exit(1)
	}
}

// config: the games of the room and the rules its browser page shows.
func config() room.Config {
	return room.Config{
		Games: []kit.Def{seabattle.Def(), dominoes.Def(), liarsdice.Def(), sudokurace.Def(), drawguess.Def(), categories.Def(),
			letterstwo.Def(), codebreaker.Def(), fourrow.Def(), reversi.Def(), mill.Def(), draughts.Def(), mancala.Def(),
			foxgeese.Def(), konane.Def(), honeycomb.Def(),
			fiverow.Def(), dots.Def(), goban.Def(), chess.Def(), eights.Def(), sixtysix.Def(), rummy.Def(), gofish.Def(), war.Def(), market.Def(), poker.Def(),
			tenthousand.Def(), pig.Def(), hundred.Def(), ship.Def(), shutbox.Def(),
			oldmaid.Def(), cribbage.Def(), spite.Def(), hearts.Def(), skat.Def(), doppelkopf.Def(), canasta.Def(), mystery.Def(),
			folded.Def(), wordsteps.Def(), dicesheets.Def(), racetrack.Def(),
			conquest.Def(), delta.Def(), raid.Def(), crosstiles.Def()},
		Rules: map[string]string{"seabattle": seabattle.Rules, "dominoes": dominoes.Rules, "liarsdice": liarsdice.Rules,
			"sudokurace": sudokurace.Rules, "drawguess": drawguess.Rules, "categories": categories.Rules,
			"letterstwo": letterstwo.Rules, "codebreaker": codebreaker.Rules, "eights": eights.Rules, "sixtysix": sixtysix.Rules,
			"rummy": rummy.Rules, "gofish": gofish.Rules, "war": war.Rules, "market": market.Rules, "poker": poker.Rules,
			"tenthousand": tenthousand.Rules, "pig": pig.Rules, "hundred": hundred.Rules, "ship": ship.Rules, "shutbox": shutbox.Rules,
			"oldmaid": oldmaid.Rules, "cribbage": cribbage.Rules, "spite": spite.Rules, "hearts": hearts.Rules, "skat": skat.Rules, "doppelkopf": doppelkopf.Rules,
			"canasta": canasta.Rules, "mystery": mystery.Rules, "folded": folded.Rules, "wordsteps": wordsteps.Rules, "dicesheets": dicesheets.Rules, "racetrack": racetrack.Rules,
			"foxgeese": foxgeese.Rules, "konane": konane.Rules, "honeycomb": honeycomb.Rules,
			"conquest": conquest.Rules, "delta": delta.Rules, "raid": raid.Rules, "crosstiles": crosstiles.Rules},
	}
}
