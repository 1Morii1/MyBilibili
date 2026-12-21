package mpv

import (
	"errors"
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user          = windows.NewLazySystemDLL("user32.dll")
	createWindow  = user.NewProc("CreateWindowExW")
	destroyWindow = user.NewProc("DestroyWindow")
	findWindow    = user.NewProc("FindWindowExW")
	getClient     = user.NewProc("GetClientRect")
	moveWindow    = user.NewProc("SetWindowPos")
	showWindow    = user.NewProc("ShowWindow")
	windowRegion  = user.NewProc("SetWindowRgn")
	gdi           = windows.NewLazySystemDLL("gdi32.dll")
	roundRect     = gdi.NewProc("CreateRoundRectRgn")
	deleteObject  = gdi.NewProc("DeleteObject")
	combineRgn    = gdi.NewProc("CombineRgn")
)

type placement struct{ x, y, w, h, cut, radius, top int }
type Host struct {
	parent, Handle uintptr
	visible        bool
	last           placement
	hole           rect
	holeRadius     float32
	scaleX, scaleY float64
}
type rect struct{ left, top, right, bottom int32 }

func class(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }

// The disabled child lets the native UI below it keep mouse and keyboard
// ownership. The video swap chain is never copied into a BGRA UI texture.
// Only call Host methods on the window thread.
func NewHost(hwnd uintptr) (*Host, error) {
	if hwnd == 0 {
		return nil, errors.New("窗口尚未就绪")
	}
	parent, _, _ := findWindow.Call(hwnd, 0, uintptr(unsafe.Pointer(class("MyGoSurface"))), 0)
	if parent == 0 {
		return nil, errors.New("找不到原生绘图窗口")
	}
	return attach(parent)
}
func attach(parent uintptr) (*Host, error) {
	const style = 0x40000000 | 0x08000000 | 0x04000000 | 0x02000000 // child, disabled, clip siblings and children
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class("STATIC"))), 0, style, 0, 0, 640, 360, parent, 0, 0, 0)
	if h == 0 {
		return nil, err
	}
	return &Host{parent: parent, Handle: h}, nil
}
func (h *Host) Placed() bool { return h != nil && h.visible && h.last.w > 0 && h.last.h > 0 }
func (h *Host) Hide() {
	if h != nil && h.visible {
		showWindow.Call(h.Handle, 0)
		h.visible = false
	}
}
func (h *Host) Destroy() {
	if h != nil && h.Handle != 0 {
		destroyWindow.Call(h.Handle)
		h.Handle = 0
		h.visible = false
	}
}

// Keep a native MyGo dialog clickable above the video even though
// Windows renders the child HWND on top of the parent surface.
func (h *Host) Exclude(x, y, w, height float32) { h.ExcludeRadius(x, y, w, height, 21.5) }
func (h *Host) ExcludeRadius(x, y, w, height, radius float32) {
	if h == nil || h.Handle == 0 {
		return
	}
	r := rect{}
	if w > 0 && height > 0 {
		r = rect{int32(float64(x) * h.scaleX), int32(float64(y) * h.scaleY), int32(math.Ceil(float64(x+w) * h.scaleX)), int32(math.Ceil(float64(y+height) * h.scaleY))}
	}
	if r == h.hole && radius == h.holeRadius {
		return
	}
	h.hole = r
	h.holeRadius = radius
	if h.visible {
		h.clip(h.last)
	}
}
func (h *Host) clip(pos placement) {
	d := uintptr(2 * pos.radius)
	region, _, _ := roundRect.Call(0, 0, uintptr(pos.w+1), uintptr(pos.h-pos.cut+1), d, d)
	if region == 0 {
		return
	}
	if pos.top > 0 {
		clip, _, _ := roundRect.Call(0, uintptr(pos.top), uintptr(pos.w+1), uintptr(pos.h+1), 0, 0)
		if clip != 0 {
			combineRgn.Call(region, region, clip, 1)
			deleteObject.Call(clip)
		}
	}
	if r := h.hole; r.right > r.left && r.bottom > r.top {
		radius := uintptr(float64(2*h.holeRadius) * h.scaleX)
		exclude, _, _ := roundRect.Call(uintptr(int(r.left)-pos.x), uintptr(int(r.top)-pos.y), uintptr(int(r.right)-pos.x+1), uintptr(int(r.bottom)-pos.y+1), radius, radius)
		if exclude != 0 {
			combineRgn.Call(region, region, exclude, 4)
			deleteObject.Call(exclude)
		}
	}
	if ok, _, _ := windowRegion.Call(h.Handle, region, 1); ok == 0 {
		deleteObject.Call(region)
	}
}

// A window region leaves the fullscreen controls exposed without resizing
// the decoding surface when the pointer moves in and out.
func (h *Host) Place(x, y, w, height, viewW, viewH, cut, radius float32) {
	h.PlaceClipped(x, y, w, height, viewW, viewH, cut, radius, 0)
}

// The child HWND must stay below the sticky title bar as the page scrolls.
func (h *Host) PlaceClipped(x, y, w, height, viewW, viewH, cut, radius, top float32) {
	if h == nil || h.Handle == 0 {
		return
	}
	var r rect
	ok, _, _ := getClient.Call(h.parent, uintptr(unsafe.Pointer(&r)))
	if ok == 0 || r.right <= 0 || r.bottom <= 0 || viewW <= 0 || viewH <= 0 || w < 2 || height < 2 || y+height-cut <= top || y >= viewH {
		h.Hide()
		return
	}
	sx, sy := float64(r.right)/float64(viewW), float64(r.bottom)/float64(viewH)
	px := func(v float32) int { return int(math.Round(float64(v) * sx)) }
	py := func(v float32) int { return int(math.Round(float64(v) * sy)) }
	pos := placement{px(x), py(y), px(x+w) - px(x), py(y+height) - py(y), py(cut), px(radius), max(0, py(top)-py(y))}
	if pos == h.last && h.visible {
		return
	}
	h.scaleX, h.scaleY = sx, sy
	h.clip(pos)
	ok, _, _ = moveWindow.Call(h.Handle, 0, uintptr(pos.x), uintptr(pos.y), uintptr(pos.w), uintptr(pos.h), 0x10|0x40)
	if ok != 0 {
		h.visible = true
		h.last = pos
	}
}
