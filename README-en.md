# BattBuddy

[简体中文](README-zh.md) · **English** · [Interactive prototype](prototype.html) · [Design notes in Chinese](docs/design.md)

BattBuddy shows your Bluetooth mouse’s battery percentage in the Windows system tray. Click the number to check your keyboard, headphones, and other devices or review the last seven days of readings. An optional desktop widget keeps several battery levels in view at once.

| Device panel | Settings and desktop widget |
| --- | --- |
| [![Battery rings for a mouse and headphones](docs/preview.png)](docs/preview.png) | [![The widget switch in Settings and a battery card at the top right of the desktop](docs/widget.png)](docs/widget.png) |

*The screenshots show simulated devices in the interactive prototype. Click either image for a larger view.*

## Quick start

BattBuddy **0.3.4** targets **Windows x64** and requires the Microsoft Edge WebView2 Runtime. The executable is unsigned. The app currently uses Simplified Chinese. This guide includes the labels you’ll see on screen.

1. Extract `BattBuddy-windows-x64.zip` to a folder you plan to keep, then run `BattBuddy.exe`. If you have the source code only, see [Build from source](#build-from-source).
2. Look for a number near the taskbar clock. If the icon is hidden, open the **∧** menu and drag it next to the clock. A smiling battery icon means no device has a reading available.
3. Click the tray icon to open the panel. Select a device to see its history, or click the gear in the upper right to open Settings (设置).

**Want to try the interface first?** Download the source and open [prototype.html](prototype.html) in a browser with the adjacent `web/` directory in place. Select **多设备** and move the slider to simulate 1–10 devices. The prototype uses sample data and leaves Bluetooth, Windows notifications, and startup settings untouched. Reload the page to reset it.

## Where to check battery levels

| View | What it shows | How to use it |
| --- | --- | --- |
| System tray | One device’s battery percentage | Hover to see other readings. Open a device card and enable **优先在托盘显示** to pin it |
| Device panel | Devices Windows recognizes, including disconnected ones | The panel fits up to two devices per row and grows to three rows. Scroll to see more than six devices |
| Desktop widget | Connected devices only | In Settings, enable **显示桌面组件** and drag the card wherever you want it |

By default, the tray shows the mouse with the lowest available charge. If no mouse reports a level, the tray shows the lowest reading among the other devices. The same rule applies while a pinned device has no reading. The pinned device returns automatically when it reports a level again. Choose **恢复自动选择** in Settings to clear the pin.

The widget first appears near the upper-right corner of your primary display. It sits on the desktop behind regular windows, so you can see it without opening the `Win + W` board. Its background defaults to 25% opacity while the text, icons, and rings stay fully opaque. The widget remembers its position independently of the panel and keeps updating when the panel is hidden.

### Docking and hiding the panel

- Drag the **BattBuddy** title or an empty part of the title bar. Release near any edge of the screen to dock. Drag away from the edge to undock.
- Once the pointer has been outside the docked panel for about 100 ms, the panel slides away and leaves a thin strip. Hover over the strip or click it to reopen. Turn off **贴边自动隐藏** in Settings to keep the panel open.
- Choose **恢复托盘位置** to return the panel to the tray area. On the home screen, press `Esc` or click **×** to hide both the panel and the strip. In Settings or device details, `Esc` takes you back to the home screen.
- Right-click the tray icon and select **退出 BattBuddy** to quit. To start automatically at sign-in, enable **开机自动启动** in Settings. The tray icon and any enabled widget will return at sign-in with the main panel hidden.

## Alerts and history

Low battery alerts (**设置 → 低电量提醒**) are on by default. The initial threshold is **20%**. You can choose a threshold from 10% to 30% in five-point steps. BattBuddy tracks alerts separately for each device.

For example, a mouse that drops to 20% triggers one notification. Readings of 19%, 21%, and 20% won’t trigger another. Once BattBuddy sees at least 25%, the next drop to 20% or below triggers a new alert. If you turn notifications off, the panel still highlights low batteries.

BattBuddy reads Windows device properties once a minute. You can also refresh manually. The **更新于** timestamp records when BattBuddy last read those properties successfully. The seven-day chart shows the last valid reading for each local calendar day. A dash marks a day without a reading.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| A device shows “—” or **未提供电量** | Wake the device and refresh. If Windows or the driver supplies no battery reading, BattBuddy can only show the connection state. A dash means the level is unknown. A genuine 0% appears as 0% |
| A device appears in the panel but is missing from the widget | Check its connection. Sleeping or disconnected devices can disappear from the widget. Reconnect and refresh |
| No low battery notification appeared | Click **发送测试通知** in Settings. Check Windows notification permissions and Do Not Disturb. A device that already triggered an alert must reach the recovery level before another alert can fire |
| The panel has a solid background | The frosted Acrylic effect requires Windows 11 22H2 or later. Check **Settings → Personalization → Colors → Transparency effects**. BattBuddy uses a solid background when the effect is unavailable or high contrast is enabled |

BattBuddy reads the Bluetooth information Windows exposes and does not initiate pairing. This version does not read proprietary vendor data, separate levels for individual earbuds and charging cases, or devices connected only through a non-Bluetooth USB receiver.

## Local data

BattBuddy requires no account and does not upload battery readings. It stores the following files in `%APPDATA%\BattBuddy\`.

| File | Contents |
| --- | --- |
| `state.json` | Preferences, hashed device identifiers, alert state, and seven days of readings. This file excludes Bluetooth addresses and device names |
| `window.json` | The panel’s display, position, docked edge, and auto-hide setting |
| `widget.json` | The desktop widget’s own display and position |

To reset one part of your configuration, quit BattBuddy, back up and move the corresponding file out of the folder, then relaunch. Windows manages startup separately. Turn off **开机自动启动** before moving or deleting the executable.

## Build from source

Use PowerShell on Windows x64 with Go 1.27.3 as specified in [go.mod](go.mod). The project pins MyGo v1.0.0-beta.13. The first build needs network access to download dependencies. Go embeds the frontend assets in the executable, so you don’t need Node.js or a development server.

Run these commands from the project root. Quit any running instance from the tray before starting a development build or replacing the packaged executable.

```powershell
# Run locally. Quit the app to return to the terminal.
go run .

# Run tests and static checks, then build the Windows x64 package.
.\build.ps1
```

The [build script](build.ps1) writes `BattBuddy.exe` and `THIRD-PARTY-NOTICES.txt` to `dist/windows-amd64/`, packages them in `dist/BattBuddy-windows-x64.zip`, and prints the SHA-256 hash of the executable.

### Tests

Run the following commands for tests and static checks without packaging. The test suite includes a scan of local Bluetooth devices. Add `-short` to the test command to skip that scan.

```powershell
go test -count=1 ./...
go vet ./...
```

The optional desktop tests open real windows and use temporary settings directories. Run each test separately in an interactive Windows session.

```powershell
$env:BATTBUDDY_UI_TEST = "1"
try {
    go test -count=1 -v -run '^TestPanel$' .
    go test -count=1 -v -run '^TestDesktopWidget$' .
} finally {
    Remove-Item Env:BATTBUDDY_UI_TEST
}
```

### Code map

| Files | Responsibilities |
| --- | --- |
| [main_windows.go](main_windows.go) · [monitor.go](monitor.go) | System tray, scheduled refresh, alerts, device priority, and history |
| [scan_windows.go](internal/bluetooth/scan_windows.go) | Read Windows device properties and group service nodes by physical device |
| [dock_windows.go](dock_windows.go) · [placement.go](placement.go) · [rail_windows.go](rail_windows.go) | Dragging, edge docking, auto-hide, and the reveal strip |
| [widget_windows.go](widget_windows.go) · [widget_layer_windows.go](widget_layer_windows.go) | Filter connected devices, size the widget, and keep it behind regular windows |
| [web/](web/) | Shared interface assets for the device panel, widget, and browser prototype. Only the prototype loads `demo.js` |
