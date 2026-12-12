// Package adwaita draws Cadence in GNOME's HIG, as libadwaita draws it, on Linux.
// Until it draws a component its own way, it draws the placeholder in
// look/internal/plain.
package adwaita

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Look implements look.Look.
type Look struct{ plain.Look }

var _ look.Look = Look{}
