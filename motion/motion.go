// Package motion converts the damping ratio and stiffness that Liquid
// Glass designs are described with into ui spring options.
//
// ui.SpringOptions.Damping is the viscous damping coefficient c, not a
// dimensionless damping ratio. Passing a ratio such as 0.5 straight to
// Damping leaves the spring badly underdamped, so every spring here is
// converted with c = 2*zeta*sqrt(k*m) for a unit mass.
package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Spring returns the ui animation of a spring with the given damping
// ratio and stiffness, for a unit mass. Non-finite or negative values
// collapse to zero, and a ratio of 1 or more is critically damped.
func Spring(dampingRatio, stiffness float64) ui.Animation {
	ratio := finiteNonNegative(dampingRatio)
	k := finiteNonNegative(stiffness)
	damping := 2 * ratio * math.Sqrt(k)
	return ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: k, Damping: damping}}
}

// Press is the spring of a press: 0.5 damping ratio and 300 stiffness, as
// the reference interactive glass uses. It overshoots slightly, which
// reads as a soft bounce when a control is pressed or toggled.
func Press() ui.Animation { return Spring(0.5, 300) }

// Move is the spring of a position or size change: 0.8 and 380, with a
// little overshoot, used for a thumb sliding to its place.
func Move() ui.Animation { return Spring(0.8, 380) }

// Settle is a critically damped spring for values that must not
// overshoot, such as the color of a track.
func Settle() ui.Animation { return Spring(1, 600) }

// Snap is the animation a control uses when motion must be reduced: the
// value reaches its target on the next frame.
var Snap = ui.Animation{Duration: time.Nanosecond, Ease: ui.Linear}

// Resolve returns a, or Snap when reduce is true.
func Resolve(a ui.Animation, reduce bool) ui.Animation {
	if reduce {
		return Snap
	}
	return a
}

func finiteNonNegative(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0
	}
	return v
}
