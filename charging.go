package neptune

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var errMissingEmployeeID = errors.New("neptune: server did not return an employee id")

func formatInt(v int64) string { return fmt.Sprintf("%d", v) }

// DeviceQuery identifies a charging pile by devaddress.
type DeviceQuery struct {
	DevAddress string
	// Type selects an extended device view; the socket selector uses 1.
	Type int
	// Number selects a port number view; unused by the H5 client.
	Number string
}

// GetDeviceInfo returns the device description for a charging pile.
func (c *Client) GetDeviceInfo(ctx context.Context, q DeviceQuery) (*Result[DeviceInfo], error) {
	cr := c.credentials()
	p := params{
		"areaId":     formatInt(cr.AreaID),
		"devaddress": q.DevAddress,
	}
	if q.Type > 0 {
		p.set("type", formatInt(int64(q.Type)))
	}
	if q.Number != "" {
		p.set("number", q.Number)
	}
	return call[DeviceInfo](ctx, c, "/wxn/getDeviceInfo", p)
}

// GetDeviceInfoByNumber resolves a device using its numeric code.
func (c *Client) GetDeviceInfoByNumber(ctx context.Context, number string) (*Result[DeviceInfo], error) {
	return c.GetDeviceInfo(ctx, DeviceQuery{DevAddress: number})
}

// CarDeviceNo returns the identifier used by the car charging endpoints,
// falling back to the device address when the server omits deviceNo.
func (d DeviceInfo) CarDeviceNo() string {
	if d.DeviceNo != "" {
		return d.DeviceNo
	}
	return d.DevAddress
}

// GetCarPrice returns the time-of-use electricity price for a car pile.
func (c *Client) GetCarPrice(ctx context.Context, deviceNo string) (*Result[CarPrice], error) {
	cr := c.credentials()
	return call[CarPrice](ctx, c, "/wxn/car/price", params{
		"deviceNo": deviceNo,
		"areaId":   formatInt(cr.AreaID),
	})
}

// CarStartRequest starts a new-energy car charging session.
type CarStartRequest struct {
	DeviceNo string
	PortNo   string
	PayType  int
	// UserID selects an electronic card for card payment; leave empty for
	// balance payment.
	UserID string
}

// StartCarCharging begins a car charging session and returns the serial number
// to poll with CarStartResult.
func (c *Client) StartCarCharging(ctx context.Context, req CarStartRequest) (*Result[string], error) {
	cr := c.credentials()
	return call[string](ctx, c, "/wxn/car/start", params{
		"deviceNo":   req.DeviceNo,
		"portNo":     req.PortNo,
		"employeeId": formatInt(cr.EmployeeID),
		"areaId":     formatInt(cr.AreaID),
		"payType":    formatInt(int64(req.PayType)),
		"userId":     req.UserID,
	})
}

// CarStartResult polls whether the car charging session has started.
func (c *Client) CarStartResult(ctx context.Context, chargeSerialNo string) (*Result[string], error) {
	cr := c.credentials()
	return call[string](ctx, c, "/wxn/car/start_result", params{
		"employeeId":     formatInt(cr.EmployeeID),
		"areaId":         formatInt(cr.AreaID),
		"chargeSerialNo": chargeSerialNo,
	})
}

// GetCarBill returns the final bill for a car charging session.
func (c *Client) GetCarBill(ctx context.Context, chargeSerialNo string) (*Result[CarBill], error) {
	cr := c.credentials()
	return call[CarBill](ctx, c, "/wxn/car/bill", params{
		"areaId":         formatInt(cr.AreaID),
		"employeeId":     formatInt(cr.EmployeeID),
		"chargeSerialNo": chargeSerialNo,
	})
}

