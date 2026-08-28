package poyekhali_types

import (
	"github.com/atburke/krpc-go/spacecenter"
	logger "github.com/pretty-weed/poyekhali/log"
)

// a save game and its internal craft subdirectories
type KSPSave struct {
	name             string
	CraftDirectories []string
}

func (s KSPSave) CraftDirs() []string {
	return s.CraftDirectories
}

func NewSave(name string, craftDirs ...string) *KSPSave {
	return &KSPSave{
		name, craftDirs,
	}
}

func (s KSPSave) Name() string {
	return s.name
}

func (save KSPSave) GetLaunchableVessels(sc *spacecenter.SpaceCenter) ([]LaunchableVessel, error) {
	launchVehicles := []LaunchableVessel{}
	logger.Log("save: %v", save)
	if sc != nil {
		for _, cd := range save.CraftDirectories {
			logger.Log("Craft Dir: %v", cd)
			rawLvs, err := sc.LaunchableVessels(cd)
			if err != nil {
				return launchVehicles, err
			}
			for _, lvName := range rawLvs {
				launchVehicles = append(launchVehicles, LaunchableVessel{lvName, cd})
			}
		}
	}
	return launchVehicles, nil
}
