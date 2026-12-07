// Package neptune implements a client for the Neptune charging platform
// web API used by the WeChat H5 charging site.
package neptune

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Default endpoints used by the web front end.
const (
	DefaultBaseURL      = "http://www.szlzxn.cn"
	DefaultSecureURL    = "https://szlzxn.cn"
	DefaultImageBaseURL = "http://120.24.103.8:8080/ROOTCN/images/"
	DefaultUploadURL    = "http://szlzxn.top/wxn/uploadFile"
	DefaultTextAdsURL   = "https://szlzxn.top/ffiaccount/getTextAds"
	DefaultDefaultUA    = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) " +
		"AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 MicroMessenger/8.0.47"
)

// ErrEmptyResponse is returned when the server answers with an empty body.
var ErrEmptyResponse = errors.New("neptune: empty response body")

// APIError is returned for transport or protocol failures.
type APIError struct {
	StatusCode int
	Body       string
	Err        error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("neptune: http %d: %v", e.StatusCode, e.Err)
	}
	return fmt.Sprintf("neptune: http %d: %s", e.StatusCode, e.Body)
}

func (e *APIError) Unwrap() error { return e.Err }

// Envelope is the common JSON wrapper returned by every endpoint.
type Envelope struct {
	Success bool            `json:"success"`
	Msg     string          `json:"msg"`
	Obj     json.RawMessage `json:"obj"`
}

// Result exposes the raw envelope fields alongside the decoded payload.
type Result[T any] struct {
	Success bool
	Msg     string
	Obj     T
	Raw     json.RawMessage
}

// Credentials identify a logged-in charging account.
type Credentials struct {
	OpenID     string
	AreaID     int64
	EmployeeID int64
}

// Config controls the transport used by Client.
type Config struct {
	// BaseURL is the plain-HTTP API root, e.g. http://www.szlzxn.cn.
	BaseURL string
	// SecureURL is the HTTPS API root, e.g. https://szlzxn.cn.
	SecureURL string
	// UploadURL is the fault-report image upload endpoint.
	UploadURL string
	// TextAdsURL serves the in-app text advertisement payload.
	TextAdsURL string
	// UserAgent is sent with every request. Defaults to a WeChat client string.
	UserAgent string
	// HTTPClient overrides the underlying transport.
	HTTPClient *http.Client
	// Timeout bounds each request when HTTPClient is nil.
	Timeout time.Duration
	// Jar keeps session cookies, which the SMS captcha flow requires.
	Jar http.CookieJar
}

func (c *Config) setDefaults() {
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	if c.SecureURL == "" {
		c.SecureURL = DefaultSecureURL
	}
	if c.UploadURL == "" {
		c.UploadURL = DefaultUploadURL
	}
	if c.TextAdsURL == "" {
		c.TextAdsURL = DefaultTextAdsURL
	}
	if c.UserAgent == "" {
		c.UserAgent = DefaultDefaultUA
	}
	if c.Jar == nil {
		c.Jar = newCookieJar()
	}
	if c.HTTPClient == nil {
		timeout := c.Timeout
		if timeout == 0 {
			timeout = 20 * time.Second
		}
		c.HTTPClient = &http.Client{Timeout: timeout, Jar: c.Jar}
	}
	if c.Timeout == 0 && c.HTTPClient != nil {
		c.Timeout = 20 * time.Second
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	c.SecureURL = strings.TrimRight(c.SecureURL, "/")
}

// Client is safe for concurrent use.
type Client struct {
	cfg  Config
	cred Credentials
	mu   sync.RWMutex
}

// Option customises a Client at construction time.
type Option func(*Client)

// WithBaseURL overrides the API root.
func WithBaseURL(u string) Option { return func(c *Client) { c.cfg.BaseURL = u } }

// WithSecureURL overrides the HTTPS API root.
func WithSecureURL(u string) Option { return func(c *Client) { c.cfg.SecureURL = u } }

// WithUploadURL overrides the image upload endpoint.
func WithUploadURL(u string) Option { return func(c *Client) { c.cfg.UploadURL = u } }

// WithTextAdsURL overrides the text advertisement endpoint.
func WithTextAdsURL(u string) Option { return func(c *Client) { c.cfg.TextAdsURL = u } }

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) Option { return func(c *Client) { c.cfg.UserAgent = ua } }

// WithHTTPClient overrides the HTTP transport.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.cfg.HTTPClient = h } }

// WithTimeout sets the per-request timeout when no custom client is supplied.
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.cfg.Timeout = d } }

// New creates a client. Credentials may be empty and set later with SetCredentials.
func New(openID string, areaID int64, employeeID int64, opts ...Option) *Client {
	c := &Client{cred: Credentials{OpenID: openID, AreaID: areaID, EmployeeID: employeeID}}
	for _, o := range opts {
		o(c)
	}
	c.cfg.setDefaults()
	return c
}

