package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/objc"
)

func loginClicked(item *mygo.MenuItem, _ *mygo.Window) {
	err := mygo.App.SetOpenAtLogin(item.IsChecked())
	item.SetChecked(mygo.App.OpenAtLogin())
	if err != nil {
		showLoginError(err)
	}
}

type status struct {
	tray            *mygo.Tray
	up, down, login *mygo.MenuItem
	source          reader
	stats           monitor
	previous        display
	tracking        bool
}

// Timer and menu actions are serialized on the MyGo main thread.
func (s *status) refresh(reset bool) {
	links, at := s.source.sample()
	d := s.stats.record(links, at, reset)
	if d != s.previous {
		img := render(d)
		if img != 0 {
			s.tray.SetNativeImage(img)
			img.Send(sel("release"))
			s.previous = d
			s.tray.SetToolTip("上传 " + d.up.number + d.up.unit + " /秒，下载 " + d.down.number + d.down.unit + " /秒")
		}
	}
	if s.tracking {
		s.updateTotals()
	}
}

func (s *status) updateTotals() {
	setLabel(s.up, "本次上传  "+formatTotal(s.stats.total.up))
	setLabel(s.down, "本次下载  "+formatTotal(s.stats.total.down))
}

func setLabel(item *mygo.MenuItem, label string) {
	if item.Label != label {
		item.SetLabel(label)
	}
}

func ready() {
	s := &status{
		up:    &mygo.MenuItem{Disabled: true},
		down:  &mygo.MenuItem{Disabled: true},
		login: &mygo.MenuItem{Label: "开机自启", Type: mygo.MenuItemCheckbox, Click: loginClicked},
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		s.up, s.down, mygo.Separator(),
		{Label: "重置统计", Accelerator: "Cmd+R", Click: func(*mygo.MenuItem, *mygo.Window) { s.refresh(true) }},
		s.login,
		{Label: "退出", Accelerator: "Cmd+Q", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	menu.Tracking = func(open bool) {
		s.tracking = open
		if open {
			s.updateTotals()
			if checked := mygo.App.OpenAtLogin(); checked != s.login.IsChecked() {
				s.login.SetChecked(checked)
			}
		}
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "NetNeko", Menu: menu})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s.tray = tray
	s.refresh(false)
	s.startTimer()
}

// Schedule on the main run loop, including menu tracking and modal panels.
func (s *status) startTimer() {
	objc.Register("NetNekoTimer", "", objc.Action("tick:", func(_ id, _ objc.SEL, _ id) { s.refresh(false) }))
	var timer func(id, objc.SEL, float64, id, objc.SEL, id, bool) id
	var tolerance func(id, objc.SEL, float64)
	purego.RegisterLibFunc(&timer, purego.RTLD_DEFAULT, "objc_msgSend")
	purego.RegisterLibFunc(&tolerance, purego.RTLD_DEFAULT, "objc_msgSend")
	target := class("NetNekoTimer").Send(sel("new"))
	defer target.Send(sel("release"))
	t := timer(class("NSTimer"), sel("timerWithTimeInterval:target:selector:userInfo:repeats:"), 2, target, sel("tick:"), 0, true)
	tolerance(t, sel("setTolerance:"), 0.15)
	class("NSRunLoop").Send(sel("mainRunLoop")).Send(sel("addTimer:forMode:"), t, ns("kCFRunLoopCommonModes"))
}

func main() {
	// All periodic work and menu actions share AppKit's main thread.
	if os.Getenv("GOMAXPROCS") == "" {
		runtime.GOMAXPROCS(1)
	}

	mygo.App.SetName("NetNeko")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(ready)
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
