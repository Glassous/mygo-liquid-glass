package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	liquidglass "github.com/Glassous/mygo-liquid-glass"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

// params 是舞台与导出代码共享的一组液态玻璃参数。
type params struct {
	intensity float64

	blur         float64
	lensHeight   float64
	lensAmount   float64
	tintAlpha    float64
	surfaceAlpha float64
	rimAlpha     float64

	depth       bool
	chromatic   bool
	interactive bool

	rimStyle int
	preset   int
}

type preset struct {
	name         string
	blur         float64
	lensHeight   float64
	lensAmount   float64
	tintAlpha    float64
	surfaceAlpha float64
	rimAlpha     float64
	depth        bool
	chromatic    bool
}

// presets 是四个参考强度，全部可以继续用滑杆微调。
var presets = []preset{
	{"Reference", 2, 12, 24, 0.06, 0.18, 0.90, false, false},
	{"Soft", 6, 18, 18, 0.04, 0.24, 0.70, false, false},
	{"Bold", 1, 24, 46, 0.08, 0.12, 1.00, false, true},
	{"Vivid", 10, 30, 60, 0.10, 0.08, 1.00, true, true},
}

var rimStyleNames = []string{"Default", "Ambient", "Plain", "None"}

func referenceParams() params {
	p := presets[0]
	return params{
		intensity:    1,
		blur:         p.blur,
		lensHeight:   p.lensHeight,
		lensAmount:   p.lensAmount,
		tintAlpha:    p.tintAlpha,
		surfaceAlpha: p.surfaceAlpha,
		rimAlpha:     p.rimAlpha,
		depth:        p.depth,
		chromatic:    p.chromatic,
		interactive:  true,
		rimStyle:     0,
		preset:       0,
	}
}

func (a *app) applyPreset(i int) {
	if i < 0 || i >= len(presets) {
		return
	}
	p := presets[i]
	a.params.preset = i
	a.params.blur = p.blur
	a.params.lensHeight = p.lensHeight
	a.params.lensAmount = p.lensAmount
	a.params.tintAlpha = p.tintAlpha
	a.params.surfaceAlpha = p.surfaceAlpha
	a.params.rimAlpha = p.rimAlpha
	a.params.depth = p.depth
	a.params.chromatic = p.chromatic
}

// effects 把强度倍率应用到模糊与折射，供全部玻璃组件共用。
func (p params) effects() liquidglass.Effects {
	k := float32(clampF64(p.intensity, 0.05, 4))
	return liquidglass.Effects{
		Blur: float32(clampF64(p.blur, 0, 40)) * k,
		Lens: liquidglass.Lens{
			Height:              float32(clampF64(p.lensHeight, 0, 60)) * k,
			Amount:              float32(clampF64(p.lensAmount, 0, 90)) * k,
			Depth:               p.depth,
			ChromaticAberration: p.chromatic,
		},
		Color: liquidglass.VibrancyColorMatrix(),
	}
}

func (p params) highlight() liquidglass.Highlight {
	h := liquidglass.DefaultHighlight()
	style := min(max(p.rimStyle, 0), len(rimStyleNames)-1)
	h.Style = liquidglass.HighlightStyle(style)
	h.Alpha = float32(clampF64(p.rimAlpha, 0, 1))
	h.Color = ui.RGBA(255, 255, 255, 0.55)
	return h
}

func (p params) tint() ui.Color {
	return ui.RGBA(8, 12, 24, float32(clampF64(p.tintAlpha, 0, 1)))
}

func (p params) surface() ui.Color {
	return ui.RGBA(255, 255, 255, float32(clampF64(p.surfaceAlpha, 0, 1)))
}

// controls 在宽屏时是可独立滚动的右栏，窄屏时跟随整页滚动。
func (a *app) controls(c *ui.Context, th *md3e.Theme, scroll bool) {
	if scroll {
		ui.Scroll(c.Key("glass-controls-scroll")).
			Width(panelWidth).
			FillHeight().
			KeepScrollbars(true).
			Children(func() {
				a.controlsCard(c, th).FillWidth()
			})
		return
	}
	a.controlsCard(c, th).FillWidth()
}

