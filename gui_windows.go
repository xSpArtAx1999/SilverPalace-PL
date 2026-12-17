//go:build windows

package main

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const width = 880
const height = 500
const wmDone = 0x8001

var gdi = syscall.NewLazyDLL("gdi32.dll")
var stateText = "Wskaż katalog Silver Palace."
var stateColor = muted
var working bool
var allButtons []uintptr
var fontSmall, fontNormal, fontLarge, fontTitle, fontSubtitle uintptr
var brushEdit, winIcon uintptr
var events = make(chan event, 4)

type event struct {
	text string
	err  error
}
type rect struct{ left, top, right, bottom int32 }
type paintStruct struct {
	dc                 uintptr
	erase              int32
	rect               rect
	restore, incUpdate int32
	reserved           [32]byte
}
type bitmapInfo struct {
	size                   uint32
	width, height          int32
	planes, bitCount       uint16
	compression, sizeImage uint32
	x, y                   int32
	colors, important      uint32
}
type drawItem struct {
	typ, id, item, action, state uint32
	hwnd, dc                     uintptr
	r                            rect
	data                         uintptr
}

func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var white = rgb(237, 239, 250)
var muted = rgb(170, 179, 211)
var violet = rgb(189, 174, 255)
var green = rgb(151, 226, 186)

func mkFont(size, weight int, face string) uintptr {
	r, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(int32(-size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(face))
	return r
}
func fill(dc uintptr, r rect, c uintptr) {
	b, _, _ := gdi.NewProc("CreateSolidBrush").Call(c)
	user32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&r)), b)
	gdi.NewProc("DeleteObject").Call(b)
}
func text(dc uintptr, r rect, s string, f, c uintptr, flags uintptr) {
	gdi.NewProc("SelectObject").Call(dc, f)
	gdi.NewProc("SetBkMode").Call(dc, 1)
	gdi.NewProc("SetTextColor").Call(dc, c)
	b, _ := syscall.UTF16FromString(strings.ReplaceAll(s, "\x00", ""))
	user32.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)-1), uintptr(unsafe.Pointer(&r)), flags|0x800)
	runtime.KeepAlive(b)
}
func lineText(dc uintptr, x, y, w int, s string, f, c uintptr) {
	text(dc, rect{int32(x), int32(y), int32(x + w), int32(y + 28)}, s, f, c, 0x20|0x8000)
}
func wrapped(dc uintptr, x, y, w, h int, s string, f, c uintptr) {
	text(dc, rect{int32(x), int32(y), int32(x + w), int32(y + h)}, s, f, c, 0x10|0x40000)
}
func repaint() { user32.NewProc("InvalidateRect").Call(window, 0, 0) }
func paint(h uintptr) {
	var ps paintStruct
	dc, _, _ := user32.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&ps)))
	defer user32.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&ps)))
	mem, _, _ := gdi.NewProc("CreateCompatibleDC").Call(dc)
	if mem == 0 {
		return
	}
	defer gdi.NewProc("DeleteDC").Call(mem)
	bm, _, _ := gdi.NewProc("CreateCompatibleBitmap").Call(dc, width, height)
	if bm == 0 {
		return
	}
	old, _, _ := gdi.NewProc("SelectObject").Call(mem, bm)
	defer func() { gdi.NewProc("SelectObject").Call(mem, old); gdi.NewProc("DeleteObject").Call(bm) }()
	if len(backdrop) == width*height*4 {
		bi := bitmapInfo{size: 40, width: width, height: height, planes: 1, bitCount: 32}
		gdi.NewProc("StretchDIBits").Call(mem, 0, 0, width, height, 0, 0, width, height, uintptr(unsafe.Pointer(&backdrop[0])), uintptr(unsafe.Pointer(&bi)), 0, 0x00CC0020)
	} else {
		fill(mem, rect{0, 0, width, height}, rgb(15, 20, 39))
		fill(mem, rect{22, 204, 858, 348}, rgb(27, 33, 56))
	}
	lineText(mem, 36, 24, 450, "FANOWSKA POLSKA LOKALIZACJA", fontSmall, violet)
	text(mem, rect{34, 56, 680, 130}, "Silver Palace", fontTitle, white, 0x20)
	lineText(mem, 38, 130, 560, "SPOLSZCZENIE PC", fontSubtitle, violet)
	lineText(mem, 38, 164, 560, "Native v0.8  ·  TEST klienta 1.0.1.11", fontSmall, muted)
	lineText(mem, 38, 216, 800, "Katalog gry", fontLarge, white)
	wrapped(mem, 38, 299, 804, 50, stateText, fontNormal, stateColor)
	lineText(mem, 38, 435, 804, "Po instalacji wybierz język English w ustawieniach gry.", fontSmall, white)
	lineText(mem, 38, 467, 804, "Nieoficjalny projekt. Instalacja wyłącznie za zgodą wydawcy.", fontSmall, muted)
	gdi.NewProc("BitBlt").Call(dc, 0, 0, width, height, mem, 0, 0, 0x00CC0020)
}
func ownerButton(d *drawItem) {
	selected := d.state&1 != 0
	disabled := d.state&4 != 0
	primary := d.id == 103

	c := rgb(43, 49, 78)
	edge := rgb(103, 112, 159)
	if primary {
		c = rgb(87, 66, 156)
		edge = rgb(188, 163, 255)
	}
	if selected {
		c = rgb(60, 49, 111)
	}
	if disabled {
		c = rgb(35, 40, 59)
		edge = rgb(72, 77, 104)
	}
	fill(d.dc, d.r, edge)
	r := d.r
	r.left++
	r.top++
	r.right--
	r.bottom--
	fill(d.dc, r, c)
	var b [256]uint16
	gettext.Call(d.hwnd, uintptr(unsafe.Pointer(&b[0])), 256)
	s := syscall.UTF16ToString(b[:])
	tc := white
	if disabled {
		tc = muted
	}
	f := fontNormal
	if primary {
		f = fontLarge
	}
	text(d.dc, r, s, f, tc, 0x25)
	if d.state&0x10 != 0 {
		r.left += 3
		r.top += 3
		r.right -= 3
		r.bottom -= 3
		user32.NewProc("DrawFocusRect").Call(d.dc, uintptr(unsafe.Pointer(&r)))
	}
}
func btn(id int, label string, x, y, w, h int) uintptr {
	p := control("BUTTON", label, x, y, w, h, uintptr(id), 0x1000b)
	allButtons = append(allButtons, p)
	return p
}
func enable(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	user32.NewProc("EnableWindow").Call(h, v)
}
func setWorking(v bool) {
	working = v
	for _, p := range allButtons {
		enable(p, !v)
	}
	enable(edit, !v)
	repaint()
}
func post(e event) { events <- e; user32.NewProc("PostMessageW").Call(window, wmDone, 0, 0) }