// GetCarPowerBilling returns the live car charging snapshot.
func (c *Client) GetCarPowerBilling(ctx context.Context, chargeSerialNo string) (*Result[CarChargingInfo], error) {
	cr := c.credentials()
	return call[CarChargingInfo](ctx, c, "/wxn/car/power_billing", params{
		"areaId":         formatInt(cr.AreaID),
		"employeeId":     formatInt(cr.EmployeeID),
		"chargeSerialNo": chargeSerialNo,
	})
}

// StopCarCharging stops a car charging session.
func (c *Client) StopCarCharging(ctx context.Context, deviceNo, portNo, chargeSerialNo string) (*WriteResult, error) {
	return callWrite(ctx, c, "/wxn/car/carstop", params{
		"deviceNo":       deviceNo,
		"portNo":         portNo,
		"chargeSerialNo": chargeSerialNo,
	})
}

// IsCharging reports the active charging sessions of the account. payType 2
// restricts the query to electronic-card sessions. A nil slice means no session
// is running.
func (c *Client) IsCharging(ctx context.Context, payType int) (*Result[[]ChargingSession], error) {
	cr := c.credentials()
	p := params{
		"areaId": formatInt(cr.AreaID),
		"openId": cr.OpenID,
	}
	if payType > 0 {
		p.set("payType", formatInt(int64(payType)))
	}
	return call[[]ChargingSession](ctx, c, "/wxn/isChargeing", p)
}

// ChargingSession is one active session row returned by /wxn/isChargeing.
type ChargingSession struct {
	DevAddress     string          `json:"devaddress"`
	DevPort        string          `json:"devport"`
	ChargeSerialNo string          `json:"chargeSerialNo"`
	UserID         string          `json:"userId"`
	PayType        int64           `json:"payType"`
	BeginDate      string          `json:"begindt"`
	IsCharging     bool            `json:"isCharging"`
	Index          int64           `json:"index"`
	Raw            json.RawMessage `json:"-"`
}

// BeginChargeRequest is the payload sent to /wxn/beginCharge. The web client
// builds it while navigating from the payment page.
type BeginChargeRequest struct {
	DevAddress    string
	Port          string
	Money         float64
	AreaID        *int64
	OpenID        string
	BeforeMoney   float64
	DevTypeID     int
	FullStop      int
	PayType       int
	SafeOpen      int
	SafeCharge    float64
	EdtType       int
	UserID        string
	Efee          *float64
	ECharge       *float64
	ServiceCharge *float64
	Yuan7         *float64
	YuanMoney     *float64
	YuanTime      *int
	// MsgFlag is echoed back from the first beginCharge response during polling.
	MsgFlag string
}

// BeginCharge opens a socket and starts a charging session. The web client
// retries this call every POWERON seconds while the response msgflag is
// non-empty, so callers may pass MsgFlag on retries.
func (c *Client) BeginCharge(ctx context.Context, req BeginChargeRequest) (*Result[string], error) {
	cr := c.credentials()
	p := params{
		"devaddress":  req.DevAddress,
		"port":        req.Port,
		"money":       trimFloat(req.Money),
		"areaId":      formatInt(cr.AreaID),
		"openId":      firstNonEmpty(req.OpenID, cr.OpenID),
		"beforemoney": trimFloat(req.BeforeMoney),
		"devtypeid":   formatInt(int64(req.DevTypeID)),
		"fullStop":    formatInt(int64(req.FullStop)),
		"payType":     formatInt(int64(req.PayType)),
		"safeOpen":    formatInt(int64(req.SafeOpen)),
		"safeCharge":  trimFloat(req.SafeCharge),
		"edtType":     formatInt(int64(req.EdtType)),
	}
	if req.UserID != "" {
		p.set("userId", req.UserID)
	}
	if req.Efee != nil {
		p.setFloat("efee", *req.Efee)
	}
	if req.ECharge != nil {
		p.setFloat("eCharge", *req.ECharge)
	}
	if req.ServiceCharge != nil {
		p.setFloat("serviceCharge", *req.ServiceCharge)
	}
	if req.Yuan7 != nil {
		p.setFloat("yuan7", *req.Yuan7)
	}
	if req.YuanMoney != nil {
		p.setFloat("yuannMoney", *req.YuanMoney)
	}
	if req.YuanTime != nil {
		p.setInt("yuannTime", int64(*req.YuanTime))
	}
	if req.MsgFlag != "" {
		p.set("msgflag", req.MsgFlag)
	}
	if req.AreaID != nil {
		p.setInt("areaId", *req.AreaID)
	}
	return call[string](ctx, c, "/wxn/beginCharge", p)
}

