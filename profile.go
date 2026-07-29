package fresco

// ColorProfile is fresco's own name for the colour depth Render emits at, so a
// caller can pin depth without importing colorprofile — which is an implementation
// detail of the emitter (the SGR bytes are baked per-profile in splashLUTFor).
// It is the counterpart to Variant: a small, closed enum the public surface owns.

import (
	"os"

	"github.com/charmbracelet/colorprofile"
)

// ColorProfile selects the colour depth Render bakes its SGR bytes for.
//
// The zero value, Auto, defers to the terminal's auto-detected profile — so an
// Options with no Profile set behaves exactly as the old unset (nil)
// *termenv.Profile did (v1), and a caller that never pins depth needs to name neither
// this type nor colorprofile. Pinning any other value makes Render pure over its
// inputs: the same Options yield the same bytes regardless of ambient stdout
// state, which is what a standalone consumer (and a snapshot test) needs.
//
// colorprofile's own Profile cannot serve this role directly: its zero value is
// Unknown, and its ordering makes "unset" indistinguishable from a real choice. That asymmetry — not merely
// the wish to hide colorprofile — is why fresco owns the type (see resolve).
type ColorProfile int

const (
	// Auto auto-detects the terminal's colour profile (the pre-enum nil default).
	Auto ColorProfile = iota
	// TrueColor pins 24-bit colour.
	TrueColor
	// ANSI256 pins the 256-colour palette.
	ANSI256
	// ANSI16 pins the 16-colour palette.
	ANSI16
	// NoColor emits no colour at all; the glyphs still render as plain text.
	NoColor
)

// resolve maps a ColorProfile to the colorprofile.Profile the emitter bakes SGR
// for. This is the only place colorprofile is named on the Options path.
//
// Auto reads the ambient auto-detected profile; every other value is fixed, so a
// pinned profile never touches ambient stdout state — an improvement over the
// previous code, which called lipgloss.ColorProfile() unconditionally and then
// discarded it when a profile was pinned. Any unrecognised value resolves to
// Auto, matching how an unset Options field behaved before.
// detectAmbient resolves the terminal's own colour depth, for Auto.
//
// It is a var, not a direct call, because Auto is the one impure input on the
// Options path and tests have to be able to pin it. Under v1 that came free:
// lipgloss kept a settable global profile, so a test could move the ambient depth
// and every builder followed. v2 deletes that global — Style is a pure value and
// down-sampling moved to the writer — so the seam has to live here instead.
// Production never reassigns it.
var detectAmbient = func() colorprofile.Profile {
	return colorprofile.Detect(os.Stdout, os.Environ())
}

func (p ColorProfile) resolve() colorprofile.Profile {
	switch p {
	case TrueColor:
		return colorprofile.TrueColor
	case ANSI256:
		return colorprofile.ANSI256
	case ANSI16:
		return colorprofile.ANSI
	case NoColor:
		return colorprofile.ASCII
	default: // Auto (and any out-of-range value)
		return detectAmbient()
	}
}
