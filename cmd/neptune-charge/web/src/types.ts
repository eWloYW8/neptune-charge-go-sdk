export type Scalar = string | number | boolean | null

export interface Result<T> {
  success: boolean
  msg: string
  data: T
}

export interface UserInfo {
  employeeid: number
  telphone: string
  wxid?: string
  employeename?: string | null
  nickname?: string
  readyaccountmoney: number
  givenaccountmoney: number
  creditsaccount?: number | null
  email?: string | null
  isuse: number
  areaid: number
  registerdt?: number | null
  cardNo: string
  cardAccountMoney?: string
  language?: number
  startTime?: number
  stopTime?: number
  refund?: number | null
  ecuserCount?: number
  showEfeeEchargefee?: number
  showMonitoring?: number
}

export interface MessageFlags {
  premium?: string
  registrationDzk?: string
  telphone?: string
  registrationCz?: string
  sellInsurance?: string
}

export interface AreaInfo {
  areaid: number
  recharge1: number
  recharge2: number
  recharge3: number
  recharge4: number
  recharge5: number
  give1: number
  give2: number
  give3: number
  give4: number
  give5: number
  refundOnOff?: number | null
  refundBalance?: number | null
  invoiceOnOff?: number | null
  registrationCz?: number | null
  registrationDzk?: number | null
  sellInsurance?: number | null
}

export interface DeviceInfo {
  devaddress: string
  deviceNo?: string
  devname: string
  devtypeid: number
  devdescript?: string
  isuse: number
  areaid: number
  areaName?: string
  contacttel?: string
  port?: string
  portSize: number
  portstatur: string
  countPay: number
  minbalance: number
  safeCharge: number
  safeOpen: number
  ecuserPay: number
  wxPay: number
  eCharge: number
  serviceCharge: number
  eCharge_l: number
  efee: number
  efee_l: number
  serviceCharge_l: number
  yk: number
  ycTime: number
  freetime: number
  advertTz?: string
  measure: number
  measureMinPower?: number | null
  storagerate?: number
  chargingStoragerate?: number
  workTime?: string
  isWorkTime?: number
  billingtype?: number
  help?: string
  pictureUrl?: string
  compensationAmount?: number
  maximumconsumption?: number
  minimumconsumption?: number
  minConSume?: number
  tfMoney?: number
  tfTime?: number
  yuan1?: number
  yuan2?: number
  yuan3?: number
  yuan4?: number
  yuan5?: number
  yuan6?: number
  yuan8?: number
  yuan11?: number
  yuann?: number
  yuannMoney?: number
  yuannTime?: number
  latitude?: number | null
  longitude?: number | null
  rateunit?: number
  timeunit?: number
  maxGL?: number
  maxGLFB?: number
  [key: string]: unknown
}

export interface ChargingOptions {
  Modes: string[] | null
  Amounts: number[] | null
  Hours: number[] | null
  FullStop: boolean
}

export interface PortView {
  number: string
  state: number
  idle: boolean
  inUse: boolean
  fault: boolean
  faultMetering: boolean
  faultFuse: boolean
  faultRelay: boolean
  stored: boolean
}

export interface PortsResponse {
  success: boolean
  msg: string
  device: DeviceInfo
  ports: PortView[]
}

export interface ChargingSession {
  devaddress: string
  devport: string
  chargeSerialNo: string
  userId: string
  payType: number
  begindt: string
  isCharging: boolean
  index: number
}

export interface ChargeLog {
  devaddress: string
  devport: string
  begindt: string
  areaid: number
  consumeType: number
  yfMoney: number
  ycTime: number
  yjEndDate: number
  tfMoney: number
  tfDate: number
  enddt: number
  employeeid: number
  beforemoney: number
  consumemoney: number
  aftermoney: number
  powerrate: number
  costunit: number
  chargetime: number
  endtype: number
  dealmark: number
  billingtype: number
  canrefund: number
  createDate: number
  eleconsum: number
  mealType: number
  efee: number
  eCharge: number
  serviceCharge: number
  eChargeEfee: number
  serviceChargeEfee: number
  eCharge_l: number
  serviceCharge_l: number
  minConSume: number
  payType: number
  userId: string | null
  carType: number | null
  discount: number
  storageTime: number
  storageFee: number | null
  storageState: number
  doorOpenTime: number | null
  doorWay: string | null
  chargeSerialNo: string | null
  power?: number | null
  name?: string | null
  phoneNumber?: string | null
  userNumber?: string | null
  [key: string]: unknown
}

export interface PayLog {
  orderid: string
  employeeid: number
  totalfee: number
  rechargeway: number
  body: string
  gmtpayment: number
  tradeno: string
  givenfee: number
  beforemoney: number
  aftermoney: number
  [key: string]: unknown
}

export interface CardPayLog {
  employeeid: number
  cardNo: string
  amount: number
  givenfee: number
  rechargeType: number
  dealmark: number
  createDate: number
  beforemoney: number
  aftermoney: number
  orderNo: string
  [key: string]: unknown
}

