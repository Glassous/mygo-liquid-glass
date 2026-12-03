package liquidglass

// Lens is the refraction of the reference lens effect: the backdrop bends
// inward over the last Height DIPs of the rim by up to Amount DIPs.
type Lens struct {
	// Height is how far from the rim the refraction reaches, in DIPs.
	Height float32
	// Amount is how far, at most, the backdrop is pulled inward, in DIPs.
	Amount float32
	// Depth pulls the sample toward the center, bending the middle of the
	// surface too, as the reference depthEffect does.
	Depth bool
	// ChromaticAberration splits the sample into seven dispersed taps,
	// coloring the rim.
	ChromaticAberration bool
}

// Effects is what a glass surface does to the backdrop behind it, in the
// order the renderer applies them: a Gaussian blur, the lens, then a
// color matrix. The reference chain filters, blurs and refracts in call
// order; the linear stages commute, so the fused order matches it except
// for intermediate clamping.
type Effects struct {
	// Blur is the standard deviation of the backdrop blur, in DIPs; zero
	// or less leaves the backdrop sharp. It also widens the sampled area
	// by the blur's reach, which is what keeps the edges from fading.
	Blur float32
	// Lens refracts the blurred backdrop near the rim.
	Lens Lens
	// Color filters the refracted result. The zero value is identity.
	Color ColorMatrix
}

// DefaultEffects returns the reference library's common button material:
// vibrancy, a 2 DIP blur and a 12 DIP lens refracting by 24 DIPs.
func DefaultEffects() Effects {
	return Effects{
		Blur:  2,
		Lens:  Lens{Height: 12, Amount: 24},
		Color: VibrancyColorMatrix(),
	}
}

// WithBlur returns e with its blur set.
func (e Effects) WithBlur(sigma float32) Effects {
	e.Blur = sigma
	return e
}

// WithLens returns e with its lens set.
func (e Effects) WithLens(l Lens) Effects {
	e.Lens = l
	return e
}

// WithColor returns e with its color matrix set.
func (e Effects) WithColor(m ColorMatrix) Effects {
	e.Color = m
	return e
}
