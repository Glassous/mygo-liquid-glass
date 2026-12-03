# 将 AndroidLiquidGlass 移植到 MyGo

本文档将 Kyant 的 AndroidLiquidGlass backdrop 引擎（Apache-2.0）的每个部分映射到本仓库的 Go 实现，并列出有意保留的差异。目标是渲染原理的 1:1 复刻，而不是 Compose API 表面的复刻。

## 映射

| 参考实现（Kotlin / Compose） | 本库（Go / MyGo） |
| --- | --- |
| `Backdrop` 接口 | `liquidglass.Backdrop`，含 `WindowBackdrop`、`CanvasBackdrop` 与 `EmptyBackdrop` |
| `LayerBackdrop`（录制页面图层并按元素位置偏移） | `WindowBackdrop`（渲染器捕获元素背后内容，天然对齐） |
| `rememberCombinedBackdrop(a, b)` | 无需：实时背景已包含此前绘制的所有内容，包括其他玻璃 |
| `CanvasBackdrop`（绘制局部场景） | `CanvasBackdrop{Draw: func(p, box)}`，在表面下绘制后被实时采样 |
| `EmptyBackdrop` | `EmptyBackdrop{}` |
| `Modifier.drawBackdrop(backdrop, shape, effects, highlight, shadow, innerShadow, ...)` | `Element.Material(liquidglass.Glass{...})` |
| `BackdropEffectScope` 与效果链 | `liquidglass.Effects{Blur, Lens, Color}` |
| `effects.blur(radius)` | `Effects.Blur`，作为 `shader.Options.BackdropBlur` 传入 |
| `effects.lens(height, amount, depthEffect, chromaticAberration)` | `Effects.Lens{Height, Amount, Depth, ChromaticAberration}` |
| `effects.vibrancy()` / `opacity()` / `colorControls()` / `colorFilter()` | `VibrancyColorMatrix()`、`OpacityColorMatrix()`、`ColorControls()`、`ColorMatrix` |
| `effects.runtimeShaderEffect(key, agsl, name) { ... }` | `shader.go` 中的 Kage 着色器；应用可直接使用 `ui/shader` 编写自己的通道 |
| Skia `RuntimeEffect` + `RuntimeShaderBuilder` | `ui/shader.Compile` 与 `shader.Values` |
| Skia `ImageFilter` 链（`makeCompose`、`makeRuntimeShader`、`makeColorFilter`） | 一个带 uniform 的融合 Kage `Fragment` 着色器 |
| `RoundedRectSDF`、`radiusAt`、`circleMap`、`gradSdRoundedRect` | `shader.go` 中同名函数，使用 DIP 坐标 |
| `RoundedRectRefractionShaderString` | `RefractionHeight` / `RefractionAmount` / `DepthEffect` 路径 |
| `RoundedRectRefractionWithDispersionShaderString`（七次采样） | `ChromaticAberration` 路径，采样偏移与通道权重一致 |
| `Highlight` + `HighlightStyle`（`Default`、`Ambient`、`Plain`） | `liquidglass.Highlight` 与 `DefaultHighlight`、`AmbientHighlight`、`PlainHighlight` |
| `DefaultHighlightShaderString` / `AmbientHighlightShaderString` | 融合着色器中相同的 SDF 梯度与角度数学 |
| `Shadow`（外阴影） | `liquidglass.Shadow`，通过 `Painter.Shadow` 绘制 |
| `InnerShadow` + `InnerShadowModifier`（裁剪到形状内的模糊月牙） | `liquidglass.InnerShadow`，由平移后的 SDF 在着色器中求值 |
| 目录组件中的 `Highlight.Ambient.width / 1.5`、`blurRadius / 1.5` | `Toggle` 与 `Slider` 中同样的除法 |
| `Capsule`、`RoundedRectangularShape`、`CornerBasedShape` | `CapsuleShape()`、`Rounded()`、`Corners()`，以及元素的 `Radius` 作为回退 |
| `LiquidButton`、`LiquidToggle`、`LiquidSlider`、`LiquidBottomTabs` | `Button`、`Toggle`、`Slider`、`BottomTabs` |
| Compose `Animatable` / `spring(0.5, 300)` | `ui.Element.AnimateTo` 配合 `motion.Press()` = `c = 2·0.5·√300` |
| `DampedDragAnimation` | `Element.Dragged`、`Element.PointerPosition`、`Element.AnimateTo` |

