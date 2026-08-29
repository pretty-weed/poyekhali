package ui

import (
	"errors"
	"image"

	"github.com/atburke/krpc-go/spacecenter"
	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	"github.com/pretty-weed/poyekhali/ksp"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

type TabPane struct {
	*widgets.TabPane
	Vessels *[]*spacecenter.Vessel
	ui      *UI
}

func (tp *TabPane) SetUI(ui *UI) error {
	if tp.ui != nil {
		return errors.New("TabPane already has a UI")
	}
	tp.ui = ui
	return nil
}

func (tp TabPane) HandleEvent(e tui.Event) bool {
	if tp.ui == nil {
		util.FlushAndPanic(errors.New("cannot handle events in main tab pane without first setting UI with SetUI()"))
	}
	switch e.ID {
	case "[":
		tp.FocusLeft()
		tp.ui.activateTab()
		return true
	case "]":
		tp.FocusRight()
		tp.ui.activateTab()

		return true
	case "<MouseLeft>":
		payload := e.Payload.(tui.Mouse)
		x, y := payload.X, payload.Y
		idx := tp.ResolveClick(image.Pt(x, y))
		if idx != -1 {
			tp.ui.SetStatus("Tab idx: %d", idx)
			tp.ActiveTabIndex = idx
			tp.ui.activateTab()
		} else {
			tp.ui.SetStatus("Not on tab: %d, %d", x, y)
		}
		return true

	}
	return false
}

func NewTabPane(ctx pTypes.ContextIface) TabPane {
	tabPane := widgets.NewTabPane("Launcher")
	tp := TabPane{
		TabPane: tabPane,
	}
	tp.ActiveTabIndex = 0
	tp.Update(ctx)
	if tp.Vessels != nil {
		logger.Log("end init: %v", *tp.Vessels)
	} else {
		logger.Log("end init: %v", tp.Vessels)
	}
	return tp
}

func (tp *TabPane) getMainTabNames(ctx pTypes.ContextIface) []string {
	tabs := []string{"Launcher"}
	vessels := make([]*spacecenter.Vessel, 0)
	var err error
	sc := ctx.SpaceCenter()
	err = sc.Validate()
	if err != nil {
		logger.Log("Error Validating Space Center: %v", err)
		return tabs
	}
	if sc != nil {
		logger.Log("SpaceCenter: %v", sc)
		vessels, err = sc.Vessels()
		if err != nil {
			util.FlushAndPanic(err)
		}
		vessels = ksp.FixRefSlice(vessels, spacecenter.NewVessel, sc.Client())
		tp.Vessels = &vessels
	}
	for _, v := range vessels {
		name, err := v.Name()
		if err != nil {
			util.FlushAndPanic(err)
		}
		tabs = append(tabs, name)
	}

	return tabs
}

func (t *TabPane) Update(ctx pTypes.ContextIface) {
	tabNames := t.getMainTabNames(ctx)
	t.TabNames = tabNames
}
