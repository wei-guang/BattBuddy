package bluetooth

import "testing"

func TestMultipleRoots(t *testing.T) {
	stale, live := 90, 38
	offline := Device{State: "offline", Level: &stale}
	online := Device{State: "connected"}
	var g group
	g.mergeRoot(offline)
	g.mergeRoot(online)
	if g.result().Level != nil {
		t.Fatal("stale level copied to active transport")
	}
	g.fallback = &live
	g.mergeRoot(offline)
	if g.result().Level != &live {
		t.Fatal("service reading unavailable")
	}
	g = group{fallback: &live}
	g.mergeRoot(offline)
	if g.result().Level != nil {
		t.Fatal("showing inactive service")
	}
}

func TestSystemScan(t *testing.T) {
	if testing.Short() {
		t.Skip("requires Windows device manager")
	}
	devices, err := Scan()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, d := range devices {
		if ids[d.ID] || d.Name == "" {
			t.Fatal("duplicate or unnamed device")
		}
		ids[d.ID] = true
		if d.Level != nil {
			if d.State != "connected" || *d.Level < 0 || *d.Level > 100 {
				t.Fatal("invalid live reading")
			}
			t.Logf("%s (%s): %d%%", d.Name, d.Kind, *d.Level)
		} else {
			t.Logf("%s (%s): %s, no reading", d.Name, d.Kind, d.State)
		}
	}
}
