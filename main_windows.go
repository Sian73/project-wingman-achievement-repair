//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmDestroy               = 0x0002
	wmCommand               = 0x0111
	wmSetFont               = 0x0030
	wmDropFiles             = 0x0233
	bnClicked               = 0
	csHRedraw               = 0x0002
	csVRedraw               = 0x0001
	wsOverlapped            = 0x00000000
	wsCaption               = 0x00C00000
	wsSysMenu               = 0x00080000
	wsMinimizeBox           = 0x00020000
	wsVisible               = 0x10000000
	wsChild                 = 0x40000000
	wsTabStop               = 0x00010000
	bsPushButton            = 0
	ssLeft                  = 0
	ssCenter                = 1
	ssNoPrefix              = 0x80
	cwUseDefault            = ^uintptr(0x7fffffff)
	swShow                  = 5
	colorWindow             = 5
	defaultGUIFont          = 17
	mbOK                    = 0
	mbIconError             = 0x10
	mbIconInfo              = 0x40
	idSelectFile            = 1001
	idRepair                = 1002
	invalidHandle           = ^uintptr(0)
	clsctxInprocServer      = 1
	coinitApartmentThreaded = 2
	fosNoChangeDir          = 0x8
	fosForceFileSystem      = 0x40
	fosPathMustExist        = 0x800
	fosFileMustExist        = 0x1000
	sigdnFileSystemPath     = 0x80058000
)

type point struct{ X, Y int32 }
type message struct {
	HWnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndClassEx struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSmall                          uintptr
}
type guid struct {
	Data1        uint32
	Data2, Data3 uint16
	Data4        [8]byte
}

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	gdi32                = syscall.NewLazyDLL("gdi32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	ole32                = syscall.NewLazyDLL("ole32.dll")
	procRegisterClass    = user32.NewProc("RegisterClassExW")
	procCreateWindow     = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMsg     = user32.NewProc("TranslateMessage")
	procDispatchMsg      = user32.NewProc("DispatchMessageW")
	procPostQuit         = user32.NewProc("PostQuitMessage")
	procMessageBox       = user32.NewProc("MessageBoxW")
	procSetWindowText    = user32.NewProc("SetWindowTextW")
	procEnableWindow     = user32.NewProc("EnableWindow")
	procSendMessage      = user32.NewProc("SendMessageW")
	procLoadCursor       = user32.NewProc("LoadCursorW")
	procSetDPIAware      = user32.NewProc("SetProcessDPIAware")
	procGetModule        = kernel32.NewProc("GetModuleHandleW")
	procGetStockObj      = gdi32.NewProc("GetStockObject")
	procCreateFont       = gdi32.NewProc("CreateFontW")
	procDeleteObject     = gdi32.NewProc("DeleteObject")
	procDragAccept       = shell32.NewProc("DragAcceptFiles")
	procDragQueryFile    = shell32.NewProc("DragQueryFileW")
	procDragFinish       = shell32.NewProc("DragFinish")
	procSHCreateItem     = shell32.NewProc("SHCreateItemFromParsingName")
	procCoInitialize     = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
)

