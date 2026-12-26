//go:build darwin && !ios

package darwin

import (
	"errors"
	"fmt"

	"strings"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// Starting at login: on macOS 13 and later the app is a login item of the
// user through SMAppService (System Settings > General > Login Items); on
// macOS 12 a launch agent opens it. Both need an app bundle.

// SMAppService statuses.
const (
	smNotRegistered    = 0
	smEnabled          = 1
	smRequiresApproval = 2
)

// mainAppService returns the SMAppService of the app, or 0 before macOS 13.
func mainAppService() id {
	c := id(objc.GetClass("SMAppService"))
	if c == 0 {
		return 0
	}
	return send(c, "mainAppService")
}

func bundlePath() (string, error) {
	path := goString(send(send(class("NSBundle"), "mainBundle"), "bundlePath"))
	if !strings.HasSuffix(path, ".app") {
		return "", errors.New("mygo: starting at login needs an app bundle; run the app with mygo dev or build it with mygo build")
	}
	return path, nil
}

func (a appController) SetOpenAtLogin(open bool, appID, name, arg string) error {
	var err error
	withPool(func() {

		if _, err = bundlePath(); err != nil {
			return
		}
		svc := mainAppService()
		if svc == 0 {
			err = fmt.Errorf("SMAppService unavailable")
			return
		}
		if !open && sendInt(svc, "status") == smNotRegistered {
			return
		}
		selector := "unregisterAndReturnError:"
		if open {
			selector = "registerAndReturnError:"
		}
		var nserr id
		if !sendBool(svc, selector, uintptr(unsafe.Pointer(&nserr))) {
			err = fmt.Errorf("mygo: %s", goString(send(nserr, "localizedDescription")))
			return
		}
		if open && sendInt(svc, "status") == smRequiresApproval {
			err = fmt.Errorf("mygo: allow %s to open at login in System Settings > General > Login Items", name)
		}
	})
	return err
}

func (a appController) OpenAtLogin(appID, name, arg string) bool {
	ok := false
	withPool(func() {
		if _, err := bundlePath(); err != nil {
			return
		}
		if svc := mainAppService(); svc != 0 {
			ok = sendInt(svc, "status") == smEnabled
			return
		}

	})
	return ok
}
