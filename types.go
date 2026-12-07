package neptune

import (
	"encoding/json"
	"strconv"
	"strings"
)

// UserInfo is the account profile returned by /wxn/getUserInfo.
type UserInfo struct {
	EmployeeID         int64           `json:"employeeid"`
	Telephone          string          `json:"telphone"`
	LoginPassword      *string         `json:"logpwd"`
	WxID               string          `json:"wxid"`
	EmployeeName       *string         `json:"employeename"`
	ReadyAccountMoney  int64           `json:"readyaccountmoney"`
	GivenAccountMoney  int64           `json:"givenaccountmoney"`
	CreditsAccount     *float64        `json:"creditsaccount"`
	IdentifierName     *string         `json:"identifiername"`
	Identifier         *string         `json:"identifier"`
	Email              *string         `json:"email"`
	IsUse              int64           `json:"isuse"`
	AreaID             int64           `json:"areaid"`
	FirstXFDate        *int64          `json:"firstxfdt"`
	RegisterDate       *int64          `json:"registerdt"`
	CheckMark          *int64          `json:"checkmark"`
	JGAccount          *string         `json:"jgaccount"`
	InviterTel         *string         `json:"invitertel"`
	InviteActive       *int64          `json:"inviteactive"`
	CardNo             string          `json:"cardNo"`
	CardAccountMoney   string          `json:"cardAccountMoney"`
	CardAreaID         int64           `json:"cardAreaid"`
	HeadImgURL         *string         `json:"headimgurl"`
	Nickname           string          `json:"nickname"`
	City               *string         `json:"city"`
	MarkerID           *int64          `json:"markerId"`
	StartTime          int64           `json:"startTime"`
	StopTime           int64           `json:"stopTime"`
	Language           int64           `json:"language"`
	Refund             *int64          `json:"refund"`
	DateStart          *int64          `json:"dateStart"`
	DateEnd            *int64          `json:"dateEnd"`
	MarkerName         *string         `json:"markerName"`
	EcuserCount        int64           `json:"ecuserCount"`
	ShowEfeeEchargeFee int64           `json:"showEfeeEchargefee"`
	ShowMonitoring     int64           `json:"showMonitoring"`
	Raw                json.RawMessage `json:"-"`
}

// MessageFlags is the notification switch payload from /wxn/getMsgs.
type MessageFlags struct {
	Premium         string `json:"premium"`
	RegistrationDzk string `json:"registrationDzk"`
	Telephone       string `json:"telphone"`
	RegistrationCz  string `json:"registrationCz"`
	SellInsurance   string `json:"sellInsurance"`
}

