//go:build !windows

package main

import "time"

// applyWindowShape does nothing here: frameless windows are drawn square by the
// window system, and only the rim in the frontend hints at the rounded design.
func applyWindowShape(radius int) {}

// toggleMaximise reports false so the caller falls back to Wails on this platform.
func toggleMaximise() bool { return false }

func cloakWindowForPreRender() bool { return false }

func restoreTaskbarStyleWhileCloaked() {}

func uncloakWindow() {}

func waitForWindowPaint(maxWait time.Duration) {}
