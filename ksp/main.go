package ksp

import (
	"fmt"

	krpcgo "github.com/atburke/krpc-go"
	"github.com/atburke/krpc-go/spacecenter"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

func GetKerbin(sc *spacecenter.SpaceCenter) *spacecenter.CelestialBody {
	bodies, err := sc.Bodies()
	if err != nil {
		util.FlushAndPanic(err)
	}
	kerbin, ok := bodies["Kerbin"]
	if !ok {
		util.FlushAndPanic(fmt.Errorf("failed to get Kerbin"))
	}
	return FixRef(kerbin, spacecenter.NewCelestialBody, sc.Client)
}

type KrpcObject interface {
	ID() uint64
}

func FixRef[T KrpcObject](
	raw T,
	factory func(uint64, *krpcgo.KRPCClient) T,
	client pTypes.ClientInterface) T {
	// The factory function takes the raw object (or its internal ID/client)
	// and returns a fully initialized, correct object.
	id := raw.ID()
	c, ok := client.(*krpcgo.KRPCClient)
	if !ok {
		util.FlushAndPanic(fmt.Errorf("Could not convert %v [%T] to KPRCClient", c, c))
	}

	return factory(id, c)

}

// FixRefSlice converts a slice of bad/shallow KRPC objects into a slice of fully initialized objects.
func FixRefSlice[T KrpcObject](
	rawSlice []T, factory func(uint64, *krpcgo.KRPCClient) T, client pTypes.ClientInterface) []T {
	result := make([]T, len(rawSlice))
	c, ok := client.(*krpcgo.KRPCClient)
	if !ok {
		util.FlushAndPanic(fmt.Errorf("Could not convert %v [%T] to KPRCClient", c, c))
	}
	for i, raw := range rawSlice {
		result[i] = factory(raw.ID(), c)
	}
	return result
}

func GetKerbinRefFrame(sc *spacecenter.SpaceCenter, surfacePos ...pTypes.Position) *spacecenter.ReferenceFrame {
	kerbin := GetKerbin(sc)
	rf, err := kerbin.ReferenceFrame()
	if err != nil {
		util.FlushAndPanic(fmt.Errorf("failed to fetch raw reference frame: %w", err))
	}
	return rf
}
