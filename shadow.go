package liquidglass

import "github.com/egoist/mygo/ui"

// Shadow is the drop shadow a glass surface casts, as the reference
// shadow effect blurs the shape behind it before painting the surface.
type Shadow struct {
	// Radius is the blur radius in DIPs.
	Radius float32
	// OffsetX and OffsetY move the shadow, in DIPs.
	OffsetX float32
	OffsetY float32
	// Color is the shadow's color; its alpha scales it.
	Color ui.Color
	// Alpha scales the shadow, from 0 to 1.
	Alpha float32
}

// DefaultShadow returns the reference default: a 24 DIP black shadow at
// 10%, 4 DIPs below the surface.
func DefaultShadow() Shadow {
	return Shadow{
		Radius:  24,
		OffsetY: 4,
		Color:   ui.RGBA(0, 0, 0, 26),
		Alpha:   1,
	}
}

// InnerShadow is the shadow a glass surface casts on its own inside edge,
// as the reference innerShadow clips a blurred crescent to the shape.
type InnerShadow struct {
	// Radius is the blur radius in DIPs.
	Radius float32
	// OffsetX and OffsetY move the cut-out shape, in DIPs.
	OffsetX float32
	OffsetY float32
	// Color is the shadow's color; its alpha scales it.
	Color ui.Color
	// Alpha scales the shadow, from 0 to 1.
	Alpha float32
}

// DefaultInnerShadow returns the reference default: a 24 DIP black inner
// shadow at 15%, 24 DIPs below the surface.
func DefaultInnerShadow() InnerShadow {
	return InnerShadow{
		Radius:  24,
		OffsetY: 24,
		Color:   ui.RGBA(0, 0, 0, 38),
		Alpha:   1,
	}
}

// WithAlpha returns s with its alpha set.
func (s Shadow) WithAlpha(alpha float32) Shadow {
	s.Alpha = alpha
	return s
}

// WithAlpha returns s with its alpha set.
func (s InnerShadow) WithAlpha(alpha float32) InnerShadow {
	s.Alpha = alpha
	return s
}
