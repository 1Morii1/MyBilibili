// Package mpv binds the libmpv client API in-process. Only the packaged,
// verified DLL and Windows system libraries take part in DLL resolution.
package mpv

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/windows"
)

type api struct {
	create    func() uintptr
	destroy   func(uintptr)
	init      func(uintptr) int32
	setOption func(uintptr, string, string) int32
	get       func(uintptr, string) *byte
	set       func(uintptr, string, string) int32
	free      func(*byte)
	command   func(uintptr, **byte) int32
	wait      func(uintptr, float64) *event
	errString func(int32) *byte
}
type event struct {
	ID, Error int32
	Reply     uint64
	Data      unsafe.Pointer
}
type endFile struct{ Reason, Error int32 }
type core struct {
	*api
	h uintptr
}

var loadMu sync.Mutex
var loaded *api

func load(path string) (*api, error) {
	loadMu.Lock()
	defer loadMu.Unlock()
	if loaded != nil {
		return loaded, nil
	}
	if !filepath.IsAbs(path) {
		return nil, errors.New("libmpv 需要绝对路径")
	}
	dll, err := windows.LoadLibraryEx(path, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, err
	}
	a := &api{}
	for name, ptr := range map[string]any{
		"mpv_create": &a.create, "mpv_initialize": &a.init, "mpv_terminate_destroy": &a.destroy,
		"mpv_set_option_string": &a.setOption, "mpv_get_property_string": &a.get, "mpv_set_property_string": &a.set,
		"mpv_command": &a.command, "mpv_wait_event": &a.wait, "mpv_error_string": &a.errString, "mpv_free": &a.free,
	} {
		addr, e := windows.GetProcAddress(dll, name)
		if e != nil {
			windows.FreeLibrary(dll)
			return nil, e
		}
		purego.RegisterFunc(ptr, addr)
	}
	loaded = a
	return a, nil
}
func (m core) check(code int32, op string) error {
	if code >= 0 {
		return nil
	}
	return fmt.Errorf("libmpv %s: %s", op, windows.BytePtrToString(m.errString(code)))
}
func (m core) option(key, value string) error { return m.check(m.setOption(m.h, key, value), key) }
func (m core) prop(key string) string {
	p := m.get(m.h, key)
	if p == nil {
		return ""
	}
	s := windows.BytePtrToString(p)
	m.free(p)
	return s
}
func (m core) number(key string) float64 {
	v, err := strconv.ParseFloat(m.prop(key), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}
func (m core) cmd(args ...string) error {
	v := make([]*byte, len(args)+1)
	for i, arg := range args {
		p, e := windows.BytePtrFromString(arg)
		if e != nil {
			return e
		}
		v[i] = p
	}
	code := m.command(m.h, &v[0])
	runtime.KeepAlive(v)
	return m.check(code, args[0])
}
func yn(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// Check initializes the same client API without an audio or video device.
func Check(path string) error {
	m, err := newCore(Config{DLL: path, Headless: true})
	if err != nil {
		return err
	}
	defer m.destroy(m.h)
	if m.prop("mpv-version") == "" {
		return errors.New("libmpv 版本读取失败")
	}
	return nil
}
func newCore(cfg Config) (core, error) {
	lib, err := load(cfg.DLL)
	if err != nil {
		return core{}, err
	}
	m := core{lib, lib.create()}
	if m.h == 0 {
		return core{}, errors.New("libmpv 初始化失败")
	}
	options := [][2]string{
		{"config", "no"}, {"load-scripts", "no"}, {"ytdl", "no"}, {"terminal", "no"}, {"osc", "no"},
		{"input-default-bindings", "no"}, {"input-vo-keyboard", "no"}, {"input-cursor", "no"}, {"osd-level", "0"},
		{"sub-auto", "no"}, {"audio-file-auto", "no"}, {"keep-open", "yes"}, {"idle", "yes"}, {"pause", "yes"},
		{"volume", "0"}, {"mute", "yes"}, {"network-timeout", "12"}, {"demuxer-max-bytes", "64MiB"},
		{"demuxer-max-back-bytes", "12MiB"}, {"cache-on-disk", "no"},
	}
	if cfg.Headless {
		options = append(options, [2]string{"vo", "null"}, [2]string{"ao", "null"})
	} else {
		if cfg.Window == 0 {
			m.destroy(m.h)
			return core{}, errors.New("没有可用的视频窗口")
		}
		options = append(options, [][2]string{
			{"wid", strconv.FormatUint(uint64(uint32(cfg.Window)), 10)}, {"vo", "gpu-next"}, {"gpu-api", "d3d11"}, {"gpu-context", "d3d11"},
			{"hwdec", "auto-safe"}, {"d3d11-output-format", "rgb10_a2"}, {"target-colorspace-hint", "yes"},
			{"target-colorspace-hint-mode", "target"}, {"target-prim", "auto"}, {"target-trc", "auto"},
			{"tone-mapping", "auto"}, {"ao", "wasapi"}, {"audio-exclusive", yn(cfg.Exclusive)},
			{"gpu-shader-cache", "no"},
		}...)
	}
	if cfg.Audio != "" {
		options = append(options, [2]string{"audio-files", cfg.Audio})
	}
	for _, o := range options {
		if err = m.option(o[0], o[1]); err != nil {
			m.destroy(m.h)
			return core{}, err
		}
	}
	if err = m.check(m.init(m.h), "初始化"); err != nil {
		m.destroy(m.h)
		return core{}, err
	}
	return m, nil
}
