package link

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client talks to one room. It connects only to home network addresses, reads at most MaxReply bytes of a
// reply, and sends no TCP keep-alive probes: a held request is the only traffic while a game waits.
type Client struct {
	base  string // http://host:port
	token string
	hc    *http.Client
	tr    *http.Transport
}

// RoomError is a refusal by the room (a 4xx or 5xx reply).
type RoomError struct {
	Status int
	Text   string
}

func (e *RoomError) Error() string { return e.Text }

func newTransport() *http.Transport {
	d := &net.Dialer{Timeout: 8 * time.Second, KeepAlive: -1, Control: privateOnly}
	return &http.Transport{
		DialContext:            d.DialContext,
		MaxIdleConns:           2,
		MaxIdleConnsPerHost:    2,
		IdleConnTimeout:        2 * Hold,
		ResponseHeaderTimeout:  Hold + 20*time.Second,
		MaxResponseHeaderBytes: 8 << 10,
		DisableCompression:     true,
		Proxy:                  nil,
	}
}

// NewClient makes a client for the room at address (see ParseAddress).
func NewClient(address string) (*Client, error) {
	a, err := ParseAddress(address)
	if err != nil {
		return nil, err
	}
	tr := newTransport()
	return &Client{base: "http://" + a, tr: tr, hc: &http.Client{Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// CloseIdle closes kept connections, so nothing stays open while the game page is closed.
func (c *Client) CloseIdle() { c.tr.CloseIdleConnections() }

func (c *Client) do(ctx context.Context, method, path string, body any, out func([]byte) error) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxReply+1))
	if err != nil {
		return err
	}
	if len(b) > MaxReply {
		return errors.New("the room sent too much")
	}
	if resp.StatusCode != http.StatusOK {
		p, err := ParseProblem(b)
		if err != nil || p.Error == "" {
			p.Error = fmt.Sprintf("the room answered %d", resp.StatusCode)
		}
		return &RoomError{resp.StatusCode, p.Error}
	}
	return out(b)
}

func (c *Client) Hello(ctx context.Context) (Hello, error) {
	var h Hello
	err := c.do(ctx, http.MethodGet, "/api/hello", nil, func(b []byte) (err error) { h, err = ParseHello(b); return })
	return h, err
}

func (c *Client) ticket(ctx context.Context, path string, body any) (Ticket, error) {
	var t Ticket
	err := c.do(ctx, http.MethodPost, path, body, func(b []byte) (err error) { t, err = ParseTicket(b); return })
	if err == nil {
		c.token = t.Token
	}
	return t, err
}

func (c *Client) New(ctx context.Context, game string, opts json.RawMessage) (Ticket, error) {
	return c.ticket(ctx, "/api/new", NewReq{Game: game, Opts: opts})
}

func (c *Client) Join(ctx context.Context, code string) (Ticket, error) {
	return c.ticket(ctx, "/api/join", JoinReq{Code: code})
}

// SetToken resumes a seat that a ticket gave earlier.
func (c *Client) SetToken(t string) { c.token = t }

func (c *Client) state(ctx context.Context, method, path string, body any) (State, error) {
	var s State
	err := c.do(ctx, method, path, body, func(b []byte) (err error) { s, err = ParseState(b); return })
	return s, err
}

// View returns the table as soon as it is newer than since, or after the room's hold time.
func (c *Client) View(ctx context.Context, since uint64) (State, error) {
	return c.state(ctx, http.MethodGet, "/api/view?since="+strconv.FormatUint(since, 10), nil)
}

func (c *Client) Act(ctx context.Context, n int, act json.RawMessage) (State, error) {
	return c.state(ctx, http.MethodPost, "/api/act", ActReq{N: n, Act: act})
}

func (c *Client) Leave(ctx context.Context) (State, error) {
	return c.state(ctx, http.MethodPost, "/api/leave", struct{}{})
}

// Tap asks a switch page to start the room: a POST to start, with the page's own origin, as a browser
// button on that page sends it. The reply is a page; "Done." in it means the switch ran.
func Tap(ctx context.Context, start string) error {
	u, err := url.Parse(start)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(start) > 200 {
		return errors.New("the start address is not a plain http address")
	}
	if _, err := ParseAddress(u.Host); err != nil {
		return err
	}
	tr := newTransport()
	defer tr.CloseIdleConnections()
	hc := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, start, strings.NewReader(""))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", u.Scheme+"://"+u.Host)
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK || !bytes.Contains(b, []byte("Done.")) {
		return fmt.Errorf("the switch did not start the room (answer %d)", resp.StatusCode)
	}
	return nil
}
