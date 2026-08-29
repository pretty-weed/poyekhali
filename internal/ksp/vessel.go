package ksp

import (
	"errors"
	"fmt"

	"github.com/atburke/krpc-go/spacecenter"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

func GetVehicleOnPad(sc pTypes.SpaceCenterInterface) (*Vehicle, error) {
	vessel, err := GetVesselOnPad(sc)
	if err != nil {
		return nil, err
	}
	return NewVehicle(NewVehicleArgs{Vessel: vessel}), nil
}

type Vehicle struct {
	vessel  *spacecenter.Vessel
	control *spacecenter.Control
	name    string
}

// Force a compile-time check
var _ pTypes.VehicleIface = &Vehicle{}

//var _ pTypes.VehicleIface = Vehicle{}

func NewVehicle(a NewVehicleArgs) *Vehicle {
	if a.Vessel == nil {
		panic(fmt.Errorf("Vehicle cannot be nil for NewVehicleArgs"))
	}
	vessel := a.Vessel
	if vessel.Client == nil {
		vessel = FixRef(vessel, spacecenter.NewVessel, vessel.Client)
	}
	control := a.Control
	c, e := vessel.Control()
	control = spacecenter.NewControl(c.ID(), vessel.Client)
	n, e := vessel.Name()
	logger.Log("error vessel control %s: %v|%v[%d];%v;%v", n, vessel, control, c.ID(), c, e)
	var err error
	if control == nil {
		control, err = a.Vessel.Control()
		if err != nil {
			logger.Log("error vessel control %v %v", vessel, control)
			util.FlushAndPanic(err)
		}

	}
	return &Vehicle{
		vessel, control, n,
	}
}

func (v *Vehicle) Vessel() *spacecenter.Vessel {
	return v.vessel
}

type NewVehicleArgs struct {
	Vessel  *spacecenter.Vessel
	Control *spacecenter.Control
}

// ToDo handle other launch sites
func GetVesselOnPad(sc pTypes.SpaceCenterInterface) (*spacecenter.Vessel, error) {
	vessels, err := sc.Vessels()
	if err != nil {
		return nil, err
	}
	vesselErrs := make([]error, 0)
	vessels = FixRefSlice(vessels, spacecenter.NewVessel, sc.Client())
	for _, v := range vessels {
		situation, err := v.Situation()

		if situation == spacecenter.VesselSituation_PreLaunch {
			return v, err
		} else if err != nil {
			vesselErrs = append(vesselErrs, err)
		}
	}
	return nil, errors.Join(vesselErrs...)
}

func (v *Vehicle) Name() string {
	if v.name == "" {
		name, err := v.vessel.Name()
		if err != nil {
			return ""
		}
		v.name = name
	}
	return v.name
}

func (v *Vehicle) Control() *spacecenter.Control {
	if v.control != nil {
		return v.control
	}
	c, err := v.vessel.Control()
	if err != nil {
		logger.Log("Couldn't get control for vessel %v (%v)", v.Vessel(), err)
		return nil
	}
	v.control = c
	return c
}
