package liquidglass

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"github.com/Glassous/mygo-liquid-glass/motion"
)

// Glass is a Liquid Glass surface and a ui.Material: Element.Material
// fills the element's background with it, and the element's children draw
// over it.
//
//	ui.Box(c).Size(160, 48).Radius(24).
//		Material(liquidglass.Glass{
//			Shape:       liquidglass.CapsuleShape(),
//			Effects:     liquidglass.DefaultEffects(),
//			Highlight:   highlight,
//		})
//
// What the window painted under the element shows through, blurred and
// refracted by Effects, toned by Tint and Surface, and lit by Highlight.
type Glass struct {
	// Shape is the rounded rectangle the surface fills. The zero value
	// takes the element's radii.
	Shape Shape
	// Effects is the blur, lens and color filter applied to the backdrop.
	Effects Effects
	// Backdrop is what the surface samples. Nil means WindowBackdrop.
	Backdrop Backdrop
	// Highlight lights the rim; nil draws none.
	Highlight *Highlight
	// Shadow draws a drop shadow behind the surface; nil draws none.
	Shadow *Shadow
	// InnerShadow darkens the inside edge; nil draws none.
	InnerShadow *InnerShadow
	// Tint colors the surface, composited over the backdrop by its alpha.
	Tint ui.Color
	// Surface paints over the tint, as a container color does; its alpha
	// decides how much of the glass shows. Left transparent, the glass is
	// clear.
	Surface ui.Color
	// Interactive makes the surface glow where the pointer presses it, as
	// the reference interactive glass does.
	Interactive bool
	// ReduceMotion snaps the interactive glow instead of springing it.
	ReduceMotion bool

	interactive float32
	pointerX    float32
	pointerY    float32
	hasPointer  bool
}

type interactiveKey struct{}

// BuildMaterial follows the press of an interactive glass: the glow
// springs up while the pointer holds the element, and follows the pointer.
// It implements ui.MaterialBuilder.
func (g Glass) BuildMaterial(e ui.Element) ui.Material {
	if !g.Interactive {
		return g
	}
	target := float32(0)
	if e.Pressed() {
		target = 1
	}
	g.interactive = e.AnimateTo(interactiveKey{}, target, motion.Resolve(motion.Press(), g.ReduceMotion))
	if e.Pressed() {
		if x, y, over := e.PointerPosition(); over {
			g.pointerX, g.pointerY, g.hasPointer = x, y, true
		}
	}
	return g
}

// PaintMaterial paints the glass over box, rounded by radii, under the
// element's children. It implements ui.Material.
func (g Glass) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if !finitePositive(box.W) || !finitePositive(box.H) {
		return
	}
	shapeRadii := g.Shape.resolved(box.W, box.H, radii)
	maxR := maxRadius(shapeRadii)

	if g.Shadow != nil {
		s := *g.Shadow
		alpha := clampF32(s.Alpha, 0, 1)
		if alpha > 0 && s.Color.A > 0 && s.Radius >= 0 {
			p.Shadow(box, maxR, s.OffsetX, s.OffsetY, max(s.Radius, 0), 0, s.Color.Alpha(alpha))
		}
	}

	backdrop := g.Backdrop
	if backdrop == nil {
		backdrop = WindowBackdrop{}
	}
	paintBackdrop(p, backdrop, box, maxR)

	live := samplesBackdrop(backdrop)
	var (
		sh *shader.Shader
		u  uniforms
	)
	if live {
		sh, u = liveProgram.get()
	} else {
		sh, u = solidProgram.get()
	}

	values := sh.NewValues()
	values.Vec2(u.size, box.W, box.H)
	values.Floats(u.radii, shapeRadii[0], shapeRadii[1], shapeRadii[2], shapeRadii[3])

	lens := g.Effects.Lens
	height := max(lens.Height, 0)
	amount := max(lens.Amount, 0)
	values.Float(u.refractionHeight, height)
	values.Float(u.refractionAmount, amount)
	values.Float(u.depthEffect, boolFloat(lens.Depth))
	values.Float(u.chromaticAberration, boolFloat(lens.ChromaticAberration))

	matrix := g.Effects.Color
	if matrix.isZero() {
		matrix = IdentityColorMatrix()
	}
	values.Floats(u.colorMatrix, matrix[:]...)

	values.Color(u.tint, g.Tint)
	values.Color(u.surface, g.Surface)

	highlight := Highlight{Style: NoHighlight}
	if g.Highlight != nil {
		highlight = *g.Highlight
	}
	values.Float(u.highlightStyle, float32(highlight.Style))
	values.Color(u.highlightColor, highlight.Color)
	values.Float(u.highlightWidth, max(highlight.Width, 0))
	values.Float(u.highlightBlur, max(highlight.Blur, 0))
	values.Float(u.highlightAngle, highlight.Angle*float32(math.Pi)/180)
	values.Float(u.highlightFalloff, max(highlight.Falloff, 0.01))
	values.Float(u.hlAlpha, clampF32(highlight.Alpha, 0, 1))

	inner := InnerShadow{}
	if g.InnerShadow != nil {
		inner = *g.InnerShadow
	}
	values.Color(u.innerColor, inner.Color)
	values.Float(u.innerRadius, max(inner.Radius, 0))
	values.Vec2(u.innerOffset, inner.OffsetX, inner.OffsetY)
	values.Float(u.innerAlpha, clampF32(inner.Alpha, 0, 1))

	px, py := box.W/2, box.H/2
	if g.hasPointer {
		px, py = g.pointerX, g.pointerY
	}
	values.Vec2(u.interactivePos, px, py)
	values.Float(u.interactiveAlpha, clampF32(g.interactive, 0, 1))

	opts := shader.Options{Values: values}
	if live {
		opts.BackdropBlur = max(g.Effects.Blur, 0)
	}
	sh.Draw(p, box, opts)
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
