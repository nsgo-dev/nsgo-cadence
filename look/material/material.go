// Package material draws Cadence in Material 3 Expressive on Android.
// Until it draws a component its own way, it draws the placeholder in
// look/internal/plain.
package material

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Look implements look.Look.
type Look struct{ plain.Look }

var _ look.Look = Look{}