// SetCredentials updates the account credentials used by subsequent calls.
func (c *Client) SetCredentials(openID string, areaID int64, employeeID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cred = Credentials{OpenID: openID, AreaID: areaID, EmployeeID: employeeID}
}

// Credentials returns a copy of the current credentials.
func (c *Client) Credentials() Credentials {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cred
}

// Config returns a copy of the resolved client configuration.
func (c *Client) Config() Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg
}

func (c *Client) credentials() Credentials {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cred
}

type params map[string]string

func (p params) set(k, v string) params {
	p[k] = v
	return p
}

func (p params) setInt(k string, v int64) params {
	p[k] = fmt.Sprintf("%d", v)
	return p
}

func (p params) setFloat(k string, v float64) params {
	p[k] = trimFloat(v)
	return p
}

func trimFloat(v float64) string {
	s := fmt.Sprintf("%f", v)
	s = strings.TrimRight(s, "0")
	return strings.TrimRight(s, ".")
}

// postForm performs a form-encoded POST against the API root and returns the
// parsed envelope.
func (c *Client) postForm(ctx context.Context, path string, p params) (*Envelope, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if p == nil {
		p = params{}
	}
	form := url.Values{}
	for k, v := range p {
		form.Set(k, v)
	}
	u := c.cfg.BaseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, &APIError{Err: err}
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Err: err}
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return nil, ErrEmptyResponse
	}
	var env Envelope
	if err := decodeJSON([]byte(trimmed), &env); err != nil {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: trimErrorBody(trimmed), Err: err}
	}
	return &env, nil
}

// trimErrorBody keeps non-JSON server pages short enough to read in an error.
func trimErrorBody(body string) string {
	body = strings.TrimSpace(body)
	if len(body) > 300 {
		return body[:300] + "..."
	}
	return body
}

// get performs a GET with the configured headers.
func (c *Client) get(ctx context.Context, u string) ([]byte, int, error) {
	return c.getBytesWithAccept(ctx, u)
}

func (c *Client) getBytes(ctx context.Context, u string) ([]byte, int, error) {
	return c.getBytesWithAccept(ctx, u)
}

func (c *Client) getBytesWithAccept(ctx context.Context, u string) ([]byte, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, &APIError{Err: err}
	}
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, &APIError{Err: err}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, &APIError{StatusCode: resp.StatusCode, Err: err}
	}
	return body, resp.StatusCode, nil
}

// postBytes posts a body with an explicit content type to an absolute URL.
func (c *Client) postBytes(ctx context.Context, u, contentType string, body []byte) ([]byte, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return nil, 0, &APIError{Err: err}
	}
	req.Header.Set("Content-Type", contentType)
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, &APIError{Err: err}
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, &APIError{StatusCode: resp.StatusCode, Err: err}
	}
	return respBody, resp.StatusCode, nil
}

// postFormAbsolute posts a form body to an absolute URL and returns the raw
// response bytes.
func (c *Client) postFormAbsolute(ctx context.Context, absURL string, p params) ([]byte, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	form := url.Values{}
	for k, v := range p {
		form.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, absURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, &APIError{Err: err}
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, &APIError{StatusCode: resp.StatusCode, Err: err}
	}
	return body, resp.StatusCode, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	if c.cfg.UserAgent != "" {
		req.Header.Set("User-Agent", c.cfg.UserAgent)
	}
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, &APIError{Err: err}
	}
	return resp, nil
}

// call issues a form POST and decodes obj into T.
func call[T any](ctx context.Context, c *Client, path string, p params) (*Result[T], error) {
	env, err := c.postForm(ctx, path, p)
	if err != nil {
		return nil, err
	}
	res := &Result[T]{Success: env.Success, Msg: env.Msg, Raw: env.Obj}
	if len(env.Obj) > 0 && string(env.Obj) != "null" {
		if err := decodeJSON(env.Obj, &res.Obj); err != nil {
			return nil, &APIError{Body: string(env.Obj), Err: err}
		}
	}
	return res, nil
}

// JSON returns the raw obj payload as compact JSON.
func (r *Result[T]) JSON() string { return string(r.Raw) }

// callWrite issues a form POST and discards the decoded payload.
func callWrite(ctx context.Context, c *Client, path string, p params) (*WriteResult, error) {
	env, err := c.postForm(ctx, path, p)
	if err != nil {
		return nil, err
	}
	return &WriteResult{Success: env.Success, Msg: env.Msg, Obj: append([]byte(nil), env.Obj...)}, nil
}

// Bool reports the success flag.
func (r *Result[T]) Bool() bool { return r.Success }

func decodeRows[T any](raw json.RawMessage) ([]T, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var rows []T
	if err := decodeJSON(raw, &rows); err != nil {
		return nil, &APIError{Body: string(raw), Err: err}
	}
	return rows, nil
}
