package poyekhali_types

import (
	"context"
	"sync"

	krpcgo "github.com/atburke/krpc-go"
	"github.com/atburke/krpc-go/spacecenter"
	rpcTypes "github.com/atburke/krpc-go/types"
)

type VehicleIface interface {
	Name() string
	Vessel() *spacecenter.Vessel
	Control() *spacecenter.Control
}

type ContextIface interface {
	context.Context
	SpaceCenter() SpaceCenterInterface
	Vehicle() VehicleIface
	Vessel() *spacecenter.Vessel
	Save() KSPSave
	GameRoot() string
}

type ClientInterface interface {
	Call(call *rpcTypes.ProcedureCall) (*rpcTypes.ProcedureResult, error)
	CallMultiple(calls []*rpcTypes.ProcedureCall) ([]*rpcTypes.ProcedureResult, error)
	Close() error
	Connect(ctx context.Context) error
	DeleteStream(id uint64)
	GetStream(id uint64) *krpcgo.Stream[[]byte]
	Lock()
	RLock()
	RLocker() sync.Locker
	RUnlock()
	Receive() ([]byte, error)
	Run(ctx context.Context)
	Send(data []byte) error
	SetDefaults()
	TryLock() bool
	TryRLock() bool
	Unlock()
	WriteToStream(id uint64, b []byte)
}

// This takes the interface of Spacecenter, and adds some methods for getting
// a public field from the Spacecenter, `Client()`, which we handle in the wrapper
type SpaceCenterInterface interface {
	ActiveVessel() (*spacecenter.Vessel, error)
	AlarmClock() (*spacecenter.AlarmClock, error)
	Bodies() (map[string]*spacecenter.CelestialBody, error)
	BodiesStream() (*krpcgo.Stream[map[string]*spacecenter.CelestialBody], error)
	Client() ClientInterface
	Camera() (*spacecenter.Camera, error)
	CanRailsWarpAt(factor int32) (bool, error)
	CanRailsWarpAtStream(factor int32) (*krpcgo.Stream[bool], error)
	ClearTarget() error
	ContractManager() (*spacecenter.ContractManager, error)
	FARAvailable() (bool, error)
	FARAvailableStream() (*krpcgo.Stream[bool], error)
	Funds() (float64, error)
	FundsStream() (*krpcgo.Stream[float64], error)
	G() (float64, error)
	GStream() (*krpcgo.Stream[float64], error)
	GameMode() (spacecenter.GameMode, error)
	GameModeStream() (*krpcgo.Stream[spacecenter.GameMode], error)
	LaunchVessel(craftDirectory string, name string, launchSite string, recover bool) error
	LaunchVesselFromSPH(name string, recover bool) error
	LaunchVesselFromVAB(name string, recover bool) error
	LaunchableVessels(craftDirectory string) ([]string, error)
	LaunchableVesselsStream(craftDirectory string) (*krpcgo.Stream[[]string], error)
	Load(name string) error
	MaximumRailsWarpFactor() (int32, error)
	MaximumRailsWarpFactorStream() (*krpcgo.Stream[int32], error)
	Navball() (bool, error)
	NavballStream() (*krpcgo.Stream[bool], error)
	PhysicsWarpFactor() (int32, error)
	PhysicsWarpFactorStream() (*krpcgo.Stream[int32], error)
	Quickload() error
	Quicksave() error
	RailsWarpFactor() (int32, error)
	RailsWarpFactorStream() (*krpcgo.Stream[int32], error)
	RaycastDistance(position rpcTypes.Tuple3[float64, float64, float64], direction rpcTypes.Tuple3[float64, float64, float64], referenceFrame *spacecenter.ReferenceFrame) (float64, error)
	RaycastDistanceStream(position rpcTypes.Tuple3[float64, float64, float64], direction rpcTypes.Tuple3[float64, float64, float64], referenceFrame *spacecenter.ReferenceFrame) (*krpcgo.Stream[float64], error)
	RaycastPart(position rpcTypes.Tuple3[float64, float64, float64], direction rpcTypes.Tuple3[float64, float64, float64], referenceFrame *spacecenter.ReferenceFrame) (*spacecenter.Part, error)
	Reputation() (float32, error)
	ReputationStream() (*krpcgo.Stream[float32], error)
	Save(name string) error
	Science() (float32, error)
	ScienceStream() (*krpcgo.Stream[float32], error)
	SetActiveVessel(value *spacecenter.Vessel) error
	SetNavball(value bool) error
	SetPhysicsWarpFactor(value int32) error
	SetRailsWarpFactor(value int32) error
	SetTargetBody(value *spacecenter.CelestialBody) error
	SetTargetDockingPort(value *spacecenter.DockingPort) error
	SetTargetVessel(value *spacecenter.Vessel) error
	SetUIVisible(value bool) error
	TargetBody() (*spacecenter.CelestialBody, error)
	TargetDockingPort() (*spacecenter.DockingPort, error)
	TargetVessel() (*spacecenter.Vessel, error)
	TransformDirection(direction rpcTypes.Tuple3[float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (rpcTypes.Tuple3[float64, float64, float64], error)
	TransformDirectionStream(direction rpcTypes.Tuple3[float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (*krpcgo.Stream[rpcTypes.Tuple3[float64, float64, float64]], error)
	TransformPosition(position rpcTypes.Tuple3[float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (rpcTypes.Tuple3[float64, float64, float64], error)
	TransformPositionStream(position rpcTypes.Tuple3[float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (*krpcgo.Stream[rpcTypes.Tuple3[float64, float64, float64]], error)
	TransformRotation(rotation rpcTypes.Tuple4[float64, float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (rpcTypes.Tuple4[float64, float64, float64, float64], error)
	TransformRotationStream(rotation rpcTypes.Tuple4[float64, float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (*krpcgo.Stream[rpcTypes.Tuple4[float64, float64, float64, float64]], error)
	TransformVelocity(position rpcTypes.Tuple3[float64, float64, float64], velocity rpcTypes.Tuple3[float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (rpcTypes.Tuple3[float64, float64, float64], error)
	TransformVelocityStream(position rpcTypes.Tuple3[float64, float64, float64], velocity rpcTypes.Tuple3[float64, float64, float64], from *spacecenter.ReferenceFrame, to *spacecenter.ReferenceFrame) (*krpcgo.Stream[rpcTypes.Tuple3[float64, float64, float64]], error)
	UIVisible() (bool, error)
	UIVisibleStream() (*krpcgo.Stream[bool], error)
	UT() (float64, error)
	UTStream() (*krpcgo.Stream[float64], error)
	Validate() error
	Vessels() ([]*spacecenter.Vessel, error)
	VesselsStream() (*krpcgo.Stream[[]*spacecenter.Vessel], error)
	WarpFactor() (float32, error)
	WarpFactorStream() (*krpcgo.Stream[float32], error)
	WarpMode() (spacecenter.WarpMode, error)
	WarpModeStream() (*krpcgo.Stream[spacecenter.WarpMode], error)
	WarpRate() (float32, error)
	WarpRateStream() (*krpcgo.Stream[float32], error)
	WarpTo(ut float64, maxRailsRate float32, maxPhysicsRate float32) error
	WaypointManager() (*spacecenter.WaypointManager, error)
}