var (
	mainWindow, pathLabel, statusLabel, repairButton uintptr
	selectedPath                                     string
	selectedInspect                                  saveInspection
	bodyFont, titleFont                              uintptr
	clsidFileOpenDialog                              = guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidFileOpenDialog                                = guid{0xD57C7288, 0xD4AD, 0x4768, [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	iidShellItem                                     = guid{0x43826D1E, 0xE718, 0x42EE, [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

func utf16Ptr(s string) *uint16   { p, _ := syscall.UTF16PtrFromString(s); return p }
func setText(h uintptr, s string) { procSetWindowText.Call(h, uintptr(unsafe.Pointer(utf16Ptr(s)))) }
func messageBox(title, text string, flags uintptr) {
	procMessageBox.Call(mainWindow, uintptr(unsafe.Pointer(utf16Ptr(text))), uintptr(unsafe.Pointer(utf16Ptr(title))), flags)
}
func createControl(class, text string, style uintptr, x, y, w, h int32, id uintptr) uintptr {
	handle, _, _ := procCreateWindow.Call(0, uintptr(unsafe.Pointer(utf16Ptr(class))), uintptr(unsafe.Pointer(utf16Ptr(text))), style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), mainWindow, id, 0, 0)
	font := bodyFont
	if font == 0 {
		font, _, _ = procGetStockObj.Call(defaultGUIFont)
	}
	procSendMessage.Call(handle, wmSetFont, font, 1)
	return handle
}
func failedHRESULT(r uintptr) bool { return int32(uint32(r)) < 0 }
func comCall(obj, index uintptr, args ...uintptr) (uintptr, error) {
	if obj == 0 {
		return 0, fmt.Errorf("%s", tr("gui.empty_com"))
	}
	vt := *(*uintptr)(unsafe.Pointer(obj))
	method := *(*uintptr)(unsafe.Pointer(vt + index*unsafe.Sizeof(uintptr(0))))
	callArgs := append([]uintptr{obj}, args...)
	r, _, e := syscall.SyscallN(method, callArgs...)
	if failedHRESULT(r) {
		return r, fmt.Errorf("HRESULT 0x%08X：%v", uint32(r), e)
	}
	return r, nil
}
func releaseCOM(obj uintptr) {
	if obj != 0 {
		_, _ = comCall(obj, 2)
	}
}
func utf16PointerToString(p uintptr) string {
	if p == 0 {
		return ""
	}
	u := make([]uint16, 0, 260)
	for i := uintptr(0); i < 32768; i++ {
		v := *(*uint16)(unsafe.Pointer(p + i*2))
		if v == 0 {
			break
		}
		u = append(u, v)
	}
	return syscall.UTF16ToString(append(u, 0))
}

func chooseFile() {
	var dialog uintptr
	hr, _, callErr := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOpenDialog)), 0, clsctxInprocServer, uintptr(unsafe.Pointer(&iidFileOpenDialog)), uintptr(unsafe.Pointer(&dialog)))
	if failedHRESULT(hr) || dialog == 0 {
		messageBox(tr("gui.open_failed"), fmt.Sprintf("CoCreateInstance: 0x%08X, %v", uint32(hr), callErr), mbOK|mbIconError)
		return
	}
	defer releaseCOM(dialog)
	_, _ = comCall(dialog, 9, fosNoChangeDir|fosForceFileSystem|fosPathMustExist|fosFileMustExist)
	_, _ = comCall(dialog, 15, uintptr(unsafe.Pointer(utf16Ptr("stat.sav"))))
	_, _ = comCall(dialog, 17, uintptr(unsafe.Pointer(utf16Ptr(tr("gui.dialog_title")))))
	_, _ = comCall(dialog, 22, uintptr(unsafe.Pointer(utf16Ptr("sav"))))
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidate := filepath.Join(local, "ProjectWingman", "Saved", "SaveGames")
		if _, e := os.Stat(candidate); e == nil {
			var folder uintptr
			p := utf16Ptr(candidate)
			r, _, _ := procSHCreateItem.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&folder)))
			if !failedHRESULT(r) && folder != 0 {
				_, _ = comCall(dialog, 12, folder)
				releaseCOM(folder)
			}
		}
	}
	if _, e := comCall(dialog, 3, mainWindow); e != nil {
		return
	}
	var item uintptr
	if _, e := comCall(dialog, 20, uintptr(unsafe.Pointer(&item))); e != nil || item == 0 {
		return
	}
	defer releaseCOM(item)
	var pathPtr uintptr
	if _, e := comCall(item, 5, sigdnFileSystemPath, uintptr(unsafe.Pointer(&pathPtr))); e != nil || pathPtr == 0 {
		messageBox(tr("gui.path_failed"), tr("gui.no_filesystem_path"), mbOK|mbIconError)
		return
	}
	path := utf16PointerToString(pathPtr)
	procCoTaskMemFree.Call(pathPtr)
	selectPath(path)
}

