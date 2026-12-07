package neptune

import (
	"context"
	"encoding/json"
)

// ListInvoices returns the invoicing history for a lookback term in months.
func (c *Client) ListInvoices(ctx context.Context, term int) (*Result[[]InvoiceLog], error) {
	cr := c.credentials()
	return call[[]InvoiceLog](ctx, c, "/wxn/getInvoicesLog", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"term":       formatInt(int64(term)),
	})
}

// GetInvoiceInfo returns whether invoicing is enabled and which invoice types
// are available.
func (c *Client) GetInvoiceInfo(ctx context.Context) (*Result[InvoiceInfo], error) {
	cr := c.credentials()
	return call[InvoiceInfo](ctx, c, "/wxn/getInvoiceInfo", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
	})
}

// ListInvoiceTitles returns the saved invoice headers.
func (c *Client) ListInvoiceTitles(ctx context.Context) (*Result[[]InvoiceTitle], error) {
	cr := c.credentials()
	return call[[]InvoiceTitle](ctx, c, "/wxn/getInvoiceTitles", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
	})
}

// InvoiceTitleRequest carries both add and update invoice title payloads.
type InvoiceTitleRequest struct {
	TitleID     int64
	TitleType   int
	TitleName   string
	TitleNo     string
	Email       string
	RegAddress  string
	RegPhone    string
	BankName    string
	BankAccount string
	Sort        int
	IsUse       int
}

func (r InvoiceTitleRequest) params() params {
	return params{
		"titleType":   formatInt(int64(r.TitleType)),
		"titleName":   r.TitleName,
		"titleNo":     r.TitleNo,
		"email":       r.Email,
		"regAddress":  r.RegAddress,
		"regPhone":    r.RegPhone,
		"bankName":    r.BankName,
		"bankAccount": r.BankAccount,
		"sort":        formatInt(int64(r.Sort)),
	}
}

// AddInvoiceTitle saves a new invoice header.
func (c *Client) AddInvoiceTitle(ctx context.Context, req InvoiceTitleRequest) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	p := req.params()
	p.set("areaid", formatInt(cr.AreaID))
	p.set("employeeid", formatInt(cr.EmployeeID))
	return call[json.RawMessage](ctx, c, "/wxn/addInvoiceTitle", p)
}

// UpdateInvoiceTitle modifies an existing invoice header.
func (c *Client) UpdateInvoiceTitle(ctx context.Context, req InvoiceTitleRequest) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	p := req.params()
	p.set("areaid", formatInt(cr.AreaID))
	p.set("employeeid", formatInt(cr.EmployeeID))
	p.set("isuse", formatInt(int64(req.IsUse)))
	p.set("titleid", formatInt(req.TitleID))
	return call[json.RawMessage](ctx, c, "/wxn/updateInvoiceTitle", p)
}

// SetDefaultInvoiceTitle marks one header as the default selection.
func (c *Client) SetDefaultInvoiceTitle(ctx context.Context, title InvoiceTitle) (*Result[json.RawMessage], error) {
	return c.UpdateInvoiceTitle(ctx, InvoiceTitleRequest{
		TitleID:     title.TitleID,
		TitleType:   int(title.TitleType),
		TitleName:   title.TitleName,
		TitleNo:     title.TitleNo,
		Email:       title.Email,
		RegAddress:  title.RegAddress,
		RegPhone:    title.RegPhone,
		BankName:    title.BankName,
		BankAccount: title.BankAccount,
		Sort:        int(title.Sort),
		IsUse:       1,
	})
}

// AddInvoiceRequest is the payload for AddInvoice.
type AddInvoiceRequest struct {
	InvoiceType    int
	InvoiceContent string
	InvoiceAmount  float64
	TitleType      int
	TitleName      string
	TitleNo        string
	Email          string
	RegAddress     string
	RegPhone       string
	BankName       string
	BankAccount    string
	Remark         string
	// PayType selects the source ledger: 1 wallet, 2 electronic card,
	// 4 physical card.
	PayType int
	// Term is used for wallet invoices.
	Term string
	// RechargeID is used for card invoices.
	RechargeID string
}

// AddInvoice submits an invoice application.
func (c *Client) AddInvoice(ctx context.Context, req AddInvoiceRequest) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/addInvoice", params{
		"areaid":         formatInt(cr.AreaID),
		"employeeid":     formatInt(cr.EmployeeID),
		"invoiceType":    formatInt(int64(req.InvoiceType)),
		"invoiceContent": req.InvoiceContent,
		"invoiceAmount":  trimFloat(req.InvoiceAmount),
		"titleType":      formatInt(int64(req.TitleType)),
		"titleName":      req.TitleName,
		"titleNo":        req.TitleNo,
		"email":          req.Email,
		"regAddress":     req.RegAddress,
		"regPhone":       req.RegPhone,
		"bankName":       req.BankName,
		"bankAccount":    req.BankAccount,
		"remark":         req.Remark,
		"payType":        formatInt(int64(req.PayType)),
		"term":           req.Term,
		"rechargeId":     req.RechargeID,
	})
}

// GetInvoiceDetails returns the order lines bundled into one invoice.
func (c *Client) GetInvoiceDetails(ctx context.Context, invoiceID string) (*Result[[]InvoiceDetail], error) {
	cr := c.credentials()
	return call[[]InvoiceDetail](ctx, c, "/wxn/getInvoiceDetailsByinvoiceid", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"invoiceid":  invoiceID,
	})
}

// ResendInvoiceEmail re-sends an issued invoice by email.
func (c *Client) ResendInvoiceEmail(ctx context.Context, invoiceID string) (*Result[json.RawMessage], error) {
	cr := c.credentials()
	return call[json.RawMessage](ctx, c, "/wxn/resendEmailByinvoiceid", params{
		"areaid":     formatInt(cr.AreaID),
		"employeeid": formatInt(cr.EmployeeID),
		"invoiceid":  invoiceID,
	})
}
