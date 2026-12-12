package look

import "github.com/nsgo-dev/nsgo/core"

// Page is one screen of content under a title, with the page's own
// actions, such as adding something, where the look puts them.
type Page struct {
	Title    func() string
	Actions  []core.Node
	TestID   string
	Children []core.Node
}

// Render implements core.Node.
func (p Page) Render(cx *core.Scope) core.Node { return use(cx).Page(cx, p) }

// Section groups rows or other content under an optional header.
type Section struct {
	Title    func() string
	Children []core.Node
}

// Render implements core.Node.
func (s Section) Render(cx *core.Scope) core.Node { return use(cx).Section(cx, s) }

// Row is one line of a section: a title, an optional detail and mark, and
// an action when pressed.
type Row struct {
	Title   func() string
	Detail  func() string
	Mark    func() Mark
	OnPress func()
	TestID  string
}

// Render implements core.Node.
func (r Row) Render(cx *core.Scope) core.Node { return use(cx).Row(cx, r) }

// CheckRow is something the user checks off, such as a habit due today:
// pressing it runs OnPress, and its edit action, TestID and -edit,
// OnEdit. Progress is how much of it is done, from 0 to 1, and Done
// whether it is complete.
type CheckRow struct {
	Title     func() string
	Detail    func() string
	Mark      func() Mark
	Done      func() bool
	Progress  func() float64
	OnPress   func()
	OnEdit    func()
	EditLabel func() string
	TestID    string
}

// Render implements core.Node.
func (r CheckRow) Render(cx *core.Scope) core.Node { return use(cx).CheckRow(cx, r) }

// ButtonKind is what a button's action means to the user.
type ButtonKind int

const (
	ButtonDefault ButtonKind = iota
	// ButtonPrimary is the main action of a page.
	ButtonPrimary
	// ButtonDestructive deletes or discards something.
	ButtonDestructive
)

// Button is an action the user takes. With Confirm, the look asks before
// running OnPress.
type Button struct {
	Text     func() string
	Icon     Icon
	Kind     ButtonKind
	Disabled func() bool
	Confirm  *Confirm
	OnPress  func()
	TestID   string
}

// Render implements core.Node.
func (b Button) Render(cx *core.Scope) core.Node { return use(cx).Button(cx, b) }

// Confirm is the question a button asks before it acts: Confirm names the
// action and Cancel the way back.
type Confirm struct {
	Title, Detail, Confirm, Cancel func() string
}

// Actions groups the buttons that act on what is above them.
type Actions struct {
	Children []core.Node
}

// Render implements core.Node.
func (a Actions) Render(cx *core.Scope) core.Node { return use(cx).Actions(cx, a) }

// Empty fills a page that has nothing to show yet.
type Empty struct {
	Title  func() string
	Detail func() string
	TestID string
}

// Render implements core.Node.
func (e Empty) Render(cx *core.Scope) core.Node { return use(cx).Empty(cx, e) }

// Sheet is a task the user finishes or cancels above the page, such as
// editing a habit, while Open says so. OnClose is called when the user
// dismisses it; Actions are its buttons, which the look places.
type Sheet struct {
	Title    func() string
	Open     func() bool
	OnClose  func()
	Children []core.Node
	Actions  []core.Node
	TestID   string
}

// Render implements core.Node.
func (s Sheet) Render(cx *core.Scope) core.Node { return use(cx).Sheet(cx, s) }

// Mark is a habit's symbol and color, by the names in HabitIcons and
// HabitColors; each look draws them its own way.
type Mark struct {
	Icon, Color string
}

// HabitIcons and HabitColors are the symbols and colors a habit can take.
var (
	HabitIcons  = []string{"check", "book", "run", "water", "sleep", "code", "music", "leaf", "heart", "pen", "dumbbell", "coffee"}
	HabitColors = []string{"red", "orange", "amber", "green", "teal", "blue", "indigo", "pink"}
)
