package main

import (
	"net/http"
	"strings"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

// createReservationRequest is the payload accepted by the scheduling endpoint.
type createReservationRequest struct {
	DevAddress string  `json:"devAddress"`
	Port       string  `json:"port"`
	Mode       string  `json:"mode"`
	Money      float64 `json:"money"`
	Hours      int     `json:"hours"`
	FullStop   bool    `json:"fullStop"`
	PayType    int     `json:"payType"`
	CardUserID string  `json:"cardUserId"`
	SafeOpen   int     `json:"safeOpen"`
	// ScheduledAt is an RFC3339 timestamp with the browser's timezone offset.
	ScheduledAt string `json:"scheduledAt"`
}

func (a *app) handleCreateReservation(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req createReservationRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DevAddress == "" || req.Port == "" {
		writeErr(w, http.StatusBadRequest, "devAddress and port are required")
		return
	}
	when, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ScheduledAt))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "scheduledAt must be an RFC3339 timestamp")
		return
	}
	if when.Before(time.Now().Add(-1 * time.Minute)) {
		writeErr(w, http.StatusBadRequest, "scheduled time is in the past")
		return
	}
	if when.After(time.Now().Add(30 * 24 * time.Hour)) {
		writeErr(w, http.StatusBadRequest, "reservations are limited to 30 days ahead")
		return
	}

	// Verify the device and socket exist before storing the job.
	info, err := c.GetDeviceInfo(r.Context(), neptune.DeviceQuery{DevAddress: req.DevAddress})
	if err != nil {
		handleErr(w, err)
		return
	}
	if !info.Success {
		writeErr(w, http.StatusBadRequest, firstNonEmpty(info.Msg, "设备不可用"))
		return
	}

	uid, _ := randomID()
	res := &Reservation{
		ID:          uid,
		OpenID:      sess.OpenID,
		AreaID:      sess.AreaID,
		EmployeeID:  sess.EmployeeID,
		DevAddress:  req.DevAddress,
		DevName:     info.Obj.DevName,
		Port:        req.Port,
		Mode:        req.Mode,
		Money:       req.Money,
		Hours:       req.Hours,
		FullStop:    req.FullStop,
		PayType:     req.PayType,
		CardUserID:  req.CardUserID,
		SafeOpen:    req.SafeOpen,
		ScheduledAt: when,
		State:       ReservationPending,
		CreatedAt:   time.Now(),
	}
	a.resv.add(res)
	writeJSON(w, http.StatusOK, res)
}

func (a *app) handleListReservations(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	items := a.resv.list(sess.OpenID)
	writeJSON(w, http.StatusOK, map[string]any{"reservations": items})
}

func (a *app) handleCancelReservation(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	item, ok := a.resv.update(req.ID, func(rr *Reservation) {
		if rr.OpenID == sess.OpenID && rr.State == ReservationPending {
			rr.State = ReservationCancelled
			rr.Message = "已取消"
		}
	})
	if !ok || item == nil || item.OpenID != sess.OpenID {
		writeErr(w, http.StatusNotFound, "reservation not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *app) handleDeleteReservation(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	items := a.resv.list(sess.OpenID)
	found := false
	for _, item := range items {
		if item.ID == req.ID {
			found = true
			break
		}
	}
	if !found {
		writeErr(w, http.StatusNotFound, "reservation not found")
		return
	}
	a.resv.remove(req.ID)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