// OffChargeRequest stops a charging session from the charging screen.
type OffChargeRequest struct {
	DevAddress  string
	Port        string
	OpenID      string
	BeforeMoney int64
	EdtType     int
	Count       int
	// MsgFlag carries the server handle returned when the first close attempt
	// failed, matching the retry the web client performs.
	MsgFlag string
}

// OffCharge stops the current charging session. BeforeMoney is the wallet
// balance in cents.
func (c *Client) OffCharge(ctx context.Context, req OffChargeRequest) (*WriteResult, error) {
	cr := c.credentials()
	p := params{
		"devaddress":  req.DevAddress,
		"port":        req.Port,
		"openId":      firstNonEmpty(req.OpenID, cr.OpenID),
		"employeeid":  formatInt(cr.EmployeeID),
		"beforemoney": formatInt(req.BeforeMoney),
		"edtType":     formatInt(int64(req.EdtType)),
		"count":       formatInt(int64(req.Count)),
	}
	if req.MsgFlag != "" {
		p.set("msgflag", req.MsgFlag)
	}
	return callWrite(ctx, c, "/wxn/offCharge", p)
}

// SelectBill returns the bill for a socket between begindt and now. beginDate
// uses the yyyyMMddHHmmss encoding sent by the web client, e.g.
// "20261207224721".
func (c *Client) SelectBill(ctx context.Context, devAddress, devPort, beginDate string) (*Result[ChargeLog], error) {
	return call[ChargeLog](ctx, c, "/wxn/selectBill", params{
		"devaddress": devAddress,
		"devport":    devPort,
		"begindt":    beginDate,
	})
}

// SelectTewLog returns the per-slot telemetry for a socket. beginDate uses the
// yyyyMMddHHmmss encoding sent by the web client.
func (c *Client) SelectTewLog(ctx context.Context, devAddress, devPort, beginDate string, dealMark int) (*Result[PowerLog], error) {
	return call[PowerLog](ctx, c, "/wxn/selectTewlog", params{
		"devaddress": devAddress,
		"devport":    devPort,
		"begindt":    beginDate,
		"dealmark":   formatInt(int64(dealMark)),
	})
}

// GetDoorOpenPasswords returns the cabinet door password for a charging order.
func (c *Client) GetDoorOpenPasswords(ctx context.Context, devAddress, devPort, beginDate string) (*Result[string], error) {
	cr := c.credentials()
	return call[string](ctx, c, "/wxn/getDoorOpenPd", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"devaddress": devAddress,
		"devPort":    devPort,
		"beginDt":    beginDate,
	})
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// OrderDetailKind describes which detail view the web client opens for an
// order row.
type OrderDetailKind int

const (
	// OrderDetailSocket is a socket-based charging order.
	OrderDetailSocket OrderDetailKind = iota
	// OrderDetailCar is a new-energy car charging order.
	OrderDetailCar
	// OrderDetailPhysicalCard is a physical IC card order.
	OrderDetailPhysicalCard
)

// DetailKind maps a /wxn/getChargeLog row to the detail view the web client
// navigates to.
func (log ChargeLog) DetailKind() OrderDetailKind {
	if log.HasCarSerial() {
		return OrderDetailCar
	}
	if log.ConsumeType == 2 {
		return OrderDetailPhysicalCard
	}
	return OrderDetailSocket
}

