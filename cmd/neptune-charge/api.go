package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

const sessionCookie = "neptune_session"

type app struct {
	store   *sessionStore
	resv    *reservationStore
	cfg     serverConfig
	timeout int
}

// apiError is the JSON error envelope returned to the browser.
type apiError struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: http.StatusText(status), Message: msg})
}

// clientFor builds a Neptune client bound to a session.
func (a *app) clientFor(sess *session) *neptune.Client {
	opts := []neptune.Option{
		neptune.WithBaseURL(a.cfg.BaseURL),
		neptune.WithSecureURL(a.cfg.SecureURL),
		neptune.WithUploadURL(a.cfg.UploadURL),
		neptune.WithTextAdsURL(a.cfg.TextAdsURL),
		neptune.WithTimeout(time.Duration(a.timeout) * time.Second),
	}
	return neptune.New(sess.OpenID, sess.AreaID, sess.EmployeeID, opts...)
}

// withSession resolves the session cookie or writes 401.
func (a *app) withSession(h func(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		sess, ok := a.store.get(cookie.Value)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "session expired")
			return
		}
		h(w, r, sess, a.clientFor(sess))
	}
}

// syncEmployeeID caches the employee id resolved by the SDK on the server side.
func (a *app) syncEmployeeID(sess *session, c *neptune.Client) {
	if id := c.Credentials().EmployeeID; id != 0 && id != sess.EmployeeID {
		a.store.update(sess.ID, id)
		sess.EmployeeID = id
	}
}

// writeResult serialises a neptune.Result as {success, msg, data}.
type resultPayload struct {
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Data    any    `json:"data"`
}

func resultOf[T any](res *neptune.Result[T]) resultPayload {
	return resultPayload{Success: res.Success, Msg: res.Msg, Data: res.Obj}
}

func writeOf(res *neptune.WriteResult) resultPayload {
	p := resultPayload{Success: res.Success, Msg: res.Msg}
	if len(res.Obj) > 0 && string(res.Obj) != "null" {
		var v any
		if err := json.Unmarshal(res.Obj, &v); err == nil {
			p.Data = v
		}
	}
	return p
}

// scalarOf exposes a string obj payload under data, which endpoints such as
// car/start_result use to return the charge serial number.
func scalarOf[T any](res *neptune.Result[T]) resultPayload {
	return resultPayload{Success: res.Success, Msg: res.Msg, Data: res.Obj}
}

// handleErr maps errors to HTTP responses.
func handleErr(w http.ResponseWriter, err error) {
	var apiErr *neptune.APIError
	var svcErr *neptune.ServiceError
	switch {
	case errors.As(err, &apiErr):
		writeErr(w, http.StatusBadGateway, apiErr.Error())
	case errors.As(err, &svcErr):
		writeJSON(w, http.StatusOK, resultPayload{Success: false, Msg: svcErr.Message})
	default:
		writeErr(w, http.StatusBadGateway, err.Error())
	}
}

func decodeBody(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	return dec.Decode(v)
}

func queryInt(r *http.Request, key string, def int64) int64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}

func queryFloat(r *http.Request, key string, def float64) float64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}

func queryString(r *http.Request, key, def string) string {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	return v
}

func ctxTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 30*time.Second)
}
