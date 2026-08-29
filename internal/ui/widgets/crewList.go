package widgets

import (
	"fmt"

	krpc "github.com/atburke/krpc-go"
	"github.com/atburke/krpc-go/spacecenter"
	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	logger "github.com/pretty-weed/poyekhali/log"
	ticker "github.com/pretty-weed/poyekhali/ui/ticker"
)

type CrewSlice []*spacecenter.CrewMember

// ToDo configurable refresh delay
type CrewList struct {
	*widgets.List
	members     CrewSlice
	stream      *krpc.Stream[[]*spacecenter.CrewMember]
	pauseStream bool
}

func (cl *CrewList) Update() error {
	if cl.pauseStream || cl.stream == nil {
		return nil
	}
	cl.List.Rows = cl.List.Rows[:0]
	for _, c := range <-cl.stream.C {
		name, err := c.Name()
		if err != nil {
			return err
		}
		active, err := c.OnMission()
		cl.List.Rows = append(cl.List.Rows, fmt.Sprintf("%s [%v]", name, active))
	}
	return nil
}

func (cl CrewList) HandleEvent(e *tui.Event) bool {
	if cl.pauseStream || cl.stream == nil {
		return false
	}
	switch e.Type {
	case ticker.TickEvent:
		cl.Update()
		return true
	}
	return false
}

func NewCrewList(v *spacecenter.Vessel) *CrewList {
	members := CrewSlice{}
	var stream *krpc.Stream[[]*spacecenter.CrewMember] = nil
	if v != nil {

		var err error
		stream, err = v.CrewStream()
		if err != nil {
			logger.Log("Failed Getting crew stream %v for vehicle %v", stream, v)
		}
	} else {
		//testMember := spacecenter.NewCrewMember(1, nil)
		//members = append(members, testMember)
	}
	baseList := widgets.NewList()

	return &CrewList{baseList, members, stream, false}

}
