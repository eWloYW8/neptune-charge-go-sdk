package main

import (
	"net/http"
	"strconv"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

func (a *app) handleResolveDevice(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	if addr == "" {
		writeErr(w, http.StatusBadRequest, "devAddress is required")
		return
	}
	res, err := c.ResolveDevAddress(r.Context(), addr)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleDeviceInfo(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	if addr == "" {
		writeErr(w, http.StatusBadRequest, "devAddress is required")
		return
	}
	typ := int(queryInt(r, "type", 0))
	res, err := c.GetDeviceInfo(r.Context(), neptune.DeviceQuery{DevAddress: addr, Type: typ})
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

type portView struct {
	Number        string `json:"number"`
	State         int    `json:"state"`
	Idle          bool   `json:"idle"`
	InUse         bool   `json:"inUse"`
	Fault         bool   `json:"fault"`
	FaultMetering bool   `json:"faultMetering"`
	FaultFuse     bool   `json:"faultFuse"`
	FaultRelay    bool   `json:"faultRelay"`
	Stored        bool   `json:"stored"`
}

func portViews(ports []neptune.Port) []portView {
	out := make([]portView, 0, len(ports))
	for _, p := range ports {
		out = append(out, portView{
			Number:        p.Number,
			State:         int(p.State),
			Idle:          p.Idle,
			InUse:         p.InUse,
			Fault:         p.Fault,
			FaultMetering: p.FaultMetering,
			FaultFuse:     p.FaultFuse,
			FaultRelay:    p.FaultRelay,
			Stored:        p.Stored,
		})
	}
	return out
}

func (a *app) handleDevicePorts(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	if addr == "" {
		writeErr(w, http.StatusBadRequest, "devAddress is required")
		return
	}
	res, ports, err := c.GetPortStatus(r.Context(), addr)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": res.Success,
		"msg":     res.Msg,
		"device":  res.Obj,
		"ports":   portViews(ports),
	})
}

func (a *app) handleServiceTel(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	res, err := c.GetServiceTel(r.Context(), addr)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleChargingStatus(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	payType := int(queryInt(r, "payType", 0))
	res, err := c.IsCharging(r.Context(), payType)
	if err != nil {
		handleErr(w, err)
		return
	}
	sessions := res.Obj
	if sessions == nil {
		sessions = []neptune.ChargingSession{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":  res.Success,
		"msg":      res.Msg,
		"sessions": sessions,
	})
}

// handleChargingChecks returns everything the payment screen needs for a
// device: device configuration, derived options, cards and prices.
func (a *app) handleChargingChecks(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	if addr == "" {
		writeErr(w, http.StatusBadRequest, "devAddress is required")
		return
	}
	res, err := c.GetDeviceInfo(r.Context(), neptune.DeviceQuery{DevAddress: addr})
	if err != nil {
		handleErr(w, err)
		return
	}
	dev := res.Obj
	cards, _ := c.ListEcusers(r.Context(), 1, dev.DevAddress)
	user, _ := c.GetUserInfo(r.Context())

	var cardList []neptune.Ecuser
	if cards != nil {
		cardList = cards.Obj
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":    res.Success,
		"msg":        res.Msg,
		"device":     dev,
		"options":    dev.ChargingOptions(),
		"cards":      cardList,
		"balance":    user.Obj.ReadyAccountMoney,
		"givenMoney": user.Obj.GivenAccountMoney,
	})
}

type startChargingRequest struct {
	DevAddress string  `json:"devAddress"`
	Port       string  `json:"port"`
	Mode       string  `json:"mode"`
	Money      float64 `json:"money"`
	Hours      int     `json:"hours"`
	FullStop   bool    `json:"fullStop"`
	PayType    int     `json:"payType"`
	CardUserID string  `json:"cardUserId"`
	SafeOpen   int     `json:"safeOpen"`
	SafeCharge float64 `json:"safeCharge"`
}

func (a *app) handleStartCharging(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req startChargingRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DevAddress == "" || req.Port == "" {
		writeErr(w, http.StatusBadRequest, "devAddress and port are required")
		return
	}
	devRes, err := c.GetDeviceInfo(r.Context(), neptune.DeviceQuery{DevAddress: req.DevAddress})
	if err != nil {
		handleErr(w, err)
		return
	}
	dev := devRes.Obj
	begin := neptune.BeginChargeRequest{
		DevAddress: req.DevAddress,
		Port:       req.Port,
		PayType:    req.PayType,
		SafeOpen:   req.SafeOpen,
		SafeCharge: dev.SafeCharge,
	}
	if req.FullStop {
		begin.FullStop = 1
	}
	// The web client encodes the selected option per billing mode:
	//   hourlyRate:  money = 60 * hours (minutes), or 5 for full stop
	//   dollarCharge: money = selected amount in yuan
	//   meterage:    money = 7, yuan7 = selected amount or minutes, plus fees
	//   mergeMeterage: money = selected amount or minutes, yuan7 = 59 default
	switch req.Mode {
	case string(neptune.ModeHourlyRate):
		if req.FullStop {
			begin.Money = 5
		} else if req.Hours > 0 {
			begin.Money = float64(req.Hours * 60)
		} else {
			writeErr(w, http.StatusBadRequest, "hours is required")
			return
		}
	case string(neptune.ModeDollarCharge):
		if req.Money <= 0 {
			writeErr(w, http.StatusBadRequest, "money is required")
			return
		}
		begin.Money = req.Money
	case string(neptune.ModeMeterage):
		begin.Money = 7
		begin.Efee = &dev.ECharge
		begin.ECharge = &dev.ECharge
		begin.ServiceCharge = &dev.ServiceCharge
		begin.UserID = req.CardUserID
		yuan7 := meterageYuan7(req, dev)
		begin.Yuan7 = &yuan7
	case string(neptune.ModeMergeMeterage):
		begin.ECharge = &dev.ECharge
		begin.UserID = req.CardUserID
		yuan7 := 59.0
		if req.FullStop {
			begin.Money = 5
		} else if req.Money > 0 {
			begin.Money = req.Money
		} else if req.Hours > 0 {
			begin.Money = float64(req.Hours * 60)
		}
		begin.Yuan7 = &yuan7
	case string(neptune.ModeDiscount):
		begin.Money = 10
		if req.Money > 0 {
			begin.Money = req.Money
		}
		begin.YuanMoney = &dev.YuannMoney
		yuannTime := int(dev.YuannTime)
		begin.YuanTime = &yuannTime
	default:
		if req.Money <= 0 {
			writeErr(w, http.StatusBadRequest, "money is required")
			return
		}
		begin.Money = req.Money
	}
	res, err := c.BeginChargeFromPayment(r.Context(), dev, req.Port, begin)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": res.Success,
		"msg":     res.Msg,
		"handle":  res.Obj,
	})
}

