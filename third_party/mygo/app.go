// The tray profile only exposes the menu operations used by NetNeko.
package mygo

import (
	"errors"
	"runtime"

	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/internal/platform"
)

func init() { runtime.LockOSThread() }

const ActivationPolicyAccessory = "accessory"
const loginArg = "--mygo-opened-at-login"

var errLoopStopped = errors.New("mygo: event loop stopped")
var App = &Application{started: make(chan struct{})}

type Application struct {
	native       *darwin.Backend
	name, policy string
	ready        []func()
	started      chan struct{}
	items        []*MenuItem
}

func backend() *darwin.Backend                      { return App.native }
func appID() string                                 { return App.Name() } // Unused by the macOS 13+ login service.
func (a *Application) Name() string                 { return a.name }
func (a *Application) SetName(name string)          { a.name = name }
func (a *Application) SetActivationPolicy(p string) { a.policy = p }
func (a *Application) WhenReady(fn func())          { a.ready = append(a.ready, fn) }
func (a *Application) IsReady() bool {
	select {
	case <-a.started:
		return true
	default:
		return false
	}
}
func (a *Application) waitReady() { <-a.started }
func (a *Application) Ready() {
	close(a.started)
	for _, fn := range a.ready {
		fn()
	}
}
func (a *Application) Dispatch() { loop.drain() }
func (a *Application) Run() error {
	a.native = darwin.New()
	if err := a.native.Init(a, a.policy); err != nil {
		return err
	}
	defer loop.shutdown()
	return a.native.Run()
}
func (a *Application) Quit() { onMain(a.native.Quit) }

type Window struct{} // Tray click callbacks always receive nil.
type Menu struct {
	items    []*MenuItem
	Tracking func(bool)
}
type MenuItemType = platform.MenuItemType

const MenuItemCheckbox = platform.MenuItemCheckbox

type MenuItem struct {
	id                 int
	Label, Accelerator string
	Disabled, Checked  bool
	Type               MenuItemType
	Click              func(*MenuItem, *Window)
}

func Separator() *MenuItem { return &MenuItem{Type: platform.MenuItemSeparator} }
func NewMenu(items []*MenuItem) *Menu {
	for _, it := range items {
		App.items = append(App.items, it)
		it.id = len(App.items)
	}
	return &Menu{items: items}
}
func (m *Menu) snapshot() *platform.Menu {
	if m == nil {
		return nil
	}
	out := &platform.Menu{Tracking: m.Tracking}
	for _, it := range m.items {
		out.Items = append(out.Items, it.snapshot())
	}
	return out
}
func (i *MenuItem) snapshot() *platform.MenuItem {
	return &platform.MenuItem{ID: i.id, Type: i.Type, Label: i.Label, Enabled: !i.Disabled, Checked: i.Checked, Accelerator: i.Accelerator}
}
func (i *MenuItem) SetLabel(s string) {
	onMain(func() { i.Label = s; backend().UpdateMenuItem(i.snapshot()) })
}
func (i *MenuItem) SetChecked(v bool) {
	onMain(func() { i.Checked = v; backend().UpdateMenuItem(i.snapshot()) })
}
func (i *MenuItem) IsChecked() bool { return onMainValue(func() bool { return i.Checked }) }
func (a *Application) MenuItemClicked(uid int) {
	if uid <= 0 || uid > len(a.items) {
		return
	}
	it := a.items[uid-1]
	if it.Disabled {
		return
	}
	if it.Type == MenuItemCheckbox {
		it.SetChecked(!it.Checked)
	}
	if it.Click != nil {
		it.Click(it, nil)
	}
}
func (a *Application) SetOpenAtLogin(open bool) error {
	id, name := appID(), a.Name()
	return onMainValue(func() error { return backend().App().SetOpenAtLogin(open, id, name, loginArg) })
}

// OpenAtLogin reports whether the app starts when the user logs in.
func (a *Application) OpenAtLogin() bool {
	id, name := appID(), a.Name()
	return onMainValue(func() bool { return backend().App().OpenAtLogin(id, name, loginArg) })
}