func (a *app) controlsCard(c *ui.Context, th *md3e.Theme) ui.Element {
	cs := th.Colors
	return md3e.Card(c, func() {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				md3e.Text(c, "Glass controls", tokens.TitleLarge, true)
				md3e.BodyText(c, "Tune the reference pipeline, then copy the values as Go code.", md3e.TextOptions{
					Color: cs.OnSurfaceVariant,
				})
			})

			items := make([]md3e.TabItem, len(presets))
			for i, p := range presets {
				items[i] = md3e.TabItem{Label: p.name}
			}
			md3e.SegmentedTabs(c.Key("glass-presets"), items, md3e.PillTabsOptions{
				Selected:  &a.params.preset,
				Changed:   a.applyPreset,
				FullWidth: true,
				Label:     "Glass presets",
			}).FillWidth()

			a.sliderRow(c, th, "glass-intensity", "Intensity", &a.params.intensity, 0.25, 2, func(v float64) string {
				return fmt.Sprintf("%.2fx", v)
			})

			md3e.Divider(c)
			a.sectionLabel(c, th, "EFFECTS")
			a.sliderRow(c, th, "glass-blur", "Blur", &a.params.blur, 0, 24, func(v float64) string {
				return fmt.Sprintf("%.1f dp", v)
			})
			a.sliderRow(c, th, "glass-lens-height", "Lens reach", &a.params.lensHeight, 0, 40, func(v float64) string {
				return fmt.Sprintf("%.0f dp", v)
			})
			a.sliderRow(c, th, "glass-lens-amount", "Lens bend", &a.params.lensAmount, 0, 72, func(v float64) string {
				return fmt.Sprintf("%.0f dp", v)
			})

			md3e.Divider(c)
			a.sectionLabel(c, th, "SURFACE")
			a.sliderRow(c, th, "glass-tint", "Tint", &a.params.tintAlpha, 0, 0.4, func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			})
			a.sliderRow(c, th, "glass-surface", "Frost", &a.params.surfaceAlpha, 0, 0.8, func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			})

			md3e.Divider(c)
			a.sectionLabel(c, th, "RIM LIGHT")
			rimItems := make([]md3e.TabItem, len(rimStyleNames))
			for i, name := range rimStyleNames {
				rimItems[i] = md3e.TabItem{Label: name}
			}
			md3e.SegmentedTabs(c.Key("glass-rim-style"), rimItems, md3e.PillTabsOptions{
				Selected:  &a.params.rimStyle,
				FullWidth: true,
				Label:     "Rim highlight style",
			}).FillWidth()
			a.sliderRow(c, th, "glass-rim-alpha", "Highlight", &a.params.rimAlpha, 0, 1, func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			})

			md3e.Divider(c)
			a.sectionLabel(c, th, "LENS OPTIONS")
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				md3e.Switch(c.Key("glass-depth"), &a.params.depth, md3e.SwitchOptions{Label: "Depth"})
				md3e.Switch(c.Key("glass-chromatic"), &a.params.chromatic, md3e.SwitchOptions{Label: "Dispersion"})
				md3e.Switch(c.Key("glass-interactive"), &a.params.interactive, md3e.SwitchOptions{Label: "Glow"})
			})

			md3e.Divider(c)
			a.sectionLabel(c, th, "BACKDROP")
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				for i, sc := range a.scenes {
					i, sc := i, sc
					opts := md3e.ImageOptions{
						Width:     64,
						Height:    44,
						Fit:       ui.Cover,
						Radius:    10,
						HasRadius: true,
						NoFade:    true,
						Label:     sc.name,
						OnClick:   func() { a.scene = i },
					}
					if i == a.scene {
						opts.BorderWidth = 2
						opts.BorderColor = cs.Primary
					} else {
						opts.BorderWidth = 1
						opts.BorderColor = cs.OutlineVariant
					}
					md3e.Image(c.Key(fmt.Sprintf("glass-scene-%d", i)), sc.bmp, opts)
				}
				if len(a.scenes) == 0 {
					md3e.BodyText(c, "No backdrop images loaded.", md3e.TextOptions{Color: cs.Error})
				}
			})

			md3e.Divider(c)
			a.sectionLabel(c, th, "EXPORT")
			copyBtn := md3e.Button(c.Key("glass-copy"), "Copy Go snippet", md3e.ButtonOptions{
				Variant:     md3e.ButtonFilled,
				Size:        tokens.SizeS,
				LeadingIcon: symbols.ContentCopy.Draw,
			}).FillWidth()
			if copyBtn.Clicked() {
				a.copySnippet(c, a.params.snippet(), "Current glass parameters copied")
			}
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				refBtn := md3e.Button(c.Key("glass-copy-reference"), "Copy reference", md3e.ButtonOptions{
					Variant:     md3e.ButtonTonal,
					Size:        tokens.SizeS,
					LeadingIcon: symbols.ContentCopy.Draw,
				})
				if refBtn.Clicked() {
					a.copySnippet(c, referenceParams().snippet(), "Reference parameters copied")
				}
				resetBtn := md3e.Button(c.Key("glass-reset"), "Reset", md3e.ButtonOptions{
					Variant:     md3e.ButtonText,
					Size:        tokens.SizeS,
					LeadingIcon: symbols.Refresh.Draw,
				})
				if resetBtn.Clicked() {
					a.resetAll()
				}
			})
			md3e.BodyText(c, "The snippet is a ready-to-paste liquidglass.Glass; it uses ui.RGBA from github.com/egoist/mygo/ui.", md3e.TextOptions{
				Role:     tokens.BodySmall,
				Color:    cs.OnSurfaceVariant,
				MaxLines: 3,
			})
		})
	}, md3e.CardOptions{
		Variant: md3e.CardOutlined,
		Padding: 18,
		Label:   "Glass controls",
	})
}