// AreaInfo is the operator/area configuration from /wxn/getAreaInfo.
type AreaInfo struct {
	AreaID              int64    `json:"areaid"`
	ContactPerson       *string  `json:"contactperson"`
	ContactTel          *string  `json:"contacttel"`
	SalerID             *int64   `json:"salerid"`
	Address             *string  `json:"address"`
	ProvinceName        *string  `json:"provinceName"`
	CityName            *string  `json:"cityName"`
	StreetName          *string  `json:"streetName"`
	CommunityName       *string  `json:"communityName"`
	HousingEstateName   *string  `json:"housingEstateName"`
	PlaceType           *string  `json:"placeType"`
	AppID               *string  `json:"app_id"`
	PublicKey           *string  `json:"public_key"`
	PlatformMark        *string  `json:"platformMark"`
	AlipayAccount       *string  `json:"alipayaccount"`
	BankID              *string  `json:"bankid"`
	BankNo              *string  `json:"bankno"`
	BankAccountNo       *string  `json:"bankaccountno"`
	BankAccountName     *string  `json:"bankaccountname"`
	ProfitSharingFirst  *float64 `json:"profitsharingfirst"`
	ProfitSharingSecond *float64 `json:"profitsharingsecend"`
	WxgzhName           *string  `json:"wxgzhName"`
	OpenURL             *string  `json:"openUrl"`
	AppID2              *string  `json:"appid"`
	Partner             *string  `json:"partner"`
	PartnerKey          *string  `json:"partnerkey"`
	AppSecret           *string  `json:"appsecret"`
	UINBase64           *string  `json:"uin_base64"`
	InterPercent        *float64 `json:"interPercent"`
	CardPercent         *float64 `json:"cardPercent"`
	CoinPercent         *float64 `json:"coinPercent"`
	InterSplitType      *int64   `json:"interSplitType"`
	CardSplitType       *int64   `json:"cardSplitType"`
	CoinSplitType       *int64   `json:"coinSplitType"`
	SplitOpenID         *string  `json:"splitOpenId"`
	SplitName           *string  `json:"splitName"`
	DBName              *string  `json:"dbName"`
	DBURL               *string  `json:"dbUrl"`
	Recharge1           float64  `json:"recharge1"`
	Recharge2           float64  `json:"recharge2"`
	Recharge3           float64  `json:"recharge3"`
	Recharge4           float64  `json:"recharge4"`
	Recharge5           float64  `json:"recharge5"`
	Give1               float64  `json:"give1"`
	Give2               float64  `json:"give2"`
	Give3               float64  `json:"give3"`
	Give4               float64  `json:"give4"`
	Give5               float64  `json:"give5"`
	Efee                *float64 `json:"efee"`
	EfeeBy              int64    `json:"efeeBy"`
	RegistrationCz      *int64   `json:"registrationCz"`
	RegistrationDzk     *int64   `json:"registrationDzk"`
	SellInsurance       *int64   `json:"sellInsurance"`
	Premium             *string  `json:"premium"`
	RefundOnOff         *int64   `json:"refundOnOff"`
	RefundBalance       *float64 `json:"refundBalance"`
	InvoiceOnOff        *int64   `json:"invoiceOnOff"`
	APIV3Key            *string  `json:"apiV3Key"`
	WechatPublicKey     *string  `json:"wechatPublicKey"`
	WechatPublicKeyID   *string  `json:"wechatPublicKeyId"`
	RefundOnOffV3       *int64   `json:"refundOnOffV3"`
}

