package main

import (
	"net/http"
	"strconv"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

func (a *app) handleInvoiceList(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	term := queryString(r, "year", "")
	if term == "" {
		term = strconv.Itoa(timeNow().Year())
	}
	res, err := c.ListInvoices(r.Context(), term)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleInvoiceInfo(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetInvoiceInfo(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleInvoiceTitles(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.ListInvoiceTitles(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

type invoiceTitleRequest struct {
	TitleID     int64  `json:"titleId"`
	TitleType   int    `json:"titleType"`
	TitleName   string `json:"titleName"`
	TitleNo     string `json:"titleNo"`
	Email       string `json:"email"`
	RegAddress  string `json:"regAddress"`
	RegPhone    string `json:"regPhone"`
	BankName    string `json:"bankName"`
	BankAccount string `json:"bankAccount"`
	Sort        int    `json:"sort"`
	IsUse       int    `json:"isUse"`
}

func (req invoiceTitleRequest) toSDK() neptune.InvoiceTitleRequest {
	return neptune.InvoiceTitleRequest{
		TitleID:     req.TitleID,
		TitleType:   req.TitleType,
		TitleName:   req.TitleName,
		TitleNo:     req.TitleNo,
		Email:       req.Email,
		RegAddress:  req.RegAddress,
		RegPhone:    req.RegPhone,
		BankName:    req.BankName,
		BankAccount: req.BankAccount,
		Sort:        req.Sort,
		IsUse:       req.IsUse,
	}
}

func (a *app) handleAddInvoiceTitle(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req invoiceTitleRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.AddInvoiceTitle(r.Context(), req.toSDK())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleUpdateInvoiceTitle(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req invoiceTitleRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.IsUse == 0 {
		req.IsUse = 1
	}
	res, err := c.UpdateInvoiceTitle(r.Context(), req.toSDK())
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

type addInvoiceRequest struct {
	InvoiceType    int     `json:"invoiceType"`
	InvoiceContent string  `json:"invoiceContent"`
	InvoiceAmount  float64 `json:"invoiceAmount"`
	TitleType      int     `json:"titleType"`
	TitleName      string  `json:"titleName"`
	TitleNo        string  `json:"titleNo"`
	Email          string  `json:"email"`
	RegAddress     string  `json:"regAddress"`
	RegPhone       string  `json:"regPhone"`
	BankName       string  `json:"bankName"`
	BankAccount    string  `json:"bankAccount"`
	Remark         string  `json:"remark"`
	PayType        int     `json:"payType"`
	Term           string  `json:"term"`
	RechargeID     string  `json:"rechargeId"`
}

func (a *app) handleAddInvoice(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req addInvoiceRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.AddInvoice(r.Context(), neptune.AddInvoiceRequest{
		InvoiceType:    req.InvoiceType,
		InvoiceContent: req.InvoiceContent,
		InvoiceAmount:  req.InvoiceAmount,
		TitleType:      req.TitleType,
		TitleName:      req.TitleName,
		TitleNo:        req.TitleNo,
		Email:          req.Email,
		RegAddress:     req.RegAddress,
		RegPhone:       req.RegPhone,
		BankName:       req.BankName,
		BankAccount:    req.BankAccount,
		Remark:         req.Remark,
		PayType:        req.PayType,
		Term:           req.Term,
		RechargeID:     req.RechargeID,
	})
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

// handleInvoiceEligible lists the orders or payments that can be invoiced for a
// given ledger.
func (a *app) handleInvoiceEligible(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	term := parseTerm(r)
	payType := queryString(r, "payType", "1")
	switch payType {
	case "4":
		res, err := c.GetCardPayLogByInvoices(r.Context(), term)
		if err != nil {
			handleErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resultOf(res))
	case "2":
		res, err := c.GetEcuserPayByInvoices(r.Context(), term)
		if err != nil {
			handleErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resultOf(res))
	default:
		res, err := c.GetChargeLogByInvoices(r.Context(), term)
		if err != nil {
			handleErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resultOf(res))
	}
}

func (a *app) handleInvoiceDetails(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	id := queryString(r, "invoiceId", "")
	res, err := c.GetInvoiceDetails(r.Context(), id)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleInvoiceResend(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		InvoiceID string `json:"invoiceId"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.ResendInvoiceEmail(r.Context(), req.InvoiceID)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleStations(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	point := neptune.GMSPoint{
		Latitude:  queryFloat(r, "lat", 0),
		Longitude: queryFloat(r, "lng", 0),
	}
	devType := int(queryInt(r, "devType", 0))
	res, err := c.ListStations(r.Context(), point, devType)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleNearbyServices(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	point := neptune.GMSPoint{
		Latitude:  queryFloat(r, "lat", 0),
		Longitude: queryFloat(r, "lng", 0),
	}
	res, err := c.ListNearbyServices(r.Context(), point)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleCaptcha(w http.ResponseWriter, r *http.Request) {
	c := neptune.New("", a.defaultAreaID(), 0,
		neptune.WithBaseURL(a.cfg.BaseURL),
		neptune.WithTimeout(20*time.Second),
	)
	img, err := c.Captcha(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(img)
}

func (a *app) handleSendSMS(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		Telephone string `json:"telephone"`
		ValiCode  string `json:"valiCode"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.GetCMS(r.Context(), req.Telephone, req.ValiCode)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleBindPhone(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		Telephone string `json:"telephone"`
		Code      string `json:"code"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.BindPhone(r.Context(), req.Telephone, req.Code)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleUnbindPhone(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		Telephone string `json:"telephone"`
		Code      string `json:"code"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.UnbindPhone(r.Context(), req.Telephone, req.Code)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}
