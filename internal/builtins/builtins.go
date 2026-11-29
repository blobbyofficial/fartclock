package builtins

import _ "embed"

// DefaultSound is a provisional, locally generated fallback sound. The user's
// originally supplied audio file was not available in this workspace.
//
//go:embed default.wav
var DefaultSound []byte
