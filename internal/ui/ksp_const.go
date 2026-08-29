package ui

import (
	pTypes "github.com/pretty-weed/poyekhali/types"
)

// x, y Consts sourced from here: https://www.reddit.com/r/KerbalSpaceProgram/comments/xxy9ag/spoiler_map_of_everything_there_is_to_see_at/
// altitude grabbed myself from game data

var MainLC, IslandAirfieldLC pTypes.Position

func init() {
	MainLC = pTypes.NewPosition(float64(-0.1025), float64(-74.5753), float64(68.4))
	IslandAirfieldLC = pTypes.NewPosition(float64(-1.540833), float64(-71.909722), float64(133.0))
}