type stopChargingRequest struct {
	DevAddress  string `json:"devAddress"`
	Port        string `json:"port"`
	IsCabinet   bool   `json:"isCabinet"`
	BeforeMoney int64  `json:"beforeMoney"`
	EdtType     int    `json:"edtType"`
}

func (a *app) handleStopCharging(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req stopChargingRequest
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.DevAddress == "" || req.Port == "" {
		writeErr(w, http.StatusBadRequest, "devAddress and port are required")
		return
	}
	user, err := c.GetUserInfo(r.Context())
	if err != nil {
		handleErr(w, err)
		return
	}
	edtType := req.EdtType
	if edtType == 0 && req.IsCabinet {
		edtType = 12
	}
	res, err := c.OffCharge(r.Context(), neptune.OffChargeRequest{
		DevAddress:  req.DevAddress,
		Port:        req.Port,
		BeforeMoney: user.Obj.ReadyAccountMoney,
		EdtType:     edtType,
		Count:       1,
	})
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func (a *app) handleBill(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	port := queryString(r, "port", "")
	begin := queryString(r, "beginDate", "")
	if addr == "" || port == "" || begin == "" {
		writeErr(w, http.StatusBadRequest, "devAddress, port and beginDate are required")
		return
	}
	res, err := c.SelectBill(r.Context(), addr, port, begin)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

type telemetryPoint struct {
	T int64   `json:"t"`
	V float64 `json:"v"`
}

func toPoints(in []neptune.TelemetryPoint) []telemetryPoint {
	out := make([]telemetryPoint, 0, len(in))
	for _, p := range in {
		out = append(out, telemetryPoint{T: p.Timestamp, V: p.Value})
	}
	return out
}

func (a *app) handlePowerLog(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	port := queryString(r, "port", "")
	begin := queryString(r, "beginDate", "")
	dealMark := int(queryInt(r, "dealMark", 0))
	if addr == "" || port == "" || begin == "" {
		writeErr(w, http.StatusBadRequest, "devAddress, port and beginDate are required")
		return
	}
	res, err := c.SelectTewLog(r.Context(), addr, port, begin, dealMark)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":  res.Success,
		"msg":      res.Msg,
		"power":    toPoints(res.Obj.Power()),
		"current":  toPoints(res.Obj.Current()),
		"voltage":  toPoints(res.Obj.Voltage()),
		"temp":     toPoints(neptune.ParseTelemetry(res.Obj.TempLog)),
		"consumed": toPoints(neptune.ParseTelemetry(res.Obj.EleConsumLog)),
		"maxPower": res.Obj.PowerMax,
	})
}

