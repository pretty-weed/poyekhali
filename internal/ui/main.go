package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"maps"

	"github.com/atburke/krpc-go/spacecenter"
	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	"github.com/pretty-weed/poyekhali/config"
	pContext "github.com/pretty-weed/poyekhali/context"
	"github.com/pretty-weed/poyekhali/ksp"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	pBody "github.com/pretty-weed/poyekhali/ui/body"
	"github.com/pretty-weed/poyekhali/ui/ticker"
	pWidgets "github.com/pretty-weed/poyekhali/ui/widgets"
	"github.com/pretty-weed/poyekhali/util"
)

type EventHandler *func(tui.Event) bool

type UI struct {
	*widgets.Flex
	StatusBar    *status
	TitleBar     *widgets.Paragraph
	StatusWidget *statusTextWidget
	Tabs         TabPane
	Body         *body
	App          *tui.Application
	// ToDo: Modal stuff
	modal         *widgets.Modal
	CurrentFocus  FocusZone
	ModalShown    bool
	updaters      map[SectionKeyMask]UpdaterFn
	modalCallback *ModalCallback // todo: slice with bool return for fallthrough
	Context       pTypes.ContextIface
}

func newUI(ctx pTypes.ContextIface) *UI {
	logger.Log("NewUI start ctx: %v", ctx)
	app := tui.NewApp()
	mainStatus := newStaticTextWidget("New Status, who dis?", "Status", 30, -1)

	defer func() {
		logger.Flush()
	}()
	gameRoot := ctx.GameRoot()
	if gameRoot == "" {
		util.FlushAndPanic(errors.New("GameRoot must be set before UI"))
	}
	saves, err := ksp.GetKSPSaves(gameRoot)
	logger.Log("Saves: %v", saves)

	if err != nil {
		util.FlushAndPanic(err)
	}

	conf, err := config.Load()
	if err != nil {
		util.FlushAndPanic(err)
	}
	var save *pTypes.KSPSave
	switch len(saves) {
	case 0:
		util.FlushAndPanic(fmt.Errorf("No saves found in ksp root %s", gameRoot))
	case 1:
		logger.Log("Found one save in saves: %v", saves)
		for _, s := range saves {
			logger.Log("Assigning save %v to save", s)
			save = &s
		}
	default:
		logger.Log("Found multiple saves in saves: %v", saves)
		if conf.Save != "" {
			logger.Log("Checking for expected save %s", conf.Save)
			s, ok := saves[conf.Save]
			if ok {
				logger.Log("Using Selected Save %v", s)
				// take the selected save
				save = &s
			} else {
				util.FlushAndPanic(
					fmt.Errorf("Could not get save named %s from saves (%v)", conf.Save, maps.Keys(saves)),
				)
			}

		} else {

			pickApp := tui.NewApp()
			picker, err := pWidgets.NewSavePickerModal(
				ctx, func(selected string) error {
					if selected == "" {
						return errors.New("No selection!")
					}
					conf.Save = selected
					s, ok := saves[selected]
					if !ok {
						util.FlushAndPanic(fmt.Errorf("Could not find save %s in %s", selected, saves))
					}
					save = &s
					app.SetRoot(nil, false)
					return nil

				})

			if err != nil {
				util.FlushAndPanic(err)
			}
			picker.SetRect(15, 15, 65, 65)
			pickApp.SetRoot(picker, true)
			err = pickApp.Run()
			if err != nil {
				panic(err)
			}
		}

	}

	if save == nil || save.Name() == "" {
		util.FlushAndPanic(fmt.Errorf("save %v is nil or has no name", save))
	} else {
		logger.Log("Using Save with valid name: %v", save)
		conf.Save = save.Name()
		err = conf.Dump()
		if err != nil {
			util.FlushAndPanic(fmt.Errorf("Error Dumping config: %w", err))
		}
		ctx = pContext.WithSave(ctx, *save)
	}

	rootFlex := widgets.NewFlex()
	rootFlex.Border = true
	rootFlex.BorderCollapse = true
	rootFlex.Direction = widgets.FlexColumn // Vertical layout
	ui := &UI{
		Flex:          rootFlex,
		StatusBar:     newStatus(mainStatus),
		TitleBar:      widgets.NewParagraph(),
		StatusWidget:  &mainStatus,
		Tabs:          NewTabPane(ctx),
		Body:          newBody(),
		App:           app,
		modal:         nil,
		ModalShown:    false,
		modalCallback: nil,
		updaters:      make(map[SectionKeyMask]UpdaterFn),
		Context:       ctx,
	}
	ui.Tabs.SetUI(ui)
	rootFlex.AddItem(ui.TitleBar, 3, 0, false) // Fixed 3 height
	rootFlex.AddItem(ui.Tabs, 5, 0, false)     // 100% remaining height
	rootFlex.AddItem(ui.Body, 0, 75, true)
	rootFlex.AddItem(ui.StatusBar, 3, 0, false)

	if ui.SpaceCenter() != nil && ui.Tabs.Vessels != nil {
		for i, v := range *ui.Tabs.Vessels {
			name, err := v.Name()
			if err != nil {
				util.FlushAndPanic(err)
			}
			rf, err := v.SurfaceReferenceFrame()
			if err != nil {
				logger.Log("Failed fetching surface ref frame for %s: %v", name, err)
				continue
			}
			logger.Log("veh: %s, %v %T", name, v, v)
			flight, err := v.Flight(rf)
			if err != nil {
				logger.Log("failed fetching game string for %s: %v", name, err)
				continue
			}

			pos, err := flight.SurfaceAltitude()

			logger.Log("init vehicle %d: %v (%v) %s) e: %v", i, &v, pos, name, err)
			ui.SetStatus("init vehicle %d: %v e: %v", i, v, err)
		}
	}

	ui.StatusBar.Create(ctx)

	ui.TitleBar.Text = "Let's Go"

	// Set root size to screen
	w, h := tui.TerminalDimensions()
	rootFlex.SetRect(0, 0, w, h)

	app.SetRoot(ui, true)
	return ui
}

