package liquidglass

import (
	"github.com/egoist/mygo/ui"

	"github.com/Glassous/mygo-liquid-glass/motion"
)

// ToggleOptions configures Toggle. The zero value is an enabled 64x28
// track with the theme's accent.
type ToggleOptions struct {
	// Label names the switch for assistive technology.
	Label string
	// Disabled disables the switch.
	Disabled bool
	// Accent colors the track when on; transparent uses the theme accent.
	Accent ui.Color
	// TrackColor colors the track when off; transparent uses the
	// reference gray for the theme's lightness.
	TrackColor ui.Color
}

type toggleKey struct{}
type toggleProgressKey struct{}
type togglePressKey struct{}

type toggleState struct {
	fraction float32
	dragging bool
}

// Toggle builds a Liquid Glass switch over *on, as the reference
// LiquidToggle: a capsule track that tints toward the accent, and a
// capsule thumb that is white at rest and turns into a lens with a
// chromatic rim while pressed, following the pointer.
//
// A click, or Space while the switch has the focus, turns *on over.
// Dragging the thumb horizontally and letting go past halfway does too.
//
//	liquidglass.Toggle(c, &app.wifi, liquidglass.ToggleOptions{Label: "Wi-Fi"})
func Toggle(c *ui.Context, on *bool, opts ...ToggleOptions) ui.Element {
	if len(opts) > 1 {
		panic("liquidglass: Toggle takes at most one ToggleOptions")
	}
	if on == nil {
		panic("liquidglass: Toggle requires a non-nil *bool")
	}
	var o ToggleOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	const (
		trackWidth  = 64
		trackHeight = 28
		thumbWidth  = 40
		thumbHeight = 24
		pad         = 2
	)
	travel := float32(trackWidth - 2*pad - thumbWidth)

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
	reduce := c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft

	el := ui.Box(c).
		Size(trackWidth, trackHeight).
		Role(ui.RoleSwitch).
		Label(o.Label).
		Focusable().
		FocusRing(false)
	if o.Disabled {
		el.Disabled(true)
	}

	st := ui.Local(el, toggleKey{}, func() toggleState {
		return toggleState{fraction: boolFloat(*on)}
	})
	if !o.Disabled {
		if el.Clicked() {
			*on = !*on
		}
		if dx, _, ok := el.Dragged(); ok && dx != 0 {
			st.dragging = true
			st.fraction = clampF32(st.fraction+dx/travel, 0, 1)
		}
		if st.dragging && !el.Pressed() {
			*on = st.fraction >= 0.5
			st.dragging = false
		}
	}
	target := boolFloat(*on)
	if st.dragging {
		target = st.fraction
	}
	progress := el.AnimateTo(toggleProgressKey{}, target, motion.Resolve(motion.Move(), reduce))
	if !st.dragging {
		st.fraction = progress
	}
	pressTarget := float32(0)
	if !o.Disabled && el.Pressed() {
		pressTarget = 1
	}
	press := el.AnimateTo(togglePressKey{}, pressTarget, motion.Resolve(motion.Press(), reduce))
	el.Checked(*on)

	p := clampF32(progress, 0, 1)
	track := off.Mix(accent, p)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		p.Fill(r, track, r.H/2)
	})

	x := float32(pad) + travel*p
	if rtl {
		x = float32(pad) + travel*(1-p)
	}
	inner := DefaultInnerShadow()
	inner.Radius = 4 * press
	inner.OffsetY = 4 * press
	inner.Alpha = press
	highlight := AmbientHighlight()
	highlight.Width /= 1.5
	highlight.Blur /= 1.5
	highlight.Alpha = press

	el.Children(func() {
		ui.Box(c).
			Absolute().
			Left(float32(pad)).
			Top(float32(pad)).
			Size(thumbWidth, thumbHeight).
			Translate(x-float32(pad), 0).
			Radius(thumbHeight / 2).
			Material(Glass{
				Shape: CapsuleShape(),
				Effects: Effects{
					Blur:  8 * (1 - press),
					Lens:  Lens{Height: 5 * press, Amount: 10 * press, ChromaticAberration: true},
					Color: VibrancyColorMatrix(),
				},
				Highlight:    &highlight,
				Shadow:       &Shadow{Radius: 4, Color: ui.RGBA(0, 0, 0, 13), Alpha: 1},
				InnerShadow:  &inner,
				Surface:      ui.RGB(255, 255, 255).Alpha(1 - press),
				ReduceMotion: reduce,
			})
	})
	return el
}
