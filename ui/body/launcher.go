package body

import (
	"fmt"
	"image"
	"slices"

	krpcgo "github.com/atburke/krpc-go"
	"github.com/atburke/krpc-go/spacecenter"
	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	pContext "github.com/pretty-weed/poyekhali/context"
	"github.com/pretty-weed/poyekhali/ksp"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/ui/ticker"
	pWidgets "github.com/pretty-weed/poyekhali/ui/widgets"
	"github.com/pretty-weed/poyekhali/util"
)

type LauncherTab struct {
	*widgets.Flex
	// Todo location
	VehicleOnPad *ksp.Vehicle
	// LaunchVessel is the desired launch vehicle
	LaunchVessel  *ksp.Vehicle
	launchable    *krpcgo.Stream[[]string]
	vehiclePicker *widgets.TabPane
	controls      *pWidgets.Controls
}

func (lt *LauncherTab) Draw(buf *tui.Buffer) {
	lt.Flex.Draw(buf)

}

func (lt *LauncherTab) Update(ctx pContext.Context) error {

	lt.vehiclePicker.TabNames = lt.vehiclePicker.TabNames[:0]
	save := ctx.Save()
	var err error
	if save.Name() != "" {
		save, err = ksp.GetKSPSave("", save.Name())
		if err != nil {
			return err
		}
	} else {
		return ksp.NoSelectedSaveError()
	}
	current := lt.vehiclePicker.TabNames
	lt.vehiclePicker.TabNames = <-lt.launchable.C
	if !slices.Equal(current, lt.vehiclePicker.TabNames) {
		if lt.VehicleOnPad != nil && slices.Contains(current, lt.VehicleOnPad.Name()) {
			lt.vehiclePicker.ActiveTabIndex = slices.Index(lt.vehiclePicker.TabNames, lt.VehicleOnPad.Name())

		} else {
			lt.vehiclePicker.ActiveTabIndex = -1
		}
	}
	return nil
}

func (lt LauncherTab) HandleEvent(e tui.Event) bool {
	if e.ID != "<MouseRelease>" {
		logger.Log("Handling event %v in launcher tab", e)
	}
	switch e.Type {
	case tui.MouseEvent:
		switch e.ID {
		case "<MouseLeft>":
			payload := e.Payload.(tui.Mouse)
			x, y := payload.X, payload.Y
			pt := image.Pt(x, y)
			if pt.In(lt.vehiclePicker.Inner) {
				picked := lt.vehiclePicker.ResolveClick(pt)
				if picked >= 0 {
					lt.vehiclePicker.ActiveTabIndex = picked
					logger.Log("Picked vehicle: %v", picked)
					// ToDo actual picking

					return true
				}
			} else if pt.In(lt.controls.Inner) {
				return lt.controls.HandleEvent(e)
			}

		}
	case ticker.TickEvent:

		_ = 0
	}

	return false
}

func (lt *LauncherTab) Clear() {
	lt.Border = false
	lt.Title = ""
	lt.vehiclePicker.TabNames = lt.vehiclePicker.TabNames[:0]
	lt.vehiclePicker.Title = ""
	lt.vehiclePicker.Border = false
	lt.Flex.Items = lt.Flex.Items[:0]
	tui.Render(lt)
}

var ltCache *LauncherTab

func rectDebug(w tui.Drawable) string {
	return fmt.Sprintf("%T.%p", w, w)
}

func namesFromVessels(vs []*spacecenter.Vessel) ([]string, error) {
	res := make([]string, len(vs))
	for i, v := range vs {
		name, err := v.Name()
		if err != nil {
			return []string{}, err
		}
		res[i] = name
	}
	return res, nil
}

// Tab container, error
func GetLauncherTab(ctx pTypes.ContextIface) (
	*LauncherTab, error) {
	var lt *LauncherTab
	sc := pContext.GetSpaceCenter(ctx)
	save := pContext.GetSave(ctx)
	logger.Log("in get launcher tab, SC is %v (%p)", sc, sc)
	if ltCache != nil {

		lt = ltCache

	} else {
		logger.Log("save: %v, cds: %v", save, save.CraftDirs())
		if len(save.CraftDirs()) < 1 {
			util.FlushAndPanic(fmt.Errorf("Save %v (%s: %v) has no craft directories", save, save.Name(), save.CraftDirs()))
		}
		launchStream, _ := sc.LaunchableVesselsStream(save.CraftDirs()[0])
		launcherFlex := widgets.NewFlex()
		launcherFlex.Title = "flex"
		launcherFlex.Direction = widgets.FlexColumn
		launcherFlex.Border = true

		p := widgets.NewParagraph()
		p.Text = "Foo"
		p.Title = "Bar"
		p.Border = true
		onPad, err := ksp.GetVehicleOnPad(sc)
		if err != nil {
			return nil, err
		}
		picker := widgets.NewTabPane()
		picker.Title = "Launchify me, Capn"
		//picker.TabPane.Border = false

		logger.Log("made picker")
		launcherFlex.AddItem(picker, 3, 0, true)

		controls := pWidgets.NewControls(ctx)
		if controls != nil {
			launcherFlex.AddItem(controls, 0, 85, false)
		}

		lt = &LauncherTab{
			Flex:          launcherFlex,
			vehiclePicker: picker,
			launchable:    launchStream,
			VehicleOnPad:  onPad,
			controls:      controls}
	}
	ltCache = lt

	// Wait until this stage runs out of liquid fuel.
	//for amount := <-amountStream.C; amount > 0.1 {}

	//amountStream.Close()

	veh := pContext.GetVehicle(ctx)

	padVehicle, err := ksp.GetVehicleOnPad(sc)
	if err != nil {
		return lt, err
	}
	vehicle, ok := veh.(*ksp.Vehicle)
	if ok {
		lt.LaunchVessel = vehicle
	} else {
		logger.Log("failed to convert %v to *ksp.Vehicle", veh)
	}
	lt.VehicleOnPad = padVehicle
	return lt, nil
}