// DeviceInfo describes a charging pile or socket from /wxn/getDeviceInfo.
type DeviceInfo struct {
	DevAddress         string          `json:"devaddress"`
	DeviceNo           string          `json:"deviceNo"`
	DevName            string          `json:"devname"`
	DevTypeID          int64           `json:"devtypeid"`
	DevDescript        string          `json:"devdescript"`
	IsUse              int64           `json:"isuse"`
	AreaID             int64           `json:"areaid"`
	AreaName           string          `json:"areaName"`
	ContactTel         string          `json:"contacttel"`
	Port               string          `json:"port"`
	PortSize           int64           `json:"portSize"`
	PortStatur         string          `json:"portstatur"`
	DevPortConn        string          `json:"devPortConn"`
	CountPay           int64           `json:"countPay"`
	MinBalance         float64         `json:"minbalance"`
	SafeCharge         float64         `json:"safeCharge"`
	SafeOpen           int64           `json:"safeOpen"`
	EcuserPay          int64           `json:"ecuserPay"`
	WxPay              int64           `json:"wxPay"`
	ECharge            float64         `json:"eCharge"`
	EChargeL           float64         `json:"eCharge_l"`
	Efee               float64         `json:"efee"`
	EfeeL              float64         `json:"efee_l"`
	ServiceCharge      float64         `json:"serviceCharge"`
	ServiceChargeL     float64         `json:"serviceCharge_l"`
	YK                 float64         `json:"yk"`
	YCTime             int64           `json:"ycTime"`
	FreeTime           int64           `json:"freetime"`
	AdvertTz           string          `json:"advertTz"`
	CommunType         int64           `json:"communType"`
	SimDevAddress      string          `json:"simDevaddress"`
	Measure            int64           `json:"measure"`
	MeasureMinPower    *float64        `json:"measureMinPower"`
	StorageRate        float64         `json:"storagerate"`
	ChargingStorage    float64         `json:"chargingStoragerate"`
	WorkTime           string          `json:"workTime"`
	IsWorkTime         int64           `json:"isWorkTime"`
	BillingType        int64           `json:"billingtype"`
	Help               string          `json:"help"`
	PictureHref        string          `json:"pictureHref"`
	PictureURL         string          `json:"pictureUrl"`
	PutPoster          string          `json:"putPoster"`
	CompensationAmount float64         `json:"compensationAmount"`
	MaxConsumption     float64         `json:"maximumconsumption"`
	MinConsumption     float64         `json:"minimumconsumption"`
	MinConSume         float64         `json:"minConSume"`
	TfMoney            float64         `json:"tfMoney"`
	TfTime             int64           `json:"tfTime"`
	Yuan1              float64         `json:"yuan1"`
	Yuan2              float64         `json:"yuan2"`
	Yuan3              float64         `json:"yuan3"`
	Yuan4              float64         `json:"yuan4"`
	Yuan5              float64         `json:"yuan5"`
	Yuan6              float64         `json:"yuan6"`
	Yuan8              float64         `json:"yuan8"`
	Yuan11             float64         `json:"yuan11"`
	Yuann              float64         `json:"yuann"`
	YuannMoney         float64         `json:"yuannMoney"`
	YuannTime          int64           `json:"yuannTime"`
	Latitude           *float64        `json:"latitude"`
	Longitude          *float64        `json:"longitude"`
	RateUnit           int64           `json:"rateunit"`
	TimeUnit           int64           `json:"timeunit"`
	Ratio              *float64        `json:"ratio"`
	Reverse            *int64          `json:"reverse"`
	SysParaID          string          `json:"sysParaId"`
	Rate1              float64         `json:"rate1"`
	Rate2              float64         `json:"rate2"`
	Rate3              float64         `json:"rate3"`
	Rate4              float64         `json:"rate4"`
	Rate5              float64         `json:"rate5"`
	Rate6              float64         `json:"rate6"`
	Rate1FB            float64         `json:"rate1FB"`
	Rate2FB            float64         `json:"rate2FB"`
	Rate3FB            float64         `json:"rate3FB"`
	Rate4FB            float64         `json:"rate4FB"`
	Rate5FB            float64         `json:"rate5FB"`
	Rate6FB            float64         `json:"rate6FB"`
	MaxGL              float64         `json:"maxGL"`
	MaxGL1             float64         `json:"maxGL1"`
	MaxGL2             float64         `json:"maxGL2"`
	MaxGL3             float64         `json:"maxGL3"`
	MaxGL4             float64         `json:"maxGL4"`
	MaxGL5             float64         `json:"maxGL5"`
	MaxGL6             float64         `json:"maxGL6"`
	MaxGLFB            float64         `json:"maxGLFB"`
	MaxGL1FB           float64         `json:"maxGL1FB"`
	MaxGL2FB           float64         `json:"maxGL2FB"`
	MaxGL3FB           float64         `json:"maxGL3FB"`
	MaxGL4FB           float64         `json:"maxGL4FB"`
	MaxGL5FB           float64         `json:"maxGL5FB"`
	MaxGL6FB           float64         `json:"maxGL6FB"`
	Raw                json.RawMessage `json:"-"`
}

// DevAddressInfo is the parsed device address from /wxn/getDevaddress.
type DevAddressInfo struct {
	DevAddress string `json:"devaddress"`
	Port       string `json:"port"`
}

