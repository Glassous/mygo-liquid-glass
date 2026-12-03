// Package liquidglass draws Liquid Glass in MyGo apps: what is painted
// behind an element shows through it, blurred and bent near its rim as
// through a lens, lit along a hairline highlight, and toned by a color
// filter.
//
// The package is a native Go port of the backdrop engine of Kyant's
// AndroidLiquidGlass (github.com/Kyant0/AndroidLiquidGlass, Apache-2.0):
// the same backdrop-and-effects pipeline, the same rounded-rectangle signed
// distance field, the same circle-mapped refraction with optional depth and
// chromatic dispersion, and the same highlight, shadow and inner-shadow
// composition. Shaders are written in the Kage dialect of package
// github.com/egoist/mygo/ui/shader, so one code path draws on Metal,
// Direct3D 11, OpenGL, WebGL 2 and the CPU.
//
// A glass surface is a ui.Material: give an element radii, a shape and the
// effects, and its children draw over the glass:
//
//	el := ui.Row(c).Size(160, 48).Radius(24)
//	el.Material(liquidglass.Glass{
//		Shape:   liquidglass.CapsuleShape(),
//		Effects: liquidglass.DefaultEffects(),
//	})
//
// Material.PaintMaterial samples the window's backdrop, which the renderer
// captures for the element, so the glass follows everything painted behind
// it, including other glass, as a layer backdrop does in the reference
// library. CanvasBackdrop paints an app's own scene under the glass first,
// and EmptyBackdrop draws the tinted surface alone.
//
// The package also ships four ready-made controls built on it: Button,
// Toggle, Slider and BottomTabs.
package liquidglass
