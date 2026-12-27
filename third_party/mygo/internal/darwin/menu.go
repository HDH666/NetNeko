//go:build darwin && !ios

package darwin

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/accelerator"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/objc"
)

// Native menu items are tracked per owner (the app menu, a tray, a popup)
// so they can be updated in place and released when the owner rebuilds.
type nativeItem struct {
	owner int
	item  id
}

var menuOwners int
var itemsByID = map[int][]nativeItem{}

func newOwner() int {
	menuOwners++
	return menuOwners
}

func dropOwner(owner int) {
	for uid, items := range itemsByID {
		kept := items[:0]
		for _, n := range items {
			if n.owner == owner {
				release(n.item)
			} else {
				kept = append(kept, n)
			}
		}
		if len(kept) == 0 {
			delete(itemsByID, uid)
		} else {
			itemsByID[uid] = kept
		}
	}
}

func menuTracking(menu id, open bool) {
	for _, t := range theBackend.trays {
		if t.tracking != nil && send(t.item, "menu") == menu {
			t.tracking(open)
			return
		}
	}
}

func registerMenuTarget() {
	objc.Register("MyGoMenuTarget", "NSMenuDelegate",
		objc.Action("menuWillOpen:", func(_ id, _ objc.SEL, m id) { menuTracking(m, true) }),
		objc.Action("menuDidClose:", func(_ id, _ objc.SEL, m id) { menuTracking(m, false) }),
		objc.Action("mygoMenuItemClicked:", func(self id, _ objc.SEL, item id) {
			theBackend.h.MenuItemClicked(sendInt(item, "tag"))
		}),
	)
}

