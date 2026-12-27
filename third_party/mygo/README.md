# MyGo for NetNeko

This directory contains a macOS tray-only adaptation of [MyGo v0.11.1](https://github.com/egoist/mygo/tree/v0.11.1), distributed under the [upstream MIT license](LICENSE).

NetNeko adapts the upstream tray and menu backend, accelerator parser, main-thread dispatch queue and macOS 13+ login service. PostImage queues an immutable NSImage and tooltip for the status button on the main thread. Menu.Tracking reports menu opening and closing so hidden items need no periodic work. The Objective-C bindings, application lifecycle, menu API and platform interfaces are reduced to the subset needed by NetNeko. Window creation, WebKit, IPC, update checks and legacy login agents are excluded.

The root Go module resolves MyGo to this directory. When updating, review upstream changes to these components and run the app and module tests before committing.
