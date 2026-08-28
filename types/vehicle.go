package poyekhali_types

import (
	"fmt"
)

type LaunchableVessel struct {
	Name string
	Dir  string
}

func (lv LaunchableVessel) Key() string {
	return fmt.Sprintf("%s[%s]", lv.Name, lv.Dir)
}
