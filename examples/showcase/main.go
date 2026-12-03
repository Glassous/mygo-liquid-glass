// Command showcase 是 mygo-liquid-glass 的独立交互示范程序：左侧是液态玻璃
// 舞台，右侧是用 mygo-md3e 搭建的参数面板，可实时调整强度并复制 Go 参数。
//
// 场景图片来自 Unsplash（Unsplash License），已下载到 assets 并通过
// go:embed 编译进二进制，因此桌面端与 WebAssembly 端都不依赖网络：
//
//	https://images.unsplash.com/photo-1557682250-33bd709cbe85
//	https://images.unsplash.com/photo-1506905925346-21bda4d32df4
//	https://images.unsplash.com/photo-1518837695005-2083093ee35b
//	https://images.unsplash.com/photo-1550745165-9bc0b252726f
//
// 运行（从本目录）：
//
//	CGO_ENABLED=0 go run .
package main

import (
	"embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

//go:embed assets/*.jpg
var sceneFS embed.FS

const (
	pagePad    float32 = 16
	pageGap    float32 = 16
	panelWidth float32 = 372
	// narrowStageHeight 是窄屏下单列布局的舞台高度；整页由外层 Scroll 滚动。
	narrowStageHeight float32 = 700
)

var seedColor = ui.Hex("#7A5AF8")

// scene 是一张已经解码好的背景图。
type scene struct {
	name string
	bmp  *ui.Bitmap
}

type app struct {
	dark bool
	lang int
	seed ui.Color

	theme     *md3e.Theme
	themeDark bool
	win       *mygo.Window

	snack *md3e.SnackbarState

	params params
	scenes []scene
	scene  int

	notifications bool
	volume        float64
	tab           int

	// 拖动玻璃圆盘的位置，单位是舞台内的 DIP。
	puck       ui.Point
	puckPlaced bool
	stageW     float32
	stageH     float32
}

func newApp() *app {
	a := &app{
		dark:          true,
		lang:          langEnglish,
		seed:          seedColor,
		snack:         &md3e.SnackbarState{},
		params:        referenceParams(),
		notifications: true,
		volume:        42,
		tab:           0,
	}
	a.loadScenes()
	return a
}

// loadScenes 解码嵌入的示例壁纸，供舞台与缩略图共用。
func (a *app) loadScenes() {
	files := []struct{ name, path string }{
		{"Aurora", "assets/aurora.jpg"},
		{"Alpine", "assets/mountain.jpg"},
		{"Ocean", "assets/ocean.jpg"},
		{"Retro", "assets/neon.jpg"},
	}
	for _, f := range files {
		data, err := sceneFS.ReadFile(f.path)
		if err != nil {
			log.Printf("showcase: read %s: %v", f.path, err)
			continue
		}
		bmp, err := ui.DecodeBitmapScaled(data, 1800)
		if err != nil {
			log.Printf("showcase: decode %s: %v", f.path, err)
			continue
		}
		a.scenes = append(a.scenes, scene{name: f.name, bmp: bmp})
	}
}

// currentTheme 只在明暗模式切换时重建 HCT 主题。
func (a *app) currentTheme() *md3e.Theme {
	if a.theme == nil || a.themeDark != a.dark {
		a.theme = md3e.ThemeFromSeed(a.seed, md3e.ThemeOptions{
			Dark:         a.dark,
			Variant:      tokens.Expressive,
			SurfaceStyle: tokens.SurfaceNeutral,
			Motion:       motion.Expressive,
		})
		a.themeDark = a.dark
	}
	return a.theme
}

func (a *app) view(c *ui.Context) {
	th := a.currentTheme()
	md3e.ThemeScope(c, th, func() {
		cs := th.Colors
		ui.Column(c).Fill().Background(cs.Surface).Lang(a.langTag()).Children(func() {
			a.header(c, th)
			md3e.Divider(c)
			a.body(c, th)
			md3e.SnackbarHost(c, a.snack)
		})
	}).Fill()
}

func (a *app) header(c *ui.Context, th *md3e.Theme) {
	cs := th.Colors
	s := a.s()
	ui.Row(c).FillWidth().Padding(14, 20).Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
		md3e.Card(c, func() {
			ui.Box(c).Size(22, 22).Draw(func(p *ui.Painter, r ui.Rect) {
				symbols.AutoAwesome.Draw(p, r, cs.OnPrimary)
			})
		}, md3e.CardOptions{
			Variant:        md3e.CardFilled,
			ContainerColor: cs.Primary,
			ContentColor:   cs.OnPrimary,
			Radius:         14,
			Padding:        9,
		})
		ui.Column(c).Grow(1).MinWidth(220).Gap(1).Children(func() {
			md3e.Text(c, s.appTitle, tokens.HeadlineSmall, true)
			md3e.BodyText(c, s.subtitle, md3e.TextOptions{
				Color: cs.OnSurfaceVariant,
			})
		})
		md3e.SegmentedTabs(c.Key("language"),
			[]md3e.TabItem{{Label: languageNames[0]}, {Label: languageNames[1]}},
			md3e.PillTabsOptions{
				Selected: &a.lang,
				Changed:  a.changeLang,
				Label:    s.language,
			})
		md3e.Switch(c.Key("dark-mode"), &a.dark, md3e.SwitchOptions{
			Label:   s.dark,
			OffIcon: symbols.LightMode.Draw,
			OnIcon:  symbols.DarkMode.Draw,
		})
	})
}

func (a *app) body(c *ui.Context, th *md3e.Theme) {
	w, h := c.Size()
	wide := w >= 1040

	// 首帧拿不到舞台的布局尺寸，先用窗口尺寸估算拖动圆盘的初始位置。
	if wide {
		a.stageW = max(320, w-2*pagePad-panelWidth-pageGap)
		a.stageH = max(360, h-112)
	} else {
		a.stageW = max(280, w-2*pagePad)
		a.stageH = narrowStageHeight
	}

	if wide {
		ui.Row(c).Grow(1).MinHeight(0).Padding(pagePad).Gap(pageGap).AlignItems(ui.Stretch).Children(func() {
			a.stage(c, th, 0)
			a.controls(c, th, true)
		})
		return
	}

	ui.Scroll(c.Key("showcase-page")).Grow(1).KeepScrollbars(true).Children(func() {
		ui.Column(c).FillWidth().Padding(pagePad).Gap(pageGap).Children(func() {
			a.stage(c, th, narrowStageHeight)
			a.controls(c, th, false)
		})
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     a.s().windowTitle,
			Width:     1240,
			Height:    820,
			MinWidth:  380,
			MinHeight: 520,
			Content:   ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
