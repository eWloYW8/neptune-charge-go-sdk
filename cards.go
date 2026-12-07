package neptune

import (
	"context"
	"strconv"
)

// ListEcusers returns the account's electronic cards. carState 1 lists valid
// cards; other values match the card state filter used by the web client.
func (c *Client) ListEcusers(ctx context.Context, carState int, devAddress string) (*Result[[]Ecuser], error) {
	cr := c.credentials()
	p := params{
		"employeeid": formatInt(cr.EmployeeID),
		"areaId":     formatInt(cr.AreaID),
		"carState":   formatInt(int64(carState)),
	}
	if devAddress != "" {
		p.set("devaddress", devAddress)
	}
	return call[[]Ecuser](ctx, c, "/wxn/getEcuserList", p)
}

// GetEcuserBuyList returns the electronic cards purchasable at a device.
func (c *Client) GetEcuserBuyList(ctx context.Context, devAddress string) (*Result[[]Ecuser], error) {
	cr := c.credentials()
	return call[[]Ecuser](ctx, c, "/wxn/getEcuserBuyList", params{
		"employeeId": formatInt(cr.EmployeeID),
		"areaId":     formatInt(cr.AreaID),
		"openId":     cr.OpenID,
		"devaddress": devAddress,
	})
}

// GetEcuser returns one electronic card by its user id.
func (c *Client) GetEcuser(ctx context.Context, userID string) (*Result[Ecuser], error) {
	return call[Ecuser](ctx, c, "/wxn/getEcuserByUserId", params{
		"userId": userID,
	})
}

// BindPhysicalCard binds a physical IC card to the account.
func (c *Client) BindPhysicalCard(ctx context.Context, cardNo string) (*WriteResult, error) {
	cr := c.credentials()
	return callWrite(ctx, c, "/wxn/bdcard", params{
		"employeeid": formatInt(cr.EmployeeID),
		"cardNo":     cardNo,
		"flag":       "1",
	})
}

// UnbindPhysicalCard detaches a physical IC card from the account.
func (c *Client) UnbindPhysicalCard(ctx context.Context, cardNo string) (*WriteResult, error) {
	cr := c.credentials()
	return callWrite(ctx, c, "/wxn/bdcard", params{
		"employeeid": formatInt(cr.EmployeeID),
		"cardNo":     cardNo,
		"flag":       "0",
	})
}

// GetPhysicalCard returns the balance and state of a bound physical card.
func (c *Client) GetPhysicalCard(ctx context.Context, cardNo string) (*Result[PhysicalCardInfo], error) {
	cr := c.credentials()
	return call[PhysicalCardInfo](ctx, c, "/wxn/cardcz", params{
		"employeeid": formatInt(cr.EmployeeID),
		"cardNo":     cardNo,
	})
}

// GetCardInfoByCZJ reads a card balance straight from a CZJ recharge device.
// The server returns an encoded string whose first 8 characters are the card
// number and next 5 the balance in cents.
func (c *Client) GetCardInfoByCZJ(ctx context.Context, devAddress string) (*Result[string], error) {
	return call[string](ctx, c, "/wxn/getCardInfoByCZJ", params{
		"devaddress": devAddress,
	})
}

// DecodeCZJCardInfo splits the encoded CZJ payload into card number and
// balance in cents.
func DecodeCZJCardInfo(encoded string) (cardNo string, balanceCents int64, ok bool) {
	if len(encoded) < 13 {
		return "", 0, false
	}
	cardNo = encoded[:8]
	cents, err := strconv.ParseInt(encoded[8:13], 10, 64)
	if err != nil {
		return "", 0, false
	}
	return cardNo, cents, true
}

// SMSLoginRequest is used by the phone number verification flow.
type SMSLoginRequest struct {
	Telephone string
	Code      string
	Flag      int
}

// LoginWithSMS binds or verifies a phone number using an SMS code.
func (c *Client) LoginWithSMS(ctx context.Context, req SMSLoginRequest) (*WriteResult, error) {
	cr := c.credentials()
	return callWrite(ctx, c, "/wxn/bdTel", params{
		"telphone": req.Telephone,
		"code":     req.Code,
		"openId":   cr.OpenID,
		"areaId":   formatInt(cr.AreaID),
		"flag":     formatInt(int64(req.Flag)),
	})
}

// CardKind enumerates the electronic card flavours by SerialNumber.
type CardKind int

const (
	// CardTime is a time-based card (serial 5), balance in cents.
	CardTime CardKind = 5
	// CardMonthly is a monthly card (serial 6), priced per month.
	CardMonthly CardKind = 6
	// CardMeter is a metered card (serial 7), balance in cents.
	CardMeter CardKind = 7
	// CardCount is a counting card (serial 8), balance in yuan.
	CardCount CardKind = 8
)

// Kind returns the card flavour.
func (e Ecuser) Kind() CardKind { return CardKind(e.SerialNumber) }

// BalanceYuan converts the card balance to yuan using the unit rules the web
// client applies: metered and time cards store cents, counting cards store
// yuan.
func (e Ecuser) BalanceYuan() float64 {
	switch e.Kind() {
	case CardCount:
		return e.Balance
	default:
		return e.Balance / 100
	}
}

// DiscountedBalanceYuan applies the card discount, mirroring the purchase
// screen.
func (e Ecuser) DiscountedBalanceYuan() float64 {
	if e.Discount == 0 || e.Discount == 100 {
		return e.BalanceYuan()
	}
	return e.BalanceYuan() * e.Discount / 100
}

// PriceYuan returns the purchase or renewal price in yuan.
func (e Ecuser) PriceYuan() float64 {
	if e.Kind() == CardMonthly {
		return e.MothRent
	}
	return e.CarFee
}
