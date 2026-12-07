package neptune

import (
	"context"
	"encoding/json"
)

// GetUserInfo returns the account profile for the current openId and areaId.
func (c *Client) GetUserInfo(ctx context.Context) (*Result[UserInfo], error) {
	cr := c.credentials()
	return call[UserInfo](ctx, c, "/wxn/getUserInfo", credParams(cr))
}

// EnsureEmployeeID resolves and caches the employeeId when it is not yet known.
func (c *Client) EnsureEmployeeID(ctx context.Context) (int64, error) {
	cr := c.credentials()
	if cr.EmployeeID > 0 {
		return cr.EmployeeID, nil
	}
	res, err := c.GetUserInfo(ctx)
	if err != nil {
		return 0, err
	}
	if res.Obj.EmployeeID <= 0 {
		return 0, &APIError{Body: res.JSON(), Err: errMissingEmployeeID}
	}
	c.SetCredentials(cr.OpenID, cr.AreaID, res.Obj.EmployeeID)
	return res.Obj.EmployeeID, nil
}

// GetAreaInfo returns the area configuration. typ selects the recharge preset
// group: 1 for wallet balance, 2 for physical card, 3 for CZJ card recharge.
func (c *Client) GetAreaInfo(ctx context.Context, typ int) (*Result[AreaInfo], error) {
	cr := c.credentials()
	p := params{"areaId": formatInt(cr.AreaID)}
	if typ > 0 {
		p.set("type", formatInt(int64(typ)))
	}
	return call[AreaInfo](ctx, c, "/wxn/getAreaInfo", p)
}

// GetMsgs returns the notification flags shown on the home screen.
func (c *Client) GetMsgs(ctx context.Context) (*Result[MessageFlags], error) {
	cr := c.credentials()
	return call[MessageFlags](ctx, c, "/wxn/getMsgs", params{
		"employeeid": formatInt(cr.EmployeeID),
		"areaid":     formatInt(cr.AreaID),
	})
}

// GetRefundInfo returns the maximum refundable balance in cents.
func (c *Client) GetRefundInfo(ctx context.Context) (*Result[float64], error) {
	cr := c.credentials()
	return call[float64](ctx, c, "/wxn/getRefundInfo", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
	})
}

// SetNickname updates the user display name.
func (c *Client) SetNickname(ctx context.Context, nickname string) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/setNickname", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"nickname":   nickname,
	})
}

// SetLanguage switches the interface language. Use 1 for Chinese and 2 for English.
func (c *Client) SetLanguage(ctx context.Context, language int) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/setLanguage", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"language":   formatInt(int64(language)),
	})
}

// SetMsgTime configures the charging notification window.
func (c *Client) SetMsgTime(ctx context.Context, accept int, startTime, stopTime string) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/setMsgTime", params{
		"employeeid": formatInt(cr.EmployeeID),
		"areaid":     formatInt(cr.AreaID),
		"accept":     formatInt(int64(accept)),
		"startTime":  startTime,
		"stopTime":   stopTime,
	})
}

// GetCMS sends an SMS verification code to telphone after validating the
// image captcha value.
func (c *Client) GetCMS(ctx context.Context, telphone, valiCode string) (*Result[json.RawMessage], error) {
	return call[json.RawMessage](ctx, c, "/wxn/getCMS", params{
		"telphone": telphone,
		"valiCode": valiCode,
	})
}

// BindPhone binds a phone number to the current openId.
func (c *Client) BindPhone(ctx context.Context, telphone, code string) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/bdTel", params{
		"telphone": telphone,
		"code":     code,
		"openId":   cr.OpenID,
		"areaId":   formatInt(cr.AreaID),
		"flag":     "1",
	})
}

// UnbindPhone detaches the phone number from the current openId.
func (c *Client) UnbindPhone(ctx context.Context, telphone, code string) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/bdTel", params{
		"telphone": telphone,
		"code":     code,
		"openId":   cr.OpenID,
		"areaId":   formatInt(cr.AreaID),
		"flag":     "0",
	})
}

// GetHelpList returns the FAQ entries for the area.
func (c *Client) GetHelpList(ctx context.Context) (*Result[[]HelpItem], error) {
	cr := c.credentials()
	return call[[]HelpItem](ctx, c, "/wxn/getHelpList", params{
		"openId": cr.OpenID,
		"areaid": formatInt(cr.AreaID),
	})
}

// GetReportType returns the fault report categories keyed by id.
func (c *Client) GetReportType(ctx context.Context) (*Result[map[string]string], error) {
	return call[map[string]string](ctx, c, "/wxn/getReportType", nil)
}

// FaultReportRequest is the payload for SubmitFaultReport.
type FaultReportRequest struct {
	DevAddress     string
	ReportType     string
	ReportingPhone string
	Description    string
	ImgURL         string
}

// SubmitFaultReport files a fault report. ImgURL is a comma separated list of
// uploaded image URLs.
func (c *Client) SubmitFaultReport(ctx context.Context, req FaultReportRequest) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/faultReporting", params{
		"areaid":         formatInt(cr.AreaID),
		"employeeid":     formatInt(cr.EmployeeID),
		"imgurl":         req.ImgURL,
		"reportType":     req.ReportType,
		"devaddress":     req.DevAddress,
		"reportingPhone": req.ReportingPhone,
		"description":    req.Description,
	})
}

// ListFaultReports returns the user's submitted fault reports.
func (c *Client) ListFaultReports(ctx context.Context) (*Result[[]FaultReport], error) {
	cr := c.credentials()
	return call[[]FaultReport](ctx, c, "/wxn/faultReportingList", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"openId":     cr.OpenID,
	})
}

// ListSystemMessages returns the inbox messages for the user.
func (c *Client) ListSystemMessages(ctx context.Context) (*Result[[]SystemMessage], error) {
	cr := c.credentials()
	return call[[]SystemMessage](ctx, c, "/wxn/systemMessageList", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"openId":     cr.OpenID,
	})
}

// ReadMessage marks a system message as read. msgtype 2 is the system message
// channel used by the web client.
func (c *Client) ReadMessage(ctx context.Context, msgType int, msgID int64) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/read", params{
		"msgtype":    formatInt(int64(msgType)),
		"msgid":      formatInt(msgID),
		"employeeid": formatInt(cr.EmployeeID),
	})
}

// GetServiceTel returns the on-site service phone number for a device.
func (c *Client) GetServiceTel(ctx context.Context, devAddress string) (*Result[string], error) {
	cr := c.credentials()
	return call[string](ctx, c, "/wxn/getServiceTel", params{
		"areaId":     formatInt(cr.AreaID),
		"devaddress": devAddress,
	})
}

// ResolveDevAddress expands a scanned short code into a device address and port.
func (c *Client) ResolveDevAddress(ctx context.Context, devAddress string) (*Result[DevAddressInfo], error) {
	cr := c.credentials()
	return call[DevAddressInfo](ctx, c, "/wxn/getDevaddress", params{
		"areaId":     formatInt(cr.AreaID),
		"devaddress": devAddress,
	})
}

func credParams(cr Credentials) params {
	return params{
		"openId": cr.OpenID,
		"areaId": formatInt(cr.AreaID),
	}
}
