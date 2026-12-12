package look

import "github.com/nsgo-dev/nsgo/core"

// Page is one screen of content under a title.
type Page struct {
	Title    func() string
	TestID   string
	Children []core.Node
}

// Render implements core.Node.
func (p Page) Render(cx *core.Scope) core.Node { return use(cx).Page(cx, p) }

// Section groups rows under an optional header.
type Section struct {
	Title    func() string
	Children []core.Node
}

// Render implements core.Node.
func (s Section) Render(cx *core.Scope) core.Node { return use(cx).Section(cx, s) }

// Row is one line of a section: a title, an optional detail, and an
// action when pressed.
type Row struct {
	Title   func() string
	Detail  func() string
	OnPress func()
	TestID  string
}

// Render implements core.Node.
func (r Row) Render(cx *core.Scope) core.Node { return use(cx).Row(cx, r) }

// ButtonKind is what a button's action means to the user.
type ButtonKind int

const (
	ButtonDefault ButtonKind = iota
	// ButtonPrimary is the main action of a page.
	ButtonPrimary
	// ButtonDestructive deletes or discards something.
	ButtonDestructive
)

// Button is an action the user takes.
type Button struct {
	Text    func() string
	Kind    ButtonKind
	OnPress func()
	TestID  string
}

// Render implements core.Node.
func (b Button) Render(cx *core.Scope) core.Node { return use(cx).Button(cx, b) }

// Empty fills a page that has nothing to show yet.
type Empty struct {
	Title  func() string
	Detail func() string
	TestID string
}

// Render implements core.Node.
func (e Empty) Render(cx *core.Scope) core.Node { return use(cx).Empty(cx, e) }
