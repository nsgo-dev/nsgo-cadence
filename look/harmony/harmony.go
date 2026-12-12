// Package harmony draws Cadence in HarmonyOS Design on HarmonyOS.
// Until it draws a component its own way, it draws the placeholder in
// look/internal/plain.
package harmony

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Look implements look.Look.
type Look struct{ plain.Look }

var _ look.Look = Look{}
