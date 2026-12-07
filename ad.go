package neptune

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// topEnvelope is the response shape used by the ffiaccount and szlzxn.top
// services: {"success":true,"code":10000,"message":"...","data":{...}}.
type topEnvelope struct {
	Success bool            `json:"success"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Msg     string          `json:"msg"`
	Obj     json.RawMessage `json:"obj"`
}

// topResult carries the decoded payload of a topEnvelope endpoint.
type TopResult[T any] struct {
	Success bool
	Code    int
	Message string
	Data    T
	Raw     json.RawMessage
}

func decodeTop[T any](body []byte, status int) (*TopResult[T], error) {
	var env topEnvelope
	if err := decodeJSON(body, &env); err != nil {
		return nil, &APIError{StatusCode: status, Body: string(body), Err: err}
	}
	raw := env.Data
	if len(raw) == 0 || string(raw) == "null" {
		raw = env.Obj
	}
	res := &TopResult[T]{Success: env.Success, Code: env.Code, Message: env.Message, Raw: raw}
	if len(raw) > 0 && string(raw) != "null" {
		if err := decodeJSON(raw, &res.Data); err != nil {
			return nil, &APIError{StatusCode: status, Body: string(raw), Err: err}
		}
	}
	if !env.Success && env.Message != "" {
		return res, &ServiceError{Message: env.Message, Code: env.Code}
	}
	return res, nil
}

// ServiceError reports a business failure returned by the platform with a
// human readable message.
type ServiceError struct {
	Message string
	Code    int
}

func (e *ServiceError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("neptune: %s (code %d)", e.Message, e.Code)
	}
	return "neptune: " + e.Message
}

// QRResult is the full payload returned by /wechat/scanQR, including the
// JS-SDK ticket.
type QRResult struct {
	Signature   string `json:"signature"`
	AppID       string `json:"appId"`
	JsapiTicket string `json:"jsapi_ticket"`
	URL         string `json:"url"`
	NonceStr    string `json:"nonceStr"`
	Timestamp   string `json:"timestamp"`
}

// ScanQRConfig returns the JS-SDK signature needed by scanQRCode. fullPath is
// the page URL without the fragment, as required by the WeChat signature.
func (c *Client) ScanQRConfig(ctx context.Context, fullPath string) (*Result[QRResult], error) {
	cr := c.credentials()
	return call[QRResult](ctx, c, "/wechat/scanQR", params{
		"areaId":   formatInt(cr.AreaID),
		"fullPath": encodeURIComponent(fullPath),
	})
}

// GetQHJURL returns the advertiser redirect URL for the given user and device.
func (c *Client) GetQHJURL(ctx context.Context, req QHJURLRequest) (*TopResult[QHJURLData], error) {
	cr := c.credentials()
	if req.UserNumber == "" {
		req.UserNumber = fmt.Sprintf("%d-%d", cr.AreaID, cr.EmployeeID)
	}
	u := c.cfg.BaseURL + "/ffiaccount/getQHJUrl?" + url.Values{
		"userNumber": {req.UserNumber},
		"devaddress": {req.DevAddress},
	}.Encode()
	body, status, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	return decodeTop[QHJURLData](body, status)
}

// QHJURLData is the advertiser jump payload.
type QHJURLData struct {
	Jump  string `json:"jump"`
	Error string `json:"error"`
}

// GetTextAds fetches the text advertisement slot served by the operator.
func (c *Client) GetTextAds(ctx context.Context, adPosIDs int) (*TopResult[TextAd], error) {
	if ctx == nil {
		ctx = context.Background()
	}
	payload, err := json.Marshal(map[string]int{"adPosIds": adPosIDs})
	if err != nil {
		return nil, &APIError{Err: err}
	}
	body, status, err := c.postBytes(ctx, c.cfg.TextAdsURL, "application/json", payload)
	if err != nil {
		return nil, err
	}
	return decodeTop[TextAd](body, status)
}

// GetAdTaskURL fetches the short-link jump URL for the configured task.
func (c *Client) GetAdTaskURL(ctx context.Context, taskID string) (*AdTaskResult, error) {
	if taskID == "" {
		taskID = AdTaskID
	}
	body, status, err := c.postFormAbsolute(ctx, AdTaskURL, params{"id": taskID})
	if err != nil {
		return nil, err
	}
	var out AdTaskResult
	if err := decodeJSON(body, &out); err != nil {
		return nil, &APIError{StatusCode: status, Body: string(body), Err: err}
	}
	return &out, nil
}

// Captcha downloads the SMS captcha image. The session cookie returned by the
// captcha endpoint is retained by the client cookie jar and is sent with the
// following GetCMS call, matching the browser flow.
func (c *Client) Captcha(ctx context.Context) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	u := c.cfg.BaseURL + "/VerifyCodeServlet?temp=" + url.QueryEscape(timestampToken())
	body, status, err := c.getBytes(ctx, u)
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, &APIError{StatusCode: status, Body: string(body)}
	}
	return body, nil
}

// QHJURLRequest queries the advertiser jump URL for a user.
type QHJURLRequest struct {
	UserNumber string
	DevAddress string
}

// AdTaskURL is the external short-link task service used by the web client's
// "back" advertisement flow.
const AdTaskURL = "http://112.126.73.112/task/getUrl"

// AdTaskID identifies the short-link task configured for the charging site.
const AdTaskID = "xncd01"

// AdTaskResult is the short-link task response.
type AdTaskResult struct {
	Jump string `json:"jump"`
}