// GetSocketOrderBill returns the socket order bill for a log row.
func (c *Client) GetSocketOrderBill(ctx context.Context, log ChargeLog) (*Result[ChargeLog], error) {
	return c.SelectBill(ctx, log.DevAddress, log.DevPort, log.BeginDate)
}

// GetPowerLog returns the per-slot power log for a socket order.
func (c *Client) GetPowerLog(ctx context.Context, log ChargeLog) (*Result[PowerLog], error) {
	return c.SelectTewLog(ctx, log.DevAddress, log.DevPort, log.BeginDate, int(log.DealMark))
}

// ChargingPollOptions controls the beginCharge retry loop.
type ChargingPollOptions struct {
	// Interval between attempts. The web client uses POWERON, 6 seconds.
	Interval time.Duration
	// MaxAttempts defaults to 16, or 23 for cabinet devices.
	MaxAttempts int
	// Cabinet selects the cabinet retry budget.
	Cabinet bool
	// OnAttempt is called after each attempt with the attempt number and the
	// current result.
	OnAttempt func(attempt int, res *Result[string])
}

// StartChargingThenPoll opens the socket with BeginCharge and then retries with
// the msgflag returned by the first response until the server reports success,
// mirroring the web client. The first call only queues the open command; its
// success flag does not mean charging has started, so a session is reported
// only after a later attempt returns success. A nil result means the attempt
// budget ran out.
func (c *Client) StartChargingThenPoll(ctx context.Context, req BeginChargeRequest, opts ChargingPollOptions) (*Result[string], error) {
	res, err := c.BeginCharge(ctx, req)
	if err != nil {
		return nil, err
	}
	interval := opts.Interval
	if interval <= 0 {
		interval = 6 * time.Second
	}
	maxAttempts := opts.MaxAttempts
	if maxAttempts <= 0 {
		if opts.Cabinet {
			maxAttempts = 23
		} else {
			maxAttempts = 16
		}
	}
	if opts.OnAttempt != nil {
		opts.OnAttempt(0, res)
	}
	msgFlag := res.Obj
	if !res.Success || msgFlag == "" {
		return res, &ServiceError{Message: firstNonEmpty(res.Msg, "charging did not start")}
	}
	for attempt := 1; attempt < maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		req.MsgFlag = msgFlag
		res, err = c.BeginCharge(ctx, req)
		if err != nil {
			return nil, err
		}
		if opts.OnAttempt != nil {
			opts.OnAttempt(attempt, res)
		}
		if res.Success {
			return res, nil
		}
		// The pile answers "设备无响应，请稍后再试！" while it is still
		// processing the previous request. The web client keeps polling in
		// that case rather than treating it as a failure.
		if isDeviceBusy(res.Msg) {
			continue
		}
		if res.Obj == "" {
			return res, &ServiceError{Message: firstNonEmpty(res.Msg, "charging did not start")}
		}
		msgFlag = res.Obj
	}
	return nil, &ServiceError{Message: "charging did not start within the attempt budget"}
}

// isDeviceBusy reports the transient message the pile returns while it is busy.
func isDeviceBusy(msg string) bool {
	return strings.Contains(msg, "设备无响应")
}

// BeginChargeFromPayment builds a BeginChargeRequest from the payment screen
// data. It fills the wallet balance as beforemoney, the cabinet edtType flag
// and the safe-charge fields the same way the H5 client does.
func (c *Client) BeginChargeFromPayment(ctx context.Context, dev DeviceInfo, port string, req BeginChargeRequest) (*Result[string], error) {
	user, err := c.GetUserInfo(ctx)
	if err != nil {
		return nil, err
	}
	req.DevAddress = dev.DevAddress
	req.Port = port
	req.BeforeMoney = float64(user.Obj.ReadyAccountMoney)
	req.DevTypeID = int(dev.DevTypeID)
	req.SafeCharge = dev.SafeCharge
	if dev.IsCabinet(port) {
		req.EdtType = 11
	}
	return c.BeginCharge(ctx, req)
}

