package app

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/egoist/mygo"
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
	mu              sync.Mutex
	tracking        bool
	totals          counters
	reset           chan struct{}
}

// The worker owns the counters and the drawing context. Only immutable
// images and copied totals cross over to AppKit.
func (s *status) refresh(reset bool) {
	links, at := s.source.sample()
	d := s.stats.record(links, at, reset)
	if d != s.previous {
		img := render(d)
		if img != 0 {
			s.tray.PostImage(img, "上传 "+d.up.number+d.up.unit+" /秒，下载 "+d.down.number+d.down.unit+" /秒")
			img.Send(sel("release"))
			s.previous = d
		}
	}
	s.mu.Lock()
	s.totals = s.stats.total
	visible := s.tracking
	s.mu.Unlock()
	if visible {
		mygo.RunOnMain(s.updateTotals)
	}
}

func (s *status) updateTotals() {
	s.mu.Lock()
	total := s.totals
	s.mu.Unlock()
	setLabel(s.up, "本次上传  "+formatTotal(total.up))
	setLabel(s.down, "本次下载  "+formatTotal(total.down))
}

func setLabel(item *mygo.MenuItem, label string) {
	if item.Label != label {
		item.SetLabel(label)
	}
}

func ready() {
	s := &status{
		reset: make(chan struct{}, 1),
		up:    &mygo.MenuItem{Disabled: true},
		down:  &mygo.MenuItem{Disabled: true},
		login: &mygo.MenuItem{Label: "开机自启", Type: mygo.MenuItemCheckbox, Click: loginClicked},
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		s.up, s.down, mygo.Separator(),
		{Label: "重置统计", Accelerator: "Cmd+R", Click: func(*mygo.MenuItem, *mygo.Window) {
			select {
			case s.reset <- struct{}{}:
			default:
			}
		}},
		s.login,
		{Label: "退出", Accelerator: "Cmd+Q", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	menu.Tracking = func(open bool) {
		s.mu.Lock()
		s.tracking = open
		s.mu.Unlock()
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
	atlas()
	s.refresh(false)
	go s.run()
}

// AppKit autorelease pools are thread-local. The worker owns only private
// bitmaps, and enqueues completed images in creation order.
func (s *status) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	timer := time.NewTicker(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-s.reset:
			s.refresh(true)
		case <-timer.C:
			s.refresh(false)
		}
	}
}

// Run starts the menu bar monitor on the main thread.
func Run() {
	// Drawing and event handling are light enough to share one Go processor.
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
