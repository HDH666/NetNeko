package mygo

import "github.com/egoist/mygo/internal/platform"

type TrayOptions struct {
	// ID names the icon across launches, unique among the app's icons: on
	// macOS, where the user moves menu bar items by dragging them with ⌘
	// held, the icon goes back where the user put it, as an app's several
	// items each keep their place. Empty, a new icon goes left of those
	// already there. On Windows, which places icons itself, the icon keeps
	// whether the user shows it on the taskbar or in its overflow, as the
	// app makes it again or makes its icons in another order. On Linux it
	// is the icon's StatusNotifierItem ID, after the program's name, by
	// which a panel keeps its settings for the icon, as KDE Plasma keeps
	// whether it shows the icon or hides it; empty, it is the program's
	// name and the icon's number among the app's icons.
	ID string
	// Icon is a PNG image, ideally 16x16 points (32x32 pixels for Retina).
	Icon []byte
	// IconIsTemplate lets macOS tint a black-and-transparent icon to match
	// the menu bar; Windows shows it white on a dark taskbar, and Linux
	// while the desktop prefers dark.
	IconIsTemplate bool
	// Title is shown next to the icon (macOS).
	Title string
	// MonospacedTitle draws the title in the system's monospaced font
	// (macOS), where every character is as wide as the others: a title of
	// a fixed number of characters keeps its width whatever they are, as a
	// rate whose unit changes ("60K", then "1.3M"). Otherwise only its
	// digits share a width.
	MonospacedTitle bool
	ToolTip         string
	// Menu is shown when the icon is clicked.
	Menu *Menu
}

// Tray is an icon in the menu bar (macOS) or notification area.
type Tray struct {
	native       platform.Tray
	menu         *Menu
	onClick      listeners[func()]
	onRight      listeners[func()]
	onAppearance listeners[func()]
}

type trayHandler struct{ t *Tray }

func (h trayHandler) Clicked()           { fire(&h.t.onClick) }
func (h trayHandler) RightClicked()      { fire(&h.t.onRight) }
func (h trayHandler) AppearanceChanged() { fire(&h.t.onAppearance) }

// NewTray adds an icon to the menu bar or notification area. It must be
// called after the application is ready.
func NewTray(opts TrayOptions) (*Tray, error) {
	if !isMainThread() {
		App.waitReady()
	} else if !App.IsReady() {
		panic("mygo: NewTray called before the application is ready; create trays in App.WhenReady")
	}
	t := &Tray{menu: opts.Menu}
	var err error
	onMain(func() {
		t.native, err = backend().NewTray(opts.ID, trayHandler{t})
		if err != nil {
			return
		}
		if opts.ID != "" {
			t.native.SetID(opts.ID)
		}
		if len(opts.Icon) > 0 {
			if err = t.native.SetImage(opts.Icon, opts.IconIsTemplate); err != nil {
				// The icon is not returned, so nothing could remove it.
				t.native.Destroy()
				t.native = nil
				return
			}
		}
		if opts.MonospacedTitle {
			t.native.SetTitleMonospaced(true)
		}
		if opts.Title != "" {
			t.native.SetTitle(opts.Title)
		}
		if opts.ToolTip != "" {
			t.native.SetToolTip(opts.ToolTip)
		}
		if opts.Menu != nil {
			t.native.SetMenu(opts.Menu.snapshot())
		}
	})
	if err != nil {
		return nil, err
	}
	if t.native == nil {
		return nil, errLoopStopped
	}
	return t, nil
}

func (t *Tray) do(fn func(n platform.Tray)) {
	onMain(func() {
		if t.native != nil {
			fn(t.native)
		}
	})
}

// SetIcon replaces the icon with a PNG image.
func (t *Tray) SetIcon(png []byte, template bool) error {
	var err error
	t.do(func(n platform.Tray) { err = n.SetImage(png, template) })
	return err
}

// SetTitle sets the text next to the icon (macOS). Its digits all have
// the same width, so a number that changes, such as a rate, keeps the
// item's width as long as the text keeps its length: pad the value to a
// fixed number of characters with figure spaces (U+2007), as wide as a
// digit, rather than ordinary spaces. Letters and punctuation keep their
// own widths, so text that changes them changes the item's width, unless
// the tray was made with TrayOptions.MonospacedTitle.
func (t *Tray) SetTitle(title string) { t.do(func(n platform.Tray) { n.SetTitle(title) }) }

// SetToolTip sets the hover text.
func (t *Tray) SetToolTip(tip string) { t.do(func(n platform.Tray) { n.SetToolTip(tip) }) }

// SetMenu sets the menu shown when the icon is clicked; nil removes it so
// clicks reach OnClick.
func (t *Tray) SetMenu(m *Menu) {
	t.menu = m
	snap := m.snapshot()
	t.do(func(n platform.Tray) { n.SetMenu(snap) })
}