// EndReasonCode returns the label key for the reason a socket order ended,
// following the socket order screen's code table. The car order screen uses a
// different table; use CarEndReasonCode for rows with a chargeSerialNo.
func (l ChargeLog) EndReasonCode() (code string, ok bool) {
	if l.HasCarSerial() {
		return l.CarEndReasonCode()
	}
	table := map[int64]string{
		0: "reason1", 1: "reason2", 2: "reason3", 3: "reason4", 4: "reason5",
		5: "reason6", 6: "reason7", 7: "reason8", 8: "reason9", 9: "reason10",
		10: "reason11", 11: "reason12", 12: "reason13", 13: "reason14", 14: "reason15",
		15: "reason16", 16: "reason17", 17: "reason18", 19: "reason19", 20: "reason20",
		21: "reason21", 22: "reason22", 23: "reason23", 24: "reason24", 25: "reason25",
		26: "reason29", 30: "reason27", 31: "reason28", 39: "reason30", 41: "reason26",
	}
	if key, found := table[l.EndType]; found {
		return key, true
	}
	return fmt.Sprintf("%d", l.EndType), false
}

// CarEndReasonCode returns the label key for a new energy order, following the
// car order screen's code table.
func (l ChargeLog) CarEndReasonCode() (code string, ok bool) {
	table := map[int64]string{
		0: "endReason0", 1: "endReason1", 2: "endReason2", 3: "endReason3",
		4: "endReason4", 50: "endReason4", 5: "endReason5", 10: "endReason6",
		11: "endReason7", 41: "endReason8", 64: "endReason9", 65: "endReason10",
		66: "endReason11", 67: "endReason12", 68: "endReason13", 69: "endReason14",
		107: "endReason15", 109: "endReason16", 110: "endReason17", 114: "endReason18",
		121: "endReason19", 122: "endReason20", 131: "endReason21", -125: "endReason21",
		116: "endReason22", 144: "endReason23", 160: "endReason24", 161: "endReason25",
		119: "endReason26", -126: "endReason27", 48: "endReason28",
	}
	if key, found := table[l.EndType]; found {
		return key, true
	}
	return fmt.Sprintf("%d", l.EndType), false
}

// OffChargePollOptions controls the stop-charging retry loop.
type OffChargePollOptions struct {
	// Interval defaults to 8 seconds, or 15 seconds for cabinets.
	Interval time.Duration
	// Cabinet selects the cabinet interval and retry budget.
	Cabinet bool
	// MaxAttempts defaults to 10, matching the web client's counter check.
	MaxAttempts int
	// OnAttempt is called with the running attempt count.
	OnAttempt func(count int, res *WriteResult)
}

// StopChargingThenPoll stops a session and retries with the returned handle the
// way the charging screen does. It returns the write result of the attempt that
// succeeded, or the last result when the budget runs out.
func (c *Client) StopChargingThenPoll(ctx context.Context, req OffChargeRequest, opts OffChargePollOptions) (*WriteResult, error) {
	first, err := c.OffCharge(ctx, req)
	if err != nil {
		return nil, err
	}
	if opts.OnAttempt != nil {
		opts.OnAttempt(req.Count, first)
	}
	if first.Success {
		return first, nil
	}
	interval := opts.Interval
	if interval <= 0 {
		if opts.Cabinet {
			interval = 15 * time.Second
		} else {
			interval = 8 * time.Second
		}
	}
	maxAttempts := opts.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 10
	}
	handle := string(first.Obj)
	last := first
	count := req.Count
	for attempt := 2; attempt <= maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		count++
		req.Count = count
		req.MsgFlag = handle
		last, err = c.OffCharge(ctx, req)
		if err != nil {
			return nil, err
		}
		if opts.OnAttempt != nil {
			opts.OnAttempt(count, last)
		}
		if last.Success {
			return last, nil
		}
	}
	return last, &ServiceError{Message: firstNonEmpty(last.Msg, "charging did not stop")}
}

