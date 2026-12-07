# neptune-charge-go-sdk

Go SDK for the Neptune charging platform H5 API. Credentials are the
`openId` and `areaId` values carried by the WeChat entry URL; `employeeId` is
resolved automatically when it is not supplied.

```go
c := neptune.New(openID, areaID, 0)
user, err := c.Login(ctx)
fmt.Println(user.EmployeeID, float64(user.ReadyAccountMoney)/100)
```

All requests use `POST` with `application/x-www-form-urlencoded` bodies against
`http://www.szlzxn.cn`, matching the browser client.

## Browser app

`cmd/neptune-charge` is a self-contained web app: a Go server with the React
frontend embedded. Build it with `make build` (runs `pnpm build`, then
`go build`), then run:

```sh
./neptune-charge -addr :8080
```

Flags and environment variables:

| Setting | Default | Purpose |
| --- | --- | --- |
| `-addr` / `NEPTUNE_ADDR` | `:8080` | listen address |
| `-default-area-id` | `6` | prefilled areaId on the login screen |
| `NEPTUNE_BASE_URL` | `http://www.szlzxn.cn` | upstream API root |
| `NEPTUNE_SECURE_URL` | `https://szlzxn.cn` | upstream HTTPS root |
| `NEPTUNE_UPLOAD_URL` | `http://szlzxn.top/wxn/uploadFile` | image host |
| `NEPTUNE_TEXTADS_URL` | `https://szlzxn.top/ffiaccount/getTextAds` | ad slot |

Credentials stay in server memory behind an `HttpOnly` session cookie, so the
browser never stores the openId. Pages: home and charging, orders, wallet,
cards, invoices, messages, faults, help, nearby stations with browser
geolocation.

## Docker

The image is built from a multi-stage Dockerfile (pnpm frontend, Go binary with
embedded assets, Alpine runtime running as a non-root user) and published to
GitHub Container Registry by `.github/workflows/docker.yml`.

```sh
docker run -d --name neptune-charge \
  -p 8080:8080 \
  -v neptune-data:/data \
  -e NEPTUNE_DEFAULT_AREA_ID=6 \
  ghcr.io/ewloyw8/neptune-charge-go-sdk:latest
```

| Variable | Default | Purpose |
| --- | --- | --- |
| `NEPTUNE_ADDR` | `:8080` | listen address |
| `NEPTUNE_RESERVATIONS` | `/data/reservations.json` | reservation persistence |
| `NEPTUNE_BASE_URL` / `NEPTUNE_SECURE_URL` | upstream defaults | API roots |
| `NEPTUNE_UPLOAD_URL` / `NEPTUNE_TEXTADS_URL` | upstream defaults | image and ad hosts |
| `TZ` | `Asia/Shanghai` | timezone for scheduled charging |

`GET /healthz` reports liveness and the build version; the image declares a
`HEALTHCHECK` against it. Mount a volume at `/data` to keep scheduled charging
reservations across container restarts.

Registry tags: branch name, `pr-<n>`, `sha-<short>`, `latest` on the default
branch, and `v*` tags produce semantic versions.

The workflow builds `linux/amd64` and `linux/arm64`.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

