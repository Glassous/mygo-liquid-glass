package liquidglass

import "github.com/egoist/mygo/ui"

// Backdrop is what a glass surface samples. The zero value of Glass uses
// WindowBackdrop.
type Backdrop interface {
	liquidGlassBackdrop()
}

// WindowBackdrop samples whatever the window painted behind the surface,
// blurred and refracted by the effects. The renderer captures it for each
// glass element, so content scrolling under the glass, other glass and
// the app's background all show through, as a layer backdrop does in the
// reference library.
type WindowBackdrop struct{}

// EmptyBackdrop samples nothing: the surface is its tint and surface
// color alone, which is the reference EmptyBackdrop.
type EmptyBackdrop struct{}

// CanvasBackdrop paints an app's own scene under the glass before the
// surface samples it. Draw paints in DIPs in box, the surface's box; the
// scene is clipped to the surface, so it never peeks around the rim.
type CanvasBackdrop struct {
	Draw func(p *ui.Painter, box ui.Rect)
}

func (WindowBackdrop) liquidGlassBackdrop() {}
func (EmptyBackdrop) liquidGlassBackdrop()  {}
func (CanvasBackdrop) liquidGlassBackdrop() {}

// paintBackdrop paints a canvas backdrop under the glass, if b is one.
func paintBackdrop(p *ui.Painter, b Backdrop, box ui.Rect, radius float32) {
	cb, ok := b.(CanvasBackdrop)
	if !ok || cb.Draw == nil {
		return
	}
	p.Clip(box, radius, func() {
		cb.Draw(p, box)
	})
}

// samplesBackdrop reports whether b reads the window behind the surface.
func samplesBackdrop(b Backdrop) bool {
	_, empty := b.(EmptyBackdrop)
	return !empty
}