// NetNeko uses plain native rows, separators and one checkable item.
func (b *Backend) buildMenu(m *platform.Menu, title string, owner int) id {
	menu := autorelease(send(send(class("NSMenu"), "alloc"), "initWithTitle:", uintptr(nsString(title))))
	send(menu, "setAutoenablesItems:", 0)
	for _, it := range m.Items {
		if it.Type == platform.MenuItemSeparator {
			send(menu, "addItem:", uintptr(send(class("NSMenuItem"), "separatorItem")))
			continue
		}
		key, mods := keyEquivalent(it.Accelerator)
		item := autorelease(send(send(class("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:",
			uintptr(nsString(it.Label)), uintptr(sel("mygoMenuItemClicked:")), uintptr(nsString(key))))
		if key != "" {
			send(item, "setKeyEquivalentModifierMask:", uintptr(mods))
		}
		send(item, "setTarget:", uintptr(b.menuTarget))
		send(item, "setTag:", uintptr(it.ID))
		send(item, "setEnabled:", boolArg(it.Enabled))
		send(item, "setState:", boolArg(it.Checked))
		send(menu, "addItem:", uintptr(item))
		itemsByID[it.ID] = append(itemsByID[it.ID], nativeItem{owner, retain(item)})
	}
	return menu
}

func (b *Backend) UpdateMenuItem(it *platform.MenuItem) {
	withPool(func() {
		for _, n := range itemsByID[it.ID] {
			send(n.item, "setTitle:", uintptr(nsString(it.Label)))
			if it.Type == platform.MenuItemCheckbox {
				send(n.item, "setState:", boolArg(it.Checked))
			}
		}
	})
}

// keyEquivalent converts an accelerator to an NSMenuItem key equivalent and
// modifier mask.
func keyEquivalent(acc string) (string, uint) {
	if acc == "" {
		return "", 0
	}
	a, err := accelerator.Parse(acc, "darwin")
	if err != nil {
		return "", 0
	}
	var mods uint
	if a.Has(accelerator.Super) {
		mods |= 1 << 20
	}
	if a.Has(accelerator.Ctrl) {
		mods |= 1 << 18
	}
	if a.Has(accelerator.Alt) {
		mods |= 1 << 19
	}
	if a.Has(accelerator.Shift) {
		mods |= 1 << 17
	}
	// A character key is one code point, of one byte or more ("é").
	if utf8.RuneCountInString(a.Key) == 1 {
		// AppKit matches a lower case letter with Shift in the mask to the
		// press without Shift too: Command-W would choose an item of
		// Shift-Command-W. The upper case letter, as Shift types it, matches
		// the shifted press alone.
		if r, _ := utf8.DecodeRuneInString(a.Key); a.Has(accelerator.Shift) && unicode.IsLower(r) {
			return string(unicode.ToUpper(r)), mods
		}
		return a.Key, mods
	}
	named := map[string]rune{
		"Enter": '\r', "Tab": '\t', "Space": ' ', "Backspace": 0x08, "Delete": 0xF728, "Escape": 0x1b,
		"Up": 0xF700, "Down": 0xF701, "Left": 0xF702, "Right": 0xF703, "Home": 0xF729, "End": 0xF72B,
		"PageUp": 0xF72C, "PageDown": 0xF72D, "Insert": 0xF727, "PrintScreen": 0xF72E,
	}
	if r, ok := named[a.Key]; ok {
		return string(r), mods
	}
	var n int
	if len(a.Key) > 1 && a.Key[0] == 'F' {
		for _, c := range a.Key[1:] {
			n = n*10 + int(c-'0')
		}
		return string(rune(0xF704 + n - 1)), mods
	}
	return "", 0
}

// Tray icons (NSStatusItem).

type tray struct {
	b        *Backend
	h        platform.TrayHandler
	item     id
	button   id
	owner    int
	tracking func(bool)
	// autosave is the item's autosave name (SetID), under which macOS
	// keeps its place in the menu bar.
	autosave string
	// dark is the menu bar's appearance, as last told.
	dark bool
	// mono draws the title in the monospaced font (SetTitleMonospaced).
	mono bool
	// clicked is where on screen the copy of the item that the user last
	// clicked is, and of the frame the item's window had then. macOS 26
	// shows a menu bar item on each display from one window, which is on
	// one of them, or out of sight on a display whose menu bar has no room
	// for it; the copies share its size. Zero until a click.
	clicked, of NSRect
}

// secondaryClick reports whether a click on a status item, ending with an
// event of type typ and modifier flags, is a right-click: the right button's,
// or the primary button's with Control held, as a Control-click is a
// secondary click across macOS, and in windows of native UI.
func secondaryClick(typ, flags uint) bool {
	const (
		leftMouseUp  = 2       // NSEventTypeLeftMouseUp
		rightMouseUp = 4       // NSEventTypeRightMouseUp
		control      = 1 << 18 // NSEventModifierFlagControl
	)
	return typ == rightMouseUp || typ == leftMouseUp && flags&control != 0
}

func registerTrayTarget() {
	objc.Register("MyGoTrayTarget", "",
		objc.Action("mygoTrayClicked:", func(self id, _ objc.SEL, sender id) {
			t := theBackend.trays[sender]
			if t == nil {
				return
			}
			ev := send(theBackend.app, "currentEvent")
			t.noteClick(ev)
			if ev != 0 && secondaryClick(uint(sendInt(ev, "type")), uint(send(ev, "modifierFlags"))) {
				t.h.RightClicked()
			} else {
				t.h.Clicked()
			}
		}),
		// The menu bar under the button turned dark or light: with the
		// system's appearance, or the wallpaper under a translucent menu
		// bar.
		objc.Observer(func(self id, _ objc.SEL, keyPath, object, change id, ctx uintptr) {
			t := theBackend.trays[object]
			if t == nil {
				return
			}
			if dark := t.Dark(); dark != t.dark {
				t.dark = dark
				t.h.AppearanceChanged()
			}
		}),
	)
}

var trayTarget id

func (b *Backend) NewTray(_ string, h platform.TrayHandler) (platform.Tray, error) {
	if trayTarget == 0 {
		trayTarget = alloc("MyGoTrayTarget")
	}
	t := &tray{b: b, h: h, owner: newOwner()}
	withPool(func() {
		bar := send(class("NSStatusBar"), "systemStatusBar")
		t.item = retain(msgFloatID(bar, sel("statusItemWithLength:"), -1)) // NSVariableStatusItemLength
		t.button = send(t.item, "button")
		send(t.button, "setTarget:", uintptr(trayTarget))
		send(t.button, "setAction:", uintptr(sel("mygoTrayClicked:")))
		send(t.button, "sendActionOn:", 1<<2|1<<4) // left and right mouse up
		t.setTitleFont()
		send(t.button, "addObserver:forKeyPath:options:context:", uintptr(trayTarget), uintptr(nsString("effectiveAppearance")), 0, 0)
	})
	b.trays[t.button] = t
	t.dark = t.Dark()
	return t, nil
}

// Dark reports whether the menu bar under the button is dark, as AppKit
// draws its own status items: by the button's appearance, which follows
// the menu bar's.
func (t *tray) Dark() bool {
	if t.item == 0 {
		return false
	}
	dark := false
	withPool(func() {
		names := nsArray(nsString("NSAppearanceNameAqua"), nsString("NSAppearanceNameDarkAqua"))
		match := send(send(t.button, "effectiveAppearance"), "bestMatchFromAppearancesWithNames:", uintptr(names))
		dark = match != 0 && goString(match) == "NSAppearanceNameDarkAqua"
	})
	return dark
}

// SetID gives the status item an autosave name: macOS keeps under it where
// the user dragged the item with ⌘, and puts it there as it is made again.
func (t *tray) SetID(name string) {
	t.autosave = name
	withPool(func() { send(t.item, "setAutosaveName:", uintptr(nsString(name))) })
}

func (t *tray) SetNativeImage(image uintptr) {
	send(t.button, "setImage:", image)
}

func (t *tray) SetTitle(title string) {
	// The monospaced font has no figure space: AppKit would draw one of
	// another font, narrower than the digits it stands for.
	if t.mono {
		title = strings.ReplaceAll(title, "\u2007", " ")
	}
	withPool(func() { send(t.button, "setTitle:", uintptr(nsString(title))) })
}

// SetTitleMonospaced draws the titles set from here on in the system's
// monospaced font, or in its font again.
func (t *tray) SetTitleMonospaced(on bool) {
	t.mono = on
	withPool(t.setTitleFont)
}

// setTitleFont gives the button the font of its title, at the menu bar
// font's size and weight: the system's with its digits at one width, so a
// changing number (a rate, a timer) doesn't resize the item and shift the
// icon and the items beside it, or the system's monospaced one, where
// letters and punctuation have that width too. Set on the button rather
// than in an attributed title, it keeps AppKit's colors for light and dark
// bars and the highlight.
func (t *tray) setTitleFont() {
	name := "monospacedDigitSystemFontOfSize:weight:"
	if t.mono {
		name = "monospacedSystemFontOfSize:weight:"
	}
	size := msgFloat(msgFloatID(class("NSFont"), sel("menuBarFontOfSize:"), 0), sel("pointSize"))
	if font := msgFloat2ID(class("NSFont"), sel(name), size, 0); font != 0 { // NSFontWeightRegular
		send(t.button, "setFont:", uintptr(font))
	}
}

func (t *tray) SetToolTip(tip string) {
	withPool(func() { send(t.button, "setToolTip:", uintptr(nsString(tip))) })
}

func (t *tray) SetMenu(m *platform.Menu) {
	withPool(func() {
		dropOwner(t.owner)
		if m == nil {
			t.tracking = nil
			send(t.item, "setMenu:", 0)
			return
		}
		t.tracking = m.Tracking
		menu := t.b.buildMenu(m, "", t.owner)
		send(menu, "setDelegate:", uintptr(t.b.menuTarget))
		send(t.item, "setMenu:", uintptr(menu))
	})
}

// SetActivatable does nothing: AppKit reports its clicks itself.
func (t *tray) SetActivatable(bool) {}

func (t *tray) PopUpMenu(m *platform.Menu) {
	if m == nil || t.item == 0 {
		return
	}
	withPool(func() {
		owner := newOwner()
		defer dropOwner(owner)
		menu := t.b.buildMenu(m, "", owner)
		// Let the status item place and track its menu, including the
		// button's highlight. Keep its previous menu alive while swapped.
		previous := retain(send(t.item, "menu"))
		defer release(previous)
		send(t.item, "setMenu:", uintptr(menu))
		send(t.button, "performClick:", 0)
		// Menu actions run in a nested event loop: they may destroy the
		// tray or install another menu, which we must leave intact.
		if t.item != 0 && send(t.item, "menu") == menu {
			send(t.item, "setMenu:", uintptr(previous))
		}
	})
}

func (t *tray) Bounds() platform.Rect {
	if send(t.button, "window") == 0 {
		return platform.Rect{}
	}
	return rectFromMac(t.frame())
}

// noteClick keeps where on screen the copy of the item that the click ev was
// on is (clickedItem). An event in another window, which an action that no
// click sent leaves current, changes nothing.
func (t *tray) noteClick(ev id) {
	win := send(t.button, "window")
	if ev == 0 || win == 0 || send(ev, "window") != win {
		return
	}
	of := msgRect(win, sel("frame"))
	t.clicked = clickedItem(of, msgPoint(class("NSEvent"), sel("mouseLocation")), msgPoint(ev, sel("locationInWindow")))
	t.of = of
}

// clickedItem is the frame on screen of the item a click hit, the pointer at
// at and the click in at its window: the window's own, when the pointer is in
// it, and else the copy's (clickedCopy). The click's place in the window
// can't be trusted there: on macOS 26 and 27 it is the item's middle
// wherever the click landed, which would move the item by as much as the
// click was off it.
func clickedItem(window NSRect, at, in NSPoint) NSRect {
	if inRect(at, window) {
		return window
	}
	return clickedCopy(at, in, window.Size)
}

// clickedCopy is the frame on screen of the copy of a menu bar item of size
// that a click hit at at, a point on screen, and at in, its place in the
// item's window.
func clickedCopy(at, in NSPoint, size NSSize) NSRect {
	return NSRect{Origin: NSPoint{X: at.X - in.X, Y: at.Y - in.Y}, Size: size}
}

// itemFrame is where a menu bar item shows, given its window's frame: the copy
// the user last clicked, while the window keeps the frame it had then, or else
// the window's frame. A window that moved, as the menu bar was laid out again,
// may have moved its copies too.
func itemFrame(window, clicked, of NSRect) NSRect {
	if clicked.Size.Width > 0 && window == of {
		return clicked
	}
	return window
}

// frame is where the item shows on screen (itemFrame), in Cocoa's
// coordinates; zero without a window.
func (t *tray) frame() NSRect {
	win := send(t.button, "window")
	if win == 0 {
		return NSRect{}
	}
	return itemFrame(msgRect(win, sel("frame")), t.clicked, t.of)
}

func (t *tray) Destroy() {
	if t.item == 0 {
		return
	}
	delete(t.b.trays, t.button)
	// Removing a status item deletes the place the user dragged it to with
	// ⌘ ("NSStatusItem Preferred Position <name>" in the app's defaults),
	// and freeing it deletes it again: an app that removes its icon as it
	// quits would find it back at the left. Keep the place and put it back
	// once the item is gone.
	var key, pos id
	withPool(func() {
		if t.autosave != "" {
			key = retain(nsString("NSStatusItem Preferred Position " + t.autosave))
			pos = retain(send(send(class("NSUserDefaults"), "standardUserDefaults"), "objectForKey:", uintptr(key)))
		}
		send(t.button, "removeObserver:forKeyPath:", uintptr(trayTarget), uintptr(nsString("effectiveAppearance")))
		dropOwner(t.owner)
		send(send(class("NSStatusBar"), "systemStatusBar"), "removeStatusItem:", uintptr(t.item))
		release(t.item)
	})
	t.item = 0
	if pos != 0 {
		withPool(func() {
			send(send(class("NSUserDefaults"), "standardUserDefaults"), "setObject:forKey:", uintptr(pos), uintptr(key))
		})
		release(pos)
	}
	if key != 0 {
		release(key)
	}
}
