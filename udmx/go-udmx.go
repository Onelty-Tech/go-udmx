package udmx

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/gousb"
)

// Main profile of the uDMX controller
type Device struct {
	Dev *gousb.Device
}

/*
Creates a new uDMX instance

¡Default VID PID!:
If you do not enter a vid and pid, 0x16c0 will be used as the VID and 0x5dc as the PID.
*/
func NewUDMXDevice(vid, pid *gousb.ID, ctx *gousb.Context) (*Device, error) {
	if vid == nil && pid == nil {
		defVid, defPid := gousb.ID(0x16c0), gousb.ID(0x5dc)
		vid, pid = &defVid, &defPid
	}
	dev, err := ctx.OpenDeviceWithVIDPID(*vid, *pid)
	if err != nil {
		return nil, err
	}
	if dev == nil {
		return nil, errors.New("could not find uDMX device")
	}
	return &Device{
		Dev: dev,
	}, nil
}

/*
Standard function to send values ​​to the specified address.
*/
func (d *Device) Set(address, value uint16) error {
	if _, err := d.Dev.Control(gousb.ControlOut|gousb.ControlVendor|gousb.ControlDevice, 1, value, address-1, []byte{}); err != nil {
		return fmt.Errorf("error Set: %w", err)
	}
	return nil
}

/*
Clear all channels of a uDMX universe
*/
func (d *Device) Clear() error {
	for ch := uint16(1); ch <= 512; ch++ {
		if err := d.Set(ch, 0); err != nil {
			return fmt.Errorf("error Clear: %w", err)
		}
	}
	return nil
}

/*
Function not completed...
*/
func (d *Device) PlayChase(chase Chase) error {
	for _, step := range chase {
		for ch, value := range step.Values {
			if err := d.Set(uint16(ch), uint16(value)); err != nil {
				return fmt.Errorf("error PlayChase:%w", err)
			}
		}
		time.Sleep(time.Duration(step.Duration) * time.Millisecond)
	}
	return nil
}
