# mygo-liquid-glass

[English](README.md) | 简体中文

仓库地址：[github.com/Glassous/mygo-liquid-glass](https://github.com/Glassous/mygo-liquid-glass)

基于 [MyGo](https://github.com/egoist/mygo) 的原生液态玻璃（Liquid Glass）库，纯 Go 实现，零 cgo、零 WebView。本库是 [Kyant 的 AndroidLiquidGlass](https://github.com/Kyant0/AndroidLiquidGlass)（Apache-2.0）backdrop 引擎的 Go 移植：相同的背景与效果管线、相同的圆角矩形有符号距离场、相同的圆形映射折射（可选深度与色散），以及相同的高光、阴影与内阴影合成方式。

着色器使用 MyGo `ui/shader` 的 Kage 方言编写，同一套代码可在 Metal、Direct3D 11、OpenGL、WebGL 2 与 CPU 回退路径上绘制。

## 安装

```sh
go get github.com/Glassous/mygo-liquid-glass
```

需要 Go 1.27.3 或更高版本，以及 `github.com/egoist/mygo` UI 工具包。

## 快速开始

玻璃表面是一个 `ui.Material`。给元素设置形状、圆角与效果，子元素会绘制在玻璃之上：

```go
import (
    "github.com/egoist/mygo/ui"
    liquidglass "github.com/Glassous/mygo-liquid-glass"
)

highlight := liquidglass.DefaultHighlight()
shadow := liquidglass.DefaultShadow()
el := ui.Row(c).
    Size(180, 48).
    Radius(24).
    Material(liquidglass.Glass{
        Shape:     liquidglass.CapsuleShape(),
        Effects:   liquidglass.DefaultEffects(),
        Highlight: &highlight,
        Shadow:    &shadow,
    })
el.Children(func() {
    ui.Text(c, "On glass").TextColor(ui.RGB(255, 255, 255))
})
```

窗口在元素背后绘制的内容会透出来：由 `Effects.Blur` 模糊，经 `Effects.Lens` 在边缘附近弯折，再由 `Effects.Color` 调色。渲染器会为该元素捕获背景，因此玻璃会跟随滚动内容、其他玻璃与页面背景变化。

## 效果

```go
liquidglass.Effects{
    Blur: 2, // 高斯标准差，单位为 DIP
    Lens: liquidglass.Lens{
        Height:              12, // 折射影响的范围，单位 DIP
        Amount:              24, // 最大向内弯折量，单位 DIP
        Depth:               false,
        ChromaticAberration: false, // 七个色散采样
    },
    Color: liquidglass.VibrancyColorMatrix(),
}
```

颜色滤镜是 4x5 行主序矩阵，常量范围为 0..1：

```go
m := liquidglass.ColorControls(0, 1, 1.5).Then(liquidglass.OpacityColorMatrix(0.9))
```

提供 `SaturationColorMatrix`、`OpacityColorMatrix`、`ColorControls` 与 `VibrancyColorMatrix`。零值矩阵等价于单位矩阵。

渲染器按「模糊 → 透镜 → 颜色滤镜」的顺序应用各阶段。参考库按调用顺序叠加效果；模糊与线性颜色滤镜可交换，因此除中间步骤的钳制外，融合顺序与参考一致。

## 高光与阴影

```go
h := liquidglass.DefaultHighlight()  // 朝向 45 度的白色发丝线
a := liquidglass.AmbientHighlight()  // 仅受光侧
p := liquidglass.PlainHighlight()    // 均匀发丝线

shadow := liquidglass.DefaultShadow()      // 外投影
inner := liquidglass.DefaultInnerShadow()  // 内边缘阴影
```

`Highlight` 包含 `Width`、`Blur`、`Alpha`、`Color`、`Angle` 与 `Falloff`。着色器保证边缘高光至少有一个设备像素宽（对应参考库对描边的向上取整），因此线条不会断续。

## 背景

| 背景 | 采样内容 |
| --- | --- |
| `WindowBackdrop{}`（或 nil） | 窗口在表面背后绘制的一切。对应参考库的 `LayerBackdrop`，并会自动与其他玻璃合成。 |
| `CanvasBackdrop{Draw: fn}` | 应用自行绘制的场景，先画在表面下方再被采样，对应参考库 `CanvasBackdrop` 绘制自身画布的方式。 |
| `EmptyBackdrop{}` | 不采样：仅使用着色与表面色，对应参考库的 `EmptyBackdrop`。 |

```go
liquidglass.Glass{
    Backdrop: liquidglass.CanvasBackdrop{Draw: func(p *ui.Painter, r ui.Rect) {
        p.Fill(r, ui.RGB(240, 90, 40), 24)
    }},
    Effects: liquidglass.DefaultEffects(),
}
```

## 着色与表面色

`Tint` 按 alpha 为玻璃着色；`Surface` 在玻璃上叠加容器色，对应参考库的 `onDrawSurface`。`ui.RGBA(250, 250, 250, 0.4)` 的表面色可得到参考库底部标签栏的磨砂胶囊外观；透明表面色则保持清澈玻璃。

## 组件

本包内置参考库目录中的四个控件，全部构建在该材质之上：

```go
// 48 DIP 胶囊按钮，带按压缩放光晕。
if liquidglass.Button(c, "Open").Clicked() {
    app.open()
}

// 胶囊开关：点击、空格或水平拖动切换。
liquidglass.Toggle(c, &app.wifi, liquidglass.ToggleOptions{Label: "Wi-Fi"})

// 轨道与透镜滑块：点击、拖动、方向键、Page Up/Down、Home 与 End。
liquidglass.Slider(c, &app.volume, liquidglass.SliderOptions{
    Label: "Volume", Min: 0, Max: 100, Step: 1,
})

// 可滑动并按压变透镜的选中胶囊。
liquidglass.BottomTabs(c, &app.tab, []string{"Home", "Search", "Library"},
    liquidglass.BottomTabsOptions{Label: "Sections"})
```

四个控件都通过 `Clicked` 报告点击，使用主题的强调色与文字色，支持从右到左布局，并向无障碍技术暴露开关、滑块与标签页角色、名称与数值。

## 示例画廊

```sh
CGO_ENABLED=0 go run ./examples/gallery
```

画廊绘制缓慢移动的柔光色块与条纹面板，并在其上放置玻璃卡片、按钮、开关、两个滑块与底部标签栏，便于观察模糊、折射、色散与高光。

## 测试与门禁

```sh
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
go tool mygo vet
CGO_ENABLED=0 go test -count=1 ./...
```

`testdata/glass.png` 是不含文字的 Golden 基线：圆角玻璃面板覆盖颜色边界与条纹。仅在有意修改视觉输出时重新生成：

```sh
MYGO_UPDATE_GOLDEN=1 go test -run TestGoldenGlass .
```

交互测试使用 `ui.NewTester` 的虚拟时钟，覆盖点击、键盘范围、无障碍角色与数值，不使用真实时间等待。

## 平台说明

- GPU 渲染器逐像素执行着色器，开销很小；CPU 回退与 `ui.Tester` 采用解释执行，因此整窗玻璃在该路径较慢，测试使用小窗口。
- `BackdropBlur` 会按模糊的触达范围扩大捕获的背景，从而为透镜留出边距并避免边缘变淡，对应参考库按模糊半径扩展图层。
- 外投影绘制在表面下方的场景中，因此实时背景会包含它：与参考库（其背景图层不包含元素自身装饰）相比，玻璃在阴影附近会略暗几个百分点。
- 不支持任意 SDF 形状；透镜作用于圆角矩形与胶囊，与参考库透镜接受的形状一致。

## 移植说明

[docs/porting.zh-CN.md](docs/porting.zh-CN.md) 将参考库的每一部分映射到本库，并列出有意保留的差异。英文版见 [docs/porting.md](docs/porting.md)。

## 许可

Apache-2.0，Copyright 2026 Glassous。着色器数学与材质合成方式源自 Kyant 的 AndroidLiquidGlass（Apache-2.0）；见 [NOTICE](NOTICE)。
