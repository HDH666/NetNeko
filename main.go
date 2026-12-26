package main

import (
	"log"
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
}

// Timer and menu actions are serialized on the MyGo main thread.
func (s *status) refresh(reset bool) {
	links, at := s.source.sample()
	d := s.stats.record(links, at, reset)
	if d != s.previous {
		if err := s.tray.SetIcon(render(d), true); err != nil {
			log.Print(err)
		} else {
			s.previous = d
			s.tray.SetToolTip("上传 " + d.up.number + d.up.unit + " /秒，下载 " + d.down.number + d.down.unit + " /秒")
		}
	}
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
		up: &mygo.MenuItem{Disabled: true}, down: &mygo.MenuItem{Disabled: true},
		login: &mygo.MenuItem{Label: "开机自启", Type: mygo.MenuItemCheckbox, Checked: mygo.App.OpenAtLogin(), Click: loginClicked},
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		s.up, s.down, mygo.Separator(),
		{Label: "重置统计", Accelerator: "Cmd+R", Click: func(*mygo.MenuItem, *mygo.Window) { s.refresh(true) }},
		s.login,
		{Label: "退出", Accelerator: "Cmd+Q", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "NetNeko", Menu: menu})
	if err != nil {
		log.Fatal(err)
	}
	s.tray = tray
	s.refresh(false)
	go func() {
		timer := time.NewTicker(2 * time.Second)
		defer timer.Stop()
		for range timer.C {
			mygo.RunOnMain(func() {
				s.refresh(false)
				if checked := mygo.App.OpenAtLogin(); checked != s.login.IsChecked() {
					s.login.SetChecked(checked)
				}
			})
		}
	}()
}

func main() {
	mygo.App.SetName("NetNeko")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