func (a *app) sectionLabel(c *ui.Context, th *md3e.Theme, s string) {
	md3e.LabelText(c, s, md3e.TextOptions{
		Color:      th.Colors.Primary,
		Emphasized: true,
	})
}

func (a *app) sliderRow(c *ui.Context, th *md3e.Theme, key, label string, v *float64, lo, hi float64, format func(float64) string) {
	ui.Column(c).FillWidth().Gap(0).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			md3e.LabelText(c, label, md3e.TextOptions{Color: th.Colors.OnSurfaceVariant})
			ui.Box(c).Grow(1)
			md3e.LabelText(c, format(*v), md3e.TextOptions{
				Color:       th.Colors.Primary,
				TabularNums: true,
			})
		})
		md3e.Slider(c.Key(key), v, lo, hi, md3e.SliderOptions{
			Label:       label,
			FormatLabel: format,
		}).FillWidth()
	})
}

func (a *app) copySnippet(c *ui.Context, snippet, message string) {
	c.WriteClipboard(snippet)
	a.snack.Show(md3e.SnackbarOptions{
		Message:  message,
		Duration: 3 * time.Second,
	})
}

func (a *app) resetAll() {
	a.params = referenceParams()
	a.scene = 0
	a.notifications = true
	a.volume = 42
	a.tab = 0
	a.puckPlaced = false
}

// snippet 生成可直接粘贴到 MyGo 视图里的液态玻璃参数。
func (p params) snippet() string {
	fx := p.effects()
	style := "liquidglass.NoHighlight"
	switch min(max(p.rimStyle, 0), len(rimStyleNames)-1) {
	case 0:
		style = "liquidglass.HighlightDefault"
	case 1:
		style = "liquidglass.HighlightAmbient"
	case 2:
		style = "liquidglass.HighlightPlain"
	}
	return fmt.Sprintf(`// Liquid Glass parameters from the MyGo showcase.
glass := liquidglass.Glass{
	Shape: liquidglass.Rounded(28),
	Effects: liquidglass.Effects{
		Blur: %s,
		Lens: liquidglass.Lens{
			Height:              %s,
			Amount:              %s,
			Depth:               %t,
			ChromaticAberration: %t,
		},
		Color: liquidglass.VibrancyColorMatrix(),
	},
	Highlight: &liquidglass.Highlight{
		Style:   %s,
		Width:   0.5,
		Blur:    0.25,
		Alpha:   %s,
		Color:   ui.RGBA(255, 255, 255, 0.55),
		Angle:   45,
		Falloff: 1,
	},
	Shadow:      &liquidglass.Shadow{Radius: 24, OffsetY: 4, Color: ui.RGBA(0, 0, 0, 0.10), Alpha: 1},
	InnerShadow: &liquidglass.InnerShadow{Radius: 14, OffsetY: 14, Color: ui.RGBA(0, 0, 0, 0.12), Alpha: 0.8},
	Tint:        ui.RGBA(8, 12, 24, %s),
	Surface:     ui.RGBA(255, 255, 255, %s),
}`,
		f2(fx.Blur), f2(fx.Lens.Height), f2(fx.Lens.Amount),
		fx.Lens.Depth, fx.Lens.ChromaticAberration,
		style, f2(float32(clampF64(p.rimAlpha, 0, 1))),
		f2(float32(clampF64(p.tintAlpha, 0, 1))), f2(float32(clampF64(p.surfaceAlpha, 0, 1))),
	)
}

func f2(v float32) string { return strconv.FormatFloat(float64(v), 'f', 2, 64) }

func clampF64(v, lo, hi float64) float64 { return min(max(v, lo), hi) }
