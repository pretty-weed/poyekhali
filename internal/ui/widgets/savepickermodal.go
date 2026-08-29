package widgets

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"

	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	"github.com/pretty-weed/poyekhali/config"
	pContext "github.com/pretty-weed/poyekhali/context"
	"github.com/pretty-weed/poyekhali/ksp"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

type SavePickerHandler func(selected string) error

type SavePickerModal struct {
	*widgets.Modal
	selected string
}

func (m SavePickerModal) HandleEvent(e *tui.Event) bool {
	switch e.Type {
	case tui.KeyboardEvent:
		switch e.ID {
		case "<Escape>":

		}
	}
	return false
}

// ToDo maybe allow overriding always prioritize current selection
func NewSavePickerModal(ctx pTypes.ContextIface, handler SavePickerHandler, priorities ...string) (*widgets.Modal, error) {
	toAdd := 0
	var err error
	save := ctx.Save()
	if save.Name() != "" {
		_, err := ksp.GetKSPSave("", save.Name())

		if err != nil {
			var multiE *ksp.MultipleInstallations
			if errors.As(err, &multiE) {
				modal := widgets.NewModal(fmt.Sprintf("%v", err))
				for _, dir := range multiE.Paths {
					modal.AddButton(dir, func() {
						handler(dir)
					})
				}
			}

			logger.Log("WARNING: could not find selected save %s", save.Name())
			return nil, fmt.Errorf("Could not find selected save: %s", save.Name())
		}

	} else {
		toAdd += 1
		priorities = append([]string{}, priorities...)
	}
	getPriority := func(val string) int {
		priority := slices.Index(priorities, val)
		if priority < 0 {
			priority = len(priorities)
		}
		return priority
	}

	pickButton := func(saves ...string) int {
		top := 0
		topVal := math.MaxInt
		for i, sn := range saves {
			p := getPriority(sn)
			if p < topVal {
				top = i
				topVal = p
			}
		}
		return top
	}
	saves, err := ksp.GetKSPSaves("")
	if err != nil {
		return nil, err
	}
	saveNames := make([]string, len(saves))
	buttons := make([]*widgets.Button, len(saves))
	i := 0
	for sn := range saves {
		saveNames = append(saveNames, sn)
		b := widgets.NewButton(sn)
		b.OnClick = func() {
			err := handler(sn)
			if err != nil {
				util.FlushAndPanic(err)
			}
		}
		buttons[i] = b
		i += 1
	}
	m := widgets.NewModal("Which save do you which to use?")
	m.Buttons = buttons
	m.ActiveButtonIndex = pickButton(saveNames...)
	return m, nil
}

type App struct {
	p     *widgets.Paragraph
	modal *widgets.Modal
}

func Show() {
	if err := tui.Init(); err != nil {
		util.FlushAndPanic(fmt.Errorf("failed to initialize gotui: %v", err))
	}
	defer tui.Close()
	conf, err := config.Load()
	if err != nil {
		util.FlushAndPanic(err)
	}
	var handler SavePickerHandler
	handler = func(selected string) error {
		conf.Save = selected
		err = conf.Dump()
		return err
	}
	app := NewApp(handler)
	app.Draw()

	uiEvents := tui.PollEvents()
	for {
		e := <-uiEvents
		if !app.HandleEvent(e) {
			return
		}
	}
}

func NewApp(handler SavePickerHandler) *App {
	p := widgets.NewParagraph()
	p.Title = "Select a Save"
	p.Text = "OMG Saves."
	ctx := pContext.NewContext()

	modal, err := NewSavePickerModal(ctx, handler)
	if err != nil {
		util.FlushAndPanic(err)
	}

	app := &App{
		p:     p,
		modal: modal,
	}
	termWidth, termHeight := tui.TerminalDimensions()
	app.resize(termWidth, termHeight)

	return app
}

func (a *App) resize(w, h int) {
	a.p.SetRect(0, 0, w, h)
	logger.Log("a modal is : %v", a.modal)
	//util.FlushAndPanic(fmt.Errorf("a modal is : %v [%T]", a.modal, a.modal))
	a.modal.CenterIn(0, 0, w, h, 50, 12)
}

func (a *App) Draw() {
	var items []tui.Drawable
	items = append(items, a.p, a.modal)
	tui.Render(items...)
}

func (a *App) HandleEvent(e tui.Event) bool {
	if e.Type == tui.ResizeEvent {
		payload := e.Payload.(tui.Resize)
		a.resize(payload.Width, payload.Height)
		a.Draw()
		return true
	}

	switch e.ID {
	case "q", "<C-c>", "<Escape>":
		return false
	case "<Enter>":
		a.handleEnter()
	case "<Tab>":
		a.cycleButton(1)
	case "<S-Tab>", "<Up>", "<Left>":
		a.cycleButton(-1)
	case "<Down>", "<Right>":
		a.cycleButton(1)
	case "<MouseLeft>":
		a.handleMouseLeft(e)
	case "<MouseRelease>":
		a.handleMouseRelease(e)
	}
	return true
}

func (a *App) handleEnter() {
	if a.modal.ActiveButtonIndex >= 0 && a.modal.ActiveButtonIndex < len(a.modal.Buttons) {
		btn := a.modal.Buttons[a.modal.ActiveButtonIndex]
		if btn.OnClick != nil {
			btn.OnClick()
		}
		a.Draw()
	}
}

func (a *App) cycleButton(dir int) {
	a.modal.ActiveButtonIndex += dir
	if a.modal.ActiveButtonIndex >= len(a.modal.Buttons) {
		a.modal.ActiveButtonIndex = 0
	} else if a.modal.ActiveButtonIndex < 0 {
		a.modal.ActiveButtonIndex = len(a.modal.Buttons) - 1
	}
	a.Draw()
}

func (a *App) handleMouseLeft(e tui.Event) {
	payload := e.Payload.(tui.Mouse)
	pt := image.Pt(payload.X, payload.Y)

	clicked := false
	for i, b := range a.modal.Buttons {
		if pt.In(b.GetRect()) {
			a.modal.ActiveButtonIndex = i
			clicked = true
			a.Draw()
			break
		}
	}

	if !clicked {
		if !pt.In(a.modal.GetRect()) {
			a.Draw()
		}
	}
}

func (a *App) handleMouseRelease(e tui.Event) {
	payload := e.Payload.(tui.Mouse)
	pt := image.Pt(payload.X, payload.Y)

	if a.modal.ActiveButtonIndex >= 0 && a.modal.ActiveButtonIndex < len(a.modal.Buttons) {
		activeBtn := a.modal.Buttons[a.modal.ActiveButtonIndex]
		if pt.In(activeBtn.GetRect()) {
			if activeBtn.OnClick != nil {
				activeBtn.OnClick()
			}
			a.Draw()
		}
	}
}
