package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"battbuddy/internal/bluetooth"
	"battbuddy/internal/icon"
	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
)

//go:embed web/index.html web/app.js web/style.css web/widget.html web/widget.js web/widget.css
var assets embed.FS

type Snapshot struct {
	Devices     []bluetooth.Device   `json:"devices"`
	Preferences Preferences          `json:"preferences"`
	History     map[string][]Reading `json:"history"`
	Login       bool                 `json:"login"`
	Checked     string               `json:"checked"`
	Message     string               `json:"message"`
}

var updates = mygo.NewEvent[Snapshot]("snapshot")
var resetPanel = mygo.NewEvent[bool]("home")

// Refreshes, preference writes and alerts are serialized. No main-thread
// callback waits on this mutex: tray and UI operations can dispatch to it.
type Buddy struct {
	mu        sync.Mutex
	active    atomic.Bool
	path      string
	data      storage
	tray      *mygo.Tray
	widget    *desktopWidget
	dirty     bool
	tip       string
	iconLevel int
	iconLow   bool
	readOnly  bool
}

func (s *Buddy) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refresh()
}

func (s *Buddy) refresh() {
	devs, err := bluetooth.Scan()
	now := time.Now()
	view := Snapshot{Devices: devs, Preferences: s.data.Preferences, History: make(map[string][]Reading), Login: mygo.App.OpenAtLogin()}
	if err != nil {
		view.Message = "读取蓝牙设备失败，请重试或检查蓝牙设置"
		view.Devices = []bluetooth.Device{}
	} else {
		view.Checked = now.Format("15:04:05")
		changed, err := s.data.observe(now, devs, notify)
		if err != nil {
			view.Message = "通知发送失败，请检查 Windows 通知设置"
		}
		s.dirty = s.dirty || changed
		for _, d := range devs {
			if r := s.data.Records[d.ID]; r != nil {
				view.History[d.ID] = r.Days
			}
		}
	}
	if s.readOnly {
		view.Message = "无法读取本地设置，本次更改仅在运行期间有效"
	} else if s.dirty {
		if err := s.data.save(s.path); err != nil {
			view.Message = "无法保存设置，请检查应用数据目录权限"
		} else {
			s.dirty = false
		}
	}
	s.updateTray(devs)
	// The desktop is independent of the panel's visibility and suspension.
	mygo.RunOnMain(func() { s.widget.update(view) })
	if s.active.Load() {
		if err := updates.Broadcast(view); err != nil {
			log.Print(err)
		}
	}
}

func (s *Buddy) updateTray(devs []bluetooth.Device) {
	p := s.data.Preferences
	tip := trayTip(devs, p.Pinned)
	if tip != s.tip {
		s.tray.SetToolTip(tip)
		s.tip = tip
	}
	level := -1
	if d := trayDevice(devs, p.Pinned); d != nil {
		level = *d.Level
	}
	low := level >= 0 && level <= p.Threshold
	if level != s.iconLevel || low != s.iconLow {
		if err := s.tray.SetIcon(icon.Tray(level, low), false); err == nil {
			s.iconLevel, s.iconLow = level, low
		}
	}
}

func (s *Buddy) Configure(p Preferences) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validThreshold(p.Threshold) || len(p.Pinned) > 24 {
		return errors.New("设置值无效")
	}
	s.data.Preferences = p
	s.dirty = true
	s.refresh()
	return nil
}

func (s *Buddy) Startup(enabled bool) error {
	if err := mygo.App.SetOpenAtLogin(enabled); err != nil {
		return errors.New("设置开机自启失败")
	}
	s.Refresh()
	return nil
}

func (s *Buddy) BluetoothSettings() error {
	return mygo.Shell.OpenExternal("ms-settings:bluetooth")
}

func (s *Buddy) TestAlert() error {
	return mygo.NewNotification(mygo.NotificationOptions{
		Title: "BattBuddy · 测试提醒", Body: "低电量通知可以正常显示。", Image: icon.Logo(),
	}).Show()
}

func notify(d bluetooth.Device) error {
	return mygo.NewNotification(mygo.NotificationOptions{
		ID: "low-" + d.ID, Title: d.Name + " 电量低",
		Body:  fmt.Sprintf("剩余电量 %d%%，请及时充电或更换电池。", *d.Level),
		Image: icon.Logo(),
	}).Show()
}

func (s *Buddy) Quit() { mygo.App.Quit() }

func (s *Buddy) run(ctx context.Context) {
	s.Refresh()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Refresh()
		}
	}
}

func run(name string) error {
	mygo.App.SetName(name)
	mygo.App.SetVersion("0.3.4")
	mygo.Theme.SetSource(mygo.ThemeDark)
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	if !mygo.WebViewAvailable() {
		return errors.New("请先安装 Microsoft Edge WebView2 运行时")
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	s := &Buddy{path: filepath.Join(dir, "state.json"), iconLevel: -1, widget: newDesktopWidget(dir)}
	s.data, err = load(s.path)
	s.readOnly = err != nil
	frontend, err := fs.Sub(assets, "web")
	if err != nil {
		return err
	}
	mygo.SetFrontend(frontend)
	dock := newDock(s, dir)
	mygo.Bind(s, dock)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		dock.quitting = true
		dock.stopTimer()
		dock.stopRestore()
		s.widget.layer.stop()
		cancel()
	})
	mygo.App.OnSecondInstance(func(_ []string, _ string) { dock.open() })
	mygo.App.OnNotificationClick(func(_ string) { dock.open() })
	var startupErr error
	mygo.App.WhenReady(func() {
		tray, err := mygo.NewTray(mygo.TrayOptions{ID: "battery", Icon: icon.Tray(-1, false), ToolTip: "BattBuddy"})
		if err != nil {
			startupErr = err
			mygo.App.Quit()
			return
		}
		s.tray = tray
		if !mygo.App.WasOpenedAtLogin() {
			dock.open()
		}
		menu := mygo.NewMenu([]*mygo.MenuItem{
			{Label: "打开 BattBuddy", Click: func(*mygo.MenuItem, *mygo.Window) { dock.open() }},
			{Label: "刷新电量", Click: func(*mygo.MenuItem, *mygo.Window) { go s.Refresh() }},
			{Label: "恢复托盘位置", Click: func(*mygo.MenuItem, *mygo.Window) { _ = dock.Reset(); dock.open() }},
			{Label: "蓝牙设置", Click: func(*mygo.MenuItem, *mygo.Window) { _ = s.BluetoothSettings() }},
			mygo.Separator(),
			{Label: "退出 BattBuddy", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
		})
		tray.OnClick(dock.toggle)
		tray.OnRightClick(func() { tray.SetMenu(menu); tray.PopUpMenu(); tray.SetMenu(nil) })
		go s.run(ctx)
	})
	if err := mygo.App.Run(); err != nil {
		return err
	}
	return startupErr
}

func main() {
	if err := run("BattBuddy"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		msg, _ := windows.UTF16PtrFromString(err.Error())
		title, _ := windows.UTF16PtrFromString("BattBuddy")
		_, _ = windows.MessageBox(0, msg, title, windows.MB_ICONERROR)
		os.Exit(1)
	}
}