// ChargeLog is one charging order row from /wxn/getChargeLog.
type ChargeLog struct {
	DevAddress          string          `json:"devaddress"`
	DevPort             string          `json:"devport"`
	BeginDate           string          `json:"begindt"`
	AreaID              int64           `json:"areaid"`
	ConsumeType         int64           `json:"consumeType"`
	YFMoney             float64         `json:"yfMoney"`
	YCTime              int64           `json:"ycTime"`
	YJEndDate           int64           `json:"yjEndDate"`
	TFMoney             float64         `json:"tfMoney"`
	TFDate              int64           `json:"tfDate"`
	EndDate             int64           `json:"enddt"`
	EmployeeID          int64           `json:"employeeid"`
	BeforeMoney         float64         `json:"beforemoney"`
	ConsumeMoney        float64         `json:"consumemoney"`
	AfterMoney          float64         `json:"aftermoney"`
	PowerRate           int64           `json:"powerrate"`
	CostUnit            int64           `json:"costunit"`
	ChargeTime          int64           `json:"chargetime"`
	EndType             int64           `json:"endtype"`
	GivenRecID          int64           `json:"givenrecid"`
	GivenTime           *int64          `json:"giventime"`
	GivenMoney          float64         `json:"givenmoney"`
	DealMark            int64           `json:"dealmark"`
	BillingType         int64           `json:"billingtype"`
	CanRefund           int64           `json:"canrefund"`
	CreateDate          int64           `json:"createDate"`
	EleConsum           float64         `json:"eleconsum"`
	MealType            int64           `json:"mealType"`
	Efee                float64         `json:"efee"`
	ECharge             float64         `json:"eCharge"`
	ServiceCharge       float64         `json:"serviceCharge"`
	JsJLEFeeUnit        int64           `json:"jsjl_efeeunit"`
	JsJLMaxConsumeMoney int64           `json:"jsjl_maxconsumemoney"`
	EChargeEfee         float64         `json:"eChargeEfee"`
	ServiceChargeEfee   float64         `json:"serviceChargeEfee"`
	EfeeL               float64         `json:"efee_l"`
	EChargeL            float64         `json:"eCharge_l"`
	ServiceChargeL      float64         `json:"serviceCharge_l"`
	TimeUnit            int64           `json:"timeunit"`
	MinConSume          float64         `json:"minConSume"`
	PayType             int64           `json:"payType"`
	UserID              *string         `json:"userId"`
	CarType             *int64          `json:"carType"`
	Discount            float64         `json:"discount"`
	StorageTime         int64           `json:"storageTime"`
	ChargingStorage     *float64        `json:"chargingStoragerate"`
	StorageRate         *float64        `json:"storagerate"`
	FreeTime            *int64          `json:"freetime"`
	RateUnit            *string         `json:"rateunit"`
	MaxConsumption      *float64        `json:"maximumconsumption"`
	MinConsumption      *float64        `json:"minimumconsumption"`
	SafeOpen            int64           `json:"safeOpen"`
	SafeCharge          float64         `json:"safeCharge"`
	StorageFee          *float64        `json:"storageFee"`
	StorageState        int64           `json:"storageState"`
	DoorOpenTime        *int64          `json:"doorOpenTime"`
	DoorWay             *string         `json:"doorWay"`
	ChargeSerialNo      *string         `json:"chargeSerialNo"`
	DateStart           *int64          `json:"dateStart"`
	DateEnd             *int64          `json:"dateEnd"`
	BD                  *string         `json:"bd"`
	Name                *string         `json:"name"`
	PhoneNumber         *string         `json:"phoneNumber"`
	Power               *float64        `json:"power"`
	Size                *string         `json:"size"`
	UserNumber          *string         `json:"userNumber"`
	Raw                 json.RawMessage `json:"-"`
}

// HasCarSerial reports whether the row belongs to a new-energy car session.
func (l ChargeLog) HasCarSerial() bool {
	return l.ChargeSerialNo != nil && *l.ChargeSerialNo != ""
}

