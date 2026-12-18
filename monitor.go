package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"battbuddy/internal/bluetooth"
)

type Preferences struct {
	DesktopWidget bool   `json:"desktopWidget"`
	Alerts        bool   `json:"alerts"`
	Threshold     int    `json:"threshold"`
	Pinned        string `json:"pinned"`
}

type Reading struct {
	Day   string `json:"day"`
	Level int    `json:"level"`
}

type record struct {
	Days   []Reading `json:"days"`
	Warned bool      `json:"warned"`
}

type storage struct {
	Preferences Preferences        `json:"preferences"`
	Records     map[string]*record `json:"records"`
}

func defaults() storage {
	return storage{Preferences: Preferences{Alerts: true, Threshold: 20}, Records: make(map[string]*record)}
}

func validThreshold(level int) bool {
	return level >= 10 && level <= 30 && level%5 == 0
}

func load(path string) (storage, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaults(), nil
	}
	if err != nil {
		return defaults(), err
	}
	data := defaults()
	if err := json.Unmarshal(b, &data); err != nil || !validThreshold(data.Preferences.Threshold) || data.Records == nil {
		return defaults(), errors.New("无效的设置文件")
	}
	for _, r := range data.Records {
		if r == nil || len(r.Days) == 0 {
			return defaults(), errors.New("无效的电量记录")
		}
	}
	return data, nil
}

func (s storage) save(path string) error {
	return saveJSON(path, s)
}

func saveJSON(path string, value any) error {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "state-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Keep the last observed percentage of each of the past seven local days.
// A notification latch survives disconnects and restarts. Allow five points
// of hysteresis so that readings near the threshold do not generate spam.
func (s *storage) observe(now time.Time, devices []bluetooth.Device, notify func(bluetooth.Device) error) (changed bool, err error) {
	today := now.Format(time.DateOnly)
	first := now.AddDate(0, 0, -6).Format(time.DateOnly)
	for id, r := range s.Records {
		n := len(r.Days)
		r.Days = slices.DeleteFunc(r.Days, func(v Reading) bool { return v.Day < first || v.Day > today })
		if n != len(r.Days) {
			changed = true
		}
		if len(r.Days) == 0 {
			delete(s.Records, id)
		}
	}
	for _, d := range devices {
		if d.State != "connected" || d.Level == nil {
			continue
		}
		pct := *d.Level
		r := s.Records[d.ID]
		if r == nil {
			r = &record{}
			s.Records[d.ID] = r
		}
		last := len(r.Days) - 1
		if last < 0 || r.Days[last].Day != today {
			r.Days = append(r.Days, Reading{today, pct})
			changed = true
		} else if r.Days[last].Level != pct {
			r.Days[last].Level = pct
			changed = true
		}
		if r.Warned && pct >= s.Preferences.Threshold+5 {
			r.Warned = false
			changed = true
		}
		if s.Preferences.Alerts && !r.Warned && pct <= s.Preferences.Threshold {
			if e := notify(d); e != nil {
				err = e
				continue
			}
			r.Warned = true
			changed = true
		}
	}
	return changed, err
}

// Prefer the pinned device, then a mouse, then the lowest available level.
func trayDevice(devices []bluetooth.Device, pinned string) *bluetooth.Device {
	var best *bluetooth.Device
	for i := range devices {
		d := &devices[i]
		if d.Level == nil || d.State != "connected" {
			continue
		}
		if d.ID == pinned {
			return d
		}
		if best == nil || (d.Kind == "mouse" && best.Kind != "mouse") ||
			((d.Kind == "mouse") == (best.Kind == "mouse") && *d.Level < *best.Level) {
			best = d
		}
	}
	return best
}

func trayTip(devices []bluetooth.Device, pinned string) string {
	d := trayDevice(devices, pinned)
	if d == nil {
		return "BattBuddy · 暂无可用电量"
	}
	tip := fmt.Sprintf("BattBuddy · %s  %d%%", d.Name, *d.Level)
	for _, other := range devices {
		if other.ID != d.ID && other.Level != nil && other.State == "connected" {
			tip += fmt.Sprintf("\n%s  %d%%", other.Name, *other.Level)
		}
	}
	return tip
}
