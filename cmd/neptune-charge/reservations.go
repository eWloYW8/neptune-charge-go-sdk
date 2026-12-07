package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

// ReservationState is the lifecycle of a scheduled charging job.
type ReservationState string

const (
	// ReservationPending waits for its scheduled time.
	ReservationPending ReservationState = "pending"
	// ReservationRunning has been dispatched to the pile.
	ReservationRunning ReservationState = "running"
	// ReservationDone fired and the session ended, or never started.
	ReservationDone ReservationState = "done"
	// ReservationCancelled was removed by the user.
	ReservationCancelled ReservationState = "cancelled"
	// ReservationFailed could not start (socket busy, device unavailable, ...).
	ReservationFailed ReservationState = "failed"
)

// Reservation is one scheduled charging job owned by an account.
type Reservation struct {
	ID           string           `json:"id"`
	OpenID       string           `json:"openId"`
	AreaID       int64            `json:"areaId"`
	EmployeeID   int64            `json:"employeeId"`
	DevAddress   string           `json:"devAddress"`
	DevName      string           `json:"devName"`
	Port         string           `json:"port"`
	Mode         string           `json:"mode"`
	Money        float64          `json:"money"`
	Hours        int              `json:"hours"`
	FullStop     bool             `json:"fullStop"`
	PayType      int              `json:"payType"`
	CardUserID   string           `json:"cardUserId"`
	SafeOpen     int              `json:"safeOpen"`
	ScheduledAt  time.Time        `json:"scheduledAt"`
	State        ReservationState `json:"state"`
	Message      string           `json:"message"`
	SessionBegin string           `json:"sessionBegin"`
	CreatedAt    time.Time        `json:"createdAt"`
}

// reservationStore keeps reservations in memory and mirrors them to a JSON
// file so a restart does not lose scheduled jobs.
type reservationStore struct {
	mu      sync.RWMutex
	items   map[string]*Reservation
	path    string
	changed chan struct{}
}

func newReservationStore(path string) *reservationStore {
	s := &reservationStore{items: map[string]*Reservation{}, path: path, changed: make(chan struct{}, 1)}
	s.load()
	return s
}

func (s *reservationStore) load() {
	if s.path == "" {
		return
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("reservations: %v", err)
		}
		return
	}
	var items []*Reservation
	if err := json.Unmarshal(data, &items); err != nil {
		log.Printf("reservations: %v", err)
		return
	}
	for _, r := range items {
		s.items[r.ID] = r
	}
}

func (s *reservationStore) persistLocked() {
	if s.path == "" {
		return
	}
	items := make([]*Reservation, 0, len(s.items))
	for _, r := range s.items {
		items = append(items, r)
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		log.Printf("reservations: %v", err)
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		log.Printf("reservations: %v", err)
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		log.Printf("reservations: %v", err)
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		log.Printf("reservations: %v", err)
	}
}

func (s *reservationStore) notify() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

func (s *reservationStore) add(r *Reservation) {
	s.mu.Lock()
	s.items[r.ID] = r
	s.persistLocked()
	s.mu.Unlock()
	s.notify()
}

func (s *reservationStore) update(id string, fn func(*Reservation)) (*Reservation, bool) {
	s.mu.Lock()
	r, ok := s.items[id]
	if !ok {
		s.mu.Unlock()
		return nil, false
	}
	fn(r)
	s.persistLocked()
	clone := *r
	s.mu.Unlock()
	s.notify()
	return &clone, true
}

func (s *reservationStore) remove(id string) bool {
	s.mu.Lock()
	_, ok := s.items[id]
	delete(s.items, id)
	s.persistLocked()
	s.mu.Unlock()
	if ok {
		s.notify()
	}
	return ok
}

func (s *reservationStore) list(openID string) []*Reservation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Reservation, 0, len(s.items))
	for _, r := range s.items {
		if r.OpenID != openID {
			continue
		}
		clone := *r
		out = append(out, &clone)
	}
	return out
}

// due returns pending reservations whose time has come.
func (s *reservationStore) due(now time.Time) []*Reservation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Reservation
	for _, r := range s.items {
		if r.State == ReservationPending && !r.ScheduledAt.After(now) {
			clone := *r
			out = append(out, &clone)
		}
	}
	return out
}

// reservableRequest mirrors startChargingRequest for a scheduled job.
type reservableRequest struct {
	DevAddress string  `json:"devAddress"`
	Port       string  `json:"port"`
	Mode       string  `json:"mode"`
	Money      float64 `json:"money"`
	Hours      int     `json:"hours"`
	FullStop   bool    `json:"fullStop"`
	PayType    int     `json:"payType"`
	CardUserID string  `json:"cardUserId"`
	SafeOpen   int     `json:"safeOpen"`
}

