// Package bluetooth reads the Bluetooth devices that Windows already knows.
// Scanning never initiates pairing, a radio inquiry or a GATT connection.
package bluetooth

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Device struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	State string `json:"state"`
	Level *int   `json:"level"`
}

func key(guid string, pid windows.DEVPROPID) windows.DEVPROPKEY {
	g, err := windows.GUIDFromString(guid)
	if err != nil {
		panic(err)
	}
	return windows.DEVPROPKEY{FmtID: windows.DEVPROPGUID(g), PID: pid}
}

var (
	getProperty = windows.NewLazySystemDLL("setupapi.dll").NewProc("SetupDiGetDevicePropertyW")
	container   = key("{8C7ED206-3F8A-4827-B3AB-AE9E1FAEFC6C}", 2)
	category    = key("{78C34FC8-104A-4ACA-9EA4-524D52996E57}", 90)
	connected   = key("{83DA6326-97A6-4088-9453-A1923F573B29}", 15)
	battery     = key("{104EA319-6EE2-4701-BD47-8DDBF425BBE5}", 2)
)

type node struct {
	set  windows.DevInfo
	data *windows.DevInfoData
}

// x/sys's high-level DeviceProperty wrapper only decodes strings. Check
// both the property type and length before interpreting these binary keys.
func (n node) read(k *windows.DEVPROPKEY, want windows.DEVPROPTYPE) []byte {
	var typ windows.DEVPROPTYPE
	var size uint32
	buf := make([]byte, 512)
	for {
		ok, _, err := getProperty.Call(uintptr(n.set), uintptr(unsafe.Pointer(n.data)),
			uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)), uintptr(unsafe.Pointer(&size)), 0)
		if ok != 0 && typ == want && int(size) <= len(buf) {
			return buf[:size]
		}
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || size <= uint32(len(buf)) || size > 65536 {
			return nil
		}
		buf = make([]byte, size)
	}
}

func (n node) name() string {
	for _, prop := range []windows.SPDRP{windows.SPDRP_FRIENDLYNAME, windows.SPDRP_DEVICEDESC} {
		v, _ := n.set.DeviceRegistryProperty(n.data, prop)
		if name, ok := v.(string); ok && strings.TrimSpace(name) != "" {
			return strings.TrimSpace(name)
		}
	}
	return "蓝牙设备"
}

func (n node) kind() string {
	data := n.read(&category, windows.DEVPROP_TYPE_STRING_LIST)
	chars := make([]uint16, len(data)/2)
	for i := range chars {
		chars[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	cats := strings.ToLower(string(utf16.Decode(chars)))
	for _, match := range []struct{ part, kind string }{
		{"mouse", "mouse"}, {"keyboard", "keyboard"}, {"head", "headphones"},
		{"speaker", "speaker"}, {"audio", "headphones"}, {"gaming", "gamepad"}, {"phone", "phone"},
	} {
		if strings.Contains(cats, match.part) {
			return match.kind
		}
	}
	return "bluetooth"
}

// A headset may expose its battery only on a Hands-Free service. A device
// root supplies identity and connection status, services supply fallback data.
type group struct {
	Device
	fallback *int
}

func (g *group) add(n node, root bool) {
	var level *int
	if b := n.read(&battery, windows.DEVPROP_TYPE_BYTE); len(b) == 1 && b[0] <= 100 {
		v := int(b[0])
		level = &v
		if !root && (g.fallback == nil || v < *g.fallback) {
			g.fallback = level
		}
	}
	if !root {
		return
	}
	state := "unknown"
	if b := n.read(&connected, windows.DEVPROP_TYPE_BOOLEAN); len(b) == 1 {
		state = "offline"
		if b[0] != 0 {
			state = "connected"
		}
	}
	g.mergeRoot(Device{ID: g.ID, Name: n.name(), Kind: n.kind(), State: state, Level: level})
}

func (g *group) mergeRoot(d Device) {
	// Some headsets have both LE and classic roots. Never copy a cached
	// level from an offline root to an active root of the same device.
	if d.State != "connected" {
		d.Level = nil
	}
	if (g.State == "connected" && (d.State != "connected" || g.Level != nil)) ||
		(g.State == "unknown" && d.State == "offline") {
		return
	}
	g.Device = d
}

func (g group) result() Device {
	if g.State == "connected" && g.Level == nil {
		g.Level = g.fallback
	}
	return g.Device
}

func Scan() ([]Device, error) {
	set, err := windows.SetupDiGetClassDevsEx(nil, "", 0, windows.DIGCF_ALLCLASSES|windows.DIGCF_PRESENT, 0, "")
	if err != nil {
		return nil, err
	}
	defer set.Close()
	groups := make(map[string]*group)
	for i := 0; ; i++ {
		info, err := set.EnumDeviceInfo(i)
		if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
			break
		}
		if err != nil {
			return nil, err
		}
		id, err := set.DeviceInstanceID(info)
		if err != nil {
			continue
		}
		id = strings.ToUpper(id)
		bus, part, _ := strings.Cut(id, "\\")
		switch bus {
		case "BTHLE", "BTHENUM", "BTHHFENUM", "BTHLEDEVICE":
		default:
			continue
		}
		n := node{set, info}
		identity := id
		if b := n.read(&container, windows.DEVPROP_TYPE_GUID); len(b) == 16 {
			identity = string(b)
		}
		sum := sha256.Sum256([]byte(identity))
		token := fmt.Sprintf("%x", sum[:12])
		if groups[token] == nil {
			groups[token] = &group{Device: Device{ID: token}}
		}
		root := (bus == "BTHLE" || bus == "BTHENUM") && strings.HasPrefix(part, "DEV_")
		groups[token].add(n, root)
	}
	out := make([]Device, 0, len(groups))
	for _, g := range groups {
		if g.Name == "" {
			continue
		}
		out = append(out, g.result())
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.State != b.State {
			return a.State < b.State
		}
		if (a.Kind == "mouse") != (b.Kind == "mouse") {
			return a.Kind == "mouse"
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	return out, nil
}
