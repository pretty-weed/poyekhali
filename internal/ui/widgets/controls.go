package widgets

import (
	"fmt"
	"image"

	krpcgo "github.com/atburke/krpc-go"
	"github.com/atburke/krpc-go/spacecenter"
	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	pContext "github.com/pretty-weed/poyekhali/context"
	"github.com/pretty-weed/poyekhali/ksp"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

type Controls struct {
	*tui.Grid
	ctx       pTypes.ContextIface
	HThrottle *Throttle
	VThrottle *Throttle
	Stager    *widgets.Button
	Crew      *CrewList
}

func NewControls(ctx pTypes.ContextIface) *Controls {
	vehicle := ctx.Vehicle()
	if vehicle == nil {
		return nil
	}
	hThrottle := NewThrottle()
	hThrottle.Orientation = HorizontalBar
	hThrottle.Percent = 25
	hThrottle.Target = 95
	v := pContext.GetVessel(ctx)

	logger.Log("v is %v (%p) [%T]", v, v, v)
	if v != nil {
		logger.Log("v is %v (%p) [%T]", v, v, v)
		ctxClient := ctx.SpaceCenter().Client()
		client, ok := ctxClient.(*krpcgo.KRPCClient)
		if !ok {
			panic(fmt.Errorf("Could not convert client from context to krpcgo.KRPCClient"))
		}
		v = ksp.FixRef(v, spacecenter.NewVessel, client)
		logger.Log("Postfix v: %v (%p) [%T]", v, v, v)
		c, err := v.Control()
		if err != nil {
			util.FlushAndPanic(fmt.Errorf("v is %v (%p) [%T] -- Error: %w", v, v, v, err))
		}
		ctx = pContext.WithVehicle(
			ctx,
			ksp.NewVehicle(ksp.NewVehicleArgs{Vessel: v, Control: c}),
		)
	}

	vThrottle := NewThrottle()
	vThrottle.Orientation = VerticalBar
	vThrottle.Percent = 34
	vThrottle.Target = 22

	stager := widgets.NewButton("Poyekhali!")
	stager.OnClick = func() {
		logger.Log("Dun pushed button!")
		logger.Log("getting Control for v: %v %T %p", vehicle, vehicle, vehicle)

		//vehicle.Control().ActivateNextStage()
	}
	//var crewList *CrewList
	//if pContext.GetVehicle(ctx) != nil {
	//	_ = v
	//	crewList = NewCrewList(v)
	//}
	grid := tui.NewGrid()
	bl := widgets.NewParagraph()
	bl.Text = "Let's Go!"
	bl.Border = false
	grid.Set(
		tui.NewRow(1.0/2,
			hThrottle,
		),
		tui.NewRow(1.0/2,
			tui.NewCol(1.0/2, vThrottle),
			tui.NewCol(1.0/6,
				tui.NewRow(1.0/3, bl),
				tui.NewRow(1.0/3, stager),
			),
			//tui.NewCol(1.0/2, crewList),
		))
	return &Controls{
		Grid:      grid,
		ctx:       ctx,
		HThrottle: hThrottle,
		VThrottle: vThrottle,
		Stager:    stager,
		//Crew:      crewList,
	}
}

// ToREmove
func (c *Controls) SetRect(x1, y1, x2, y2 int) {
	logger.Log("In Control(%v) SetRect: (%d, %d), (%d, %d)", c, x1, y1, x2, y2)
	c.Block.SetRect(x1, y1, x2, y2)
}

func (c *Controls) HandleEvent(e tui.Event) bool {
	switch e.Type {
	case tui.MouseEvent:
		payload := e.Payload.(tui.Mouse)
		pt := image.Pt(payload.X, payload.Y)
		if !pt.In(c.GetRect()) {
			return false
		}

		if pt.In(c.Stager.Rectangle) {
			if e.ID == "<MouseLeft>" {
				c.Stager.OnClick()
				return true
			}
		}

	}
	return true
}

func (c *Controls) Clear() {
	logger.Log("clearing controls")
	logger.Log("clearing control stager: %v (%v)", c.Stager, c.Stager.Rectangle)
	c.Grid.Set()
	c.HThrottle = nil
	c.VThrottle = nil
	c.Stager = nil

	tui.Render(c)
}
