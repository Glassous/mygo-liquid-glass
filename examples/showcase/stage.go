package main

import (
	"github.com/egoist/mygo/ui"

	liquidglass "github.com/Glassous/mygo-liquid-glass"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/symbols"
)

const puckSize float32 = 112

var (
	white       = ui.RGB(255, 255, 255)
	whiteStrong = ui.RGBA(255, 255, 255, 0.92)
	whiteSoft   = ui.RGBA(255, 255, 255, 0.66)
	whiteFaint  = ui.RGBA(255, 255, 255, 0.45)
)

func clampF(v, lo, hi float32) float32 { return min(max(v, lo), hi) }

// material 返回当前参数下的玻璃材质。
func (a *app) material(c *ui.Context, shape liquidglass.Shape, interactive bool) liquidglass.Glass {
	h := a.params.highlight()
	g := liquidglass.Glass{
		Shape:        shape,
		Effects:      a.params.effects(),
		Highlight:    &h,
		Shadow:       &liquidglass.Shadow{Radius: 18, OffsetY: 6, Color: ui.RGBA(0, 0, 0, 0.18), Alpha: 1},
		Tint:         a.params.tint(),
		Surface:      a.params.surface(),
		Interactive:  interactive,
		ReduceMotion: c.Preferences().ReduceMotion,
	}
	return g
}

// stage 构建左侧演示舞台：一张壁纸、全部液态玻璃组件，以及可拖动的玻璃圆盘。
func (a *app) stage(c *ui.Context, th *md3e.Theme, fixedHeight float32) ui.Element {
	el := ui.Column(c).Radius(30).Clip().Padding(18).Gap(12)
	if fixedHeight > 0 {
		el.FillWidth().Height(fixedHeight)
	} else {
		el.Grow(1).MinWidth(0).MinHeight(0)
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) { a.paintScene(p, r) })

	if b := el.Bounds(); b.W > 0 && b.H > 0 {
		a.stageW, a.stageH = b.W, b.H
	}
	a.placePuck()

	el.Children(func() {
		a.stageCaption(c)
		a.heroCard(c)
		ui.Row(c).FillWidth().Wrap().Gap(12).Children(func() {
			a.canvasTile(c)
			a.emptyTile(c)
		})
		a.buttonsRow(c)
		a.inputsRow(c, th)
		ui.Box(c).Grow(1).MinHeight(8)
		a.glassTabs(c, th)
		a.dragOrb(c)
	})
	return el
}

// paintScene 画背景壁纸，并叠一层自上而下的暗角，让白字与玻璃更易读。
func (a *app) paintScene(p *ui.Painter, r ui.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	p.Clip(r, 30, func() {
		if bmp := a.sceneBitmap(); bmp != nil {
			p.Image(bmp, r, ui.Cover)
		} else {
			p.Fill(r, ui.RGB(12, 16, 26), 0)
		}
		p.FillGradient(r, ui.LinearGradient{
			Angle: 180,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(4, 6, 14, 0.06), At: 0},
				{Color: ui.RGBA(4, 6, 14, 0.52), At: 1},
			},
		}, 0)
		p.FillGradient(r, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: ui.RGBA(4, 6, 14, 0.28), At: 0},
				{Color: ui.RGBA(4, 6, 14, 0), At: 0.55},
			},
		}, 0)
	})
}

func (a *app) sceneBitmap() *ui.Bitmap {
	if len(a.scenes) == 0 {
		return nil
	}
	i := min(max(a.scene, 0), len(a.scenes)-1)
	return a.scenes[i].bmp
}

func (a *app) stageCaption(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "LIVE GLASS STAGE").FontSize(10).Bold().TextColor(whiteFaint)
		ui.Box(c).Grow(1)
		ui.Text(c, "Drag the glass orb").FontSize(11).TextColor(whiteFaint)
	})
}