## 着色器的组合方式

参考库构建 Skia 图像滤镜链。MyGo 为每个元素只提供一个背景着色器，因此效果链被融合：

1. 渲染器捕获背景并按 `Effects.Blur`（`BackdropBlur`）模糊，同时按模糊触达范围扩大捕获区域。这对应参考库的内边距：透镜只向内采样，因此只需模糊决定额外背景的范围。
2. `Fragment` 用四个角半径计算圆角矩形 SDF，再计算圆形映射位移 `d = (1 - √(1 - u²)) · -amount` 与梯度 `normalize(gradSd + depth · normalize(centered))`。
3. 色散路径按参考库的偏移与权重取七个采样，在预乘空间中累加。
4. 颜色矩阵先解预乘，再应用 4x5 矩阵并钳制，与 Skia 颜色滤镜一致；`Tint` 与 `Surface` 叠加在其上。
5. 内阴影为 `1 - 平移后形状的覆盖率`，按半径平滑；边缘高光使用 SDF 梯度、光照角度与衰减；二者都裁剪在形状覆盖率内。
6. 最终结果乘以抗锯齿覆盖率并预乘。

## 有意保留的差异

- **融合阶段顺序。** 参考库按调用顺序应用效果。这里固定为「模糊 → 透镜 → 颜色滤镜」。模糊与线性颜色矩阵可交换，唯一差异是中间 8 位钳制；把透镜声明在模糊之前的组合会不同，但参考目录组件没有这种用法。
- **外阴影与背景。** MyGo 的实时背景是玻璃绘制之前的场景，因此 `PaintMaterial` 绘制的外阴影会被玻璃采样。参考库的图层背景不包含元素自身的阴影。可见影响是玻璃在阴影附近略暗几个百分点。
- **画布背景。** 参考库采样本地录制的画布。这里将应用场景绘制在表面下方，按表面最大圆角裁剪，再进行实时采样；这样保留了渲染器模糊与自动对齐。四角差异较大的形状可能在最尖的角处轻微裁掉画布。
- **高光与内阴影位于内容之下。** 参考库在 `drawContent` 之后把二者绘制在元素内容之上；这里它们属于材质，绘制在子元素之下，因此文字与图标不会被边缘高光提亮或被内阴影压暗。需要参考顺序的调用方可使用 `DrawOver` 自行绘制内容，或直接使用 `ui/shader`。
- **高光描边。** 参考库使用 `ceil(width·scale)·2` 描边并配合 mask filter 模糊；这里边缘至少一个设备像素宽，衰减为解析式，参数含义（`Width`、`Blur`、`Falloff`、`Angle`、`Alpha`）保持一致。
- **外阴影圆角。** `Painter.Shadow` 只接受一个半径，材质传入最大圆角半径；参考库模糊精确轮廓。
- **任意形状。** 透镜与内阴影只支持圆角矩形与胶囊，与参考库透镜一致（其他 SDF 会抛错）。MyGo 中读取背景的着色器也不能填充任意 `ui.Path`。
- **图层缩放。** 参考库按压与拖动时用 `layerBlock` 缩放、拉伸整个玻璃图层。这里的组件改为动画化滑块位置、表面透明度、透镜与高光，省略了基于速度的挤压。
- **着色混合模式。** 参考库 `LiquidButton` 可用 `BlendMode.Hue` 绘制着色；这里的 `Tint` 为普通 alpha 合成，饱和度请使用 `ColorControls`。
- **交互光晕。** 参考库的 `InteractiveHighlight` 是第二个 runtime shader 叠加在玻璃上；这里合并进同一 `Fragment` 着色器，通过 `InteractiveAlpha` 与指针位置实现相同的 0.08 均匀项与 0.15 径向项。
