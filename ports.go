package neptune

import (
	"context"
	"strconv"
)

// PortState enumerates socket states encoded in DeviceInfo.PortStatur.
type PortState int

const (
	// PortIdle means the socket is free.
	PortIdle PortState = 0
	// PortCharging means a session is running.
	PortCharging PortState = 1
	// PortFloatingCharging is the "浮充" state.
	PortFloatingCharging PortState = 3
	// PortStorage means an order finished but the plug is still held.
	PortStorage PortState = 4
	// PortIdleAlt is a second idle encoding.
	PortIdleAlt PortState = 6
	// PortMeteringFault reports a metering fault on supported device types.
	PortMeteringFault PortState = 7
	// PortFuseFailure reports a fuse failure on supported device types.
	PortFuseFailure PortState = 8
	// PortRelayFault reports a relay fault on supported device types.
	PortRelayFault PortState = 9
	// PortMalfunction is the generic fault state.
	PortMalfunction PortState = 15
)

// Port describes one socket of a charging pile.
type Port struct {
	// Number is the two character socket number, e.g. "01".
	Number string
	// State is the raw encoded state digit.
	State PortState
	// Idle reports whether the socket can be selected.
	Idle bool
	// InUse reports whether the socket is currently serving a session.
	InUse bool
	// Fault reports a hardware fault.
	Fault bool
	// FaultMetering, FaultFuse and FaultRelay flag the specific faults that are
	// only treated as faults on device types 9, 12 and 13.
	FaultMetering bool
	FaultFuse     bool
	FaultRelay    bool
	// Stored reports the state where the plug has not been removed yet.
	Stored bool
}

// Ports decodes DeviceInfo.PortStatur into individual socket states using the
// same rules as the socket selection screen.
func (d DeviceInfo) Ports() []Port {
	states := []byte(d.PortStatur)
	if n := int(d.PortSize); n > 0 && n <= len(states) {
		states = states[:n]
	}
	out := make([]Port, 0, len(states))
	for i, raw := range states {
		state := PortState(raw - '0')
		specialSlot := (d.DevTypeID == 9 && i < 3) ||
			(d.DevTypeID == 13 && i < 4) ||
			(d.DevTypeID == 12 && i < 6)
		p := Port{Number: twoDigit(i + 1), State: state}
		switch state {
		case PortIdle, PortIdleAlt:
			p.Idle = true
		case PortCharging, PortFloatingCharging:
			p.InUse = true
		case PortStorage:
			p.InUse = true
			p.Stored = true
		case PortMeteringFault:
			if specialSlot {
				p.Fault = true
				p.FaultMetering = true
			} else {
				p.Idle = true
			}
		case PortFuseFailure:
			if specialSlot {
				p.Fault = true
				p.FaultFuse = true
			} else {
				p.Idle = true
			}
		case PortRelayFault:
			if specialSlot {
				p.Fault = true
				p.FaultRelay = true
			} else {
				p.Idle = true
			}
		default:
			p.Fault = true
		}
		out = append(out, p)
	}
	return out
}

func twoDigit(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// GetPortStatus refreshes a device and returns its decoded sockets.
func (c *Client) GetPortStatus(ctx context.Context, devAddress string) (*Result[DeviceInfo], []Port, error) {
	res, err := c.GetDeviceInfo(ctx, DeviceQuery{DevAddress: devAddress, Type: 1})
	if err != nil {
		return nil, nil, err
	}
	return res, res.Obj.Ports(), nil
}

// FreePorts returns the idle sockets of a device.
func (c *Client) FreePorts(ctx context.Context, devAddress string) ([]Port, error) {
	_, ports, err := c.GetPortStatus(ctx, devAddress)
	if err != nil {
		return nil, err
	}
	var free []Port
	for _, p := range ports {
		if p.Idle {
			free = append(free, p)
		}
	}
	return free, nil
}

// IsCabinet reports whether a socket belongs to a cabinet device. The payment
// screen treats sockets 1..3, 1..4 and 1..6 as cabinet slots on device types
// 9, 13 and 12 respectively.
func (d DeviceInfo) IsCabinet(socketNumber string) bool {
	n, err := strconv.Atoi(socketNumber)
	if err != nil {
		return false
	}
	switch d.DevTypeID {
	case 9:
		return n <= 3
	case 13:
		return n <= 4
	case 12:
		return n <= 6
	}
	return false
}