func (a *app) heroCard(c *ui.Context) {
	g := a.material(c, liquidglass.Rounded(24), a.params.interactive)
	g.Shadow = &liquidglass.Shadow{Radius: 28, OffsetY: 10, Color: ui.RGBA(0, 0, 0, 0.22), Alpha: 1}
	g.InnerShadow = &liquidglass.InnerShadow{
		Radius: 14, OffsetY: 14, Color: ui.RGBA(0, 0, 0, 0.16), Alpha: 0.8,
	}
	ui.Column(c).FillWidth().MinHeight(104).Radius(24).Padding(16, 18).Gap(4).
		Material(g).
		Children(func() {
			ui.Text(c, "Refraction, live").FontSize(21).Bold().TextColor(white)
			ui.Text(c, "The wallpaper behind this panel is blurred, bent at the rim, tinted and lit by a hairline highlight. Press the card for the interactive glow, and drag the orb across the scene.").
				FontSize(12).TextColor(whiteSoft)
		})
}

func (a *app) canvasTile(c *ui.Context) {
	g := a.material(c, liquidglass.Rounded(22), false)
	g.Backdrop = liquidglass.CanvasBackdrop{Draw: paintCanvasScene}
	ui.Column(c).Size(148, 92).Radius(22).Padding(10).Justify(ui.End).Gap(1).
		Material(g).
		Children(func() {
			ui.Text(c, "Canvas").FontSize(13).Bold().TextColor(white)
			ui.Text(c, "app-painted backdrop").FontSize(9).TextColor(whiteFaint)
		})
}

// paintCanvasScene 是 CanvasBackdrop 绘制的小场景，不读取窗口内容。
func paintCanvasScene(p *ui.Painter, r ui.Rect) {
	p.Fill(r, ui.RGB(18, 20, 34), 0)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 135,
		Stops: []ui.GradientStop{
			{Color: ui.RGB(255, 122, 64), At: 0},
			{Color: ui.RGB(138, 72, 230), At: 0.52},
			{Color: ui.RGB(40, 196, 208), At: 1},
		},
	}, 0)
	for i := 0; i < 5; i++ {
		d := float32(22 + i*9)
		p.Fill(ui.Rect{
			X: r.X + r.W*0.62 - d/2,
			Y: r.Y + r.H*0.24 + float32(i)*11,
			W: d,
			H: d,
		}, ui.RGBA(255, 255, 255, 0.16), d/2)
	}
	for i := 0; i < 6; i++ {
		p.Fill(ui.Rect{
			X: r.X + float32(i)*30 - 18,
			Y: r.Y,
			W: 10,
			H: r.H,
		}, ui.RGBA(255, 255, 255, 0.14), 0)
	}
}

func (a *app) emptyTile(c *ui.Context) {
	g := a.material(c, liquidglass.Rounded(22), false)
	g.Backdrop = liquidglass.EmptyBackdrop{}
	ui.Column(c).Size(148, 92).Radius(22).Padding(10).Justify(ui.End).Gap(1).
		Material(g).
		Children(func() {
			ui.Text(c, "Empty").FontSize(13).Bold().TextColor(white)
			ui.Text(c, "tint and rim only").FontSize(9).TextColor(whiteFaint)
		})
}

func (a *app) buttonsRow(c *ui.Context) {
	fx := a.params.effects()
	shadow := liquidglass.Shadow{Radius: 12, OffsetY: 4, Color: ui.RGBA(0, 0, 0, 0.18), Alpha: 1}
	ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
		liquidglass.Button(c, "Cancel", liquidglass.ButtonOptions{
			TextColor: whiteStrong,
			Tint:      a.params.tint(),
			Surface:   a.params.surface(),
			Effects:   &fx,
			Shadow:    &shadow,
		})
		liquidglass.Button(c, "Open", liquidglass.ButtonOptions{
			TextColor:   white,
			Tint:        ui.RGBA(0, 122, 255, 0.42),
			Surface:     ui.RGBA(255, 255, 255, 0.14),
			LeadingIcon: symbols.PlayArrow.Draw,
			Effects:     &fx,
			Shadow:      &shadow,
		})
		liquidglass.Button(c, "Clear", liquidglass.ButtonOptions{
			TextColor: whiteStrong,
			Clear:     true,
			Effects:   &fx,
			Shadow:    &shadow,
		})
		liquidglass.Button(c, "Disabled", liquidglass.ButtonOptions{
			TextColor: whiteFaint,
			Disabled:  true,
			Clear:     true,
			Effects:   &fx,
			Shadow:    &shadow,
		})
	})
}

