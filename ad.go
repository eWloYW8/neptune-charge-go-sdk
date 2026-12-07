package neptune

import (
	"context"
	"encoding/json"
)

// AdTaskURL is the external short-link task service used by the web client's
// "back" advertisement flow.
const AdTaskURL = "http://112.126.73.112/task/getUrl"

// AdTaskID identifies the short-link task configured for the charging site.
const AdTaskID = "xncd01"

// QHJURLRequest queries the advertiser jump URL for a user.
type QHJURLRequest struct {
	UserNumber string
	DevAddress string
}

// GetQHJURL returns the advertiser redirect URL for the given user and device.
func (c *Client) GetQHJURL(ctx context.Context, req QHJURLRequest) (*Result[string], error) {
	return call[string](ctx, c, "/ffiaccount/getQHJUrl", params{
		"userNumber": req.UserNumber,
		"devaddress": req.DevAddress,
	})
}

// AdTaskResult is the short-link task response.
type AdTaskResult struct {
	Jump string `json:"jump"`
}

// GetAdTaskURL fetches the short-link jump URL for the configured task.
func (c *Client) GetAdTaskURL(ctx context.Context, taskID string) (*AdTaskResult, error) {
	if taskID == "" {
		taskID = AdTaskID
	}
	return c.getAdTask(ctx, taskID)
}

func (c *Client) getAdTask(ctx context.Context, taskID string) (*AdTaskResult, error) {
	body, status, err := c.postFormAbsolute(ctx, AdTaskURL, params{"id": taskID})
	if err != nil {
		return nil, err
	}
	var out AdTaskResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, &APIError{StatusCode: status, Body: string(body), Err: err}
	}
	return &out, nil
}
