package protoon

import (
	"regexp"
	"slices"

	"github.com/toon-format/toon-go"
)

// The pinned codec predates TOON 2.0 and still recognizes [#N]. Match it
// only after an optional list-item prefix and key, leaving quoted data alone.
var legacyArrayLengthHeader = regexp.MustCompile(
	`(?m)^[ \t]*(?:-[ \t]+)?` +
		`(?:[A-Za-z_][A-Za-z0-9_.]*|"(?:[^"\\\r\n]|\\[^\r\n])*")?[ \t]*` +
		`\[#[0-9|\t]+\][ \t]*(?:\{[^\r\n]*\}[ \t]*)?:`)

func marshalTOON(value any, opts []toon.EncoderOption) ([]byte, error) {
	if len(opts) == 0 {
		return toon.Marshal(value)
	}
	// The default disables markers. Override any explicit legacy option
	// without changing the caller's option slice.
	return toon.Marshal(value, append(slices.Clone(opts), toon.WithLengthMarkers(false))...)
}