// dispatchReservation attempts to start the scheduled charging session. The
// socket must be idle at that moment; otherwise the reservation fails and is
// reported back to the owner.
func (a *app) dispatchReservation(r *Reservation) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	sess := &session{OpenID: r.OpenID, AreaID: r.AreaID, EmployeeID: r.EmployeeID}
	client := a.clientFor(sess)

	devRes, err := client.GetDeviceInfo(ctx, neptune.DeviceQuery{DevAddress: r.DevAddress})
	if err != nil {
		a.failReservation(r, "无法读取设备信息")
		return
	}
	dev := devRes.Obj
	safeCharge := dev.SafeCharge

	info, err := client.GetUserInfo(ctx)
	if err != nil || !info.Success {
		a.failReservation(r, "无法读取账户信息")
		return
	}
	if info.Obj.EmployeeID > 0 {
		sess.EmployeeID = info.Obj.EmployeeID
	}

	_, portList, err := client.GetPortStatus(ctx, r.DevAddress)
	if err != nil {
		a.failReservation(r, "无法读取设备状态")
		return
	}
	var target *neptune.Port
	for i := range portList {
		if portList[i].Number == r.Port {
			target = &portList[i]
			break
		}
	}
	if target == nil {
		a.failReservation(r, "插口不存在")
		return
	}
	if !target.Idle {
		a.failReservation(r, "预约时刻插口不空闲")
		return
	}

	begin := neptune.BeginChargeRequest{
		DevAddress: r.DevAddress,
		Port:       r.Port,
		PayType:    r.PayType,
		SafeOpen:   r.SafeOpen,
		SafeCharge: safeCharge,
		UserID:     r.CardUserID,
	}
	switch r.Mode {
	case string(neptune.ModeHourlyRate):
		if r.FullStop {
			begin.Money = 5
		} else if r.Hours > 0 {
			begin.Money = float64(r.Hours * 60)
		} else {
			a.failReservation(r, "预约缺少时长")
			return
		}
	case string(neptune.ModeDollarCharge):
		if r.Money <= 0 {
			a.failReservation(r, "预约缺少金额")
			return
		}
		begin.Money = r.Money
	case string(neptune.ModeMeterage):
		begin.Money = 7
		begin.Efee = &dev.ECharge
		begin.ECharge = &dev.ECharge
		begin.ServiceCharge = &dev.ServiceCharge
		yuan7 := r.Money
		if yuan7 == 0 && r.Hours > 0 {
			yuan7 = float64(r.Hours * 60)
		}
		begin.Yuan7 = &yuan7
	case string(neptune.ModeMergeMeterage):
		begin.ECharge = &dev.ECharge
		yuan7 := 59.0
		begin.Yuan7 = &yuan7
		if r.FullStop {
			begin.Money = 5
		} else if r.Money > 0 {
			begin.Money = r.Money
		} else if r.Hours > 0 {
			begin.Money = float64(r.Hours * 60)
		}
	default:
		if r.Money <= 0 {
			a.failReservation(r, "预约缺少金额")
			return
		}
		begin.Money = r.Money
	}
	if r.FullStop {
		begin.FullStop = 1
	}

	res, err := client.StartChargingThenPoll(ctx, begin, neptune.ChargingPollOptions{})
	// The poll loop can end without a clean success while the pile has in fact
	// started, so the authoritative check is whether a session exists.
	beginDate := activeSessionBegin(ctx, client, r.DevAddress, r.Port)
	if beginDate == "" {
		msg := "设备未响应启动指令"
		if res != nil && res.Msg != "" {
			msg = res.Msg
		}
		if err != nil {
			msg = err.Error()
		}
		a.failReservation(r, msg)
		return
	}
	a.resv.update(r.ID, func(rr *Reservation) {
		rr.State = ReservationRunning
		rr.Message = "充电已启动"
		rr.SessionBegin = beginDate
	})
	log.Printf("reservation %s started on %s/%s", r.ID, r.DevAddress, r.Port)
}

func (a *app) failReservation(r *Reservation, msg string) {
	a.resv.update(r.ID, func(rr *Reservation) {
		rr.State = ReservationFailed
		rr.Message = msg
	})
	log.Printf("reservation %s failed: %s", r.ID, msg)
}

// refreshRunning marks running reservations as done once their session ended.
func (a *app) refreshRunning(now time.Time) {
	a.resv.mu.RLock()
	var running []*Reservation
	for _, r := range a.resv.items {
		if r.State == ReservationRunning && r.SessionBegin != "" {
			clone := *r
			running = append(running, &clone)
		}
	}
	a.resv.mu.RUnlock()
	for _, r := range running {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		sess := &session{OpenID: r.OpenID, AreaID: r.AreaID, EmployeeID: r.EmployeeID}
		client := a.clientFor(sess)
		begin := activeSessionBegin(ctx, client, r.DevAddress, r.Port)
		if begin == "" && now.Sub(r.ScheduledAt) > 2*time.Minute {
			a.resv.update(r.ID, func(rr *Reservation) {
				rr.State = ReservationDone
				if rr.Message == "充电已启动" {
					rr.Message = "充电已结束"
				}
			})
		}
		cancel()
	}
}

// activeSessionBegin returns the begin timestamp of a running session on the
// given socket, or an empty string when none exists.
func activeSessionBegin(ctx context.Context, client *neptune.Client, devAddress, port string) string {
	sessions, err := client.IsCharging(ctx, 0)
	if err != nil {
		return ""
	}
	for _, s := range sessions.Obj {
		if s.DevAddress == devAddress && s.DevPort == port {
			return s.BeginDate
		}
	}
	return ""
}

// runReservationWorker dispatches due reservations on a short tick.
func (a *app) runReservationWorker() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			a.refreshRunning(time.Now())
			for _, r := range a.resv.due(time.Now()) {
				// Move to running first so a slow dispatch is not re-entered.
				claimed, ok := a.resv.update(r.ID, func(rr *Reservation) {
					rr.State = ReservationRunning
					rr.Message = "正在启动"
				})
				if !ok || claimed == nil {
					continue
				}
				go a.dispatchReservation(claimed)
			}
		case <-a.resv.changed:
			// Re-check immediately after a schedule change.
		}
	}
}

// count returns the number of stored reservations.
func (s *reservationStore) count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}
