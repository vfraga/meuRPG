package table

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	loginCookie   = "__Host-meurpg_login"
	sessionCookie = "__Host-meurpg_session"
	dialTimeout   = 10 * time.Second
)

var (
	formAction = regexp.MustCompile(`<form method="post" action="([^"]*)"`)
	formHidden = regexp.MustCompile(`<input type="hidden" name="([^"]*)" value="([^"]*)">`)
)

// Dialer returns an HTTP transport that dials every *.localhost name on
// 127.0.0.1: Linux's resolver does not send them there by itself.
func Dialer(maxConns int) *http.Transport {
	d := &net.Dialer{Timeout: dialTimeout}
	return &http.Transport{
		MaxIdleConnsPerHost: maxConns,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err == nil && strings.HasSuffix(host, ".localhost") {
				address = net.JoinHostPort("127.0.0.1", port)
			}
			return d.DialContext(ctx, network, address)
		},
	}
}

// cookieTransport sends a person's session cookie by hand: a cookie jar holds
// a Secure cookie back over plain http.
type cookieTransport struct {
	cookie *http.Cookie
	next   http.RoundTripper
}

// RoundTrip implements http.RoundTripper.
func (c cookieTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.AddCookie(c.cookie)
	return c.next.RoundTrip(r)
}

// signer signs people in through the devidp's form.
type signer struct {
	base     string
	api, idp *http.Client // neither follows a redirect
}

func newSigner(base string, api, idp http.RoundTripper) signer {
	stay := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return signer{
		base: base,
		api:  &http.Client{Transport: api, CheckRedirect: stay},
		idp:  &http.Client{Transport: idp, CheckRedirect: stay},
	}
}

// reply is a response with its body read.
type reply struct {
	body     string
	location string
	cookies  []*http.Cookie
}

func exchange(client *http.Client, req *http.Request, want int) (reply, error) {
	resp, err := client.Do(req)
	if err != nil {
		return reply{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return reply{}, err
	}
	if resp.StatusCode != want && (want != http.StatusFound || resp.StatusCode != http.StatusSeeOther) {
		return reply{}, fmt.Errorf("%s %s: status %d, want %d", req.Method, req.URL.Path, resp.StatusCode, want)
	}
	return reply{body: string(body), location: resp.Header.Get("Location"), cookies: resp.Cookies()}, nil
}

func get(ctx context.Context, client *http.Client, target string, want int, cookies ...*http.Cookie) (reply, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return reply{}, err
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return exchange(client, req, want)
}

func cookieNamed(cookies []*http.Cookie, name string) (*http.Cookie, error) {
	for _, c := range cookies {
		if c.Name == name {
			return c, nil
		}
	}
	return nil, fmt.Errorf("no %s cookie", name)
}

// signIn returns the session cookie of the devidp user with that subject.
func (s signer) signIn(ctx context.Context, subject string) (*http.Cookie, error) {
	start, err := get(ctx, s.api, s.base+"/auth/login?return_to=/", http.StatusFound)
	if err != nil {
		return nil, err
	}
	login, err := cookieNamed(start.cookies, loginCookie)
	if err != nil {
		return nil, err
	}
	callback, err := s.chooseUser(ctx, start.location, subject)
	if err != nil {
		return nil, err
	}
	done, err := get(ctx, s.api, callback, http.StatusFound, login)
	if err != nil {
		return nil, err
	}
	return cookieNamed(done.cookies, sessionCookie)
}

// chooseUser opens the devidp's login page and posts its form as the user,
// and returns where the devidp sends the browser back to.
func (s signer) chooseUser(ctx context.Context, authorize, subject string) (string, error) {
	page, err := get(ctx, s.idp, authorize, http.StatusOK)
	if err != nil {
		return "", err
	}
	action := formAction.FindStringSubmatch(page.body)
	at, err := url.Parse(authorize)
	if err != nil || action == nil {
		return "", errors.New("the devidp's page has no login form")
	}
	form := url.Values{"user": {subject}}
	for _, field := range formHidden.FindAllStringSubmatch(page.body, -1) {
		form.Set(field[1], html.UnescapeString(field[2]))
	}
	target := at.ResolveReference(&url.URL{Path: html.UnescapeString(action[1])})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	sent, err := exchange(s.idp, req, http.StatusFound)
	return sent.location, err
}
