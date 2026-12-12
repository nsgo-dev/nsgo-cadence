// Package apple draws Cadence in Apple's Human Interface Guidelines, with Liquid Glass, on iOS, iPadOS, macOS and watchOS.
// Until it draws a component its own way, it draws the placeholder in
// look/internal/plain.
package apple

import (
	"github.com/nsgo-dev/nsgo/core"

	"github.com/oneo-dev/test-project-07/look"
	"github.com/oneo-dev/test-project-07/look/internal/plain"
)

// Look implements look.Look.
type Look struct{}

var _ look.Look = Look{}

func (Look) Shell(cx *core.Scope, s look.Shell) core.Node     { return plain.Shell(cx, s) }
func (Look) Page(cx *core.Scope, p look.Page) core.Node       { return plain.Page(cx, p) }
func (Look) Section(cx *core.Scope, s look.Section) core.Node { return plain.Section(cx, s) }
func (Look) Row(cx *core.Scope, r look.Row) core.Node         { return plain.Row(cx, r) }
func (Look) Button(cx *core.Scope, b look.Button) core.Node   { return plain.Button(cx, b) }
func (Look) Empty(cx *core.Scope, e look.Empty) core.Node     { return plain.Empty(cx, e) }