// PayLog is one wallet recharge row from /wxn/getWxPayLog.
type PayLog struct {
	OrderID       string          `json:"orderid"`
	EmployeeID    int64           `json:"employeeid"`
	RoyaltyParams *string         `json:"royaltyparameters"`
	RoyaltyAmount *float64        `json:"royaltyamount"`
	TotalFee      float64         `json:"totalfee"`
	RechargeWay   int64           `json:"rechargeway"`
	OrderState    *string         `json:"orderstate"`
	Body          string          `json:"body"`
	ExterInvokeIP *string         `json:"exterinvokeip"`
	Subject       *string         `json:"subject"`
	GMTCreate     *int64          `json:"gmtcreate"`
	GMTPayment    int64           `json:"gmtpayment"`
	NotifyTime    *int64          `json:"notifytime"`
	TradeNo       string          `json:"tradeno"`
	BuyerEmail    *string         `json:"buyeremail"`
	BuyerID       *string         `json:"buyerid"`
	GivenFee      float64         `json:"givenfee"`
	BeforeMoney   float64         `json:"beforemoney"`
	AfterMoney    float64         `json:"aftermoney"`
	CollectDate   *int64          `json:"collectdt"`
	DateStart     *int64          `json:"dateStart"`
	DateEnd       *int64          `json:"dateEnd"`
	Raw           json.RawMessage `json:"-"`
}

// CardPayLog is one physical/virtual card payment row from /wxn/getCardPayLog.
type CardPayLog struct {
	EmployeeID   int64           `json:"employeeid"`
	CardNo       string          `json:"cardNo"`
	Amount       float64         `json:"amount"`
	GivenFee     float64         `json:"givenfee"`
	RechargeType int64           `json:"rechargeType"`
	DealMark     int64           `json:"dealmark"`
	CreateDate   int64           `json:"createDate"`
	BeforeMoney  float64         `json:"beforemoney"`
	AfterMoney   float64         `json:"aftermoney"`
	OrderNo      string          `json:"orderNo"`
	Raw          json.RawMessage `json:"-"`
}

// Ecuser is an electronic card row from /wxn/getEcuserList or /wxn/getEcuserBuyList.
type Ecuser struct {
	UserID                string          `json:"userId"`
	CarNo                 string          `json:"carNo"`
	CarType               int64           `json:"carType"`
	SerialNumber          int64           `json:"serialNumber"`
	Balance               float64         `json:"balance"`
	MothRent              float64         `json:"mothRent"`
	CarFee                float64         `json:"carFee"`
	Discount              float64         `json:"discount"`
	EfeeDiscount          *float64        `json:"efeeDiscount"`
	ServiceChargeDiscount *float64        `json:"serviceChargeDiscount"`
	StartTime             int64           `json:"startTime"`
	EndTime               int64           `json:"endTime"`
	EcuserState           int64           `json:"ecuserState"`
	AreaID                int64           `json:"areaid"`
	EmployeeID            int64           `json:"employeeid"`
	IsCharging            bool            `json:"isCharging"`
	DevAddress            string          `json:"devaddress"`
	Index                 int64           `json:"index"`
	Raw                   json.RawMessage `json:"-"`
}

// Station is one nearby charging pile from /wxn/getStationList.
type Station struct {
	DevID         int64           `json:"devid"`
	AreaID        int64           `json:"areaid"`
	DevAddress    string          `json:"devaddress"`
	DevTypeID     int64           `json:"devtypeid"`
	DevName       string          `json:"devname"`
	DevDescript   string          `json:"devdescript"`
	Longitude     float64         `json:"longitude"`
	Latitude      float64         `json:"latitude"`
	DevStatus     int64           `json:"devstatus"`
	PortStatus    string          `json:"portstatus"`
	Distance      float64         `json:"distance"`
	SimDevAddress string          `json:"simDevaddress"`
	Type          *string         `json:"type"`
	PriceVO       *string         `json:"priceVo"`
	Raw           json.RawMessage `json:"-"`
}

