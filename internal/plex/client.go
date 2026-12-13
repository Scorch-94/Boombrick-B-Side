// Package plex plays music from a Plex Media Server: signing in with a code
// entered at plex.tv/link, finding the account's servers and the address of
// each that answers (at home, through a domain set in Plex's Custom server
// access URLs, or Plex's own), and reading its music libraries' albums,
// artists, playlists and songs. Songs are fetched whole into a cache on the
// card and play from there, so they keep playing offline once fetched.
package plex

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Product is the name Plex shows for B-Side in the account's devices.
const Product = "Boombrick B-Side"

// Errors the screens tell apart.
var (
	// ErrSignedOut: plex.tv no longer takes the token.
	ErrSignedOut = errors.New("plex: signed out")
	// ErrNoServer: the account has no server, or none with music.
	ErrNoServer = errors.New("plex: no server")
	// ErrUnreachable: none of the server's addresses answered.
	ErrUnreachable = errors.New("plex: server unreachable")
)

// Client asks plex.tv and Plex servers, saying it is B-Side on the device
// named ClientID.
type Client struct {
	HTTP     *http.Client
	ClientID string // this device's id, kept between launches
	Version  string
	Device   string // "TrimUI Brick"
	// TV and Clients are plex.tv's addresses; tests point them elsewhere.
	TV, Clients string
}

func (c *Client) tv() string      { return cmp.Or(c.TV, "https://plex.tv") }
func (c *Client) clients() string { return cmp.Or(c.Clients, "https://clients.plex.tv") }

// header sets what Plex wants of every client.
func (c *Client) header(h http.Header, token string) {
	h.Set("Accept", "application/json")
	h.Set("X-Plex-Product", Product)
	h.Set("X-Plex-Client-Identifier", c.ClientID)
	h.Set("X-Plex-Version", cmp.Or(c.Version, "dev"))
	h.Set("X-Plex-Device", cmp.Or(c.Device, "Handheld"))
	h.Set("X-Plex-Device-Name", cmp.Or(c.Device, "Handheld"))
	h.Set("X-Plex-Platform", "Linux")
	if token != "" {
		h.Set("X-Plex-Token", token)
	}
}

// statusError is a reply that wasn't 2xx.
type statusError struct {
	Code int
	URL  string
}

func (e *statusError) Error() string { return fmt.Sprintf("plex: %s answered %d", e.URL, e.Code) }

// do sends a request and decodes its JSON reply into out, if out isn't nil.
func (c *Client) do(ctx context.Context, method, u, token string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return err
	}
	c.header(req.Header, token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		host := u
		if p, err := url.Parse(u); err == nil {
			host = p.Host + p.Path
		}
		return &statusError{Code: resp.StatusCode, URL: host}
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out)
}

// unauthorized reports whether err is plex.tv or a server refusing the token.
func unauthorized(err error) bool {
	var se *statusError
	return errors.As(err, &se) && se.Code == http.StatusUnauthorized
}

// Pin is a sign-in code waiting to be entered at plex.tv/link.
type Pin struct {
	ID      int64
	Code    string
	Expires time.Time
}

// LinkURL is the page the code is entered on.
const LinkURL = "plex.tv/link"

// AuthURL is a page that signs in with p's code without typing it, for a
// phone's camera to open from a QR code.
func (c *Client) AuthURL(p Pin) string {
	return "https://app.plex.tv/auth#?clientID=" + url.QueryEscape(c.ClientID) + "&code=" + url.QueryEscape(p.Code) +
		"&context%5Bdevice%5D%5Bproduct%5D=" + url.QueryEscape(Product)
}

type pinReply struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
	ExpiresIn int       `json:"expiresIn"`
	AuthToken *string   `json:"authToken"`
}

// NewPin asks plex.tv for a four-character code to enter at plex.tv/link.
func (c *Client) NewPin(ctx context.Context) (Pin, error) {
	var r pinReply
	if err := c.do(ctx, http.MethodPost, c.tv()+"/api/v2/pins", "", &r); err != nil {
		return Pin{}, err
	}
	if r.Code == "" {
		return Pin{}, errors.New("plex: no code in the reply")
	}
	exp := r.ExpiresAt
	if exp.IsZero() {
		exp = time.Now().Add(time.Duration(cmp.Or(r.ExpiresIn, 900)) * time.Second)
	}
	return Pin{ID: r.ID, Code: r.Code, Expires: exp}, nil
}

// CheckPin reports the account's token once p's code has been entered, and
// "" until then.
func (c *Client) CheckPin(ctx context.Context, p Pin) (string, error) {
	var r pinReply
	u := c.tv() + "/api/v2/pins/" + strconv.FormatInt(p.ID, 10) + "?code=" + url.QueryEscape(p.Code)
	if err := c.do(ctx, http.MethodGet, u, "", &r); err != nil {
		return "", err
	}
	if r.AuthToken == nil {
		return "", nil
	}
	return *r.AuthToken, nil
}

