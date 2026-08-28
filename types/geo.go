package poyekhali_types

import (
	rpcTypes "github.com/atburke/krpc-go/types"
)

type Position rpcTypes.Tuple3[float64, float64, float64]

func NewPosition(x, y, z float64) Position {
	return Position{x, y, z}
}

func (p Position) X() float64 { return p.A }

func (p Position) Y() float64    { return p.B }
func (p Position) Z() float64    { return p.C }
func (p Position) Lat() float64  { return p.A }
func (p Position) Long() float64 { return p.B }
func (p Position) Alt() float64  { return p.C }
