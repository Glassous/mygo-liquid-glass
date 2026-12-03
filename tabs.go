package liquidglass

import (
	"github.com/egoist/mygo/ui"

	"github.com/Glassous/mygo-liquid-glass/motion"
)

// BottomTabsOptions configures BottomTabs. The zero value is an enabled
// 64 DIP capsule with the reference container tint and the theme accent.
type BottomTabsOptions struct {
	// Label names the tab list for assistive technology.
	Label string
	// Disabled disables the tabs.
	Disabled bool
	// Accent colors the selected label; transparent uses the theme accent.
	Accent ui.Color
	// Container colors the glass; transparent uses the reference white or
	// black at 40%.
	Container ui.Color
	// Effects replaces the selected tab's effects.
	Effects *Effects
}

type tabsPosKey struct{}
type tabsPressKey struct{}

// BottomTabs builds the reference LiquidBottomTabs: a 64 DIP capsule of
// glass whose selected tab is a capsule that slides with a spring, grows
// under the pointer and becomes a lens while pressed.
//
// Clicking a tab selects it; the arrows select the previous or next tab
// while a tab has the focus. Right to left mirrors the order.
//
//	tabs := []string{"Home", "Search", "Library"}
//	liquidglass.BottomTabs(c, &app.tab, tabs, liquidglass.BottomTabsOptions{Label: "Sections"})
func BottomTabs(c *ui.Context, selected *int, tabs []string, opts ...BottomTabsOptions) ui.Element {
	if len(opts) > 1 {
		panic("liquidglass: BottomTabs takes at most one BottomTabsOptions")
	}
	if selected == nil {
		panic("liquidglass: BottomTabs requires a non-nil *int")
	}
	var o BottomTabsOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	if len(tabs) == 0 {
		return ui.Box(c).Height(64)
	}
	*selected = min(max(*selected, 0), len(tabs)-1)
	n := float32(len(tabs))
	th := c.Theme()
	accent := o.Accent
	if accent.A == 0 {
		accent = th.Accent
	}
	container := o.Container
	if container.A == 0 {
		if th.Dark {
			container = ui.RGBA(18, 18, 18, 0.4)
		} else {
			container = ui.RGBA(250, 250, 250, 0.4)
		}
	}
	reduce := c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft

	el := ui.Box(c).
		FillWidth().
		Height(64).
		Padding(4).
		Radius(32).
		Role(ui.RoleTabList).
		Label(o.Label)
	if o.Disabled {
		el.Disabled(true)
	}

	pressTarget := float32(0)
	if !o.Disabled && el.PressedInside() {
		pressTarget = 1
	}
	press := el.AnimateTo(tabsPressKey{}, pressTarget, motion.Resolve(motion.Press(), reduce))
	pos := el.AnimateTo(tabsPosKey{}, float32(*selected), motion.Resolve(motion.Move(), reduce))

	effects := Effects{
		Blur:  8,
		Lens:  Lens{Height: 24, Amount: 24},
		Color: VibrancyColorMatrix(),
	}
	if o.Effects != nil {
		effects = *o.Effects
	}
	el.Material(Glass{
		Shape:        CapsuleShape(),
		Effects:      effects,
		Surface:      container,
		ReduceMotion: reduce,
	})

	fraction := clampF32(pos, 0, n-1)

	inner := DefaultInnerShadow()
	inner.Radius = 8 * press
	inner.Alpha = press
	highlight := DefaultHighlight()
	highlight.Alpha = press
	thumbSurface := ui.RGBA(255, 255, 255, 0.55)
	if th.Dark {
		thumbSurface = ui.RGBA(0, 0, 0, 0.45)
	}
	thumbSurface = thumbSurface.Alpha(1 - 0.8*press)

	el.Children(func() {
		ui.Box(c).
			Absolute().
			Left(0).
			Top(0).
			Height(56).
			WidthPercent(100 / n).
			StartPercent(fraction / n * 100).
			Radius(28).
			Material(Glass{
				Shape: CapsuleShape(),
				Effects: Effects{
					Blur:  8,
					Lens:  Lens{Height: 10 * press, Amount: 14 * press, ChromaticAberration: true},
					Color: VibrancyColorMatrix(),
				},
				Highlight:    &highlight,
				Shadow:       &Shadow{Radius: 8, Color: ui.RGBA(0, 0, 0, 26), Alpha: press},
				InnerShadow:  &inner,
				Surface:      thumbSurface,
				ReduceMotion: reduce,
			})
		ui.Row(c).
			Absolute().
			Left(0).
			Top(0).
			FillWidth().
			Height(56).
			Children(func() {
				for i, label := range tabs {
					index := i
					ink := th.Text.Alpha(0.72)
					if index == *selected {
						ink = accent
					}
					if o.Disabled {
						ink = th.TextMuted
					}
					tab := ui.ButtonBase(c).
						Grow(1).
						Height(56).
						FocusRing(false).
						DimDisabled(false).
						Role(ui.RoleTab).
						Label(label).
						AccessSelected(index == *selected).
						TextColor(ink)
					if o.Disabled {
						tab.Disabled(true)
					}
					tab.Children(func() {
						ui.Text(c, label).FontSize(14).Bold().TextColor(ink).NoWrap()
					})
					if !o.Disabled {
						if tab.Clicked() {
							*selected = index
						}
						back, forth := ui.KeyLeft, ui.KeyRight
						if rtl {
							back, forth = forth, back
						}
						switch {
						case tab.Shortcut(0, back):
							*selected = min(max(index-1, 0), len(tabs)-1)
						case tab.Shortcut(0, forth):
							*selected = min(max(index+1, 0), len(tabs)-1)
						}
					}
				}
			})
	})
	return el
}