// ServiceStation is one nearby service point from /wxn/getNearServiceList.
type ServiceStation struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Address   string          `json:"address"`
	Telephone string          `json:"telephone"`
	Latitude  float64         `json:"latitude"`
	Longitude float64         `json:"longitude"`
	Raw       json.RawMessage `json:"-"`
}

// CarPrice is the time-of-use price table from /wxn/car/price.
type CarPrice struct {
	JianTimePeriod   string          `json:"jianTimePeriod"`
	JianElePrice     float64         `json:"jianElePrice"`
	JianServicePrice float64         `json:"jianServicePrice"`
	FengTimePeriod   string          `json:"fengTimePeriod"`
	FengElePrice     float64         `json:"fengElePrice"`
	FengServicePrice float64         `json:"fengServicePrice"`
	PingTimePeriod   string          `json:"pingTimePeriod"`
	PingElePrice     float64         `json:"pingElePrice"`
	PingServicePrice float64         `json:"pingServicePrice"`
	GuTimePeriod     string          `json:"guTimePeriod"`
	GuElePrice       float64         `json:"guElePrice"`
	GuServicePrice   float64         `json:"guServicePrice"`
	CurrentPeriod    int64           `json:"currentPeriod"`
	Raw              json.RawMessage `json:"-"`
}

// CarBill is the final bill from /wxn/car/bill.
type CarBill struct {
	DeviceNo           string          `json:"deviceNo"`
	DevicePort         string          `json:"devicePort"`
	ChargeSerialNo     string          `json:"chargeSerialNo"`
	TotalConsumeAmount float64         `json:"totalConsumeAmount"`
	ConsumeAmount      float64         `json:"consumeAmount"`
	EleConsum          float64         `json:"eleconsum"`
	ChargeTime         int64           `json:"chargetime"`
	BeginDate          string          `json:"begindt"`
	EndDate            int64           `json:"enddt"`
	ECharge            float64         `json:"eCharge"`
	ServiceCharge      float64         `json:"serviceCharge"`
	Raw                json.RawMessage `json:"-"`
}

// CarChargingInfo is the live charging snapshot from /wxn/car/power_billing.
type CarChargingInfo struct {
	DeviceNo       string          `json:"deviceNo"`
	DevicePort     string          `json:"devicePort"`
	ChargeSerialNo string          `json:"chargeSerialNo"`
	ConsumeAmount  float64         `json:"consumeAmount"`
	EleConsum      float64         `json:"eleconsum"`
	Power          float64         `json:"power"`
	ChargeTime     int64           `json:"chargetime"`
	Raw            json.RawMessage `json:"-"`
}

// PowerLog is the per-slot telemetry returned by /wxn/selectTewlog. The three
// series are encoded as "{timestamp:value,...}" strings.
type PowerLog struct {
	DevAddress         string          `json:"devaddress"`
	DevPort            string          `json:"devport"`
	BeginDate          string          `json:"begindt"`
	EndDate            int64           `json:"enddt"`
	CreateDate         int64           `json:"createdate"`
	PowerLog           string          `json:"powerlog"`
	PowerMax           int64           `json:"powermax"`
	ElectricCurrentLog string          `json:"electricurrentlog"`
	ElectricCurrentMax int64           `json:"electricurrentmax"`
	ElevLog            string          `json:"elevlog"`
	ElevMax            int64           `json:"elevmax"`
	EleConsumLog       string          `json:"eleconsumlog"`
	EleConsumMax       int64           `json:"eleconsummax"`
	TempLog            string          `json:"templog"`
	TempMax            int64           `json:"tempmax"`
	WarningCount       int64           `json:"warningcount"`
	WarningLog         string          `json:"warninglog"`
	DateStart          *int64          `json:"dateStart"`
	DateEnd            *int64          `json:"dateEnd"`
	Raw                json.RawMessage `json:"-"`
}

// TelemetryPoint is one decoded sample from a SelectTewLog series.
type TelemetryPoint struct {
	Timestamp int64
	Value     float64
}

