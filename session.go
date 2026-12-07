package neptune

import "context"

// Session is a convenience snapshot of the account state that the H5 home
// screen loads on entry.
type Session struct {
	User            *UserInfo
	MessageFlags    *MessageFlags
	RefundableCents int64
	InvoiceEnabled  bool
	InvoiceTypes    int64
	Cards           []Ecuser
	ActiveCharge    *ChargingSession
	ActiveCharges   []ChargingSession
}

// Login validates the credentials against /wxn/getUserInfo and caches the
// resolved employeeId for later calls.
func (c *Client) Login(ctx context.Context) (*UserInfo, error) {
	cr := c.credentials()
	res, err := c.GetUserInfo(ctx)
	if err != nil {
		return nil, err
	}
	if !res.Success {
		return nil, &ServiceError{Message: res.Msg}
	}
	if res.Obj.EmployeeID > 0 {
		c.SetCredentials(cr.OpenID, cr.AreaID, res.Obj.EmployeeID)
	}
	return &res.Obj, nil
}

// LoadSession fetches the account snapshot used by the home screen. Individual
// failures are tolerated; the corresponding fields stay nil.
func (c *Client) LoadSession(ctx context.Context) (*Session, error) {
	user, err := c.Login(ctx)
	if err != nil {
		return nil, err
	}
	sess := &Session{User: user}

	if res, err := c.GetMsgs(ctx); err == nil && res.Success {
		sess.MessageFlags = &res.Obj
	}
	if res, err := c.GetRefundInfo(ctx); err == nil && res.Success {
		sess.RefundableCents = int64(res.Obj)
	}
	if res, err := c.GetInvoiceInfo(ctx); err == nil && res.Success {
		sess.InvoiceEnabled = res.Obj.InvoiceOnOff == 1
		sess.InvoiceTypes = res.Obj.InvoiceType
	}
	if res, err := c.ListEcusers(ctx, 1, ""); err == nil && res.Success {
		sess.Cards = res.Obj
	}
	if res, err := c.IsCharging(ctx, 0); err == nil && res.Success && len(res.Obj) > 0 {
		sess.ActiveCharge = &res.Obj[0]
		sess.ActiveCharges = res.Obj
	}
	return sess, nil
}
