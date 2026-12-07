package main

import (
	"net/http"
	"strings"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

type loginRequest struct {
	OpenID     string `json:"openId"`
	AreaID     int64  `json:"areaId"`
	EmployeeID int64  `json:"employeeId"`
}

func (a *app) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.OpenID = strings.TrimSpace(req.OpenID)
	if req.OpenID == "" {
		writeErr(w, http.StatusBadRequest, "openId is required")
		return
	}
	if req.AreaID <= 0 {
		req.AreaID = a.defaultAreaID()
	}
	c := neptune.New(req.OpenID, req.AreaID, req.EmployeeID,
		neptune.WithBaseURL(a.cfg.BaseURL),
		neptune.WithSecureURL(a.cfg.SecureURL),
		neptune.WithUploadURL(a.cfg.UploadURL),
		neptune.WithTextAdsURL(a.cfg.TextAdsURL),
		neptune.WithTimeout(time.Duration(a.timeout)*time.Second),
	)
	user, err := c.Login(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	sess := a.store.create(req.OpenID, req.AreaID, user.EmployeeID)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sess.ID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(a.store.ttl.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"openId":     sess.OpenID,
		"areaId":     sess.AreaID,
		"employeeId": sess.EmployeeID,
		"user":       user,
	})
}

func (a *app) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		a.store.delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *app) handleSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false, "defaultAreaId": a.defaultAreaID()})
		return
	}
	sess, ok := a.store.get(cookie.Value)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false, "defaultAreaId": a.defaultAreaID()})
		return
	}
	c := a.clientFor(sess)
	user, err := c.GetUserInfo(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	if user.Obj.EmployeeID > 0 {
		a.syncEmployeeID(sess, c)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"openId":        sess.OpenID,
		"areaId":        sess.AreaID,
		"employeeId":    sess.EmployeeID,
		"defaultAreaId": a.defaultAreaID(),
		"user":          user.Obj,
	})
}

func (a *app) defaultAreaID() int64 { return a.cfg.AreaID }