func check() {
	r, v, h, e := inspect(input())
	stateColor = muted
	if e != nil {
		stateText = e.Error()
		repaint()
		return
	}
	if input() != r {
		set(edit, r)
	}
	if e = checkCompatibility(r, v); e != nil {
		stateText = e.Error()
		stateColor = violet
	} else if h == current {
		stateText = "Spolszczenie jest zainstalowane."
		stateColor = green
		if v == experimental {
			stateText = "Pakiet zainstalowany. 1.0.1.11: działanie w grze do potwierdzenia."
			stateColor = violet
		}
	} else if h != "" && !known(h) {
		stateText = "Nieznany pakiet językowy. Nic nie zostanie nadpisane."
		stateColor = violet
	} else if e = conflicts(r); e != nil {
		stateText = e.Error()
		stateColor = violet
	} else {
		stateText = "Gra wykryta. Gotowe do instalacji."
		stateColor = green
		if v == experimental {
			stateText = "1.0.1.11: SHA-256 16 pakietów zgodne. Instalacja testowa."
			stateColor = violet
		}
	}
	repaint()
}
func runOperation(id int) {
	if working {
		return
	}
	path := input()
	if _, e := resolve(path); e != nil {
		message(e.Error(), 0x30)
		return
	}
	if id == 103 {
		root, v, _, err := inspect(path)
		if err == nil {
			err = checkCompatibility(root, v)
		}
		if err != nil {
			message(err.Error(), 0x30)
			return
		}
		prompt := "Zainstalować polską lokalizację? Instaluj wyłącznie za zgodą wydawcy."
		if v == experimental {
			prompt = "Wersja TESTOWA 1.0.1.11. Zgodność SHA-256 plików nie gwarantuje działania gry. W razie problemu zamknij grę i odinstaluj pakiet. Instaluj wyłącznie za zgodą wydawcy. Kontynuować?"
		}
		if message(prompt, 0x34) != 6 {
			return
		}
	}
	if id == 104 && message("Usunąć spolszczenie? Oryginalne zasoby pozostaną bez zmian.", 0x24) != 6 {
		return
	}
	setWorking(true)
	stateColor = muted
	stateText = "Trwa instalacja…"
	if id == 104 {
		stateText = "Trwa odinstalowanie…"
	}
	repaint()
	go func() {
		var m string
		var e error
		if id == 103 {
			m, e = install(path, busy)
		} else {
			m, e = uninstall(path, busy)
		}
		post(event{text: m, err: e})
	}()
}
func proc(h, m, w, l uintptr) uintptr {
	switch m {
	case 0x14:
		return 1
	case 0x0f:
		paint(h)
		return 0
	case 0x2b:
		if l != 0 {
			ownerButton((*drawItem)(unsafe.Pointer(l)))
			return 1
		}
	case 0x133:
		if l == edit {
			gdi.NewProc("SetTextColor").Call(w, white)
			gdi.NewProc("SetBkColor").Call(w, rgb(18, 23, 42))
			return brushEdit
		}
	case wmDone:
		ev := <-events
		setWorking(false)
		check()
		if ev.err != nil {
			stateText = ev.err.Error()
			stateColor = violet
			message(ev.err.Error(), 0x30)
		} else {
			message(ev.text, 0x40)
		}
		repaint()
		return 0
	case 0x111:
		if working {
			return 0
		}
		switch w & 0xffff {
		case 101:
			browse()
		case 105:
			if p := auto(); p != "" {
				set(edit, p)
				check()
			} else {
				message("Nie znaleziono jednej instalacji. Wybierz folder ręcznie.", 0x40)
			}
		case 103, 104:
			runOperation(int(w & 0xffff))
		case 120:
			if w>>16 == 0x300 {
				stateText = "Wskazano folder. Zgodność zostanie sprawdzona przed instalacją."
				stateColor = muted
				repaint()
			}
		}
		return 0
	case 0x10:
		if working {
			message("Operacja jest w toku.", 0x40)
			return 0
		}
	case 2:
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := def.Call(h, m, w, l)
	return r
}
func main() {
	runtime.LockOSThread()
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, ptr("Local\\SilverPalacePL_Offline"))
	if mutex == 0 {
		return
	}
	defer kernel.NewProc("CloseHandle").Call(mutex)
	if err == syscall.Errno(183) {
		message("Manager jest już uruchomiony.", 0x40)
		return
	}
	ole.NewProc("CoInitializeEx").Call(0, 2)
	defer ole.NewProc("CoUninitialize").Call()

	fontSmall = mkFont(15, 400, "Segoe UI")
	fontNormal = mkFont(17, 400, "Segoe UI")
	fontLarge = mkFont(20, 600, "Segoe UI")
	fontTitle = mkFont(52, 400, "Georgia")
	fontSubtitle = mkFont(21, 600, "Segoe UI")
	font = fontNormal
	brushEdit, _, _ = gdi.NewProc("CreateSolidBrush").Call(rgb(18, 23, 42))
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	if len(iconPNG) > 0 {
		winIcon, _, _ = user32.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&iconPNG[0])), uintptr(len(iconPNG)), 1, 0x30000, 32, 32, 0)
	}
	if winIcon == 0 {
		winIcon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512)
	}
	class := ptr("SPPL_Offline_2026")
	wc := wndClass{proc: syscall.NewCallback(proc), instance: inst, icon: winIcon, cursor: cursor, class: class}
	reg, _, _ := user32.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	if reg == 0 {
		return
	}
	r := rect{0, 0, width, height}
	const style = 0x00CA0000
	user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	window, _, _ = create.Call(0, class, ptr("Silver Palace PL | Instalator spolszczenia"), style, 0x80000000, 0x80000000, uintptr(r.right-r.left), uintptr(r.bottom-r.top), 0, 0, inst, 0)
	if window == 0 {
		return
	}
	dark := int32(1)
	if p := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute"); p.Find() == nil {
		p.Call(window, 20, uintptr(unsafe.Pointer(&dark)), 4)
	}
	edit = control("EDIT", "", 38, 250, 560, 34, 120, 0x00810080)
	btn(105, "Wykryj grę", 610, 250, 118, 34)
	btn(101, "Wybierz…", 740, 250, 102, 34)
	btn(103, "Zainstaluj spolszczenie", 38, 366, 484, 54)
	btn(104, "Odinstaluj", 538, 366, 304, 54)
	if p := auto(); p != "" {
		set(edit, p)
		check()
	}
	user32.NewProc("ShowWindow").Call(window, 5)
	user32.NewProc("UpdateWindow").Call(window)
	var msg winMsg
	for {
		r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
	for _, p := range []uintptr{fontSmall, fontNormal, fontLarge, fontTitle, fontSubtitle, brushEdit} {
		gdi.NewProc("DeleteObject").Call(p)
	}
}
