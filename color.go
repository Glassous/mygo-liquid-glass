package liquidglass

// ColorMatrix is a 4x5 color matrix in row-major order, as Compose's
// ColorMatrix: the first four columns scale red, green, blue and alpha,
// and the fifth adds a constant. Constants are in 0..1, not 0..255.
type ColorMatrix [20]float32

// IdentityColorMatrix returns the matrix that changes no color.
func IdentityColorMatrix() ColorMatrix {
	return ColorMatrix{
		1, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 1, 0,
	}
}

// Then returns the matrix that applies m first and next after it, as
// composing two color filters in the reference effect chain does.
func (m ColorMatrix) Then(next ColorMatrix) ColorMatrix {
	var out ColorMatrix
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			var v float32
			for k := 0; k < 4; k++ {
				v += next[row*5+k] * m[k*5+col]
			}
			out[row*5+col] = v
		}
		var offset float32
		for k := 0; k < 4; k++ {
			offset += next[row*5+k] * m[k*5+4]
		}
		out[row*5+4] = offset + next[row*5+4]
	}
	return out
}

// SaturationColorMatrix returns a matrix that scales saturation, 0 for
// grayscale and 1 for unchanged, with the luminance coefficients the
// reference library uses.
func SaturationColorMatrix(saturation float32) ColorMatrix {
	inv := 1 - saturation
	r := 0.213 * inv
	g := 0.715 * inv
	b := 0.072 * inv
	return ColorMatrix{
		r + saturation, g, b, 0, 0,
		r, g + saturation, b, 0, 0,
		r, g, b + saturation, 0, 0,
		0, 0, 0, 1, 0,
	}
}

// ColorControls returns brightness, contrast and saturation as one
// matrix, as the reference colorControls effect composes them.
// Brightness is added, contrast and saturation multiply around the middle.
func ColorControls(brightness, contrast, saturation float32) ColorMatrix {
	inv := 1 - saturation
	r := 0.213 * inv
	g := 0.715 * inv
	b := 0.072 * inv
	t := 0.5 - contrast*0.5 + brightness
	cr := contrast * r
	cg := contrast * g
	cb := contrast * b
	cs := contrast * saturation
	return ColorMatrix{
		cr + cs, cg, cb, 0, t,
		cr, cg + cs, cb, 0, t,
		cr, cg, cb + cs, 0, t,
		0, 0, 0, 1, 0,
	}
}

// OpacityColorMatrix returns a matrix that scales alpha by alpha.
func OpacityColorMatrix(alpha float32) ColorMatrix {
	m := IdentityColorMatrix()
	m[18] = alpha
	return m
}

// VibrancyColorMatrix is the reference vibrancy filter: 1.5 times the
// saturation, which makes the colors under thin glass read richer.
func VibrancyColorMatrix() ColorMatrix {
	return ColorControls(0, 1, 1.5)
}

// isZero reports whether m leaves every channel at zero, the zero value
// of ColorMatrix. The identity matrix, which is what the shader uses
// instead, is never zero.
func (m ColorMatrix) isZero() bool {
	for _, v := range m {
		if v != 0 {
			return false
		}
	}
	return true
}