func (ui UI) SpaceCenter() pTypes.SpaceCenterInterface {
	return ui.Context.SpaceCenter()
}

func (ui UI) FocusMap() map[FocusZone]tui.Widget {
	fm := make(map[FocusZone]tui.Widget)
	fm[FocusLauncherVehicleControls] = ui.Body
	fm[FocusLauncherVehicleSelector] = ui.Body
	fm[FocusMainBody] = ui.Body
	fm[FocusMainStatus] = ui.StatusBar
	fm[FocusMainTabs] = ui.Tabs
	fm[FocusModal] = ui.modal
	return fm
}

func (ui UI) FocusRevMap() map[tui.Widget]FocusZone {
	rm := make(map[tui.Widget]FocusZone)
	rm[ui.Body] = FocusMainBody
	rm[ui.Tabs] = FocusMainTabs
	rm[ui.StatusBar] = FocusMainStatus
	rm[ui.modal] = FocusModal
	return rm
}

func (ui UI) GetFocus(z FocusZone) tui.Widget {
	return ui.FocusMap()[z]
}

func (ui *UI) Run() error {
	ui.App.SetRoot(ui, true)
	return ui.App.Run()
}

func (ui *UI) ShowModal(modal *widgets.Modal, callback ...ModalCallback) error {
	if len(callback) > 1 {
		return fmt.Errorf("Too many callback parameters (%d) supplied to UI.ShowModal", len(callback))
	} else if len(callback) == 0 {
		return errors.New("Must set callback")
	}
	ui.App.SetRoot(modal, true)
	cb := callback[0]

	cbWrapped := func(button int) {
		cb(button)
	}
	ui.modalCallback = (*ModalCallback)(&cbWrapped)

	return nil
}

func (ui *UI) SetStatus(f string, vars ...interface{}) {
	ui.StatusWidget.Set(fmt.Sprintf(f, vars...))
}

func (ui *UI) SetSelectedSave(save pTypes.KSPSave) {
	ui.Context = pContext.WithSave(ui.Context, save)
}

func (ui *UI) ClearSelectedSave() {
	ui.SetSelectedSave(pTypes.KSPSave{})
}

func (ui UI) SelectedSave() string {
	return ui.Context.Save().Name()
}

func (ui *UI) AutoFixRefs(rawSlice interface{}) (interface{}, error) {
	switch slice := rawSlice.(type) {

	case []*spacecenter.Vessel:
		return ksp.FixRefSlice(slice, spacecenter.NewVessel, ui.Client()), nil

	case []*spacecenter.Part:
		return ksp.FixRefSlice(slice, spacecenter.NewPart, ui.Client()), nil

	case []*spacecenter.CelestialBody:
		return ksp.FixRefSlice(slice, spacecenter.NewCelestialBody, ui.Client()), nil

	// Add any other types you need here (e.g., Node, DockingPort, etc.)
	default:
		return nil, fmt.Errorf("unsupported KRPC slice type: %T", rawSlice)
	}
}