func selectPath(path string) {
	selectedPath = ""
	procEnableWindow.Call(repairButton, 0)
	abs, e := filepath.Abs(path)
	if e != nil {
		setText(statusLabel, tr("gui.path_parse_failed"))
		return
	}
	inspection, e := inspectFile(abs)
	if e != nil {
		setText(pathLabel, abs)
		setText(statusLabel, tr("gui.inspect_failed", e.Error()))
		return
	}
	selectedPath = abs
	selectedInspect = inspection
	setText(pathLabel, abs)
	if inspection.AlreadyRepaired {
		setText(statusLabel, tr("gui.valid_repaired", inspection.MissionListCount))
	} else {
		mf := tr("gui.no_frontline")
		if inspection.HasFrontline59 {
			mf = tr("gui.has_frontline")
		}
		setText(statusLabel, tr("gui.valid_pending", inspection.PendingFieldCount, mf))
	}
	procEnableWindow.Call(repairButton, 1)
}
func runRepair() {
	if selectedPath == "" {
		return
	}
	running, e := isGameRunning()
	if e != nil {
		messageBox(tr("gui.cannot_continue"), e.Error(), mbOK|mbIconError)
		return
	}
	if running {
		messageBox(tr("gui.game_running_title"), tr("gui.game_running"), mbOK|mbIconError)
		return
	}
	procEnableWindow.Call(repairButton, 0)
	setText(statusLabel, tr("gui.repairing"))
	r, e := repairFile(selectedPath)
	if e != nil {
		procEnableWindow.Call(repairButton, 1)
		setText(statusLabel, tr("gui.repair_failed_status"))
		messageBox(tr("gui.repair_failed_title"), tr("gui.repair_failed_body", e.Error()), mbOK|mbIconError)
		return
	}
	if !r.Changed {
		setText(statusLabel, tr("gui.no_repair_status"))
		messageBox(tr("gui.no_repair_title"), tr("gui.no_repair_body"), mbOK|mbIconInfo)
		procEnableWindow.Call(repairButton, 1)
		return
	}
	setText(statusLabel, tr("gui.repair_done_status", len(r.Changes)))
	messageBox(tr("gui.repair_done_title"), tr("gui.repair_done_body", len(r.Changes), r.BackupRoot, r.ReportPath), mbOK|mbIconInfo)
	selectPath(selectedPath)
}
func handleDrop(drop uintptr) {
	defer procDragFinish.Call(drop)
	count, _, _ := procDragQueryFile.Call(drop, 0xFFFFFFFF, 0, 0)
	if count != 1 {
		messageBox(tr("gui.one_file_title"), tr("gui.one_file_body"), mbOK|mbIconError)
		return
	}
	length, _, _ := procDragQueryFile.Call(drop, 0, 0, 0)
	buf := make([]uint16, length+1)
	procDragQueryFile.Call(drop, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	selectPath(syscall.UTF16ToString(buf))
}
func windowProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case wmCommand:
		id := w & 0xFFFF
		notification := (w >> 16) & 0xFFFF
		if notification == bnClicked {
			if id == idSelectFile {
				chooseFile()
				return 0
			}
			if id == idRepair {
				runRepair()
				return 0
			}
		}
	case wmDropFiles:
		handleDrop(w)
		return 0
	case wmDestroy:
		if titleFont != 0 {
			procDeleteObject.Call(titleFont)
			titleFont = 0
		}
		if bodyFont != 0 {
			procDeleteObject.Call(bodyFont)
			bodyFont = 0
		}
		procPostQuit.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(msg), w, l)
	return r
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := procCoInitialize.Call(0, coinitApartmentThreaded)
	if !failedHRESULT(hr) {
		defer procCoUninitialize.Call()
	}
	procSetDPIAware.Call()
	instance, _, _ := procGetModule.Call(0)
	className := utf16Ptr("PWAchievementRepairWindow")
	cursor, _, _ := procLoadCursor.Call(0, 32512)
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), Style: csHRedraw | csVRedraw, WndProc: syscall.NewCallback(windowProc), Instance: instance, Cursor: cursor, Background: colorWindow + 1, ClassName: className}
	if r, _, e := procRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		messageBox(tr("gui.start_failed"), tr("gui.register_failed", e), mbOK|mbIconError)
		return
	}
	mainWindow, _, _ = procCreateWindow.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf16Ptr(tr("gui.app_title")))), wsOverlapped|wsCaption|wsSysMenu|wsMinimizeBox|wsVisible, cwUseDefault, cwUseDefault, 760, 390, 0, 0, instance, 0)
	if mainWindow == 0 || mainWindow == invalidHandle {
		messageBox(tr("gui.start_failed"), tr("gui.create_failed"), mbOK|mbIconError)
		return
	}
	fontHeight := int32(-17)
	titleHeight := int32(-21)
	h := uintptr(uint32(fontHeight))
	th := uintptr(uint32(titleHeight))
	bodyFont, _, _ = procCreateFont.Call(h, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16Ptr("Microsoft YaHei UI"))))
	titleFont, _, _ = procCreateFont.Call(th, 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16Ptr("Microsoft YaHei UI"))))
	title := createControl("STATIC", tr("gui.app_title"), wsChild|wsVisible|ssCenter, 20, 20, 710, 30, 0)
	if titleFont != 0 {
		procSendMessage.Call(title, wmSetFont, titleFont, 1)
	}
	createControl("STATIC", tr("gui.instructions"), wsChild|wsVisible|ssCenter, 20, 58, 710, 24, 0)
	createControl("BUTTON", tr("gui.choose"), wsChild|wsVisible|wsTabStop|bsPushButton, 285, 95, 180, 38, idSelectFile)
	createControl("STATIC", tr("gui.selected_label"), wsChild|wsVisible|ssLeft, 30, 152, 690, 22, 0)
	pathLabel = createControl("STATIC", tr("gui.none_selected"), wsChild|wsVisible|ssLeft|ssNoPrefix, 30, 176, 690, 48, 0)
	statusLabel = createControl("STATIC", tr("gui.waiting"), wsChild|wsVisible|ssLeft|ssNoPrefix, 30, 232, 690, 42, 0)
	repairButton = createControl("BUTTON", tr("gui.repair"), wsChild|wsVisible|wsTabStop|bsPushButton, 285, 286, 180, 42, idRepair)
	procEnableWindow.Call(repairButton, 0)
	procDragAccept.Call(mainWindow, 1)
	procShowWindow.Call(mainWindow, swShow)
	procUpdateWindow.Call(mainWindow)
	var msg message
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMsg.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMsg.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