export interface EcuserPayRow {
  userId: string
  amount: number
  givenfee: number
  beforemoney: number
  aftermoney: number
  rechargeway: number
  createDate: number
  [key: string]: unknown
}

export interface Ecuser {
  userId: string
  carNo: string
  carType: number
  serialNumber: number
  balance: number
  mothRent: number
  carFee: number
  discount: number
  efeeDiscount?: number | null
  serviceChargeDiscount?: number | null
  startTime: number
  endTime: number
  ecuserState: number
  areaid: number
  employeeid: number
  isCharging: boolean
  devaddress: string
  index: number
  [key: string]: unknown
}

export interface CardView {
  userId: string
  carNo: string
  carType: number
  serialNumber: number
  kind: number
  balance: number
  balanceYuan: number
  discountedBalanceYuan: number
  priceYuan: number
  mothRent: number
  carFee: number
  discount: number
  startTime: number
  endTime: number
  isCharging: boolean
  devAddress: string
}

export interface PhysicalCardInfo {
  carNo: string
  balance: number
  carState: number
  cardNo: string
}

export interface InvoiceLog {
  invoiceid: number
  areaid: number
  employeeid: number
  invoiceType: number
  invoiceContent: string
  invoiceAmount: number
  titleType: number
  titleName: string
  titleNo: string
  email: string
  payType: number
  term: string
  invoicingStatus: number
  createDate: number
  [key: string]: unknown
}

export interface InvoiceInfo {
  invoiceOnOff: number
  invoiceType: number
}

export interface InvoiceTitle {
  titleid: number
  areaid: number
  employeeid: number
  titleType: number
  titleName: string
  titleNo: string
  email: string
  regAddress: string
  regPhone: string
  bankName: string
  bankAccount: string
  sort: number
  isuse: number
  default: boolean
  [key: string]: unknown
}

export interface InvoiceDetail {
  invoiceid: number
  rechargeId: string
  amount: number
  payType: number
  rechargeway: number
  [key: string]: unknown
}

export interface Station {
  devid: number
  areaid: number
  devaddress: string
  devtypeid: number
  devname: string
  devdescript: string
  longitude: number
  latitude: number
  devstatus: number
  portstatus: string
  distance: number
  simDevaddress: string
  [key: string]: unknown
}

export interface ServiceStation {
  id: number
  name: string
  address: string
  telephone: string
  latitude: number
  longitude: number
  [key: string]: unknown
}

export interface SystemMessage {
  messageid: number
  messageTitel: string
  messageType: string
  messageurl: string
  message: string
  operator: string
  releaseDate: number
  dealmark: number
  [key: string]: unknown
}

export interface FaultReport {
  id: number
  areaid: number
  employeeid: number
  devaddress: string
  reportType: string
  reportingPhone: string
  description: string
  imgurl: string
  dealmark: number
  createDate: number
  [key: string]: unknown
}

export interface HelpItem {
  helpid: number
  areaid: number
  askstatus: number
  ask: string
  answerType: string
  answerurl: string
  answer: string
}

export interface PowerPoint {
  t: number
  v: number
}

export interface PowerLogResponse {
  success: boolean
  msg: string
  power: PowerPoint[]
  current: PowerPoint[]
  voltage: PowerPoint[]
  temp: PowerPoint[]
  consumed: PowerPoint[]
  maxPower: number
}

export interface BillInfo {
  devaddress: string
  devport: string
  begindt: string
  enddt: number
  consumemoney: number
  chargetime: number
  payType: number
  canrefund: number
  endtype: number
  storageState: number
  storageFee: number | null
  [key: string]: unknown
}

export interface CarPrice {
  jianTimePeriod: string
  jianElePrice: number
  jianServicePrice: number
  fengTimePeriod: string
  fengElePrice: number
  fengServicePrice: number
  pingTimePeriod: string
  pingElePrice: number
  pingServicePrice: number
  guTimePeriod: string
  guElePrice: number
  guServicePrice: number
  currentPeriod: number
}

export interface PayParams {
  appId: string
  timeStamp: string
  nonceStr: string
  package: string
  signType: string
  paySign: string
}

export interface SessionSnapshot {
  user: UserInfo
  messageFlags: MessageFlags | null
  refundableCents: number
  invoiceEnabled: boolean
  cards: CardView[] | null
  activeCharges: ChargingSession[] | null
}

export interface SessionState {
  authenticated: boolean
  openId?: string
  areaId?: number
  employeeId?: number
  defaultAreaId: number
  user?: UserInfo
}

export type ReservationState = 'pending' | 'running' | 'done' | 'cancelled' | 'failed'

export interface Reservation {
  id: string
  openId: string
  areaId: number
  employeeId: number
  devAddress: string
  devName: string
  port: string
  mode: string
  money: number
  hours: number
  fullStop: boolean
  payType: number
  cardUserId: string
  safeOpen: number
  scheduledAt: string
  state: ReservationState
  message: string
  sessionBegin: string
  createdAt: string
}
