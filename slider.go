package liquidglass

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/Glassous/mygo-liquid-glass/motion"
)

// SliderOptions configures Slider. The zero value is an enabled 240 DIP
// slider from 0 to 1 with the theme's accent and no step.
type SliderOptions struct {
	// Min and Max bound the value. A Max not greater than Min selects the
	// 0..1 range.
	Min float64
	Max float64
	// Step is the increment of the arrows and Page Up and Page Down; zero
	// moves by a hundredth of the range and keeps the value continuous.
	Step float64
	// Label names the slider for assistive technology.
	Label string
	// Width is the slider's width in DIPs; zero is 240.
	Width float32
	// Disabled disables the slider.
	Disabled bool
	// Accent colors the active track; transparent uses the theme accent.
	Accent ui.Color
	// TrackColor colors the inactive track; transparent uses the reference
	// gray for the theme's lightness.
	TrackColor ui.Color
	// Effects replaces the thumb's default effects.
	Effects *Effects
}

type sliderPosKey struct{}
type sliderPressKey struct{}

// Slider builds a Liquid Glass slider over *value, as the reference
// LiquidSlider: a thin track under a capsule thumb that is white at rest
// and becomes a lens with a chromatic rim while pressed.
//
// A click on the track moves the thumb there, dragging moves it, and the
// arrows, Page Up, Page Down, Home and End move it while it has the
// focus. Right to left mirrors the track and its keys.
//
//	liquidglass.Slider(c, &app.volume, liquidglass.SliderOptions{
//		Label: "Volume", Min: 0, Max: 100, Step: 1,
//	})
func Slider(c *ui.Context, value *float64, opts ...SliderOptions) ui.Element {
	if len(opts) > 1 {
		panic("liquidglass: Slider takes at most one SliderOptions")
	}
	if value == nil {
		panic("liquidglass: Slider requires a non-nil *float64")
	}
	var o SliderOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	lo, hi := o.Min, o.Max
	if !(hi > lo) || math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		lo, hi = 0, 1
	}
	step := o.Step
	if math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 {
		step = 0
	}
	*value = clampF64(*value, lo, hi)
	width := o.Width
	if width <= 0 {
		width = 240
	}

	const (
		rowHeight = 48
		trackH    = 6
		thumbW    = 40
		thumbH    = 24
		pad       = 8
	)
	th := c.Theme()
	accent := o.Accent
	if accent.A == 0 {
		accent = th.Accent
	}
	off := o.TrackColor
	if off.A == 0 {
		if th.Dark {
			off = ui.RGBA(120, 120, 128, 0.36)
		} else {
			off = ui.RGBA(120, 120, 120, 0.2)
		}
	}
	if o.Disabled {
		accent = th.TextMuted
	}
	reduce := c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft

	el := ui.Box(c).
		Height(rowHeight).
		Width(width).
		Role(ui.RoleSlider).
		Label(o.Label).
		Range(lo, hi, *value).
		Step(step).
		Focusable().
		FocusRing(false)
	if o.Disabled {
		el.Disabled(true)
	}

	bounds := el.Bounds()
	trackW := bounds.W - 2*pad
	if trackW <= 0 {
		trackW = width - 2*pad
	}
	if !o.Disabled {
		if dx, _, ok := el.Dragged(); ok && dx != 0 {
			delta := float64(dx/trackW) * (hi - lo)
			if rtl {
				delta = -delta
			}
			*value = snapToStep(*value+delta, lo, hi, step)
		}
		if el.Clicked() {
			if x, _, over := el.PointerPosition(); over {
				f := clampF32((x-pad)/trackW, 0, 1)
				if rtl {
					f = 1 - f
				}
				*value = snapToStep(lo+float64(f)*(hi-lo), lo, hi, step)
			}
		}
		keyStep := step
		if keyStep <= 0 {
			keyStep = (hi - lo) / 100
		}
		page := max(keyStep, (hi-lo)/10)
		back, forth := ui.KeyLeft, ui.KeyRight
		if rtl {
			back, forth = forth, back
		}
		switch {
		case el.Shortcut(0, back), el.Shortcut(0, ui.KeyDown):
			*value = snapToStep(*value-keyStep, lo, hi, step)
		case el.Shortcut(0, forth), el.Shortcut(0, ui.KeyUp):
			*value = snapToStep(*value+keyStep, lo, hi, step)
		case el.Shortcut(0, ui.KeyPageDown):
			*value = snapToStep(*value-page, lo, hi, step)
		case el.Shortcut(0, ui.KeyPageUp):
			*value = snapToStep(*value+page, lo, hi, step)
		case el.Shortcut(0, ui.KeyHome):
			*value = lo
		case el.Shortcut(0, ui.KeyEnd):
			*value = hi
		}
	}
	fraction := float32((*value - lo) / (hi - lo))
	if rtl {
		fraction = 1 - fraction
	}

	pressTarget := float32(0)
	if !o.Disabled && el.Pressed() {
		pressTarget = 1
	}
	press := el.AnimateTo(sliderPressKey{}, pressTarget, motion.Resolve(motion.Press(), reduce))
	pos := el.AnimateTo(sliderPosKey{}, fraction, motion.Resolve(motion.Move(), reduce))
	el.Range(lo, hi, *value)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		x0 := r.X + pad
		x1 := r.X + r.W - pad
		cy := r.Y + r.H/2
		p.Fill(ui.Rect{X: x0, Y: cy - trackH/2, W: x1 - x0, H: trackH}, off, trackH/2)
		w := (x1 - x0) * clampF32(pos, 0, 1)
		if w > 0 {
			p.Fill(ui.Rect{X: x0, Y: cy - trackH/2, W: w, H: trackH}, accent, trackH/2)
		}
	})

	inner := DefaultInnerShadow()
	inner.Radius = 4 * press
	inner.OffsetY = 4 * press
	inner.Alpha = press
	highlight := AmbientHighlight()
	highlight.Width /= 1.5
	highlight.Blur /= 1.5
	highlight.Alpha = press
	effects := Effects{
		Blur:  8 * (1 - press),
		Lens:  Lens{Height: 10 * press, Amount: 14 * press, ChromaticAberration: true},
		Color: VibrancyColorMatrix(),
	}
	if o.Effects != nil {
		effects = *o.Effects
	}

	center := float32(pad) + trackW*clampF32(pos, 0, 1)
	el.Children(func() {
		ui.Box(c).
			Absolute().
			Left(0).
			Top((rowHeight-thumbH)/2).
			Size(thumbW, thumbH).
			Translate(center-thumbW/2, 0).
			Radius(thumbH / 2).
			Material(Glass{
				Shape:        CapsuleShape(),
				Effects:      effects,
				Highlight:    &highlight,
				Shadow:       &Shadow{Radius: 4, Color: ui.RGBA(0, 0, 0, 13), Alpha: 1},
				InnerShadow:  &inner,
				Surface:      ui.RGB(255, 255, 255).Alpha(1 - press),
				ReduceMotion: reduce,
			})
	})
	return el
}

func clampF64(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	return min(max(v, lo), hi)
}

// snapToStep clamps v to lo..hi, and to the nearest multiple of step from
// lo when step is positive.
func snapToStep(v, lo, hi, step float64) float64 {
	v = clampF64(v, lo, hi)
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		return v
	}
	return clampF64(lo+math.Round((v-lo)/step)*step, lo, hi)
}
