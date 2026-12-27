package platform

type Rect struct{ X, Y, Width, Height int }

type MenuItemType int

const (
	MenuItemNormal MenuItemType = iota
	MenuItemSeparator
	MenuItemCheckbox
)

type Menu struct {
	Items    []*MenuItem
	Tracking func(bool)
}
type MenuItem struct {
	ID                 int
	Type               MenuItemType
	Label, Accelerator string
	Enabled, Checked   bool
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
	SetNativeImage(image uintptr)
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
