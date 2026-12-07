package neptune

import (
	"context"
	"encoding/json"
)

// OrdersSubmit creates a wallet recharge order and returns WeChat payment
// parameters. totalFee and givenFee are in yuan.
func (c *Client) OrdersSubmit(ctx context.Context, totalFee, givenFee float64) (*Result[WalletPayResult], error) {
	cr := c.credentials()
	if cr.EmployeeID <= 0 {
		if _, err := c.EnsureEmployeeID(ctx); err != nil {
			return nil, err
		}
		cr = c.credentials()
	}
	return call[WalletPayResult](ctx, c, "/wxn/ordersSubmit", params{
		"openId":     cr.OpenID,
		"areaId":     formatInt(cr.AreaID),
		"employeeId": formatInt(cr.EmployeeID),
		"totalFee":   trimFloat(totalFee),
		"givenFee":   trimFloat(givenFee),
	})
}

// OrdersSubmitCardRecharge creates a physical card recharge order (CZJ flow).
func (c *Client) OrdersSubmitCardRecharge(ctx context.Context, totalFee, givenFee float64, carNo, devAddress string) (*Result[WalletPayResult], error) {
	cr := c.credentials()
	return call[WalletPayResult](ctx, c, "/wxn/ordersSubmitCZJ", params{
		"areaId":     formatInt(cr.AreaID),
		"openId":     cr.OpenID,
		"employeeId": formatInt(cr.EmployeeID),
		"totalFee":   trimFloat(totalFee),
		"givenFee":   trimFloat(givenFee),
		"carNo":      carNo,
		"devaddress": devAddress,
	})
}

// OrdersSubmitCardBalance creates a recharge order for a bound physical card.
func (c *Client) OrdersSubmitCardBalance(ctx context.Context, totalFee float64, cuserId string) (*Result[WalletPayResult], error) {
	cr := c.credentials()
	return call[WalletPayResult](ctx, c, "/wxn/ordersSubmitC", params{
		"openId":     cr.OpenID,
		"areaId":     formatInt(cr.AreaID),
		"employeeId": formatInt(cr.EmployeeID),
		"totalFee":   trimFloat(totalFee),
		"cuserId":    cuserId,
	})
}

// OrdersSubmitEcuser purchases or renews an electronic card. Set typ to 1 for
// a new purchase and 2 to renew the card identified by userID.
func (c *Client) OrdersSubmitEcuser(ctx context.Context, devAddress, userID string, typ int) (*Result[WalletPayResult], error) {
	cr := c.credentials()
	return call[WalletPayResult](ctx, c, "/wxn/ordersSubmitEcuser", params{
		"employeeId": formatInt(cr.EmployeeID),
		"areaId":     formatInt(cr.AreaID),
		"devaddress": devAddress,
		"openId":     cr.OpenID,
		"userId":     userID,
		"type":       formatInt(int64(typ)),
	})
}

// RefundRequest requests a balance refund. Amount is in cents.
type RefundRequest struct {
	Amount int64
}

// Refund submits a wallet balance refund in cents.
func (c *Client) Refund(ctx context.Context, amountCents int64) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/refund", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"amount":     formatInt(amountCents),
	})
}

// GetWxPayLog returns wallet recharge rows. term is a year-month string such
// as "202612".
func (c *Client) GetWxPayLog(ctx context.Context, term string) (*Result[[]PayLog], error) {
	cr := c.credentials()
	return call[[]PayLog](ctx, c, "/wxn/getWxPayLog", params{
		"employeeid":  formatInt(cr.EmployeeID),
		"rechargeway": "1",
		"term":        term,
	})
}

// GetCardPayLog returns physical or virtual card payment rows. term is a
// year-month string such as "202612".
func (c *Client) GetCardPayLog(ctx context.Context, term string) (*Result[[]CardPayLog], error) {
	cr := c.credentials()
	return call[[]CardPayLog](ctx, c, "/wxn/getCardPayLog", params{
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	})
}

// GetCardChargeLog returns physical card charging rows. term is a year-month
// string such as "202612".
func (c *Client) GetCardChargeLog(ctx context.Context, term string) (*Result[[]ChargeLog], error) {
	cr := c.credentials()
	return call[[]ChargeLog](ctx, c, "/wxn/getCardChargeLog", params{
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	})
}

// GetChargeLog returns wallet charging order rows. term is a year-month
// string such as "202612".
func (c *Client) GetChargeLog(ctx context.Context, term string) (*Result[[]ChargeLog], error) {
	cr := c.credentials()
	return call[[]ChargeLog](ctx, c, "/wxn/getChargeLog", params{
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	})
}

// SearchEcuserPay returns electronic card transaction rows, optionally filtered
// by card user id.
func (c *Client) SearchEcuserPay(ctx context.Context, term string, userID string) (*Result[EcuserPayPage], error) {
	cr := c.credentials()
	p := params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	}
	if userID != "" {
		p.set("userId", userID)
	}
	return call[EcuserPayPage](ctx, c, "/wxn/searchEcuserPay", p)
}

// GetChargeLogByInvoices returns wallet charging rows eligible for invoicing.
func (c *Client) GetChargeLogByInvoices(ctx context.Context, term string) (*Result[[]ChargeLog], error) {
	cr := c.credentials()
	return call[[]ChargeLog](ctx, c, "/wxn/getChargeLogByInvoices", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	})
}

// GetCardPayLogByInvoices returns card recharge rows eligible for invoicing.
func (c *Client) GetCardPayLogByInvoices(ctx context.Context, term string) (*Result[[]CardPayLog], error) {
	cr := c.credentials()
	return call[[]CardPayLog](ctx, c, "/wxn/getCardPayLogByInvoices", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	})
}

// GetEcuserPayByInvoices returns electronic card rows eligible for invoicing.
func (c *Client) GetEcuserPayByInvoices(ctx context.Context, term string) (*Result[[]EcuserPayRow], error) {
	cr := c.credentials()
	return call[[]EcuserPayRow](ctx, c, "/wxn/getEcuserPayByInvoices", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"term":       term,
	})
}
