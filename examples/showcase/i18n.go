package main

// Language indices used by the header switcher and the string table.
const (
	langEnglish = iota
	langSimplifiedChinese
)

// uiStrings holds every user-facing string of the showcase. Both languages
// share the type, so a missing translation fails to compile.
type uiStrings struct {
	windowTitle string
	appTitle    string
	subtitle    string
	language    string
	dark        string

	liveStage string
	dragOrb   string
	heroTitle string
	heroBody  string
	canvas    string
	canvasSub string
	empty     string
	emptySub  string

	cancel        string
	open          string
	clear         string
	disabled      string
	notifications string
	volume        string
	tabs          []string
	sections      string
	drag          string

	controlsTitle    string
	controlsSubtitle string
	presetsLabel     string
	presetNames      []string
	intensity        string
	effects          string
	blur             string
	lensReach        string
	lensBend         string
	surface          string
	tint             string
	frost            string
	rimLight         string
	rimStyleLabel    string
	rimNames         []string
	highlight        string
	lensOptions      string
	depth            string
	dispersion       string
	glow             string
	backdrop         string
	noBackdrops      string
	export           string
	copySnippet      string
	copyReference    string
	reset            string
	snippetHint      string
	copiedCurrent    string
	copiedReference  string
}

var enStrings = uiStrings{
	windowTitle: "Liquid Glass Lab",
	appTitle:    "Liquid Glass Lab",
	subtitle:    "Reference-accurate refraction, blur and rim light on MyGo.",
	language:    "Language",
	dark:        "Dark",

	liveStage: "LIVE GLASS STAGE",
	dragOrb:   "Drag the glass orb",
	heroTitle: "Refraction, live",
	heroBody:  "The wallpaper behind this panel is blurred, bent at the rim, tinted and lit by a hairline highlight. Press the card for the interactive glow, and drag the orb across the scene.",
	canvas:    "Canvas",
	canvasSub: "app-painted backdrop",
	empty:     "Empty",
	emptySub:  "tint and rim only",

	cancel:        "Cancel",
	open:          "Open",
	clear:         "Clear",
	disabled:      "Disabled",
	notifications: "Notifications",
	volume:        "Volume",
	tabs:          []string{"Home", "Search", "Library", "Profile"},
	sections:      "Sections",
	drag:          "DRAG",

	controlsTitle:    "Glass controls",
	controlsSubtitle: "Tune the reference pipeline, then copy the values as Go code.",
	presetsLabel:     "Glass presets",
	presetNames:      []string{"Reference", "Soft", "Bold", "Vivid"},
	intensity:        "Intensity",
	effects:          "EFFECTS",
	blur:             "Blur",
	lensReach:        "Lens reach",
	lensBend:         "Lens bend",
	surface:          "SURFACE",
	tint:             "Tint",
	frost:            "Frost",
	rimLight:         "RIM LIGHT",
	rimStyleLabel:    "Rim highlight style",
	rimNames:         []string{"Default", "Ambient", "Plain", "None"},
	highlight:        "Highlight",
	lensOptions:      "LENS OPTIONS",
	depth:            "Depth",
	dispersion:       "Dispersion",
	glow:             "Glow",
	backdrop:         "BACKDROP",
	noBackdrops:      "No backdrop images loaded.",
	export:           "EXPORT",
	copySnippet:      "Copy Go snippet",
	copyReference:    "Copy reference",
	reset:            "Reset",
	snippetHint:      "The snippet is a ready-to-paste liquidglass.Glass; it uses ui.RGBA from github.com/egoist/mygo/ui.",
	copiedCurrent:    "Current glass parameters copied",
	copiedReference:  "Reference parameters copied",
}

var zhStrings = uiStrings{
	windowTitle: "液态玻璃实验室",
	appTitle:    "液态玻璃实验室",
	subtitle:    "在 MyGo 上精准复刻折射、模糊与边缘光。",
	language:    "语言",
	dark:        "深色",

	liveStage: "实时玻璃舞台",
	dragOrb:   "拖动玻璃圆球",
	heroTitle: "实时折射",
	heroBody:  "面板后的壁纸被模糊、在边缘弯折、着色，并由一圈细线高光点亮。按住卡片查看交互辉光，并把圆球拖过场景。",
	canvas:    "画布",
	canvasSub: "应用自绘背景",
	empty:     "空背景",
	emptySub:  "仅着色与边缘",

	cancel:        "取消",
	open:          "打开",
	clear:         "清除",
	disabled:      "已禁用",
	notifications: "通知",
	volume:        "音量",
	tabs:          []string{"首页", "搜索", "资料库", "我的"},
	sections:      "分区",
	drag:          "拖动",

	controlsTitle:    "玻璃控制",
	controlsSubtitle: "调节参考管线，然后把参数复制为 Go 代码。",
	presetsLabel:     "玻璃预设",
	presetNames:      []string{"参考", "柔和", "大胆", "鲜艳"},
	intensity:        "强度",
	effects:          "效果",
	blur:             "模糊",
	lensReach:        "折射范围",
	lensBend:         "折射弯曲",
	surface:          "表面",
	tint:             "色调",
	frost:            "磨砂",
	rimLight:         "边缘光",
	rimStyleLabel:    "边缘高光样式",
	rimNames:         []string{"默认", "环境", "纯色", "无"},
	highlight:        "高光",
	lensOptions:      "透镜选项",
	depth:            "深度",
	dispersion:       "色散",
	glow:             "辉光",
	backdrop:         "背景",
	noBackdrops:      "未加载背景图片。",
	export:           "导出",
	copySnippet:      "复制 Go 代码",
	copyReference:    "复制参考值",
	reset:            "重置",
	snippetHint:      "代码片段可直接粘贴为 liquidglass.Glass；它使用 github.com/egoist/mygo/ui 的 ui.RGBA。",
	copiedCurrent:    "已复制当前玻璃参数",
	copiedReference:  "已复制参考参数",
}

// s returns the strings of the language the demo is showing.
func (a *app) s() *uiStrings {
	if a.lang == langSimplifiedChinese {
		return &zhStrings
	}
	return &enStrings
}

// langTag returns the BCP 47 tag of the current language, so text shaping
// picks the right Han glyphs.
func (a *app) langTag() string {
	if a.lang == langSimplifiedChinese {
		return "zh-Hans"
	}
	return "en"
}

// languageNames are shown in their own language, as language menus do.
var languageNames = []string{"English", "简体中文"}

// changeLang switches the demo's language and the window title.
func (a *app) changeLang(i int) {
	if i != langEnglish && i != langSimplifiedChinese {
		return
	}
	a.lang = i
	if a.win != nil {
		a.win.SetTitle(a.s().windowTitle)
	}
}