func (u *UI) activateTab() (tui.Widget, error) {
	sc := u.Context.SpaceCenter()
	logger.Log("in activateTab: %d, sc: %v [%T:%p]", u.Tabs.ActiveTabIndex, sc, sc, sc)
	if sc == nil {
		return nil, fmt.Errorf("Spacecenter must be set")
	}
	if u.Tabs.ActiveTabIndex == 0 {
		// Start looking for KSP with the built in search. If multiple
		// installs are found will need to pick
		lTab, err := pBody.GetLauncherTab(u.Context)
		if err != nil {
			return lTab, err
		}
		//p := fmt.Sprintf("%v (%T)", lTab.Flex, lTab.Flex)
		u.Body.Set(lTab)
		return lTab, nil

	} else {
		v := (*u.Tabs.Vessels)[u.Tabs.ActiveTabIndex-1]
		ctx := u.Context.(context.Context)
		u.Context = pContext.WithVehicle(
			pContext.WithVessel(ctx, v),
			ksp.NewVehicle(ksp.NewVehicleArgs{Vessel: v}),
		)
		cTab := pBody.NewCraftTab(u.Context)
		u.Body.Set(cTab)
		return cTab, nil
	}
}

func Ui(ctx pContext.Context) {
	defer func() {
		logger.Flush()
	}()
	ui := newUI(ctx)

	//	tui.Clear()
	//	activateTab()

	ui.activateTab()
	saveModal, err := pWidgets.NewSavePickerModal(ui.Context, func(s string) error {
		save, err := ksp.GetKSPSave("", s)
		if err != nil {
			return err
		}
		ui.SetSelectedSave(save)
		return nil
	})
	if err != nil {
		// ToDo: handle better
		util.FlushAndPanic(err)
	}
	ui.ShowModal(saveModal)
	if err := ui.Run(); err != nil {
		logger.Log("App run failed: %v", err)
	}
}

func (u UI) Client() pTypes.ClientInterface {
	return u.SpaceCenter().Client()
}

func (u UI) Update() {
	//if u.modal != nil {

	logger.Log("updating UI (%dx%d)", u.Flex.Dx(), u.Flex.Dy())
	if u.Context.SpaceCenter() == nil {
		util.FlushAndPanic(fmt.Errorf("ui context %v SpaceCenter is nil", u.Context))
	}
	u.Tabs.Update(u.Context)
	u.StatusBar.Update(u.Context)

}

func (ui UI) Draw(buf *tui.Buffer) {
	// Always render the background dashboard view first
	if ui.Flex == nil {
		util.FlushAndPanic(fmt.Errorf("No ui flex set"))
	} else if buf == nil {
		util.FlushAndPanic(fmt.Errorf("buf is nil"))
	}
	ui.Flex.Draw(buf)
	// Overlay the modal layout on top if toggled open
	if ui.ModalShown && ui.modal != nil {
		ui.modal.Draw(buf)
	}

}

func (u *UI) HandleEvent(e tui.Event) bool {
	if e.ID != "<MouseRelease>" {
		logger.Log("Focused: %v - Handling UI event: %v", u.CurrentFocus, e)
	}

	switch e.Type {
	case tui.KeyboardEvent:
		switch e.ID {
		case "q", "<C-c>":
			u.App.Stop()
			logger.Flush()
			return true
		case "[":
			u.Tabs.FocusLeft()
			u.activateTab()
			return true
		case "]":
			u.Tabs.FocusRight()
			u.activateTab()

			return true
		}
	case tui.MouseEvent:
		switch e.ID {
		case "<MouseLeft>", "<MouseRight>", "<MouseWheelDown>":
			payload := e.Payload.(tui.Mouse)
			pt := image.Pt(payload.X, payload.Y)
			focusMap := u.FocusRevMap()
			for _, guest := range u.Flex.Items {
				if pt.In(guest.Widget.GetRect()) {
					w, ok := guest.Widget.(tui.Widget)

					if e.ID != "<MouseRelease>" && u.CurrentFocus.Int()&focusMap[w].Int() == 0 {
						logger.Log("Setting current focus")
						u.CurrentFocus = focusMap[w]
					}
					eh, ok := guest.Widget.(tui.EventHandler)
					if ok {
						return eh.HandleEvent(e)
					}
				}
			}
		}
	case ticker.TickEvent:
		u.Update()
	}
	for _, item := range u.Flex.Items {
		w := item.Widget.(tui.Widget)
		if w.HandleEvent(e) {
			return true
		}
	}
	if e.ID != "<MouseRelease>" {
		logger.Log("Unhandled body event: %v", e)
	}
	//update()
	return true

}

type Picker struct {
	*widgets.TabPane
}

func (u *UI) UpdateGuests() error {
	for _, guestUpdater := range u.updaters {

		if err := guestUpdater(u.Context); err != nil {
			return err
		}
	}
	return nil
}