// BeginChargeOptions is the derived set of charger options used by the payment
// screen.
type BeginChargeOptions struct {
	// Modes lists the supported charging modes.
	Modes []ChargingMode
	// Amounts lists the selectable fixed amounts in yuan for dollar charging.
	Amounts []float64
	// Hours lists the selectable hour presets.
	Hours []int
	// FullStop reports whether a full-charge option exists.
	FullStop bool
}

// ChargingMode is one billing mode of a charger.
type ChargingMode string

const (
	// ModeHourlyRate charges per hour.
	ModeHourlyRate ChargingMode = "hourlyRate"
	// ModeDollarCharge charges a fixed amount.
	ModeDollarCharge ChargingMode = "dollarCharge"
	// ModeMeterage charges by metered energy.
	ModeMeterage ChargingMode = "meterage"
	// ModeMergeMeterage combines metered energy with a time cap.
	ModeMergeMeterage ChargingMode = "mergeMeterage"
	// ModeDiscount applies the discounted rate.
	ModeDiscount ChargingMode = "discount"
)

// ChargingOptions derives the selectable modes and amounts from the device
// configuration, following the payment screen logic.
func (d DeviceInfo) ChargingOptions() BeginChargeOptions {
	var opt BeginChargeOptions
	if d.Measure != 1 && d.Measure != 2 {
		if d.Yuan11 == 1 || d.Yuan5 == 1 {
			opt.Modes = append(opt.Modes, ModeHourlyRate)
		}
		if d.Yuan1 == 1 || d.Yuan2 == 1 || d.Yuan3 == 1 || d.Yuan4 == 1 || d.Yuan6 == 1 || d.Yuan8 == 1 {
			opt.Modes = append(opt.Modes, ModeDollarCharge)
		}
	}
	if d.Measure == 1 {
		opt.Modes = append(opt.Modes, ModeMeterage)
	}
	if d.Measure == 2 {
		opt.Modes = append(opt.Modes, ModeMergeMeterage)
	}
	if d.Measure == 1 || d.Measure == 2 {
		for _, pair := range []struct {
			flag  float64
			value float64
		}{
			{d.Yuan1, 1}, {d.Yuan2, 2}, {d.Yuan3, 3},
			{d.Yuan4, 4}, {d.Yuan6, 6}, {d.Yuan8, 8},
		} {
			if pair.flag == 1 {
				opt.Amounts = append(opt.Amounts, pair.value)
			}
		}
	}
	if d.Yuann == 1 {
		opt.Modes = append(opt.Modes, ModeDiscount)
	}
	if len(opt.Modes) > 0 && opt.Modes[0] == ModeHourlyRate {
		if d.Yuan5 == 1 {
			opt.FullStop = true
		}
		if d.Yuan11 == 1 {
			opt.Hours = []int{1, 2, 4, 6, 8, 10, 12}
		}
		return opt
	}
	if len(opt.Modes) > 0 && opt.Modes[0] == ModeDollarCharge {
		var amounts []float64
		for _, pair := range []struct {
			flag  float64
			value float64
		}{
			{d.Yuan1, 1}, {d.Yuan2, 2}, {d.Yuan3, 3},
			{d.Yuan4, 4}, {d.Yuan6, 6}, {d.Yuan8, 8},
		} {
			if pair.flag == 1 {
				amounts = append(amounts, pair.value)
			}
		}
		opt.Amounts = amounts
		opt.FullStop = true
		return opt
	}
	if len(opt.Modes) > 0 && (opt.Modes[0] == ModeMeterage || opt.Modes[0] == ModeMergeMeterage) {
		opt.FullStop = d.Yuan5 == 1
		if d.Yuan11 == 1 {
			opt.Hours = []int{1, 2, 4, 6, 8, 10, 12}
		}
	}
	return opt
}
