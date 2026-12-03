package liquidglass

import "github.com/egoist/mygo/ui"

// HighlightStyle selects how the rim of a glass surface is lit.
type HighlightStyle uint8

const (
	// NoHighlight draws no rim.
	NoHighlight HighlightStyle = iota
	// HighlightDefault lights the rim where it faces the light, fading
	// with the gradient of the rounded-rectangle field raised to Falloff.
	HighlightDefault
	// HighlightAmbient lights the side facing the light evenly, as an
	// ambient reflection.
	HighlightAmbient
	// HighlightPlain lights the whole rim evenly.
	HighlightPlain
)

// Highlight is the hairline of light along a glass surface's rim, as the
// reference highlight paints a blurred stroke clipped to the shape.
type Highlight struct {
	Style HighlightStyle
	// Width is the stroke width in DIPs, including both sides of the rim.
	Width float32
	// Blur is the Gaussian blur of the stroke in DIPs; the reference
	// defaults it to half the width.
	Blur float32
	// Alpha scales the whole highlight, from 0 to 1.
	Alpha float32
	// Color is the light's color; its alpha scales it, too.
	Color ui.Color
	// Angle is the direction the light comes from, in degrees.
	Angle float32
	// Falloff steepens the gradient of the default style; larger values
	// narrow the lit rim.
	Falloff float32
}

// DefaultHighlight returns the reference default: a 0.5 DIP white rim at
// 50% facing 45 degrees.
func DefaultHighlight() Highlight {
	return Highlight{
		Style:   HighlightDefault,
		Width:   0.5,
		Blur:    0.25,
		Alpha:   1,
		Color:   ui.RGBA(255, 255, 255, 128),
		Angle:   45,
		Falloff: 1,
	}
}

// AmbientHighlight returns the reference ambient rim: a soft white line
// on the side facing the light.
func AmbientHighlight() Highlight {
	return Highlight{
		Style:   HighlightAmbient,
		Width:   0.5,
		Blur:    0.25,
		Alpha:   1,
		Color:   ui.RGBA(255, 255, 255, 97),
		Angle:   45,
		Falloff: 1,
	}
}

// PlainHighlight returns the reference plain rim: a uniform white line at
// 38% over the whole edge.
func PlainHighlight() Highlight {
	return Highlight{
		Style: HighlightPlain,
		Width: 0.5,
		Blur:  0.25,
		Alpha: 1,
		Color: ui.RGBA(255, 255, 255, 97),
	}
}

// WithAlpha returns h with its alpha set.
func (h Highlight) WithAlpha(alpha float32) Highlight {
	h.Alpha = alpha
	return h
}
