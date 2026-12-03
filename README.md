# mygo-liquid-glass

[English](README.md) | [简体中文](README.zh-CN.md)

Repository: [github.com/Glassous/mygo-liquid-glass](https://github.com/Glassous/mygo-liquid-glass)

Native Liquid Glass for [MyGo](https://github.com/egoist/mygo), in pure Go with no cgo and no WebView. The library is a Go port of the backdrop engine of [Kyant's AndroidLiquidGlass](https://github.com/Kyant0/AndroidLiquidGlass) (Apache-2.0): the same backdrop-and-effects pipeline, the same rounded-rectangle signed distance field, the same circle-mapped refraction with optional depth and chromatic dispersion, and the same highlight, shadow and inner-shadow composition.

The shaders are written in the Kage dialect of MyGo's `ui/shader`, so one code path draws on Metal, Direct3D 11, OpenGL, WebGL 2 and the CPU fallback.

## Install

```sh
go get github.com/Glassous/mygo-liquid-glass
```

Go 1.27.3 or later, with `github.com/egoist/mygo` as the UI toolkit.

## Quick start

A glass surface is a `ui.Material`. Give an element a shape, a radius and the effects, and its children draw over the glass:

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

What the window painted behind the element shows through, blurred by `Effects.Blur`, bent near the rim by `Effects.Lens`, and filtered by `Effects.Color`. The renderer captures the backdrop for the element, so the glass follows scrolling content, other glass and the app's background.

## Effects

```go
liquidglass.Effects{
    Blur: 2, // Gaussian sigma in DIPs
    Lens: liquidglass.Lens{
        Height:               12, // how far the refraction reaches, in DIPs
        Amount:               24, // the largest inward bend, in DIPs
        Depth:                false,
        ChromaticAberration:  false, // seven dispersed taps
    },
    Color: liquidglass.VibrancyColorMatrix(),
}
```

Color filters are 4x5 matrices in row-major order, with constants in 0..1:

```go
m := liquidglass.ColorControls(0, 1, 1.5).Then(liquidglass.OpacityColorMatrix(0.9))
```

`SaturationColorMatrix`, `OpacityColorMatrix`, `ColorControls` and `VibrancyColorMatrix` are provided. The zero matrix is identity.

The renderer applies the stages in the order blur, lens, color filter. The reference applies them in call order; blur and a linear color filter commute, so the fused order matches except for intermediate clamping.

## Highlights and shadows

```go
h := liquidglass.DefaultHighlight()  // white hairline facing 45 degrees
a := liquidglass.AmbientHighlight()  // lit side only
p := liquidglass.PlainHighlight()    // even hairline

shadow := liquidglass.DefaultShadow()      // outer drop shadow
inner := liquidglass.DefaultInnerShadow()  // inner edge shadow
```

`Highlight` has `Width`, `Blur`, `Alpha`, `Color`, `Angle` and `Falloff`. The shader keeps the rim at least one device pixel wide, as the reference rounds its stroke up, so the line never stipples.

## Backdrops

| Backdrop | What it samples |
| --- | --- |
| `WindowBackdrop{}` (or nil) | Everything the window painted behind the surface. This is the reference `LayerBackdrop`, and it composes with other glass automatically. |
| `CanvasBackdrop{Draw: fn}` | An app-painted scene drawn under the surface and then sampled, as the reference `CanvasBackdrop` draws its own canvas. |
| `EmptyBackdrop{}` | Nothing: the tint and surface color alone, as the reference `EmptyBackdrop`. |

```go
liquidglass.Glass{
    Backdrop: liquidglass.CanvasBackdrop{Draw: func(p *ui.Painter, r ui.Rect) {
        p.Fill(r, ui.RGB(240, 90, 40), 24)
    }},
    Effects: liquidglass.DefaultEffects(),
}
```

## Tint and surface

`Tint` colors the glass by its alpha; `Surface` paints a container color over it, as the reference `onDrawSurface` does. A surface of `ui.RGBA(250, 250, 250, 0.4)` gives the frosted capsule look of the reference bottom tabs; a transparent one leaves the glass clear.

## Components

The package ships the four reference catalog controls, built on the material:

```go
// 48 DIP capsule with an interactive glow.
if liquidglass.Button(c, "Open").Clicked() {
    app.open()
}

// Capsule switch; click, Space or a horizontal drag toggles it.
liquidglass.Toggle(c, &app.wifi, liquidglass.ToggleOptions{Label: "Wi-Fi"})

// Track and lens thumb; click, drag, arrows, Page Up/Down, Home and End.
liquidglass.Slider(c, &app.volume, liquidglass.SliderOptions{
    Label: "Volume", Min: 0, Max: 100, Step: 1,
})

// Selected capsule that slides and becomes a lens while pressed.
liquidglass.BottomTabs(c, &app.tab, []string{"Home", "Search", "Library"},
    liquidglass.BottomTabsOptions{Label: "Sections"})
```

All four report `Clicked` where they take a click, use the theme's accent and text colors, mirror right to left, and expose switch, slider and tab roles with labels and values to assistive technology.

## Gallery

```sh
CGO_ENABLED=0 go run ./examples/gallery
```

The gallery draws a moving background of soft color fields and a striped panel, with glass cards, buttons, a toggle, two sliders and bottom tabs over it, so the blur, refraction, dispersion and highlight are visible.

## Tests and gates

```sh
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
go tool mygo vet
CGO_ENABLED=0 go test -count=1 ./...
```

`testdata/glass.png` is a text-free golden baseline of a rounded glass panel over a color boundary and stripes. Regenerate it only for an intended visual change:

```sh
MYGO_UPDATE_GOLDEN=1 go test -run TestGoldenGlass .
```

The interaction tests drive the controls with `ui.NewTester`'s virtual clock and check clicks, keyboard ranges, accessibility roles and values. There is no wall-clock sleep.

## Platform notes

- The GPU renderers draw the shader per pixel cheaply. The CPU fallback, and `ui.Tester`, interpret it, so a full-window glass surface is slow there; the tests use small windows.
- `BackdropBlur` also widens the captured backdrop by the blur's reach, which pads the lens and keeps the edges from fading, as the reference pads its layer by the blur radius.
- The outer shadow is painted into the scene under the surface, and the live backdrop therefore includes it: the glass is a few percent darker near a shadow than the reference, whose backdrop layer excludes the element's own decorations.
- Arbitrary SDF shapes are not supported; the lens works on rounded rectangles and capsules, exactly the shapes the reference lens accepts.

## Porting notes

[docs/porting.md](docs/porting.md) maps each part of the reference library to this one and lists the deliberate deviations. The Chinese version is [docs/porting.zh-CN.md](docs/porting.zh-CN.md).

## License

Apache-2.0, Copyright 2026 Glassous. The shader math and the material composition are derived from Kyant's AndroidLiquidGlass (Apache-2.0); see [NOTICE](NOTICE).