func main() {
	c := neptune.New("oXXXX", 6, 0, neptune.WithTimeout(15*time.Second))
	ctx := context.Background()

	sess, err := c.LoadSession(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("employeeId=%d balance=%.2f refundable=%.2f\n",
		sess.User.EmployeeID,
		float64(sess.User.ReadyAccountMoney)/100,
		float64(sess.RefundableCents)/100)

	dev, err := c.GetDeviceInfo(ctx, neptune.DeviceQuery{DevAddress: "12345678"})
	if err != nil {
		panic(err)
	}
	fmt.Println(dev.Obj.DevName, dev.Obj.DevTypeID)
}
```

## Configuration

`neptune.New(openID, areaID, employeeID, opts...)` accepts:

| Option | Purpose |
| --- | --- |
| `WithBaseURL` | Override the HTTP API root |
| `WithSecureURL` | Override the HTTPS root |
| `WithUploadURL` | Override the image upload endpoint |
| `WithTextAdsURL` | Override the text advertisement endpoint |
| `WithUserAgent` | Override the request User-Agent |
| `WithHTTPClient` | Supply a custom `*http.Client` |
| `WithTimeout` | Per-request timeout |

## Modules

| File | Coverage |
| --- | --- |
| `account.go` | Profile, area config, messages, phone binding, FAQ, fault reports, inbox |
| `charging.go` | Device info, socket and car charging lifecycle, bills, power logs, door passwords |
| `billing.go` | Recharges, refunds, wallet and card ledgers, invoice eligibility |
| `cards.go` | Electronic cards, physical IC cards, SMS login |
| `invoice.go` | Invoice headers, applications, history, details |
| `nearby.go` | Nearby stations, service points, balances |
| `upload.go` | Fault report image upload |
| `ad.go` | JS-SDK signature, advertiser URLs, captcha image |
| `session.go` | Home screen snapshot and credential bootstrap |

## Endpoints

Every endpoint used by the H5 client is wrapped: `getUserInfo`, `getAreaInfo`,
`getMsgs`, `getRefundInfo`, `setNickname`, `setLanguage`, `setMsgTime`,
`bdTel`, `getCMS`, `getHelpList`, `getReportType`, `faultReporting`,
`faultReportingList`, `systemMessageList`, `read`, `getServiceTel`,
`getDevaddress`, `getDeviceInfo`, `car/price`, `car/start`,
`car/start_result`, `car/bill`, `car/power_billing`, `car/carstop`,
`isChargeing`, `beginCharge`, `offCharge`, `selectBill`, `selectTewlog`,
`getDoorOpenPd`, `ordersSubmit`, `ordersSubmitC`, `ordersSubmitCZJ`,
`ordersSubmitEcuser`, `refund`, `getWxPayLog`, `getCardPayLog`,
`getCardChargeLog`, `getChargeLog` (term `YYYYMM`), `searchEcuserPay`,
`getChargeLogByInvoices`, `getCardPayLogByInvoices`,
`getEcuserPayByInvoices`, `getEcuserList`, `getEcuserBuyList`,
`getEcuserByUserId`, `bdcard`, `cardcz`, `getCardInfoByCZJ`,
`getInvoicesLog` (term `YYYY`), `getInvoiceInfo`, `getInvoiceTitles`,
`addInvoiceTitle`, `updateInvoiceTitle`, `addInvoice`,
`getInvoiceDetailsByinvoiceid`, `resendEmailByinvoiceid`, `getStationList`,
`getNearServiceList`, `uploadFile`, `wechat/scanQR`,
`ffiaccount/getQHJUrl`, `ffiaccount/getTextAds`, `VerifyCodeServlet`.

## Behaviours worth knowing

- Ledger queries take a `YYYYMM` term; invoice history takes a `YYYY` year.
- `isChargeing` returns a slice of active sessions; an empty slice means idle.
- `selectTewlog` returns telemetry series encoded as `{timestamp:value,...}`;
  use `PowerLog.Power()`, `.Current()` and `.Voltage()` to decode them.
- `getDeviceInfo` socket states come back as a `portstatur` digit string with a
  `portSize` length; `DeviceInfo.Ports()` applies the device-type specific
  fault rules.
- `uploadFile` returns the stored file name, which is what the client submits
  in the `imgurl` field of a fault report.
- `getCMS` requires the session cookie set by `VerifyCodeServlet`; the client
  keeps its own cookie jar and `Captcha` primes it.
- `BeginCharge` only queues the open command. `StartChargingThenPoll` repeats
  it with the returned handle, and `StopChargingThenPoll` does the same for
  `offCharge`.
- `ChargeLog` carries the order list semantics: `Category`, `IsBalancePaid`,
  `IsWeChatPaid`, `IsCardPaid`, `AmountYuan` and `EndReasonCode`.
- `Ecuser.BalanceYuan` applies the per-card-type unit rules, and
  `DeviceInfo.IsCabinet`/`CarDeviceNo` cover the payment screen conditions.