func (a *app) handleDoorPassword(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	port := queryString(r, "port", "")
	begin := queryString(r, "beginDate", "")
	if addr == "" || port == "" || begin == "" {
		writeErr(w, http.StatusBadRequest, "devAddress, port and beginDate are required")
		return
	}
	res, err := c.GetDoorOpenPasswords(r.Context(), addr, port, begin)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleChargingSession(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	port := queryString(r, "port", "")
	begin := queryString(r, "beginDate", "")
	if addr == "" || port == "" || begin == "" {
		writeErr(w, http.StatusBadRequest, "devAddress, port and beginDate are required")
		return
	}
	dev, _ := c.GetDeviceInfo(r.Context(), neptune.DeviceQuery{DevAddress: addr})
	bill, _ := c.SelectBill(r.Context(), addr, port, begin)
	writeJSON(w, http.StatusOK, map[string]any{
		"device":    dev.Obj,
		"bill":      bill.Obj,
		"isCabinet": dev.Obj.IsCabinet(port),
	})
}

func (a *app) handleCarPrice(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	deviceNo := queryString(r, "deviceNo", "")
	res, err := c.GetCarPrice(r.Context(), deviceNo)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleCarStart(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		DeviceNo string `json:"deviceNo"`
		PortNo   string `json:"portNo"`
		PayType  int    `json:"payType"`
		UserID   string `json:"userId"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.StartCarCharging(r.Context(), neptune.CarStartRequest{
		DeviceNo: req.DeviceNo,
		PortNo:   req.PortNo,
		PayType:  req.PayType,
		UserID:   req.UserID,
	})
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleCarStartResult(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	serial := queryString(r, "chargeSerialNo", "")
	res, err := c.CarStartResult(r.Context(), serial)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, scalarOf(res))
}

func (a *app) handleCarBill(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	serial := queryString(r, "chargeSerialNo", "")
	res, err := c.GetCarBill(r.Context(), serial)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleCarPower(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	serial := queryString(r, "chargeSerialNo", "")
	res, err := c.GetCarPowerBilling(r.Context(), serial)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resultOf(res))
}

func (a *app) handleCarStop(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	var req struct {
		DeviceNo       string `json:"deviceNo"`
		PortNo         string `json:"portNo"`
		ChargeSerialNo string `json:"chargeSerialNo"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	res, err := c.StopCarCharging(r.Context(), req.DeviceNo, req.PortNo, req.ChargeSerialNo)
	if err != nil {
		handleErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, writeOf(res))
}

func parseTerm(r *http.Request) string {
	term := queryString(r, "term", "")
	if term != "" {
		return term
	}
	now := timeNow()
	return strconv.Itoa(now.Year()) + pad2(int(now.Month()))
}

// meterageYuan7 resolves the yuan7 value for metered charging: a fixed amount
// when the selected option is expressed in yuan, otherwise the minutes cap of
// the selected time preset, defaulting to 0 for full stop.
func meterageYuan7(req startChargingRequest, dev neptune.DeviceInfo) float64 {
	if req.Money > 0 {
		return req.Money
	}
	if req.FullStop {
		return 0
	}
	if req.Hours > 0 {
		return float64(req.Hours * 60)
	}
	return 0
}

// handleCZJCard reads a card balance directly from a CZJ recharge device.
func (a *app) handleCZJCard(w http.ResponseWriter, r *http.Request, sess *session, c *neptune.Client) {
	addr := queryString(r, "devAddress", "")
	if addr == "" {
		writeErr(w, http.StatusBadRequest, "devAddress is required")
		return
	}
	res, err := c.GetCardInfoByCZJ(r.Context(), addr)
	if err != nil {
		handleErr(w, err)
		return
	}
	cardNo, cents, ok := neptune.DecodeCZJCardInfo(res.Obj)
	writeJSON(w, http.StatusOK, map[string]any{
		"success": res.Success,
		"msg":     res.Msg,
		"raw":     res.Obj,
		"cardNo":  cardNo,
		"balance": cents,
		"decoded": ok,
	})
}
