package ui

import (
	tui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
)

type body struct {
	*tui.Block
	current pTypes.BodyWidget
}

type DemoScreen struct {
	*widgets.Paragraph
}

func (ds *DemoScreen) Clear() {
	if ds.Paragraph != nil {
		ds.Paragraph.Text = ""
		ds.Border = false
		ds.Title = ""
		tui.Render(ds)
		ds.Paragraph = nil
	}
}

func newBody() *body {
	ds := DemoScreen{widgets.NewParagraph()}
	tp := ds.Paragraph
	tp.Text = "Wilkum"
	tp.Title = "new begin"

	b := body{
		Block:   tui.NewBlock(),
		current: &ds,
		//Update:  func(_ *spacecenter.SpaceCenter) error { return nil },
	}
	logger.Log("newBody: %v, %v", b, &b)
	return &b
}

func (b *body) Set(w pTypes.BodyWidget) {
	b.current = w
}

func (b *body) SetRect(x1, y1, x2, y2 int) {
	b.Block.SetRect(x1, y1, x2, y2)
	if b.current != nil {
		inner := b.Block.Inner.Bounds()
		b.current.SetRect(inner.Min.X, inner.Min.Y, inner.Max.X, inner.Max.Y)
	}
}

func (b *body) Draw(buf *tui.Buffer) {

	b.Block.Draw(buf)

	if b.current != nil {
		b.current.Draw(buf)
	}
}

func (b body) HandleEvent(e tui.Event) bool {
	if e.ID != "<MouseRelease>" {
		logger.Log("Handling event %v in body", e)
	}
	if b.current != nil {
		return b.current.HandleEvent(e)
	}
	return false
}