// Account is who signed in.
type Account struct {
	Name string
}

// User asks plex.tv whose token it is; ErrSignedOut when plex.tv no longer
// takes it.
func (c *Client) User(ctx context.Context, token string) (Account, error) {
	var r struct {
		Username, Title, FriendlyName string
	}
	if err := c.do(ctx, http.MethodGet, c.tv()+"/api/v2/user", token, &r); err != nil {
		if unauthorized(err) {
			return Account{}, ErrSignedOut
		}
		return Account{}, err
	}
	return Account{Name: cmp.Or(r.FriendlyName, r.Title, r.Username)}, nil
}

// Conn is one address of a server.
type Conn struct {
	URI          string `json:"uri"`
	Local, Relay bool
}

// Server is a Plex Media Server the account can use.
type Server struct {
	ID, Name string
	Token    string // the server's own token for this account
	Owned    bool
	Conns    []Conn
}

type resource struct {
	Name             string `json:"name"`
	ClientIdentifier string `json:"clientIdentifier"`
	Provides         string `json:"provides"`
	AccessToken      string `json:"accessToken"`
	Owned            bool   `json:"owned"`
	Connections      []struct {
		URI   string `json:"uri"`
		Local bool   `json:"local"`
		Relay bool   `json:"relay"`
	} `json:"connections"`
}

// Servers lists the account's servers, the ones it owns first.
func (c *Client) Servers(ctx context.Context, token string) ([]Server, error) {
	var rs []resource
	u := c.clients() + "/api/v2/resources?includeHttps=1&includeRelay=1"
	if err := c.do(ctx, http.MethodGet, u, token, &rs); err != nil {
		if unauthorized(err) {
			return nil, ErrSignedOut
		}
		return nil, err
	}
	var out []Server
	for _, r := range rs {
		if !slices.Contains(strings.Split(r.Provides, ","), "server") {
			continue
		}
		s := Server{ID: r.ClientIdentifier, Name: r.Name, Token: cmp.Or(r.AccessToken, token), Owned: r.Owned}
		for _, cn := range r.Connections {
			if cn.URI != "" {
				s.Conns = append(s.Conns, Conn{URI: strings.TrimRight(cn.URI, "/"), Local: cn.Local, Relay: cn.Relay})
			}
		}
		out = append(out, s)
	}
	slices.SortStableFunc(out, func(a, b Server) int {
		switch {
		case a.Owned == b.Owned:
			return 0
		case a.Owned:
			return -1
		}
		return 1
	})
	return out, nil
}

// rank orders addresses: at home first, then ones over the internet (a
// domain among them), then Plex's relay, which is slow and capped.
func rank(c Conn) int {
	switch {
	case c.Relay:
		return 2
	case c.Local:
		return 0
	}
	return 1
}

// connectWait is how long each address has to answer.
const connectWait = 6 * time.Second

// Connect finds the address of s that answers, trying them all at once and
// taking the best ranked of those that do; first, when not empty, is tried
// along with them and wins a tie, being the one that worked last time.
func (c *Client) Connect(ctx context.Context, s Server, first string) (string, error) {
	conns := slices.Clone(s.Conns)
	if first != "" && !slices.ContainsFunc(conns, func(cn Conn) bool { return cn.URI == first }) {
		conns = append(conns, Conn{URI: first})
	}
	if len(conns) == 0 {
		return "", ErrUnreachable
	}
	slices.SortStableFunc(conns, func(a, b Conn) int {
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		switch {
		case a.URI == first:
			return -1
		case b.URI == first:
			return 1
		}
		return 0
	})
	ctx, cancel := context.WithTimeout(ctx, connectWait)
	defer cancel()
	ok := make([]bool, len(conns))
	done := make(chan int, len(conns))
	var wg sync.WaitGroup
	for i, cn := range conns {
		wg.Go(func() {
			if c.do(ctx, http.MethodGet, cn.URI+"/identity", s.Token, nil) == nil {
				ok[i] = true
			}
			done <- i
		})
	}
	go func() { wg.Wait(); close(done) }()
	// The best ranked answering wins: once every address ranked above one
	// that answered has ended, it is the one.
	ended := make([]bool, len(conns))
	for i := range done {
		ended[i] = true
		for j := range conns {
			if !ended[j] {
				break
			}
			if ok[j] {
				return conns[j].URI, nil
			}
		}
	}
	for j := range conns {
		if ok[j] {
			return conns[j].URI, nil
		}
	}
	return "", ErrUnreachable
}
