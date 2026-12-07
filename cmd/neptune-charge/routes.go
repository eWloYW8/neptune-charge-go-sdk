package main

import (
	"log"
	"net/http"
	"time"
)

func (a *app) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("POST /api/login", a.handleLogin)
	mux.HandleFunc("POST /api/logout", a.handleLogout)
	mux.HandleFunc("GET /api/session", a.handleSession)

	mux.HandleFunc("GET /api/session/snapshot", a.withSession(a.handleSnapshot))
	mux.HandleFunc("GET /api/user", a.withSession(a.handleUser))
	mux.HandleFunc("POST /api/user/nickname", a.withSession(a.handleSetNickname))
	mux.HandleFunc("POST /api/user/language", a.withSession(a.handleSetLanguage))
	mux.HandleFunc("POST /api/user/messages", a.withSession(a.handleSetMsgTime))
	mux.HandleFunc("GET /api/messages", a.withSession(a.handleMessages))
	mux.HandleFunc("GET /api/messages/system", a.withSession(a.handleSystemMessages))
	mux.HandleFunc("POST /api/messages/read", a.withSession(a.handleReadMessage))
	mux.HandleFunc("GET /api/messages/faults", a.withSession(a.handleFaultReports))
	mux.HandleFunc("GET /api/faults/types", a.withSession(a.handleFaultTypes))
	mux.HandleFunc("POST /api/faults", a.withSession(a.handleSubmitFault))
	mux.HandleFunc("GET /api/help", a.withSession(a.handleHelp))
	mux.HandleFunc("GET /api/refund", a.withSession(a.handleRefundInfo))
	mux.HandleFunc("POST /api/refund", a.withSession(a.handleRefund))

	mux.HandleFunc("GET /api/areas", a.withSession(a.handleArea))
	mux.HandleFunc("GET /api/devices/resolve", a.withSession(a.handleResolveDevice))
	mux.HandleFunc("GET /api/devices/ports", a.withSession(a.handleDevicePorts))
	mux.HandleFunc("GET /api/devices/info", a.withSession(a.handleDeviceInfo))
	mux.HandleFunc("GET /api/devices/service-tel", a.withSession(a.handleServiceTel))
	mux.HandleFunc("GET /api/devices/card-czj", a.withSession(a.handleCZJCard))

	mux.HandleFunc("GET /api/charging/status", a.withSession(a.handleChargingStatus))
	mux.HandleFunc("GET /api/charging/checks", a.withSession(a.handleChargingChecks))
	mux.HandleFunc("POST /api/charging/start", a.withSession(a.handleStartCharging))
	mux.HandleFunc("POST /api/charging/stop", a.withSession(a.handleStopCharging))
	mux.HandleFunc("GET /api/charging/bill", a.withSession(a.handleBill))
	mux.HandleFunc("GET /api/charging/power", a.withSession(a.handlePowerLog))
	mux.HandleFunc("GET /api/charging/door", a.withSession(a.handleDoorPassword))
	mux.HandleFunc("GET /api/charging/session", a.withSession(a.handleChargingSession))

	mux.HandleFunc("GET /api/car/price", a.withSession(a.handleCarPrice))
	mux.HandleFunc("POST /api/car/start", a.withSession(a.handleCarStart))
	mux.HandleFunc("GET /api/car/result", a.withSession(a.handleCarStartResult))
	mux.HandleFunc("GET /api/car/bill", a.withSession(a.handleCarBill))
	mux.HandleFunc("GET /api/car/power", a.withSession(a.handleCarPower))
	mux.HandleFunc("POST /api/car/stop", a.withSession(a.handleCarStop))

	mux.HandleFunc("GET /api/orders", a.withSession(a.handleOrderList))
	mux.HandleFunc("GET /api/paylog", a.withSession(a.handlePayLog))
	mux.HandleFunc("GET /api/paylog/card", a.withSession(a.handleCardPayLog))
	mux.HandleFunc("GET /api/paylog/ecuser", a.withSession(a.handleEcuserPayLog))
	mux.HandleFunc("POST /api/recharge", a.withSession(a.handleRecharge))
	mux.HandleFunc("POST /api/recharge/card", a.withSession(a.handleCardRecharge))
	mux.HandleFunc("POST /api/recharge/ecuser", a.withSession(a.handleEcuserRecharge))
	mux.HandleFunc("POST /api/recharge/bound-card", a.withSession(a.handleBoundCardRecharge))

	mux.HandleFunc("GET /api/cards", a.withSession(a.handleCardList))
	mux.HandleFunc("GET /api/cards/buy", a.withSession(a.handleCardBuyList))
	mux.HandleFunc("GET /api/cards/physical", a.withSession(a.handlePhysicalCard))
	mux.HandleFunc("POST /api/cards/physical/bind", a.withSession(a.handleBindCard))
	mux.HandleFunc("POST /api/cards/physical/unbind", a.withSession(a.handleUnbindCard))

	mux.HandleFunc("GET /api/invoices", a.withSession(a.handleInvoiceList))
	mux.HandleFunc("GET /api/invoices/info", a.withSession(a.handleInvoiceInfo))
	mux.HandleFunc("GET /api/invoices/titles", a.withSession(a.handleInvoiceTitles))
	mux.HandleFunc("POST /api/invoices/titles", a.withSession(a.handleAddInvoiceTitle))
	mux.HandleFunc("PUT /api/invoices/titles", a.withSession(a.handleUpdateInvoiceTitle))
	mux.HandleFunc("POST /api/invoices", a.withSession(a.handleAddInvoice))
	mux.HandleFunc("GET /api/invoices/eligible", a.withSession(a.handleInvoiceEligible))
	mux.HandleFunc("GET /api/invoices/details", a.withSession(a.handleInvoiceDetails))
	mux.HandleFunc("POST /api/invoices/resend", a.withSession(a.handleInvoiceResend))

	mux.HandleFunc("GET /api/nearby/stations", a.withSession(a.handleStations))
	mux.HandleFunc("GET /api/nearby/services", a.withSession(a.handleNearbyServices))

	mux.HandleFunc("POST /api/reservations", a.withSession(a.handleCreateReservation))
	mux.HandleFunc("GET /api/reservations", a.withSession(a.handleListReservations))
	mux.HandleFunc("POST /api/reservations/cancel", a.withSession(a.handleCancelReservation))
	mux.HandleFunc("POST /api/reservations/delete", a.withSession(a.handleDeleteReservation))

	mux.HandleFunc("GET /api/captcha", a.handleCaptcha)
	mux.HandleFunc("POST /api/phone/sms", a.withSession(a.handleSendSMS))
	mux.HandleFunc("POST /api/phone/bind", a.withSession(a.handleBindPhone))
	mux.HandleFunc("POST /api/phone/unbind", a.withSession(a.handleUnbindPhone))
}

// startSweeper periodically drops expired sessions.
func (a *app) startSweeper() {
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			a.store.sweep()
		}
	}()
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
