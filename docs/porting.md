# Porting AndroidLiquidGlass to MyGo

This document maps every part of Kyant's AndroidLiquidGlass backdrop engine
(Apache-2.0) to its Go counterpart here, and lists the deliberate
deviations. The goal is a 1:1 port of the rendering principle, not of the
Compose API surface.

## Mapping

| Reference (Kotlin / Compose) | Here (Go / MyGo) |
| --- | --- |
| `Backdrop` interface | `liquidglass.Backdrop` with `WindowBackdrop`, `CanvasBackdrop` and `EmptyBackdrop` |
| `LayerBackdrop` (records a page layer, offsets it to the element) | `WindowBackdrop` (the renderer captures what is behind the element, already aligned) |
| `rememberCombinedBackdrop(a, b)` | Not needed: the live backdrop already includes every earlier layer, including other glass |
| `CanvasBackdrop` (draws a local scene) | `CanvasBackdrop{Draw: func(p, box)}` painted under the surface and sampled live |
| `EmptyBackdrop` | `EmptyBackdrop{}` |
| `Modifier.drawBackdrop(backdrop, shape, effects, highlight, shadow, innerShadow, ...)` | `Element.Material(liquidglass.Glass{...})` |
| `BackdropEffectScope` and the effect chain | `liquidglass.Effects{Blur, Lens, Color}` |
| `effects.blur(radius)` | `Effects.Blur`, passed as `shader.Options.BackdropBlur` |
| `effects.lens(height, amount, depthEffect, chromaticAberration)` | `Effects.Lens{Height, Amount, Depth, ChromaticAberration}` |
| `effects.vibrancy()` / `opacity()` / `colorControls()` / `colorFilter()` | `VibrancyColorMatrix()`, `OpacityColorMatrix()`, `ColorControls()`, `ColorMatrix` |
| `effects.runtimeShaderEffect(key, agsl, name) { ... }` | The Kage shader in `shader.go`; apps can use `ui/shader` directly for their own passes |
| Skia `RuntimeEffect` + `RuntimeShaderBuilder` | `ui/shader.Compile` and `shader.Values` |
| Skia `ImageFilter` chain (`makeCompose`, `makeRuntimeShader`, `makeColorFilter`) | One fused Kage `Fragment` shader with uniforms |
| `RoundedRectSDF`, `radiusAt`, `circleMap`, `gradSdRoundedRect` | Identical functions in `shader.go`, in DIP space |
| `RoundedRectRefractionShaderString` | The `RefractionHeight` / `RefractionAmount` / `DepthEffect` path |
| `RoundedRectRefractionWithDispersionShaderString` (seven taps) | The `ChromaticAberration` path, with the same tap offsets and channel weights |
| `Highlight` + `HighlightStyle` (`Default`, `Ambient`, `Plain`) | `liquidglass.Highlight` and `DefaultHighlight`, `AmbientHighlight`, `PlainHighlight` |
| `DefaultHighlightShaderString` / `AmbientHighlightShaderString` | The same SDF-gradient and angle math in the fused shader |
| `Shadow` (outer) | `liquidglass.Shadow`, painted with `Painter.Shadow` |
| `InnerShadow` + `InnerShadowModifier` (blurred crescent clipped to the shape) | `liquidglass.InnerShadow`, evaluated from the shifted SDF in the shader |
| `Highlight.Ambient.width / 1.5`, `blurRadius / 1.5` in the catalog | The same divisions in `Toggle` and `Slider` |
| `Capsule`, `RoundedRectangularShape`, `CornerBasedShape` | `CapsuleShape()`, `Rounded()`, `Corners()`, and the element's `Radius` as fallback |
| `LiquidButton`, `LiquidToggle`, `LiquidSlider`, `LiquidBottomTabs` | `Button`, `Toggle`, `Slider`, `BottomTabs` |
| Compose `Animatable` / `spring(0.5, 300)` | `ui.Element.AnimateTo` with `motion.Press()` = `c = 2·0.5·√300` |
| `DampedDragAnimation` | `Element.Dragged`, `Element.PointerPosition`, `Element.AnimateTo` |

## How the shader is composed

The reference builds a chain of Skia image filters. MyGo exposes one
backdrop shader per element, so the chain is fused:

1. The renderer captures the backdrop and blurs it by `Effects.Blur`
   (`BackdropBlur`), expanding the capture by the blur's reach. This is the
   reference's padding: the lens only samples inward, so the blur alone
   decides how much extra backdrop is needed.
2. `Fragment` computes the rounded-rectangle SDF with four corner radii,
   then the circle-mapped displacement `d = (1 - √(1 - u²)) · -amount`
   and the gradient `normalize(gradSd + depth · normalize(centered))`.
3. Chromatic aberration takes the seven dispersed taps with the reference's
   weights, in premultiplied space.
4. The color matrix unpremultiplies, applies the 4x5 matrix and clamps, as
   Skia's color filter does; `Tint` and `Surface` composite over the result.
5. The inner shadow is `1 - coverage(shape shifted by the offset)`, smoothed
   by the radius; the rim highlight uses the SDF gradient, the light angle
   and the falloff; both are clipped to the shape's coverage.
6. The result is premultiplied by the antialiased coverage.

## Deliberate deviations

- **Fused stage order.** The reference applies effects in call order. Here
  the stage order is blur → lens → color filter. Blur and a linear color
  matrix commute; intermediate 8-bit clamping is the only difference. A lens
  declared before a blur would differ, which no catalog component does.
- **Outer shadow and the backdrop.** MyGo's live backdrop is the scene
  before the glass op, so a shadow painted by `PaintMaterial` is sampled by
  the glass. The reference's layer backdrop excludes the element's own
  shadow. The visible effect is a few percent of extra darkening near the
  shadow.
- **Canvas backdrop.** The reference samples a local recorded canvas. Here
  the app's scene is painted under the surface, clipped to the surface's
  largest corner radius, and sampled live; this keeps the renderer's blur
  and the automatic alignment. A shape whose corners differ a lot can clip
  the canvas slightly at its sharpest corner.
- **Highlight and inner shadow over content.** The reference draws both over
  the element's content after `drawContent`. Here they are part of the
  material, under the children, so text and icons are never dimmed or lit by
  the rim. A caller that wants the reference's order can paint its own
  content with `DrawOver` or use `ui/shader` directly.
- **Highlight stroke.** The reference strokes with `ceil(width·scale)·2`
  and blurs with a mask filter; here the rim is at least one device pixel
  wide and its falloff is analytic. The parameter meanings
  (`Width`, `Blur`, `Falloff`, `Angle`, `Alpha`) are kept.
- **Outer shadow corners.** `Painter.Shadow` takes one radius; the material
  passes the largest corner radius. The reference blurs the exact outline.
- **Arbitrary shapes.** The lens and inner shadow work on rounded
  rectangles and capsules, as the reference lens does (it throws for other
  SDFs). Arbitrary `ui.Path` fills cannot read the backdrop in MyGo.
- **Layer scaling.** The reference scales and stretches the whole glass
  layer with `layerBlock` while pressed and dragged. The components animate
  the thumb's position, surface opacity, lens and highlight instead; the
  velocity-based squash is omitted.
- **Tint blend mode.** The reference `LiquidButton` can draw its tint with
  `BlendMode.Hue`. Here `Tint` is a normal alpha composite; use
  `ColorControls` for saturation.
- **Interactive glow.** The reference's `InteractiveHighlight` is a second
  runtime shader drawn over the glass. Here it is folded into the same
  fragment shader as `InteractiveAlpha` and a pointer position, with the
  same 0.08 flat and 0.15 radial terms.
