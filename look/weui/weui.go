// Package weui draws Cadence in WeUI in the WeChat mini program.
// Until it draws a component its own way, it draws the placeholder in
// look/internal/plain.
package weui

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Look implements look.Look.
type Look struct{ plain.Look }

var _ look.Look = Look{}
