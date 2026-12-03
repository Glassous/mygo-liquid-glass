package liquidglass

import (
	"github.com/egoist/mygo/ui"
)

// IconDraw paints an icon inside r with ink, as any function of this
// shape does.
type IconDraw func(p *ui.Painter, r ui.Rect, ink ui.Color)

// ButtonOptions configures Button. The zero value is an enabled, 48 DIP
// capsule of default glass with the label as its content.
type ButtonOptions struct {
	// Label names the button for assistive technology when the visible
	// label is empty.
	Label string
	// LeadingIcon draws before the label.
	LeadingIcon IconDraw
	// TrailingIcon draws after the label.
	TrailingIcon IconDraw
	// TextColor colors the content; transparent uses the theme's text.
	TextColor ui.Color
	// Tint colors the glass, composited by its alpha.
	Tint ui.Color
	// Surface paints a container color over the glass, as the reference
	// LiquidButton's surfaceColor does.
	Surface ui.Color
	// Clear leaves the glass without the faint default surface, so only
	// the backdrop, tint and rim show.
	Clear bool
	// Effects replaces DefaultEffects.
	Effects *Effects
	// Highlight replaces DefaultHighlight; a pointer to the zero value
	// draws none.
	Highlight *Highlight
	// Shadow replaces DefaultShadow; nil draws none.
	Shadow *Shadow
	// InnerShadow draws an inner shadow; nil draws none.
	InnerShadow *InnerShadow
	// Disabled disables the button.
	Disabled bool
}

// Button builds a Liquid Glass button over the window's backdrop: a 48
// DIP capsule that lights under the pointer and bends the content behind
// it, with the label centered.
//
//	open := liquidglass.Button(c, "Open")
//	if open.Clicked() {
//		app.open()
//	}
//
// Clicked reports pointer clicks and Enter or Space while the button has
// the focus. The label is an accessible button.
func Button(c *ui.Context, label string, opts ...ButtonOptions) ui.Element {
	if len(opts) > 1 {
		panic("liquidglass: Button takes at most one ButtonOptions")
	}
	var o ButtonOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	th := c.Theme()
	ink := o.TextColor
	if ink.A == 0 {
		ink = th.Text
	}
	effects := DefaultEffects()
	if o.Effects != nil {
		effects = *o.Effects
	}
	highlight := DefaultHighlight()
	if o.Highlight != nil {
		highlight = *o.Highlight
	}
	shadow := DefaultShadow()
	shadow.Radius = 12
	shadow.OffsetY = 4
	shadow.Color = ui.RGBA(0, 0, 0, 30)
	if o.Shadow != nil {
		shadow = *o.Shadow
	}
	surface := o.Surface
	if !o.Clear && surface.A == 0 && o.Tint.A == 0 {
		// A faint container keeps the label readable over any backdrop, as
		// a frosted button does.
		surface = th.Surface.Alpha(0.5)
	}
	if o.Disabled {
		ink = th.TextMuted
	}

	el := ui.ButtonBase(c).
		DimDisabled(false).
		FocusRing(false).
		Height(48).
		PaddingX(16).
		Gap(8).
		Radius(24).
		Label(o.Label)
	if o.Disabled {
		el.Disabled(true)
	}
	el.Material(Glass{
		Shape:        CapsuleShape(),
		Effects:      effects,
		Highlight:    &highlight,
		Shadow:       &shadow,
		InnerShadow:  o.InnerShadow,
		Tint:         o.Tint,
		Surface:      surface,
		Interactive:  true,
		ReduceMotion: c.Preferences().ReduceMotion,
	})
	el.Children(func() {
		if o.LeadingIcon != nil {
			ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) {
				o.LeadingIcon(p, r, ink)
			})
		}
		if label != "" {
			ui.Text(c, label).FontSize(15).Bold().TextColor(ink).NoWrap()
		}
		if o.TrailingIcon != nil {
			ui.Box(c).Size(18, 18).Draw(func(p *ui.Painter, r ui.Rect) {
				o.TrailingIcon(p, r, ink)
			})
		}
	})
	return el
}
