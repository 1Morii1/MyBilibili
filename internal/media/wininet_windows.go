package media

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	wininet             = windows.NewLazySystemDLL("wininet.dll")
	internetOpen        = wininet.NewProc("InternetOpenW")
	internetSetOption   = wininet.NewProc("InternetSetOptionW")
	internetCloseHandle = wininet.NewProc("InternetCloseHandle")

	mfProxyState   loopbackProxyState
	mfProxySession winINetSession // accessed only under mfProxyState's lock
)

// SyncLoopbackProxy runs at startup and before each local stream. MF can
// open its own Internet sessions for HLS segments after resolving the
// playlist through our no-proxy locator (#772).
func SyncLoopbackProxy() {
	err := mfProxyState.sync(func() (loopbackProxyConfig, error) {
		s, err := readInternetProxySettings()
		if err != nil {
			return loopbackProxyConfig{}, err
		}
		return manualLoopbackProxy(s.server, s.override, s.pac, s.detect), nil
	}, mfProxySession.apply)
	if err != nil {
		log.Printf("media: WinINet loopback proxy: %v", err)
	}
}

const (
	openPreconfig       = 0
	optionRefresh       = 37
	optionPerConnection = 75
	perConnFlags        = 1
	perConnProxyServer  = 2
	perConnProxyBypass  = 3
	proxyTypeDirect     = 1
	proxyTypeProxy      = 2
)

// INTERNET_PER_CONN_OPTIONW's union holds a DWORD, LPWSTR or FILETIME.
type internetOption struct {
	key   uint32
	value uint64
}

type internetOptionList struct {
	size          uint32
	connection    *uint16
	count, failed uint32
	options       *internetOption
}

type winINetSession struct {
	handle        uintptr
	startedDirect bool
	initial       internetProxySettings
}

// Query only the access mode of our own handle. The strings in the
// INTERNET_PROXY_INFO buffer are not needed and must not be logged.
func (h winINetSession) direct() bool {
	if h.handle == 0 {
		return false
	}
	query := wininet.NewProc("InternetQueryOptionA")
	if query.Find() != nil {
		return false
	}
	const optionProxy = 38
	var n uint32
	query.Call(h.handle, optionProxy, 0, uintptr(unsafe.Pointer(&n)))
	if n < 4 || n > 1<<20 {
		return false
	}
	buf := make([]byte, n)
	ok, _, _ := query.Call(h.handle, optionProxy, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	const internetOpenTypeDirect = 1
	return ok != 0 && n >= 4 && *(*uint32)(unsafe.Pointer(&buf[0])) == internetOpenTypeDirect
}

func (h winINetSession) restore() error {
	// A refresh alone may retain the per-process manual proxy. Restore an
	// originally direct session only while the system policy is unchanged.
	// Never override new proxy or automatic configuration from the OS.
	if h.startedDirect {
		if now, err := readInternetProxySettings(); err == nil && now == h.initial && !now.detect && now.pac == "" {
			flags := internetOption{key: perConnFlags, value: proxyTypeDirect}
			list := internetOptionList{count: 1, options: &flags}
			list.size = uint32(unsafe.Sizeof(list))
			if err := h.set(optionPerConnection, unsafe.Pointer(&list), uintptr(list.size)); err != nil {
				return err
			}
		}
	}
	return h.set(optionRefresh, nil, 0)
}

func (h *winINetSession) apply(c loopbackProxyConfig) error {
	if c.server == "" {
		if h.handle == 0 {
			return nil
		}
		// Reload the active connection on the original PRECONFIG handle.
		// Closing alone would leave the process override in place.
		if err := h.restore(); err != nil {
			return err
		}
		internetCloseHandle.Call(h.handle)
		*h = winINetSession{}
		log.Print("media: refreshed WinINet proxy from system settings")
		return nil
	}
	if h.handle == 0 {
		for _, proc := range []*windows.LazyProc{internetOpen, internetSetOption, internetCloseHandle} {
			if err := proc.Find(); err != nil {
				return err
			}
		}
		agent, _ := windows.UTF16PtrFromString("MyDouyin")
		session, _, err := internetOpen.Call(uintptr(unsafe.Pointer(agent)), openPreconfig, 0, 0, 0)
		if session == 0 {
			return fmt.Errorf("InternetOpenW: %w", err)
		}
		h.handle = session
		if initial, e := readInternetProxySettings(); e == nil && h.direct() {
			h.initial = initial
			h.startedDirect = true
		}
	}
	var pins runtime.Pinner
	defer pins.Unpin()
	options, err := proxyOptions(c, &pins)
	if err != nil {
		return err
	}
	list := internetOptionList{count: uint32(len(options)), options: &options[0]}
	list.size = uint32(unsafe.Sizeof(list))
	if err := h.set(optionPerConnection, unsafe.Pointer(&list), uintptr(list.size)); err != nil {
		return err
	}
	log.Print("media: applied WinINet loopback bypass for this process")
	return nil
}

func proxyOptions(c loopbackProxyConfig, pins *runtime.Pinner) ([3]internetOption, error) {
	opts := [3]internetOption{{perConnFlags, proxyTypeDirect | proxyTypeProxy}, {key: perConnProxyServer}, {key: perConnProxyBypass}}
	for i, s := range []string{c.server, c.bypass} {
		p, err := windows.UTF16PtrFromString(s)
		if err != nil {
			return opts, err
		}
		pins.Pin(p) // The union's integer representation hides the pointer from Go.
		opts[i+1].value = uint64(uintptr(unsafe.Pointer(p)))
	}
	return opts, nil
}

// Option 75 affects the whole process on an InternetOpen handle, but writes
// system settings on NULL. Never fall back to NULL, even on open failure.
// https://learn.microsoft.com/windows/win32/wininet/option-flags
func (h winINetSession) set(option uintptr, data unsafe.Pointer, size uintptr) error {
	if h.handle == 0 {
		return errors.New("refusing to set global WinINet options")
	}
	if ok, _, err := internetSetOption.Call(h.handle, option, uintptr(data), size); ok == 0 {
		return fmt.Errorf("InternetSetOptionW(%d): %w", option, err)
	}
	return nil
}
