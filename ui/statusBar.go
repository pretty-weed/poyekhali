package ui

import (
	"fmt"
	"strings"

	ui "github.com/metaspartan/gotui/v5"
	"github.com/metaspartan/gotui/v5/widgets"
	pTypes "github.com/pretty-weed/poyekhali/types"
)

type statusWidget interface {
	content(ctx pTypes.ContextIface) string
	Update(ctx pTypes.ContextIface) error
	getTitle() string
	getAlign() int
	minWidth() int
}

type statusWidgetBase struct {
	*widgets.Paragraph
	align int
	minW  int
	maxW  int
}

func (w statusWidgetBase) getTitle() string { return w.Title }
func (w statusWidgetBase) getAlign() int    { return w.align }
func (w statusWidgetBase) minWidth() int    { return w.minW }

type statusTextWidget struct {
	string
	statusWidgetBase
}

func (t *statusTextWidget) Set(s string) {
	t.string = s
}

func (t statusTextWidget) content(ctx pTypes.ContextIface) string {
	var fmtStr string
	content := t.string
	switch {
	case t.align < 0:
		fmtStr = "%-*s"
	case t.align > 0:
		fmtStr = "%*s"
	default:
		//center
		fmtStr = "%*s"
		if len(content) < t.minW {
			content = strings.Repeat(" ", (t.minW-len(content))/2) + content
		}
	}

	return fmt.Sprintf(fmtStr, t.minW, content)
}

func (t statusTextWidget) Update(ctx pTypes.ContextIface) error {
	t.Paragraph.Text = t.content(ctx)
	return nil
}

// if width is negative, it is the padding added to length of the text
// align: < 0: left; == 0: center; > 0: right
func newStaticTextWidget(text, title string, width int, align int) statusTextWidget {

	pp := widgets.NewParagraph()
	pp.Title = title
	pp.Text = text
	return statusTextWidget{
		text, statusWidgetBase{pp, align, width, width},
	}
}

type status struct {
	*widgets.Flex
	widgets []statusWidget
}

func (s *status) clear() {
	s.Items = s.Items[:0]
	//ui.Render(s.Flex)
}

func (s status) Update(ctx pTypes.ContextIface) error {
	for _, w := range s.widgets {
		err := w.Update(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s status) Create(ctx pTypes.ContextIface) {
	//ws := make([]string, len(s.widgets))

	s.clear()
	for i, w := range s.widgets {

		wp := widgets.NewParagraph()
		if i > 0 {
			wp.BorderLeft = false
		}
		if i < len(s.widgets)-1 {
			wp.BorderRight = false
		}
		wp.Text = w.content(ctx)
		wp.Title = w.getTitle()
		wp.TitleAlignment = ui.AlignLeft
		wp.BorderCollapse = true
		s.AddItem(wp, 0, w.minWidth(), false)
		if i < len(s.widgets)-1 {
			dp := widgets.NewParagraph()
			dp.BorderCollapse = true
			s.AddItem(dp, 1, 0, false)

		}
	}
}

func newStatus(w ...statusWidget) *status {

	f := widgets.NewFlex()
	f.Direction = widgets.FlexRow
	f.BorderCollapse = true
	s := status{
		f, w,
	}

	s.Border = false
	s.PaddingTop = -1
	s.PaddingBottom = -1

	return &s
}
