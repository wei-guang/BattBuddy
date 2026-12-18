package main

import (
	"battbuddy/internal/bluetooth"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sample(id, kind string, level int) bluetooth.Device {
	return bluetooth.Device{ID: id, Name: "test-" + id, Kind: kind, State: "connected", Level: &level}
}

func TestAlertPersistenceAndRecovery(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.json")
	config, err := load(file)
	if err != nil || config.Preferences.Threshold != 20 || !config.Preferences.Alerts {
		t.Fatal("unexpected default preferences")
	}
	now := time.Date(2026, 12, 16, 9, 0, 0, 0, time.Local)
	alerts := 0
	send := func(d bluetooth.Device) error { alerts++; return nil }
	check := func(d bluetooth.Device, expected int) {
		t.Helper()
		changed, err := config.observe(now, []bluetooth.Device{d}, send)
		if err != nil || alerts != expected {
			t.Fatalf("got %d alerts, want %d, err=%v", alerts, expected, err)
		}
		if changed {
			if err := config.save(file); err != nil {
				t.Fatal(err)
			}
			if config, err = load(file); err != nil {
				t.Fatal(err)
			}
		}
	}
	check(sample("a", "mouse", 21), 0)
	check(sample("a", "mouse", 20), 1)
	check(sample("a", "mouse", 19), 1)
	cached := sample("a", "mouse", 96)
	cached.State = "offline"
	check(cached, 1)
	check(sample("a", "mouse", 20), 1)
	check(sample("b", "keyboard", 0), 2)
	check(sample("a", "mouse", 24), 2)
	check(sample("a", "mouse", 20), 2)
	check(sample("a", "mouse", 25), 2)
	check(sample("a", "mouse", 15), 3)
	check(sample("a", "mouse", 0), 3)
	config.Preferences.Alerts = false
	check(sample("c", "mouse", 8), 3)
	config.Preferences.Alerts = true
	check(sample("c", "mouse", 8), 4)
}

func TestMissingDataAndFailedAlert(t *testing.T) {
	s := defaults()
	now := time.Now()
	disconnected := sample("b", "mouse", 9)
	disconnected.State = "offline"
	count := 0
	send := func(d bluetooth.Device) error { count++; return errors.New("disabled") }
	changed, err := s.observe(now, []bluetooth.Device{{ID: "a", State: "connected"}, disconnected}, send)
	if changed || err != nil || len(s.Records) != 0 || count != 0 {
		t.Fatal("unknown or offline battery was used")
	}
	devices := []bluetooth.Device{sample("b", "mouse", 9)}
	_, err = s.observe(now, devices, send)
	if err == nil || s.Records["b"].Warned {
		t.Fatal("failure treated as delivered")
	}
	changed, err = s.observe(now, devices, func(d bluetooth.Device) error { count++; return nil })
	if count != 2 || err != nil || !changed || !s.Records["b"].Warned {
		t.Fatal("failed alert not retried")
	}
}

func TestHistorySevenLocalDates(t *testing.T) {
	now := time.Date(2026, 12, 26, 23, 10, 0, 0, time.FixedZone("UTC+8", 8*3600))
	s := defaults()
	observe := func(day, level int) bool {
		changed, err := s.observe(now.AddDate(0, 0, day), []bluetooth.Device{sample("x", "mouse", level)}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return changed
	}
	if !observe(0, 89) || observe(0, 89) || !observe(0, 70) {
		t.Fatal("write only when changed")
	}
	for i := 1; i <= 8; i++ {
		observe(i, 70-i)
	}
	days := s.Records["x"].Days
	if len(days) != 7 || days[0].Day != "2026-12-28" || days[6].Day != "2027-01-03" || days[6].Level != 62 {
		t.Fatal(days)
	}
	changed, _ := s.observe(now.AddDate(0, 0, 15), nil, nil)
	if !changed || len(s.Records) != 0 {
		t.Fatal("expired history not removed")
	}
}

func TestPriority(t *testing.T) {
	data := []bluetooth.Device{sample("a", "headphones", 10), sample("b", "mouse", 79), sample("c", "mouse", 72), sample("d", "keyboard", 95)}
	if trayDevice(data, "").ID != "c" || trayDevice(data, "d").ID != "d" {
		t.Fatal("wrong pinned or automatic choice")
	}
	data[3].State = "offline"
	data[2].Level = nil
	if trayDevice(data, "d").ID != "b" {
		t.Fatal("missing fallback to mouse")
	}
	data[1].State = "unknown"
	if trayDevice(data, "b").ID != "a" {
		t.Fatal("missing audio fallback")
	}
	data[0].Level = nil
	if trayDevice(data, "") != nil {
		t.Fatal("displaying stale battery")
	}
}

func TestCorruptedStorage(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.json")
	for _, content := range []string{"{", `{"preferences":{"threshold":101}}`, `{"records":{"id":null}}`} {
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := load(file); err == nil {
			t.Fatal("corrupt state accepted")
		}
	}
}
