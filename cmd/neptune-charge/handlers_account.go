package main

import (
	"net/http"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

func (a *app) handleSnapshot(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	snap, err := c.LoadSession(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	a.syncEmployeeID(sess, c)
	writeJSON(w, http.StatusOK, map[string]any{
		"user":            snap.User,
		"messageFlags":    snap.MessageFlags,
		"refundableCents": snap.RefundableCents,
		"invoiceEnabled":  snap.InvoiceEnabled,
		"cards":           snap.Cards,
		"activeCharges":   snap.ActiveCharges,
	})
}

func (a *app) handleUser(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetUserInfo(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	a.syncEmployeeID(sess, c)
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleSetNickname(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		Nickname string `json:"nickname"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.SetNickname(r.Context(), req.Nickname)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleSetLanguage(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		Language int `json:"language"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.SetLanguage(r.Context(), req.Language)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleSetMsgTime(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		Accept    int    `json:"accept"`
		StartTime string `json:"startTime"`
		StopTime  string `json:"stopTime"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.SetMsgTime(r.Context(), req.Accept, req.StartTime, req.StopTime)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleMessages(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetMsgs(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleSystemMessages(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.ListSystemMessages(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleReadMessage(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		MsgType int   `json:"msgType"`
		MsgID   int64 `json:"msgId"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.MsgType == 0 {
		req.MsgType = 2
	}
	res, err := c.ReadMessage(r.Context(), req.MsgType, req.MsgID)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleFaultReports(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.ListFaultReports(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleFaultTypes(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetReportType(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleSubmitFault(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		DevAddress     string `json:"devAddress"`
		ReportType     string `json:"reportType"`
		ReportingPhone string `json:"reportingPhone"`
		Description    string `json:"description"`
		ImgURL         string `json:"imgUrl"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.SubmitFaultReport(r.Context(), neptune.FaultReportRequest{
		DevAddress:     req.DevAddress,
		ReportType:     req.ReportType,
		ReportingPhone: req.ReportingPhone,
		Description:    req.Description,
		ImgURL:         req.ImgURL,
	})
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleHelp(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetHelpList(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleRefundInfo(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetRefundInfo(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleRefund(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		AmountCents int64 `json:"amountCents"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.AmountCents <= 0 {
		writeErr(w, http.StatusBadRequest, "amount must be positive")
		return
	}
	res, err := c.Refund(r.Context(), req.AmountCents)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleArea(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	typ := int(queryInt(r, "type", 1))
	res, err := c.GetAreaInfo(r.Context(), typ)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}
