package main

import (
	"net/http"
	"strconv"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

func (a *app) handleOrderList(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	term := parseTerm(r)
	kind := queryString(r, "kind", "wallet")
	var (
		logs any
		err  error
	)
	switch kind {
	case "card":
		res, e := c.GetCardChargeLog(r.Context(), term)
		if e == nil {
			logs = res.Obj
		}
		err = e
	default:
		res, e := c.GetChargeLog(r.Context(), term)
		if e == nil {
			logs = res.Obj
		}
		err = e
	}
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"term": term, "orders": logs})
}

func (a *app) handlePayLog(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	term := parseTerm(r)
	res, err := c.GetWxPayLog(r.Context(), term)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleCardPayLog(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	term := parseTerm(r)
	res, err := c.GetCardPayLog(r.Context(), term)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleEcuserPayLog(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	term := parseTerm(r)
	res, err := c.SearchEcuserPay(r.Context(), term, queryString(r, "userId", ""))
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

// payParams are forwarded to the browser so wx.chooseWXPay can be invoked
// inside WeChat; outside WeChat the browser cannot complete the payment.
type payParams struct {
	AppID     string `json:"appId"`
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

func toPayParams(res *neptune.Result[neptune.WalletPayResult]) map[string]any {
	return map[string]any{
		"success": res.Success,
		"msg":     res.Msg,
		"pay": payParams{
			AppID:     res.Obj.AppID,
			TimeStamp: res.Obj.TimeStamp,
			NonceStr:  res.Obj.NonceStr,
			Package:   res.Obj.PrepayID,
			SignType:  res.Obj.SignType,
			PaySign:   res.Obj.PaySign,
		},
	}
}

func (a *app) handleRecharge(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		TotalFee float64 `json:"totalFee"`
		GivenFee float64 `json:"givenFee"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.OrdersSubmit(r.Context(), req.TotalFee, req.GivenFee)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPayParams(res))
}

func (a *app) handleCardRecharge(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		TotalFee   float64 `json:"totalFee"`
		GivenFee   float64 `json:"givenFee"`
		CardNo     string  `json:"cardNo"`
		DevAddress string  `json:"devAddress"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.OrdersSubmitCardRecharge(r.Context(), req.TotalFee, req.GivenFee, req.CardNo, req.DevAddress)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPayParams(res))
}

// handleBoundCardRecharge recharges a card already bound to the account; the
// server bills through ordersSubmitC with the card user id.
func (a *app) handleBoundCardRecharge(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		TotalFee float64 `json:"totalFee"`
		CardID   string  `json:"cardId"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.TotalFee <= 0 || req.CardID == "" {
		writeErr(w, http.StatusBadRequest, "totalFee and cardId are required")
		return
	}
	res, err := c.OrdersSubmitCardBalance(r.Context(), req.TotalFee, req.CardID)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPayParams(res))
}

func (a *app) handleEcuserRecharge(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		DevAddress string `json:"devAddress"`
		UserID     string `json:"userId"`
		Type       int    `json:"type"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.OrdersSubmitEcuser(r.Context(), req.DevAddress, req.UserID, req.Type)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPayParams(res))
}

type cardView struct {
	UserID                string  `json:"userId"`
	CarNo                 string  `json:"carNo"`
	CarType               int64   `json:"carType"`
	SerialNumber          int64   `json:"serialNumber"`
	Kind                  int     `json:"kind"`
	Balance               float64 `json:"balance"`
	BalanceYuan           float64 `json:"balanceYuan"`
	DiscountedBalanceYuan float64 `json:"discountedBalanceYuan"`
	PriceYuan             float64 `json:"priceYuan"`
	MothRent              float64 `json:"mothRent"`
	CarFee                float64 `json:"carFee"`
	Discount              float64 `json:"discount"`
	StartTime             int64   `json:"startTime"`
	EndTime               int64   `json:"endTime"`
	IsCharging            bool    `json:"isCharging"`
	DevAddress            string  `json:"devAddress"`
	Raw                   any     `json:"raw,omitempty"`
}

func cardViews(cards []neptune.Ecuser) []cardView {
	out := make([]cardView, 0, len(cards))
	for _, c := range cards {
		out = append(out, cardView{
			UserID:                c.UserID,
			CarNo:                 c.CarNo,
			CarType:               c.CarType,
			SerialNumber:          c.SerialNumber,
			Kind:                  int(c.Kind()),
			Balance:               c.Balance,
			BalanceYuan:           c.BalanceYuan(),
			DiscountedBalanceYuan: c.DiscountedBalanceYuan(),
			PriceYuan:             c.PriceYuan(),
			MothRent:              c.MothRent,
			CarFee:                c.CarFee,
			Discount:              c.Discount,
			StartTime:             c.StartTime,
			EndTime:               c.EndTime,
			IsCharging:            c.IsCharging,
			DevAddress:            c.DevAddress,
		})
	}
	return out
}

func (a *app) handleCardList(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	carState := int(queryInt(r, "carState", 1))
	res, err := c.ListEcusers(r.Context(), carState, queryString(r, "devAddress", ""))
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": res.Success,
		"msg":     res.Msg,
		"cards":   cardViews(res.Obj),
	})
}

func (a *app) handleCardBuyList(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	res, err := c.GetEcuserBuyList(r.Context(), queryString(r, "devAddress", ""))
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": res.Success,
		"msg":     res.Msg,
		"cards":   cardViews(res.Obj),
	})
}

func (a *app) handlePhysicalCard(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	cardNo := queryString(r, "cardNo", "")
	if cardNo == "" {
		user, err := c.GetUserInfo(r.Context())
		if err != nil {
			handleErr(w, err)
			return
		}
		cardNo = user.Obj.CardNo
	}
	if cardNo == "" {
		writeErr(w, http.StatusBadRequest, "no physical card bound")
		return
	}
	res, err := c.GetPhysicalCard(r.Context(), cardNo)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleBindCard(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		CardNo string `json:"cardNo"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.BindPhysicalCard(r.Context(), req.CardNo)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleUnbindCard(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		CardNo string `json:"cardNo"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.UnbindPhysicalCard(r.Context(), req.CardNo)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