// ParseTelemetry decodes a "{ts:value,...}" series.
func ParseTelemetry(series string) []TelemetryPoint {
	series = strings.TrimSpace(series)
	if len(series) < 2 || series[0] != '{' || series[len(series)-1] != '}' {
		return nil
	}
	series = series[1 : len(series)-1]
	if strings.TrimSpace(series) == "" {
		return nil
	}
	parts := strings.Split(series, ",")
	points := make([]TelemetryPoint, 0, len(parts))
	for _, part := range parts {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			continue
		}
		ts, err := strconv.ParseInt(strings.TrimSpace(kv[0]), 10, 64)
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
		if err != nil {
			continue
		}
		points = append(points, TelemetryPoint{Timestamp: ts, Value: v})
	}
	return points
}

// Power returns the power series in watts.
func (p PowerLog) Power() []TelemetryPoint { return ParseTelemetry(p.PowerLog) }

// Current returns the current series in amps.
func (p PowerLog) Current() []TelemetryPoint { return ParseTelemetry(p.ElectricCurrentLog) }

// Voltage returns the voltage series in volts.
func (p PowerLog) Voltage() []TelemetryPoint { return ParseTelemetry(p.ElevLog) }

// MsgFlag is the notification message payload from /wxn/getMsgs.
type MsgFlag struct {
	Premium         string `json:"premium"`
	RegistrationDzk string `json:"registrationDzk"`
	Telephone       string `json:"telphone"`
	RegistrationCz  string `json:"registrationCz"`
	SellInsurance   string `json:"sellInsurance"`
}

// SystemMessage is one inbox entry from /wxn/systemMessageList.
type SystemMessage struct {
	MessageID      int64           `json:"messageid"`
	TargetType     *string         `json:"targetType"`
	AreaID         *int64          `json:"areaid"`
	EmployeeID     *int64          `json:"employeeid"`
	MessageStatus  *int64          `json:"messagestatus"`
	MessageTitle   string          `json:"messageTitel"`
	MessageType    string          `json:"messageType"`
	MessageURL     string          `json:"messageurl"`
	Message        string          `json:"message"`
	Operator       string          `json:"operator"`
	ReleaseDate    int64           `json:"releaseDate"`
	ExpirationDate *int64          `json:"expirationDate"`
	DealMark       int64           `json:"dealmark"`
	Raw            json.RawMessage `json:"-"`
}

// FaultReport is one report row from /wxn/faultReportingList.
type FaultReport struct {
	ID             int64           `json:"id"`
	AreaID         int64           `json:"areaid"`
	EmployeeID     int64           `json:"employeeid"`
	DevAddress     string          `json:"devaddress"`
	ReportType     string          `json:"reportType"`
	ReportingPhone string          `json:"reportingPhone"`
	Description    string          `json:"description"`
	ImgURL         string          `json:"imgurl"`
	DealMark       int64           `json:"dealmark"`
	CreateDate     int64           `json:"createDate"`
	Raw            json.RawMessage `json:"-"`
}

// HelpItem is one FAQ entry from /wxn/getHelpList.
type HelpItem struct {
	HelpID     int64  `json:"helpid"`
	AreaID     int64  `json:"areaid"`
	AskStatus  int64  `json:"askstatus"`
	Ask        string `json:"ask"`
	AnswerType string `json:"answerType"`
	AnswerURL  string `json:"answerurl"`
	Answer     string `json:"answer"`
}

// InvoiceInfo is the invoice capability payload from /wxn/getInvoiceInfo.
type InvoiceInfo struct {
	InvoiceOnOff int64 `json:"invoiceOnOff"`
	InvoiceType  int64 `json:"invoiceType"`
}