func (a *app) inputsRow(c *ui.Context, th *md3e.Theme) {
	ui.Row(c).FillWidth().Wrap().Gap(22).AlignItems(ui.End).Children(func() {
		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, "Notifications").FontSize(11).Bold().TextColor(whiteFaint)
			liquidglass.Toggle(c, &a.notifications, liquidglass.ToggleOptions{
				Label:  "Notifications",
				Accent: th.Colors.Primary,
			})
		})
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, "Volume").FontSize(11).Bold().TextColor(whiteFaint)
			liquidglass.Slider(c, &a.volume, liquidglass.SliderOptions{
				Label:  "Volume",
				Min:    0,
				Max:    100,
				Step:   1,
				Width:  220,
				Accent: th.Colors.Primary,
			})
		})
	})
}

func (a *app) glassTabs(c *ui.Context, th *md3e.Theme) {
	liquidglass.BottomTabs(c, &a.tab,
		[]string{"Home", "Search", "Library", "Profile"},
		liquidglass.BottomTabsOptions{Label: "Sections", Accent: th.Colors.Primary},
	)
}

// dragOrb 是舞台上的可拖动玻璃圆盘，用来观察玻璃穿过壁纸时的折射变化。
func (a *app) dragOrb(c *ui.Context) {
	g := a.material(c, liquidglass.CapsuleShape(), true)
	g.Shadow = &liquidglass.Shadow{Radius: 26, OffsetY: 12, Color: ui.RGBA(0, 0, 0, 0.30), Alpha: 1}
	g.Surface = ui.RGBA(255, 255, 255, 0.10)

	orb := ui.Column(c.Key("glass-orb")).
		Absolute().
		Left(a.puck.X).
		Top(a.puck.Y).
		Size(puckSize, puckSize).
		Radius(puckSize / 2).
		Material(g)
	if dx, dy, ok := orb.Dragged(); ok && (dx != 0 || dy != 0) {
		a.puck.X = clampF(a.puck.X+dx, 8, max(8, a.stageW-puckSize-8))
		a.puck.Y = clampF(a.puck.Y+dy, 8, max(8, a.stageH-puckSize-8))
	}
	orb.Children(func() {
		ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Gap(4).Children(func() {
			ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) {
				symbols.DragIndicator.Draw(p, r, ui.RGBA(255, 255, 255, 0.82))
			})
			ui.Text(c, "DRAG").FontSize(10).Bold().TextColor(ui.RGBA(255, 255, 255, 0.82))
		})
	})
}

// placePuck 在首帧把圆盘放在舞台的空旷区域，并在窗口缩放时把它夹回舞台。
func (a *app) placePuck() {
	maxX := max(8, a.stageW-puckSize-8)
	maxY := max(8, a.stageH-puckSize-8)
	if !a.puckPlaced && a.stageW > 0 && a.stageH > 0 {
		if a.stageW > 640 {
			// 宽屏把圆盘放在舞台中央偏右的空旷区域，作为视觉焦点。
			a.puck = ui.Point{X: a.stageW*0.58 - puckSize/2, Y: a.stageH*0.46 - puckSize/2}
		} else {
			a.puck = ui.Point{X: maxX - 6, Y: max(8, maxY-92)}
		}
		a.puckPlaced = true
	}
	a.puck.X = clampF(a.puck.X, 8, maxX)
	a.puck.Y = clampF(a.puck.Y, 8, maxY)
}
