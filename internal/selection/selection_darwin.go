//go:build darwin && !ios

package selection

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/plugins/permissionflow"
)

// The accessibility API is ApplicationServices', its strings
// CoreFoundation's, loaded on the first read as mygo's permissionflow
// loads AXIsProcessTrusted: no cgo.

const (
	applicationServicesPath = "/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices"
	coreFoundationPath      = "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"

	kCFStringEncodingUTF8 = 0x08000100

	// AXError values.
	kAXErrorSuccess              = 0
	kAXErrorAttributeUnsupported = -25205
	kAXErrorAPIDisabled          = -25211
	kAXErrorNoValue              = -25212

	// messagingTimeout bounds the wait for an app that does not answer, in
	// seconds; the system's is 6.
	messagingTimeout = 1
)

var (
	loadOnce sync.Once
	loadErr  error

	axUIElementCreateSystemWide       func() uintptr
	axUIElementCopyAttributeValue     func(element, attribute uintptr, value *uintptr) int32
	axUIElementSetMessagingTimeout    func(element uintptr, seconds float32) int32
	cfStringCreateWithCString         func(alloc uintptr, s string, encoding uint32) uintptr
	cfStringGetLength                 func(s uintptr) int
	cfStringGetMaximumSizeForEncoding func(length int, encoding uint32) int
	cfStringGetCString                func(s uintptr, buf *byte, size int, encoding uint32) bool
	cfStringGetTypeID                 func() uint
	cfGetTypeID                       func(obj uintptr) uint
	cfRelease                         func(obj uintptr)

	// Kept for the life of the app.
	systemWide, focusedAttr, selectedTextAttr uintptr
)

func load() error {
	loadOnce.Do(func() {
		libs := map[string]uintptr{}
		for _, path := range []string{applicationServicesPath, coreFoundationPath} {
			h, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
			if err != nil {
				loadErr = fmt.Errorf("selection: %w", err)
				return
			}
			libs[path] = h
		}
		for _, f := range []struct {
			fn        any
			lib, name string
		}{
			{&axUIElementCreateSystemWide, applicationServicesPath, "AXUIElementCreateSystemWide"},
			{&axUIElementCopyAttributeValue, applicationServicesPath, "AXUIElementCopyAttributeValue"},
			{&axUIElementSetMessagingTimeout, applicationServicesPath, "AXUIElementSetMessagingTimeout"},
			{&cfStringCreateWithCString, coreFoundationPath, "CFStringCreateWithCString"},
			{&cfStringGetLength, coreFoundationPath, "CFStringGetLength"},
			{&cfStringGetMaximumSizeForEncoding, coreFoundationPath, "CFStringGetMaximumSizeForEncoding"},
			{&cfStringGetCString, coreFoundationPath, "CFStringGetCString"},
			{&cfStringGetTypeID, coreFoundationPath, "CFStringGetTypeID"},
			{&cfGetTypeID, coreFoundationPath, "CFGetTypeID"},
			{&cfRelease, coreFoundationPath, "CFRelease"},
		} {
			p, err := purego.Dlsym(libs[f.lib], f.name)
			if err != nil {
				loadErr = fmt.Errorf("selection: %w", err)
				return
			}
			purego.RegisterFunc(f.fn, p)
		}
		systemWide = axUIElementCreateSystemWide()
		// On the system-wide element, the timeout is every element's.
		axUIElementSetMessagingTimeout(systemWide, messagingTimeout)
		focusedAttr = cfStringCreateWithCString(0, "AXFocusedUIElement", kCFStringEncodingUTF8)
		selectedTextAttr = cfStringCreateWithCString(0, "AXSelectedText", kCFStringEncodingUTF8)
	})
	return loadErr
}

func selectedText() (string, error) {
	if st, err := permissionflow.Check(permissionflow.Accessibility); err != nil {
		return "", err
	} else if st != permissionflow.Granted {
		return "", ErrNotTrusted
	}
	if err := load(); err != nil {
		return "", err
	}
	focused, err := copyAttribute(systemWide, focusedAttr)
	if err != nil {
		return "", err
	}
	defer cfRelease(focused)
	value, err := copyAttribute(focused, selectedTextAttr)
	if err != nil {
		return "", err
	}
	defer cfRelease(value)
	if cfGetTypeID(value) != cfStringGetTypeID() {
		return "", ErrNotExposed
	}
	return goString(value), nil
}

// copyAttribute returns the value of an element's attribute, which the
// caller releases.
func copyAttribute(element, attr uintptr) (uintptr, error) {
	var value uintptr
	switch code := axUIElementCopyAttributeValue(element, attr, &value); {
	case code == kAXErrorSuccess && value != 0:
		return value, nil
	case code == kAXErrorSuccess, code == kAXErrorNoValue, code == kAXErrorAttributeUnsupported:
		return 0, ErrNotExposed
	case code == kAXErrorAPIDisabled:
		return 0, ErrNotTrusted
	default:
		return 0, fmt.Errorf("selection: AXError %d", code)
	}
}

func goString(s uintptr) string {
	size := cfStringGetMaximumSizeForEncoding(cfStringGetLength(s), kCFStringEncodingUTF8) + 1
	buf := make([]byte, size)
	if !cfStringGetCString(s, &buf[0], size, kCFStringEncodingUTF8) {
		return ""
	}
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}
