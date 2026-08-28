// Largely copied from metaspartan/gotui/widgets/gauge.go
// Essentially this is a two-part vertical gauge
package widgets

import (
	"fmt"
	"image"

	"github.com/atburke/krpc-go/spacecenter"
	tui "github.com/metaspartan/gotui/v5"
	//logger "github.com/pretty-weed/poyekhali/log"
)

type BarDirection int
type ThrottleStyleUpdater func(ts ThrottleStyle, sc *spacecenter.SpaceCenter) error

const (
	HorizontalBar BarDirection = iota
	VerticalBar
)

type ThrottleStyle struct {
	GaugeGradient    tui.Gradient
	GaugeColor       tui.Color
	TargetGradient   tui.Gradient
	TargetColor      tui.Color
	LabelStyle       tui.Style
	GaugeLabelStyle  tui.Style
	TargetLabelStyle tui.Style
	Orientation      BarDirection
	BarLabelDir      BarDirection
	BarPadding       int
	updater          ThrottleStyleUpdater
}

// Todo: Figure out themes
func NewThrottleStyle() *ThrottleStyle {
	return &ThrottleStyle{
		GaugeColor:       tui.Theme.Gauge.Bar,
		TargetColor:      tui.ColorDarkRed,
		LabelStyle:       tui.Theme.Gauge.Label,
		GaugeLabelStyle:  tui.NewStyle(tui.ColorBlack),
		TargetLabelStyle: tui.NewStyle(tui.ColorBlack),
		Orientation:      HorizontalBar,
		BarLabelDir:      HorizontalBar,
		BarPadding:       1,
	}
}

func (ts *ThrottleStyle) SetUpdater(u ThrottleStyleUpdater) ThrottleStyleUpdater {
	prev := ts.updater
	ts.updater = u
	return prev
}

// todo over 100% redline
// TODO perhaps buttons

type Throttle struct {
	*tui.Block
	ThrottleStyle
	Percent     int
	Target      int
	Label       string
	TargetLabel string
}

// NewThrottle returns a new Throttle.
func NewThrottle() *Throttle {
	return &Throttle{
		Block:         tui.NewBlock(),
		ThrottleStyle: *NewThrottleStyle(),
	}
}

func (t *Throttle) UpdateColors() error {
	return nil
}

// Draw draws the Throttle
func (t *Throttle) Draw(buf *tui.Buffer) {
	t.Block.Draw(buf)

	label := t.Label
	if label == "" {
		label = fmt.Sprintf("%d%%", t.Percent)
	}

	targetLabel := t.TargetLabel
	if targetLabel == "" {
		targetLabel = fmt.Sprintf("%d%%", t.Target)
	}

	width := t.Block.Inner.Dx()
	height := t.Block.Inner.Dx()
	throttleMin := t.Block.Inner.Min
	targetMax := t.Block.Inner.Max
	switch t.BarLabelDir {
	case HorizontalBar:
		width = t.Block.Inner.Dx()
		height = (t.Block.Inner.Dy() - t.BarPadding) / 2
	case VerticalBar:
		width = (t.Block.Inner.Dx() - t.BarPadding) / 2
	default:
		t.BarLabelDir = HorizontalBar
		width = t.Block.Inner.Dx()
		height = (t.Block.Inner.Dy() - t.BarPadding) / 2
	}

	size := image.Point{width, height}
	r1 := image.Rectangle{throttleMin, throttleMin.Add(size)}
	r2 := image.Rectangle{targetMax.Sub(size), throttleMin.Add(size)}
	t.drawBar(buf, r1, t.GaugeGradient, t.GaugeColor)
	t.drawLabel(buf, label, r1, t.GaugeGradient, t.GaugeColor, t.GaugeLabelStyle)

	t.drawBar(buf, r2, t.TargetGradient, t.TargetColor)
	t.drawLabel(buf, targetLabel, r2, t.TargetGradient, t.TargetColor, t.TargetLabelStyle)
}

func (t *Throttle) drawBar(buf *tui.Buffer, rect image.Rectangle, gradient tui.Gradient, color tui.Color) {
	if gradient.Enabled {
		var gradientColors []tui.Color
		if gradient.Direction == 1 {
			gradientColors = tui.GenerateGradient(gradient.Start, gradient.End, rect.Dy())
		} else if rect.Dx() > 0 {
			gradientColors = tui.GenerateGradient(gradient.Start, gradient.End, rect.Dx())
		}

		for i := range rect.Dx() {
			for y := rect.Min.Y; y < t.Max.Y; y++ {
				color := tui.ColorClear
				if gradient.Direction == 1 {
					relativeY := y - rect.Min.Y
					if relativeY < len(gradientColors) {
						color = gradientColors[relativeY]
					}
				} else {
					if i < len(gradientColors) {
						color = gradientColors[i]
					}
				}
				buf.SetCell(
					tui.NewCell(' ', tui.NewStyle(tui.ColorClear, color)),
					image.Pt(rect.Min.X+i, y),
				)
			}
		}
	} else {
		buf.Fill(
			tui.NewCell(' ', tui.NewStyle(tui.ColorClear, color)),
			image.Rect(rect.Min.X, rect.Min.Y, rect.Min.X, rect.Max.Y),
		)
	}
}

func (t *Throttle) drawLabel(buf *tui.Buffer, label string, rect image.Rectangle, gradient tui.Gradient, color tui.Color, style tui.Style) {
	labelXCoordinate := rect.Min.X + (rect.Dx() / 2) - int(float64(len(label))/2)
	labelYCoordinate := rect.Min.Y + ((rect.Dy() - 1) / 2)

	if labelYCoordinate >= rect.Max.Y || labelXCoordinate >= rect.Max.X {
		return
	}

	var gradientColors []tui.Color
	if gradient.Enabled {
		if gradient.Direction == 1 {
			gradientColors = tui.GenerateGradient(gradient.Start, gradient.End, t.Block.Inner.Dy())
		} else {
			gradientColors = tui.GenerateGradient(gradient.Start, gradient.End, rect.Dx())
		}
	}

	for i, char := range label {

		barX := labelXCoordinate + i - t.Block.Inner.Min.X

		if barX >= 0 && barX < rect.Dx() {
			if gradient.Enabled {
				if gradient.Direction == 1 {
					relativeY := labelYCoordinate - t.Block.Inner.Min.Y
					if relativeY >= 0 && relativeY < len(gradientColors) {
						style = tui.NewStyle(tui.ColorWhite, gradientColors[relativeY])
					}
				} else if barX < len(gradientColors) {
					style = tui.NewStyle(tui.ColorWhite, gradientColors[barX])
				}
			} else {
				// Use BarLabelStyle foreground with bar color as background
				// to avoid terminal rendering quirks with ColorClear/Default
				style = tui.NewStyle(style.Fg, color)
			}
		}
		buf.SetCell(tui.NewCell(char, style), image.Pt(labelXCoordinate+i, labelYCoordinate))
	}
}
