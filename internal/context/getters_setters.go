package poyekhali_context

// Code generated automatically; DO NOT EDIT.


import (
	"context"
	"errors"
	"github.com/atburke/krpc-go/spacecenter"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

const (	
	GameRootCtx    ContextKey = "GameRoot"
	InstallCtx    ContextKey = "Install"
	SaveCtx    ContextKey = "Save"
	SpaceCenterCtx    ContextKey = "SpaceCenter"
	VehicleCtx    ContextKey = "Vehicle"
	VesselCtx    ContextKey = "Vessel"
)

func WithGameRoot(parent context.Context, value string) Context {
	
	return WithValue(parent, GameRootCtx, value)
}
func (ctx Context) WithGameRoot(value string) Context {
	
	return WithValue(ctx, GameRootCtx, value)
}

func GetGameRoot(ctx context.Context) string {
	raw := ctx.Value(GameRootCtx)
	if raw == nil {
		 return ""
	}
	gameroot, ok := raw.(string)
	if ! ok {
		logger.Log("failed to convert gameroot context to string: %v (%T)", raw, raw)
	}
	return gameroot
}

func (ctx Context) GameRoot() string {
	return GetGameRoot(ctx)
}


func WithInstall(parent context.Context, value string) Context {
	
	return WithValue(parent, InstallCtx, value)
}
func (ctx Context) WithInstall(value string) Context {
	
	return WithValue(ctx, InstallCtx, value)
}

func GetInstall(ctx context.Context) string {
	raw := ctx.Value(InstallCtx)
	if raw == nil {
		 return ""
	}
	install, ok := raw.(string)
	if ! ok {
		logger.Log("failed to convert install context to string: %v (%T)", raw, raw)
	}
	return install
}

func (ctx Context) Install() string {
	return GetInstall(ctx)
}


func WithSave(parent context.Context, value pTypes.KSPSave) Context {
	
	return WithValue(parent, SaveCtx, value)
}
func (ctx Context) WithSave(value pTypes.KSPSave) Context {
	
	return WithValue(ctx, SaveCtx, value)
}

func GetSave(ctx context.Context) pTypes.KSPSave {
	raw := ctx.Value(SaveCtx)
	if raw == nil {
		 return pTypes.KSPSave{}
	}
	save, ok := raw.(pTypes.KSPSave)
	if ! ok {
		logger.Log("failed to convert save context to pTypes.KSPSave: %v (%T)", raw, raw)
	}
	return save
}

func (ctx Context) Save() pTypes.KSPSave {
	return GetSave(ctx)
}


func WithSpaceCenter(parent context.Context, value pTypes.SpaceCenterInterface) Context {
	if value != nil && value.Client() == nil {
	util.FlushAndPanic(errors.New("pTypes.SpaceCenterInterface client(Client()) cannot be nil!"))
}

	return WithValue(parent, SpaceCenterCtx, value)
}
func (ctx Context) WithSpaceCenter(value pTypes.SpaceCenterInterface) Context {
	if value != nil && value.Client() == nil {
	util.FlushAndPanic(errors.New("pTypes.SpaceCenterInterface client(Client()) cannot be nil!"))
}

	return WithValue(ctx, SpaceCenterCtx, value)
}

func GetSpaceCenter(ctx context.Context) pTypes.SpaceCenterInterface {
	raw := ctx.Value(SpaceCenterCtx)
	if raw == nil {
		 raw = &pTypes.SpaceCenterWrapper{SpaceCenter: nil}
	}
	spacecenter, ok := raw.(pTypes.SpaceCenterInterface)
	if ! ok && raw != nil {
		logger.Log("failed to convert spacecenter context to pTypes.SpaceCenterInterface: %v (%T)", raw, raw)
	}
	return spacecenter
}

func (ctx Context) SpaceCenter() pTypes.SpaceCenterInterface {
	return GetSpaceCenter(ctx)
}


func WithVehicle(parent context.Context, value pTypes.VehicleIface) Context {
	
	return WithValue(parent, VehicleCtx, value)
}
func (ctx Context) WithVehicle(value pTypes.VehicleIface) Context {
	
	return WithValue(ctx, VehicleCtx, value)
}

func GetVehicle(ctx context.Context) pTypes.VehicleIface {
	raw := ctx.Value(VehicleCtx)
	if raw == nil {
		 raw = nil
	}
	vehicle, ok := raw.(pTypes.VehicleIface)
	if ! ok && raw != nil {
		logger.Log("failed to convert vehicle context to pTypes.VehicleIface: %v (%T)", raw, raw)
	}
	return vehicle
}

func (ctx Context) Vehicle() pTypes.VehicleIface {
	return GetVehicle(ctx)
}


func WithVessel(parent context.Context, value *spacecenter.Vessel) Context {
	
	return WithValue(parent, VesselCtx, value)
}
func (ctx Context) WithVessel(value *spacecenter.Vessel) Context {
	
	return WithValue(ctx, VesselCtx, value)
}

func GetVessel(ctx context.Context) *spacecenter.Vessel {
	raw := ctx.Value(VesselCtx)
	if raw == nil {
		 return nil
	}
	vessel, ok := raw.(*spacecenter.Vessel)
	if ! ok {
		logger.Log("failed to convert vessel context to *spacecenter.Vessel: %v (%T)", raw, raw)
	}
	return vessel
}

func (ctx Context) Vessel() *spacecenter.Vessel {
	return GetVessel(ctx)
}


