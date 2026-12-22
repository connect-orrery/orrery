package update

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winhttp         = windows.NewLazySystemDLL("winhttp.dll")
	userProxyConfig = winhttp.NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	openSession     = winhttp.NewProc("WinHttpOpen")
	closeHandle     = winhttp.NewProc("WinHttpCloseHandle")
	proxyForURL     = winhttp.NewProc("WinHttpGetProxyForUrl")
	globalFree      = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalFree")
)

// text returns a string that Windows made, and frees it.
func text(s *uint16) string {
	if s == nil {
		return ""
	}
	defer globalFree.Call(uintptr(unsafe.Pointer(s)))
	return windows.UTF16PtrToString(s)
}

// systemProxy returns the proxies that this user's Windows settings name for
// address. It is empty if there are none.
func systemProxy(address string) string {
	var config struct {
		autoDetect            int32
		script, proxy, bypass *uint16
	}
	if ok, _, _ := userProxyConfig.Call(uintptr(unsafe.Pointer(&config))); ok == 0 {
		return ""
	}
	script, proxy := text(config.script), text(config.proxy)
	text(config.bypass)
	if script != "" {
		if chosen, ok := scriptProxy(script, address); ok {
			return chosen
		}
	}
	return proxy
}

// scriptProxy asks the script at the address script for the proxies. Windows
// runs it, in a process of its own.
func scriptProxy(script, address string) (proxies string, ok bool) {
	const noProxy, scriptAddress = 1, 2
	where, err := windows.UTF16PtrFromString(script)
	if err != nil {
		return "", false
	}
	to, err := windows.UTF16PtrFromString(address)
	if err != nil {
		return "", false
	}
	session, _, _ := openSession.Call(0, noProxy, 0, 0, 0)
	if session == 0 {
		return "", false
	}
	defer closeHandle.Call(session)
	options := struct {
		flags, detect uint32
		script        *uint16
		_             uintptr
		_             uint32
		logon         int32
	}{flags: scriptAddress, script: where}
	var info struct {
		access        uint32
		proxy, bypass *uint16
	}
	if done, _, _ := proxyForURL.Call(session, uintptr(unsafe.Pointer(to)), uintptr(unsafe.Pointer(&options)), uintptr(unsafe.Pointer(&info))); done == 0 {
		return "", false
	}
	text(info.bypass)
	return text(info.proxy), true
}
