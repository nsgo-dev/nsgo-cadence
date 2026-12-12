// Package apple draws Cadence in Apple's Human Interface Guidelines, with Liquid Glass, on iOS, iPadOS, macOS and watchOS.
// Until it draws a component its own way, it draws the placeholder in
// look/internal/plain.
package apple

import (
	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Look implements look.Look.
type Look struct{ plain.Look }

var _ look.Look = Look{}
