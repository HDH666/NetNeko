package platform

type Rect struct{ X, Y, Width, Height int }

type Color struct{ R, G, B, A uint8 }

type MenuItemType int

// Menu item kinds.
const (
	MenuItemNormal MenuItemType = iota
	MenuItemSeparator
	MenuItemSubmenu
	MenuItemCheckbox
	MenuItemRadio
)

// Menu is a snapshot of a menu tree.
type Menu struct {
	Items []*MenuItem
	// RightToLeft lays a context menu out right to left, as that of an
	// interface laid out so: its items from the right, opening to the
	// left of where it shows, which is its top right corner.
	RightToLeft bool
}

// BadgeAlignment is where an item's badge sits in the column the badges of
// its menu share.
type BadgeAlignment string

const (
	BadgeAlignLeft   BadgeAlignment = "left"
	BadgeAlignCenter BadgeAlignment = "center"
	BadgeAlignRight  BadgeAlignment = "right"
)

// BadgeShape is the background behind a badge.
type BadgeShape string

const (
	BadgeShapeSquare  BadgeShape = "square"
	BadgeShapeRounded BadgeShape = "rounded"
	BadgeShapePill    BadgeShape = "pill"
)

// MenuItem is a snapshot of a menu item. ID identifies the public item the
// native item was built from.
type MenuItem struct {
	ID             int
	Type           MenuItemType
	Label          string
	Subtitle       string
	Badge          string
	BadgeAlign     BadgeAlignment
	BadgeShape     BadgeShape
	BadgeColor     *Color
	BadgeTextColor *Color
	KeepOpen       bool
	Role           string
	Accelerator    string
	Enabled        bool
	Visible        bool
	Checked        bool
	ToolTip        string
	// Icon is the image beside the label, nil for none.
	Icon *MenuIcon
	// IconColor, when set, is the color of a template Icon in the menus
	// package ui draws, in place of the text's; backends ignore it.
	IconColor *Color
	Submenu   *Menu
	// Native is set on the web view's own items of a page's context menu
	// (WindowHandler.ContextMenu): the backend's number for the item,
	// from 1, which it shows where the core puts it, doing what the web
	// view does; ID is then not the backend's business. Name is such an
	// item's name (ContextMenuReload and the other names of package mygo,
	// else the platform's own), and Accelerator the platform's own text of
	// its shortcut, shown as it is, where the backend draws the menu.
	Native int
	Name   string
}

type TrayHandler interface {
	Clicked()
	RightClicked()
	// AppearanceChanged tells that the bar the icon shows on turned dark
	// or light.
	AppearanceChanged()
}

// Tray is a status bar / notification area icon.
type Tray interface {
	// SetID names the icon across launches (macOS's autosave name).
	SetID(id string)
	// Dark reports whether the bar the icon shows on is dark.
	Dark() bool
	SetImage(png []byte, template bool) error
	SetTitle(title string)
	// SetTitleMonospaced draws the title in the system's monospaced font,
	// every character as wide as the others, where the icon has a title
	// (macOS).
	SetTitleMonospaced(on bool)
	SetToolTip(tip string)
	SetMenu(m *Menu)
	PopUpMenu(m *Menu)
	// SetActivatable tells the panel whether the icon answers activation,
	// so that it can tell a single click from a double one. Platforms that
	// report clicks themselves ignore it.
	SetActivatable(on bool)
	Bounds() Rect
	Destroy()
}

var EditCommands = map[string]bool{
	"undo": true, "redo": true, "cut": true, "copy": true, "paste": true, "pasteAndMatchStyle": true,
	"delete": true, "selectAll": true,
}
