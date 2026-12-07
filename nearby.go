package neptune

import (
	"context"
)

// ListStations returns charging piles near a point. devType 0 lists all
// online devices, 1 charging stations, 2 charging cabinets and 3 new-energy
// piles. Pass 0 for all types.
func (c *Client) ListStations(ctx context.Context, point GMSPoint, devType int) (*Result[[]Station], error) {
	cr := c.credentials()
	return call[[]Station](ctx, c, "/wxn/getStationList", params{
		"latitude":  trimFloat(point.Latitude),
		"longitude": trimFloat(point.Longitude),
		"openId":    cr.OpenID,
		"areaid":    formatInt(cr.AreaID),
		"devtype":   formatInt(int64(devType)),
	})
}

// ListNearbyServices returns the service points near a location.
func (c *Client) ListNearbyServices(ctx context.Context, point GMSPoint) (*Result[[]ServiceStation], error) {
	cr := c.credentials()
	return call[[]ServiceStation](ctx, c, "/wxn/getNearServiceList", params{
		"openId":    cr.OpenID,
		"areaid":    formatInt(cr.AreaID),
		"latitude":  trimFloat(point.Latitude),
		"longitude": trimFloat(point.Longitude),
	})
}

// ImageURL resolves a relative image path against the configured image CDN.
func (c *Client) ImageURL(path string) string { return DefaultImageBaseURL + path }

// Balance returns the wallet balance in yuan.
func (c *Client) Balance(ctx context.Context) (float64, error) {
	res, err := c.GetUserInfo(ctx)
	if err != nil {
		return 0, err
	}
	return float64(res.Obj.ReadyAccountMoney) / 100, nil
}

// GivenBalance returns the gifted wallet balance in yuan.
func (c *Client) GivenBalance(ctx context.Context) (float64, error) {
	res, err := c.GetUserInfo(ctx)
	if err != nil {
		return 0, err
	}
	return float64(res.Obj.GivenAccountMoney) / 100, nil
}
