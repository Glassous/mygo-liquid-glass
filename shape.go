package liquidglass

import "math"

// Shape is the rounded rectangle a glass surface fills. The zero value
// takes the radii the element was given with Element.Radius.
type Shape struct {
	TopLeft     float32
	TopRight    float32
	BottomRight float32
	BottomLeft  float32
	// Capsule rounds every corner by half the shorter side, as the
	// reference Capsule shape does.
	Capsule bool
}

// Rounded returns a shape with every corner rounded by radius.
func Rounded(radius float32) Shape {
	return Shape{TopLeft: radius, TopRight: radius, BottomRight: radius, BottomLeft: radius}
}

// Corners returns a shape with independent corner radii, clockwise from
// the top left.
func Corners(topLeft, topRight, bottomRight, bottomLeft float32) Shape {
	return Shape{TopLeft: topLeft, TopRight: topRight, BottomRight: bottomRight, BottomLeft: bottomLeft}
}

// CapsuleShape returns a capsule: every corner rounded by half the
// shorter side.
//
// The function is named CapsuleShape because Shape.Capsule is the field
// it sets.
func CapsuleShape() Shape { return Shape{Capsule: true} }

// resolved returns the four corner radii of the shape for a surface of w
// by h, clockwise from the top left, clamped to half the shorter side.
// When the shape sets no radius of its own, fallback, the element's
// radii, is used.
func (s Shape) resolved(w, h float32, fallback [4]float32) [4]float32 {
	if !finitePositive(w) || !finitePositive(h) {
		return [4]float32{}
	}
	maxRadius := min(w, h) / 2
	var r [4]float32
	switch {
	case s.Capsule:
		r = [4]float32{maxRadius, maxRadius, maxRadius, maxRadius}
	case s.TopLeft == 0 && s.TopRight == 0 && s.BottomRight == 0 && s.BottomLeft == 0:
		r = fallback
	default:
		r = [4]float32{s.TopLeft, s.TopRight, s.BottomRight, s.BottomLeft}
	}
	for i := range r {
		r[i] = clampF32(r[i], 0, maxRadius)
	}
	return r
}

// maxRadius returns the largest of four radii.
func maxRadius(r [4]float32) float32 {
	return max(max(r[0], r[1]), max(r[2], r[3]))
}

func finitePositive(v float32) bool {
	return v > 0 && !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func clampF32(v, lo, hi float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return lo
	}
	return min(max(v, lo), hi)
}

// sdRoundRect is the CPU twin of the shader's signed distance field, in
// DIPs, used by tests and by the shadow parameters. Negative inside.
func sdRoundRect(x, y, w, h float32, radii [4]float32) float32 {
	cx, cy := x-w/2, y-h/2
	var r float32
	switch {
	case cx < 0 && cy <= 0:
		r = radii[0]
	case cx >= 0 && cy <= 0:
		r = radii[1]
	case cx >= 0:
		r = radii[2]
	default:
		r = radii[3]
	}
	qx := absF32(cx) - w/2 + r
	qy := absF32(cy) - h/2 + r
	mx, my := max(qx, 0), max(qy, 0)
	return float32(math.Sqrt(float64(mx*mx+my*my))) + min(max(qx, qy), 0) - r
}

func absF32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
