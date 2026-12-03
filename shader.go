package liquidglass

import (
	"sync"

	"github.com/egoist/mygo/ui/shader"
)

// The shader body below is a Go-syntax Kage translation of the AGSL
// refraction, dispersion, highlight and shadow shaders of Kyant's
// AndroidLiquidGlass backdrop library. Coordinates are DIPs from the
// surface's top-left corner, as Material painting receives them.
const glassShaderBody = `package main

var ShapeSize vec2
var CornerRadii vec4
var RefractionHeight float
var RefractionAmount float
var DepthEffect float
var ChromaticAberration float
var ColorMatrix [20]float
var Tint vec4
var Surface vec4
var HighlightStyle float
var HighlightColor vec4
var HighlightWidth float
var HighlightBlur float
var HighlightAngle float
var HighlightFalloff float
var HighlightAlpha float
var InnerColor vec4
var InnerRadius float
var InnerOffset vec2
var InnerAlpha float
var InteractivePos vec2
var InteractiveAlpha float

// radiusAt returns the corner radius of the quadrant p lies in, in the
// order top-left, top-right, bottom-right, bottom-left.
func radiusAt(p vec2, radii vec4) float {
	if p.x >= 0.0 {
		if p.y <= 0.0 {
			return radii.y
		}
		return radii.z
	}
	if p.y <= 0.0 {
		return radii.x
	}
	return radii.w
}

// sdRoundRect returns the signed distance from p to a rounded rectangle
// centered at the origin with half extents halfSize: negative inside.
func sdRoundRect(p vec2, halfSize vec2, radii vec4) float {
	r := radiusAt(p, radii)
	q := vec2(abs(p.x)-halfSize.x+r, abs(p.y)-halfSize.y+r)
	mx := max(q.x, 0.0)
	my := max(q.y, 0.0)
	outside := sqrt(mx*mx+my*my) - r
	inside := min(max(q.x, q.y), 0.0)
	return outside + inside
}

// gradSdRoundRect returns the outward unit gradient of sdRoundRect at p,
// with every corner rounded by the single radius gradRadius.
func gradSdRoundRect(p vec2, halfSize vec2, gradRadius float) vec2 {
	q := vec2(abs(p.x)-halfSize.x+gradRadius, abs(p.y)-halfSize.y+gradRadius)
	if q.x >= 0.0 || q.y >= 0.0 {
		m := vec2(max(q.x, 0.0), max(q.y, 0.0))
		l := sqrt(m.x*m.x + m.y*m.y)
		if l < 0.00001 {
			return vec2(0.0, 0.0)
		}
		return vec2(sign(p.x)*m.x/l, sign(p.y)*m.y/l)
	}
	gx := 0.0
	if q.x >= q.y {
		gx = 1.0
	}
	return vec2(sign(p.x)*gx, sign(p.y)*(1.0-gx))
}

func safeNormalize(v vec2) vec2 {
	l := length(v)
	if l < 0.00001 {
		return vec2(0.0, 0.0)
	}
	return v / l
}

func circleMap(x float) float {
	return 1.0 - sqrt(max(1.0-x*x, 0.0))
}

// applyColorMatrix takes a premultiplied color through the 4x5 color
// matrix and returns a straight color, as Skia's color matrix filter does.
func applyColorMatrix(c vec4) vec4 {
	var s vec3
	if c.a > 0.0 {
		s = c.rgb / c.a
	}
	r := ColorMatrix[0]*s.x + ColorMatrix[1]*s.y + ColorMatrix[2]*s.z + ColorMatrix[3]*c.a + ColorMatrix[4]
	g := ColorMatrix[5]*s.x + ColorMatrix[6]*s.y + ColorMatrix[7]*s.z + ColorMatrix[8]*c.a + ColorMatrix[9]
	b := ColorMatrix[10]*s.x + ColorMatrix[11]*s.y + ColorMatrix[12]*s.z + ColorMatrix[13]*c.a + ColorMatrix[14]
	a := ColorMatrix[15]*s.x + ColorMatrix[16]*s.y + ColorMatrix[17]*s.z + ColorMatrix[18]*c.a + ColorMatrix[19]
	return vec4(clamp(r, 0.0, 1.0), clamp(g, 0.0, 1.0), clamp(b, 0.0, 1.0), clamp(a, 0.0, 1.0))
}

// over composites top over c, both straight colors.
func over(c vec4, top vec4) vec4 {
	a := top.a + c.a*(1.0-top.a)
	if a <= 0.0 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}
	rgb := (top.rgb*top.a + c.rgb*c.a*(1.0-top.a)) / a
	return vec4(rgb.x, rgb.y, rgb.z, a)
}

func Fragment(dst vec4, pos vec2) vec4 {
	if ShapeSize.x <= 0.0 || ShapeSize.y <= 0.0 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}
	halfSize := ShapeSize * 0.5
	centered := pos - halfSize
	sd := sdRoundRect(centered, halfSize, CornerRadii)
	cov := clamp(0.5-sd*pixelScale(), 0.0, 1.0)
	if cov <= 0.0 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}

	// Refraction: bend the backdrop inward near the rim, as the reference
	// lens does, with an optional pull toward the center (depth) and seven
	// dispersed taps (chromatic aberration).
	samplePos := pos
	disperse := vec2(0.0, 0.0)
	if RefractionHeight > 0.0 && RefractionAmount > 0.0 {
		if -sd < RefractionHeight {
			depth := min(sd, 0.0)
			u := 1.0 + depth/RefractionHeight
			d := circleMap(u) * -RefractionAmount
			cornerRadius := radiusAt(centered, CornerRadii)
			gradRadius := min(cornerRadius*1.5, min(halfSize.x, halfSize.y))
			grad := safeNormalize(gradSdRoundRect(centered, halfSize, gradRadius) + DepthEffect*safeNormalize(centered))
			samplePos = pos + d*grad
			disperse = d * grad * (ChromaticAberration * centered.x * centered.y / (halfSize.x * halfSize.y))
		}
	}

	var sampled vec4
	if ChromaticAberration > 0.5 {
		var acc vec4
		red := sampleSource(samplePos + disperse)
		acc.r += red.r / 3.5
		acc.a += red.a / 7.0
		orange := sampleSource(samplePos + disperse*(2.0/3.0))
		acc.r += orange.r / 3.5
		acc.g += orange.g / 7.0
		acc.a += orange.a / 7.0
		yellow := sampleSource(samplePos + disperse*(1.0/3.0))
		acc.r += yellow.r / 3.5
		acc.g += yellow.g / 3.5
		acc.a += yellow.a / 7.0
		green := sampleSource(samplePos)
		acc.g += green.g / 3.5
		acc.a += green.a / 7.0
		cyan := sampleSource(samplePos - disperse*(1.0/3.0))
		acc.g += cyan.g / 3.5
		acc.b += cyan.b / 3.0
		acc.a += cyan.a / 7.0
		blue := sampleSource(samplePos - disperse*(2.0/3.0))
		acc.b += blue.b / 3.0
		acc.a += blue.a / 7.0
		purple := sampleSource(samplePos - disperse)
		acc.r += purple.r / 7.0
		acc.b += purple.b / 3.0
		acc.a += purple.a / 7.0
		sampled = acc
	} else {
		sampled = sampleSource(samplePos)
	}

	c := applyColorMatrix(sampled)
	if Tint.a > 0.0 {
		c = over(c, Tint)
	}
	if Surface.a > 0.0 {
		c = over(c, Surface)
	}

	if InnerAlpha > 0.0 && InnerColor.a > 0.0 {
		shifted := pos - InnerOffset - halfSize
		sdShift := sdRoundRect(shifted, halfSize, CornerRadii)
		r := max(InnerRadius, 0.001)
		mask := smoothstep(-r, r, sdShift)
		a := mask * InnerColor.a * InnerAlpha
		c = over(c, vec4(InnerColor.rgb, a))
	}

	if HighlightStyle > 0.5 && HighlightAlpha > 0.0 {
		t := max(-sd, 0.0)
		// A rim thinner than a pixel would stipple along the edge: keep it
		// at least one device pixel wide, as the reference rounds its
		// stroke up.
		w := max(HighlightWidth, 1.0/pixelScale())
		b := max(HighlightBlur, 0.001)
		lo := max(w*0.5-b, 0.0)
		hi := w*0.5 + b
		rim := 1.0 - smoothstep(lo, hi, t)
		cornerRadius := radiusAt(centered, CornerRadii)
		gradRadius := min(cornerRadius*1.5, min(halfSize.x, halfSize.y))
		grad := gradSdRoundRect(centered, halfSize, gradRadius)
		normal := vec2(cos(HighlightAngle), sin(HighlightAngle))
		dotVal := dot(grad, normal)
		if HighlightStyle < 1.5 {
			intensity := pow(abs(dotVal), HighlightFalloff)
			c.rgb += HighlightColor.rgb * HighlightColor.a * intensity * rim * HighlightAlpha
		} else if HighlightStyle < 2.5 {
			mask := 0.0
			if dotVal >= 0.0 {
				mask = 1.0
			}
			a := mask * HighlightColor.a * rim * HighlightAlpha
			c.rgb = mix(c.rgb, vec3(1.0, 1.0, 1.0), a)
		} else {
			c.rgb += HighlightColor.rgb * HighlightColor.a * rim * HighlightAlpha
		}
	}

	if InteractiveAlpha > 0.0 {
		c.rgb += vec3(0.08*InteractiveAlpha, 0.08*InteractiveAlpha, 0.08*InteractiveAlpha)
		reach := min(ShapeSize.x, ShapeSize.y) * 1.5
		dist := distance(pos, InteractivePos)
		c.rgb += vec3(0.15*InteractiveAlpha*(1.0-smoothstep(reach*0.5, reach, dist)),
			0.15*InteractiveAlpha*(1.0-smoothstep(reach*0.5, reach, dist)),
			0.15*InteractiveAlpha*(1.0-smoothstep(reach*0.5, reach, dist)))
	}

	a := clamp(c.a, 0.0, 1.0) * cov
	return vec4(c.rgb*a, a)
}
`

