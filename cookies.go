package neptune

import (
	"net/http"
	"net/url"
	"sync"
)

// newCookieJar returns a minimal in-memory cookie jar.
func newCookieJar() http.CookieJar { return &cookieJar{} }

type cookieJar struct {
	mu      sync.Mutex
	entries map[string][]*http.Cookie
}

func jarKey(u *url.URL) string { return u.Scheme + "://" + u.Host }

// SetCookies implements http.CookieJar.
func (j *cookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.entries == nil {
		j.entries = map[string][]*http.Cookie{}
	}
	j.entries[jarKey(u)] = append(j.entries[jarKey(u)], cookies...)
}

// Cookies implements http.CookieJar.
func (j *cookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]*http.Cookie(nil), j.entries[jarKey(u)]...)
}
