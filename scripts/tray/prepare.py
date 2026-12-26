"""Generate NetNeko's tray-only profile from the pinned MyGo module."""
import json
from pathlib import Path
import shutil
import subprocess

MODULE = "github.com/egoist/mygo"
DARWIN = "internal/darwin/"
PLATFORM = "internal/platform/"
TEMPLATES = Path(__file__).parent
OUT = Path(".build/mygo-tray")
info = json.loads(subprocess.check_output(["go", "mod", "download", "-json", MODULE]))
if info["Version"] != "v0.11.1" or not info.get("Sum"):
    raise SystemExit("Review the tray profile before changing the pinned MyGo version")
source = Path(info["Dir"])


def write(path, text):
    target = OUT / path
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(text)


def read(path):
    return (source / path).read_text()


def part(text, start, end):
    """Require both markers so a changed upstream file fails at generation."""
    i = text.index(start)
    return text[i:text.index(end, i)]


def function(text, start):
    return part(text, start, "\n}") + "\n}\n"


def public_api():
    # Keep the original tray methods, listeners and main-thread queue.
    write("loop.go", read("loop.go").split("// await blocks")[0])
    events = read("events.go")
    write("events.go", 'package mygo\nimport "sync"\n' + events[events.index("type listeners["):])
    write("tray.go", 'package mygo\nimport "github.com/egoist/mygo/internal/platform"\n' +
          part(read("modules.go"), "type TrayOptions struct", "// PopUpMenu shows"))
    write("app.go", (TEMPLATES / "app.go.in").read_text() +
          part(read("login.go"), "func (a *Application) SetOpenAtLogin", "// WasOpenedAtLogin"))
    types = read(PLATFORM + "platform.go")
    write(PLATFORM + "types.go", "package platform\n" +
          part(types, "type Rect struct", "// TitleBar") +
          part(types, "type Color struct", "// Backend is") +
          part(types, "type MenuItemType int", "// FileFilter") +
          part(types, "type TrayHandler interface", "// Notification is") +
          function(read(PLATFORM + "surface.go"), "var EditCommands ="))


def native_menu():
    # Omit the popup tied to Window, leaving status-item menus intact.
    menu = read(DARWIN + "menu.go")
    menu = menu.replace('method("mygoContextItemClicked:", contextItemClicked),', "")
    popup = part(menu, "func (b *Backend) PopupMenu", "// keyEquivalent converts")
    write(DARWIN + "menu.go", menu.replace(popup, ""))
    omit = ("msgSuperFloat", "libWebKit = ", "UserNotifications.framework",
            "UniformTypeIdentifiers.framework")
    lines = read(DARWIN + "objc.go").splitlines(True)
    write(DARWIN + "objc.go", "".join(line for line in lines if not any(x in line for x in omit)))
    cf = read(DARWIN + "cf.go")
    write(DARWIN + "cf.go", cf[:cf.index("purego.RegisterLibFunc(&lsSetDefaultHandler")] + "}\n")


def login_service():
    # macOS 13+ uses SMAppService. Exclude the launch agent and XML fallback.
    login = read(DARWIN + "login.go")
    login = login[:login.index("// OpenedAtLogin reports")]
    fallback = part(login, "_, err := os.Stat(launchAgentPath", "\n\t})")
    login = login.replace(fallback, "")
    login = login.replace("setLaunchAgent(open, appID, app, arg)", 'fmt.Errorf("SMAppService unavailable")')
    login = login.replace("var app string", "").replace("if app, err =", "if _, err =")
    for pkg in ["os", "bytes", "io/fs", "encoding/xml", "path/filepath"]:
        login = login.replace(f'"{pkg}"', "")
    write(DARWIN + "login.go", login)


def application():
    app = read(DARWIN + "app.go")
    window = read(DARWIN + "window.go")
    template = (TEMPLATES / "backend.go.in").read_text()
    run_loop = part(app, "// A run loop source drives", "// Appearance (dark mode)")
    dispatch = part(app, "var dispatchCallback", "func (b *Backend) Step")
    # drainMainQueue serves auxiliary windows. Dispatch still drains RunOnMain.
    write(DARWIN + "app.go", template.replace("// RUN_LOOP", run_loop) +
          part(app, "var theBackend", "func (b *Backend) Name") +
          part(app, "func (b *Backend) IsMainThread", "func (b *Backend) Init") +
          dispatch.replace("drainMainQueue()", "") +
          function(read(DARWIN + "popover.go"), "func inRect(") +
          function(read(DARWIN + "surface_input.go"), "func units(") +
          function(window, "func nsColor(") +
          function(window, "func primaryScreenHeight(") +
          function(window, "func rectFromMac("))


for path in ["go.mod", "LICENSE", "internal/accelerator/accelerator.go", PLATFORM + "menu.go"]:
    write(path, read(path))
public_api()
native_menu()
login_service()
application()
subprocess.run(["gofmt", "-w", str(OUT)], check=True)
shutil.copyfile("go.sum", ".build/tray.sum")
Path(".build/tray.mod").write_text(Path("go.mod").read_text() + f"\nreplace {MODULE} => ./{OUT}\n")