const liveSampleSource = `
func sampleSource(p vec2) vec4 {
	return backdropSample(p)
}
`

const solidSampleSource = `
func sampleSource(p vec2) vec4 {
	return vec4(0.0, 0.0, 0.0, 0.0)
}
`

// uniforms are a program's uniform handles, looked up once.
type uniforms struct {
	size, radii                               shader.Uniform
	refractionHeight, refractionAmount        shader.Uniform
	depthEffect, chromaticAberration          shader.Uniform
	colorMatrix                               shader.Uniform
	tint, surface                             shader.Uniform
	highlightStyle, highlightColor            shader.Uniform
	highlightWidth, highlightBlur             shader.Uniform
	highlightAngle, highlightFalloff, hlAlpha shader.Uniform
	innerColor, innerRadius, innerOffset      shader.Uniform
	innerAlpha                                shader.Uniform
	interactivePos, interactiveAlpha          shader.Uniform
}

func newUniforms(s *shader.Shader) uniforms {
	return uniforms{
		size:                s.Uniform("ShapeSize"),
		radii:               s.Uniform("CornerRadii"),
		refractionHeight:    s.Uniform("RefractionHeight"),
		refractionAmount:    s.Uniform("RefractionAmount"),
		depthEffect:         s.Uniform("DepthEffect"),
		chromaticAberration: s.Uniform("ChromaticAberration"),
		colorMatrix:         s.Uniform("ColorMatrix"),
		tint:                s.Uniform("Tint"),
		surface:             s.Uniform("Surface"),
		highlightStyle:      s.Uniform("HighlightStyle"),
		highlightColor:      s.Uniform("HighlightColor"),
		highlightWidth:      s.Uniform("HighlightWidth"),
		highlightBlur:       s.Uniform("HighlightBlur"),
		highlightAngle:      s.Uniform("HighlightAngle"),
		highlightFalloff:    s.Uniform("HighlightFalloff"),
		hlAlpha:             s.Uniform("HighlightAlpha"),
		innerColor:          s.Uniform("InnerColor"),
		innerRadius:         s.Uniform("InnerRadius"),
		innerOffset:         s.Uniform("InnerOffset"),
		innerAlpha:          s.Uniform("InnerAlpha"),
		interactivePos:      s.Uniform("InteractivePos"),
		interactiveAlpha:    s.Uniform("InteractiveAlpha"),
	}
}

// program lazily compiles one shader variant: the live one samples the
// window backdrop, and the solid one draws the tinted surface alone.
type program struct {
	once sync.Once
	src  string
	sh   *shader.Shader
	u    uniforms
}

func (p *program) get() (*shader.Shader, uniforms) {
	p.once.Do(func() {
		p.sh = shader.MustCompile(p.src)
		p.u = newUniforms(p.sh)
	})
	return p.sh, p.u
}

var liveProgram = program{src: glassShaderBody + liveSampleSource}
var solidProgram = program{src: glassShaderBody + solidSampleSource}