// InvoiceTitle is one saved invoice header from /wxn/getInvoiceTitles.
type InvoiceTitle struct {
	TitleID     int64           `json:"titleid"`
	AreaID      int64           `json:"areaid"`
	EmployeeID  int64           `json:"employeeid"`
	TitleType   int64           `json:"titleType"`
	TitleName   string          `json:"titleName"`
	TitleNo     string          `json:"titleNo"`
	Email       string          `json:"email"`
	RegAddress  string          `json:"regAddress"`
	RegPhone    string          `json:"regPhone"`
	BankName    string          `json:"bankName"`
	BankAccount string          `json:"bankAccount"`
	Sort        int64           `json:"sort"`
	IsUse       int64           `json:"isuse"`
	Default     bool            `json:"default"`
	Raw         json.RawMessage `json:"-"`
}

// InvoiceLog is one invoicing history row from /wxn/getInvoicesLog.
type InvoiceLog struct {
	InvoiceID       int64           `json:"invoiceid"`
	AreaID          int64           `json:"areaid"`
	EmployeeID      int64           `json:"employeeid"`
	InvoiceType     int64           `json:"invoiceType"`
	InvoiceContent  string          `json:"invoiceContent"`
	InvoiceAmount   float64         `json:"invoiceAmount"`
	TitleType       int64           `json:"titleType"`
	TitleName       string          `json:"titleName"`
	TitleNo         string          `json:"titleNo"`
	Email           string          `json:"email"`
	PayType         int64           `json:"payType"`
	Term            string          `json:"term"`
	InvoicingStatus int64           `json:"invoicingStatus"`
	CreateDate      int64           `json:"createDate"`
	Raw             json.RawMessage `json:"-"`
}

// InvoiceDetail is one invoice line from /wxn/getInvoiceDetailsByinvoiceid.
type InvoiceDetail struct {
	InvoiceID   int64           `json:"invoiceid"`
	RechargeID  string          `json:"rechargeId"`
	Amount      float64         `json:"amount"`
	PayType     int64           `json:"payType"`
	RechargeWay int64           `json:"rechargeway"`
	Raw         json.RawMessage `json:"-"`
}

// WalletPayResult is the WeChat payment parameters returned by the
// ordersSubmit family of endpoints.
type WalletPayResult struct {
	AppID     string          `json:"appId"`
	TimeStamp string          `json:"timeStamp"`
	NonceStr  string          `json:"nonceStr"`
	PrepayID  string          `json:"prepay_id"`
	SignType  string          `json:"signType"`
	PaySign   string          `json:"paySign"`
	Raw       json.RawMessage `json:"-"`
}

// TextAd is the text advertisement payload from /ffiaccount/getTextAds.
type TextAd struct {
	ParkID  string          `json:"parkId"`
	AdTitle string          `json:"adTitle"`
	AdURL   string          `json:"adUrl"`
	Raw     json.RawMessage `json:"-"`
}

// GMSPoint is a latitude/longitude pair used by nearby queries.
type GMSPoint struct {
	Latitude  float64
	Longitude float64
}

// EcuserPayPage is the paged result returned by /wxn/searchEcuserPay.
type EcuserPayPage struct {
	Rows  []EcuserPayRow `json:"rows"`
	Total int64          `json:"total"`
}

// EcuserPayRow is one electronic card transaction.
type EcuserPayRow struct {
	UserID      string  `json:"userId"`
	Amount      float64 `json:"amount"`
	GivenFee    float64 `json:"givenfee"`
	BeforeMoney float64 `json:"beforemoney"`
	AfterMoney  float64 `json:"aftermoney"`
	RechargeWay int64   `json:"rechargeway"`
	CreateDate  int64   `json:"createDate"`
}

// PhysicalCardInfo describes a physical IC card as returned by /wxn/cardcz.
type PhysicalCardInfo struct {
	CarNo    string          `json:"carNo"`
	Balance  float64         `json:"balance"`
	CarState int64           `json:"carState"`
	CardNo   string          `json:"cardNo"`
	Raw      json.RawMessage `json:"-"`
}
