"use strict";
(() => {
  const root = document.getElementById("panel");
  const surface = document.getElementById("surface");
  const rail = document.getElementById("rail");
  let dock = { edge: "", rolled: false, autoHide: true, detached: false };
  const bridge = window.demoBridge || window.mygo;
  const paths = {
    refresh: '<path d="M20 11a8 8 0 0 0-14-4L3 10m0-6v6h6M4 13a8 8 0 0 0 14 4l3-3m0 6v-6h-6"/>',
    settings:
      '<path d="m10 2-.7 2.3-2 .98-2.28-.62L3 8l1.68 1.8v4.4L3 16l2.02 3.34 2.28-.62 2 .98L10 22h4l.7-2.3 2-.98 2.28.62L21 16l-1.68-1.8V9.8L21 8l-2.02-3.34-2.28.62-2-.98L14 2Z"/><circle cx="12" cy="12" r="3.3"/>',
    close: '<path d="m6 6 12 12M18 6 6 18"/>',
    back: '<path d="m14.5 5-7 7 7 7"/>',
    external: '<path d="m5 19 14-14M6 5h13v13"/>',
    bell: '<path d="M6 9a6 6 0 0 1 12 0c0 5 2.4 5.3 2.4 7 0 1-.6 1.45-1.6 1.45H5.2c-1 0-1.6-.45-1.6-1.45C3.6 14.3 6 14 6 9Zm4 11.3a2.5 2.5 0 0 0 4 0"/>',
    bluetooth: '<path d="M5 6l13.5 12-7 4V2l7 4L5 18"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 6.7V12l3 2"/>',
    pin: '<path d="m9 5 10 10m-9-9-4 6-3 1 8 8 1-3 6-4M7 17l-5 5" transform="translate(1 -1)"/>',
    power: '<path d="M12 2v10M6.3 5.5a9 9 0 1 0 11.4 0"/>',
    keyboard:
      '<rect x="1" y="5" width="22" height="14" rx="3"/><path d="M5 9h.3m3.2 0h.3m3.2 0h.3m3.2 0h.3m3.2 0h.3M5 12h.3m3.2 0h.3m3.2 0h.3m3.2 0h.3m3.2 0h.3M8 15.5h8"/>',
    gamepad:
      '<path d="M4 8c1-3 3.5-3 5-2h6c1.5-1 4-1 5 2l2 8c1 4-3 5-5 1l-1-2H8l-1 2c-2 4-6 3-5-1zM6 11h4M8 9v4M15 11h.2M17.8 9h.2"/>',
    speaker:
      '<rect x="5" y="2" width="14" height="20" rx="3"/><circle cx="12" cy="14.5" r="4"/><path d="M11.6 6h.8"/>',
    phone: '<rect x="5" y="2" width="14" height="20" rx="3"/><path d="M11 18h2"/>',
  };
  function icon(name, size = 18) {
    return `<svg aria-hidden="true" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${paths[name] || paths.bluetooth}</svg>`;
  }
  const logo = `<svg class="logo" viewBox="0 0 36 28" aria-hidden="true"><rect x="1" y="2.5" width="29" height="23" rx="6.5" fill="currentColor"/><rect x="32" y="9" width="3" height="10" rx="1.5" fill="currentColor"/><path stroke="#123032" stroke-linecap="round" stroke-width="3" d="M10.5 11v2.5m10-2.5V11"/><path d="M12.8 17.4q2.7 2.4 5.4 0" fill="none" stroke="#123032" stroke-width="2.1" stroke-linecap="round"/></svg>`;
  function hardware(kind, id) {
    const paint = `url(#metal${id})`;
    let form;
    if (kind === "mouse") {
      form = `<rect x="11" y="2.5" width="26" height="43" rx="13" fill="${paint}" stroke="#fff" stroke-opacity=".48"/>
        <path d="M24 2.5V21" stroke="#586372" stroke-width="1.4"/>
        <path d="M11 22q13 3.5 26 0" stroke="#2a3544" stroke-opacity=".6"/>
        <rect x="21.2" y="9" width="5.6" height="10.5" rx="2.8" fill="#263444"/>
        <rect x="22.6" y="10.1" width="2.8" height="7" rx="1.4" fill="#7a8793"/>`;
    } else if (kind === "headphones") {
      form = `<path d="M5 31V23a19 19 0 1 1 38 0v8" stroke="${paint}" stroke-width="4.5" fill="none"/>
        <path d="M9 13a18 18 0 0 1 30 0" stroke="${paint}" stroke-linecap="round" stroke-width="6.5" fill="none"/>
        <g transform="rotate(-11 10 34)"><rect x="3" y="24" width="14" height="20" rx="6" fill="${paint}"/><rect x="12.5" y="24" width="6" height="20" rx="3" fill="#86929f" stroke="#ccd1d9"/></g>
        <g transform="rotate(11 38 34)"><rect x="31" y="24" width="14" height="20" rx="6" fill="${paint}"/><rect x="29.5" y="24" width="6" height="20" rx="3" fill="#86929f" stroke="#ccd1d9"/></g>`;
    } else return icon(kind, 35);
    return `<svg width="38" height="38" viewBox="0 0 48 48" aria-hidden="true">
      <defs><linearGradient id="metal${id}" x1="0" y1="0" x2=".8" y2="1">
      <stop stop-color="#ffffff"/><stop offset=".45" stop-color="#dce4ea"/><stop offset=".85" stop-color="#acb8c4"/><stop offset="1" stop-color="#8393a2"/>
      </linearGradient></defs>${form}</svg>`;
  }
  function escapeText(value) {
    const node = document.createElement("span");
    node.textContent = value;
    return node.innerHTML.replaceAll('"', "&quot;");
  }
  function actionButton(action, title, glyph = action) {
    return `<button class="round" data-action="${action}" title="${title}" aria-label="${title}">${icon(glyph)}</button>`;
  }
  function toggle(action, label, on) {
    return `<button class="switch" data-action="${action}" role="switch" aria-label="${label}" aria-checked="${on}"></button>`;
  }
  function header(title = "") {
    const left = title
      ? `${actionButton("back", "返回")}<h1>${title}</h1>`
      : `${logo}<h1 class="brand">BattBuddy</h1>`;
    return `<header title="拖动标题栏移动，靠近屏幕边缘松开即可吸附">${left}<div class="actions">${!title ? actionButton("refresh", "刷新电量") + actionButton("settings", "设置") : ""}${actionButton("close", "收起到托盘")}</div></header>`;
  }
  function footer() {
    const time = data.checked ? "更新于 " + data.checked : "尚未更新";
    return `<footer><span>${icon("clock", 14)}${time}</span><button class="link" data-action="bluetooth">${icon("bluetooth", 16)}蓝牙设置${icon("external", 13)}</button></footer>`;
  }
  function status(device) {
    const { level, state, kind } = device;
    if (state === "unknown") return ["offline", "连接状态未知"];
    if (state !== "connected") return ["offline", "未连接"];
    if (level == null) return ["missing", "未提供电量"];
    if (level <= data.preferences.threshold) return ["low", "电量低"];
    return [kind === "headphones" || kind === "speaker" ? "blue" : "green", "已连接"];
  }
  function gauge(d) {
    const percent = d.level;
    const value = percent == null ? '<span class="dash">—</span>' : `${percent}<small>%</small>`;
    return `<div class="gauge">
      <svg viewBox="0 0 140 140" aria-hidden="true" class="meter">
        <defs><linearGradient id="gradient${d.id}" x1=".8" y1="0" x2=".15" y2="1"><stop stop-color="var(--light)"/><stop offset="1" stop-color="var(--accent)"/></linearGradient></defs>
        <circle class="track" cx="70" cy="70" r="62" pathLength="100"/>
        ${percent > 0 ? `<circle stroke="url(#gradient${d.id})" class="progress" transform="rotate(-90 70 70)" cx="70" cy="70" r="62" pathLength="100" stroke-dasharray="${percent} 100"/>` : ""}
      </svg>
      <div class="hardware">${hardware(d.kind, d.id)}</div>
      <div class="value">${value}</div>
    </div>`;
  }
  function card(d) {
    const [style, label] = status(d);
    return `<button data-action="device" data-id="${d.id}" class="device ${style}" title="${escapeText(d.name)} · 查看详情">
       ${data.preferences.pinned === d.id ? `<span class="pin" aria-label="已固定">${icon("pin", 15)}</span>` : ""}
       ${gauge(d)}
       <span class="name">${escapeText(d.name)}</span>
       <span class="status"><i></i>${label}</span>
    </button>`;
  }
  function home() {
    return `${header()}
      ${
        data.devices.length
          ? `<div class="devices" role="region" aria-label="蓝牙设备">${data.devices.map(card).join("")}</div>`
          : `<section class="empty box">${icon("bluetooth", 40)}<h2>${data.message ? "暂时无法显示设备" : "暂无蓝牙设备"}</h2><p>在 Windows 蓝牙设置中配对鼠标、耳机或键盘</p><button class="link" data-action="bluetooth">打开蓝牙设置 ${icon("external", 14)}</button></section>`
      }
      ${footer()}`;
  }
  function history(d) {
    const points = data.history[d.id] || [];
    const days = [];
    for (let i = 6; i >= 0; i--) {
      const date = new Date();
      date.setDate(date.getDate() - i);
      const key = date.toLocaleDateString("sv-SE");
      const pct = points.find((v) => v.day === key)?.level;
      const label = i ? date.getMonth() + 1 + "/" + date.getDate() : "今天";
      days.push(`<div class="day"><b>${pct == null ? "–" : pct + "%"}</b>
        <div class="bar">${pct != null ? `<i style="height:${Math.max(3, pct)}%"></i>` : ""}</div>
        <span>${label}</span></div>`);
    }
    return `<section class="box history">
      <div class="line">近 7 天电量 <span class="note">每日最后一次读数</span></div>
      <div class="chart">${days.join("")}</div>
    </section>`;
  }
  function detail(d) {
    const [style, label] = status(d);
    const pinned = data.preferences.pinned === d.id;
    const explanation = {
      offline: "设备连接后将自动更新电量。",
      missing: "Windows 暂未提供此设备的电量。",
      low: "请及时充电或更换电池。",
    }[style];
    return `${header("设备详情")}
      <section class="box detail ${style}">
        ${gauge(d)}
        <div><h2>${escapeText(d.name)}</h2><span class="status"><i></i>${label}</span>
        ${explanation ? `<p>${explanation}</p>` : ""}</div>
      </section>
      ${history(d)}
      <section class="box line preference">
        <div>优先在托盘显示<p>电量不可用时自动显示其他设备</p></div>
        ${toggle("pin", "优先在托盘显示", pinned)}
      </section>${footer()}`;
  }
  function settings() {
    const p = data.preferences;
    return `${header("设置")}
    <section class="box preferences">
      <div class="line">低电量提醒 ${toggle("alerts", "低电量提醒", p.alerts)}</div>
      <div class="choices" role="group" aria-label="低电量阈值">${[10, 15, 20, 25, 30]
        .map(
          (t) =>
            `<button data-action="threshold" data-value="${t}" aria-pressed="${t === p.threshold}">${t}%</button>`,
        )
        .join("")}</div>
      <p>电量降至 ${p.threshold}% 时提醒一次，回升到 ${p.threshold + 5}% 后恢复提醒。</p>
      <button class="link" data-action="test">${icon("bell", 15)}发送测试通知</button>
    </section>
    <section class="box preferences">
      <div class="line"><div>开机自动启动<p>登录 Windows 后在托盘运行</p></div>${toggle("login", "开机自动启动", data.login)}</div>
      <div class="divider"></div>
      <div>托盘电量<p>${pinLabel()}</p></div>
      ${p.pinned ? '<button class="link" data-action="unpin">恢复自动选择</button>' : ""}
    </section>
    <section class="box preferences">
      <div class="line"><div>显示桌面组件<p>仅显示已连接设备，拖动组件可调整位置</p></div>${toggle("widget", "显示桌面组件", p.desktopWidget)}</div>
      <div class="divider"></div>
      <div class="line"><div>贴边自动隐藏<p>拖动标题栏贴边，移到边缘色条可展开</p></div>${toggle("auto-hide", "贴边自动隐藏", dock.autoHide)}</div>
      ${dock.detached ? '<button class="link" data-action="reset-position">恢复托盘位置</button>' : ""}
    </section>
    <footer><span>BattBuddy 0.3.4</span><button class="link quit" data-action="quit">${icon("power", 15)}退出应用</button></footer>`;
  }
  function pinLabel() {
    if (!data.preferences.pinned) return "优先显示鼠标，可在设备详情里指定其他设备。";
    const device = data.devices.find((d) => d.id === data.preferences.pinned);
    return device ? "优先显示 " + escapeText(device.name) : "优先设备暂时不可用，已自动切换。";
  }

  let data,
    page = "home",
    selected = "",
    gridTop = 0,
    busy = false,
    toastTimer;
  function toast(message) {
    clearTimeout(toastTimer);
    document.getElementById("toast")?.remove();
    const box = document.createElement("div");
    box.id = "toast";
    box.role = "status";
    box.textContent = message;
    root.append(box);
    toastTimer = setTimeout(() => box.remove(), 2600);
  }
  function render() {
    if (!data) return;
    const focus = document.activeElement.dataset;
    // Keep the list position across battery updates and a trip to device details.
    gridTop = root.querySelector(".devices")?.scrollTop ?? gridTop;
    const device = data.devices.find((d) => d.id === selected);
    if (page === "detail" && !device) page = "home";
    const markup = page === "home" ? home() : page === "detail" ? detail(device) : settings();
    root.innerHTML =
      markup + (data.message ? `<div class="error" role="alert">${escapeText(data.message)}</div>` : "");
    const grid = root.querySelector(".devices");
    if (grid) grid.scrollTop = gridTop;
    else if (page === "home") gridTop = 0;
    if (focus.action) {
      [...root.querySelectorAll("button")]
        .find((el) => ["action", "value", "id"].every((k) => el.dataset[k] === focus[k]))
        ?.focus({ preventScroll: true });
    }
  }
  function goTo(nextPage, id = "") {
    page = nextPage;
    selected = id;
    render();
    window.scrollTo(0, 0);
  }
  function call(name, ...args) {
    return bridge.call("Buddy." + name, ...args);
  }
  function change(prefs) {
    return call("Configure", { ...data.preferences, ...prefs });
  }
  function close() {
    return bridge.window.close();
  }
  function failed(err) {
    const message = err?.message || String(err);
    if (data) toast(message);
    else root.textContent = "无法读取设备 · " + message;
  }
  async function handle(btn) {
    const p = data.preferences;
    switch (btn.dataset.action) {
      case "close":
        return close();
      case "back":
        return goTo("home");
      case "settings":
        return goTo("settings");
      case "device":
        return goTo("detail", btn.dataset.id);
      case "threshold":
        return change({ threshold: Number(btn.dataset.value) });
      case "alerts":
        return change({ alerts: !p.alerts });
      case "pin":
        return change({ pinned: p.pinned === selected ? "" : selected });
      case "unpin":
        return change({ pinned: "" });
      case "login":
        return call("Startup", !data.login);
      case "widget":
        return change({ desktopWidget: !p.desktopWidget });
      case "auto-hide":
        return bridge.call("Dock.SetAutoHide", !dock.autoHide);
      case "reset-position":
        return bridge.call("Dock.Reset");
      case "test":
        toast((await call("TestAlert")) || "已发送测试通知");
        return;
      case "bluetooth": {
        const message = await call("BluetoothSettings");
        if (message) toast(message);
        return;
      }
      case "refresh":
        root.classList.add("refreshing");
        try {
          await call("Refresh");
        } finally {
          setTimeout(() => root.classList.remove("refreshing"), 600);
        }
        return;
      case "quit":
        return call("Quit");
    }
  }
  root.addEventListener("click", async (e) => {
    const btn = e.target.closest("button[data-action]");
    if (!btn || busy) return;
    busy = true;
    try {
      await handle(btn);
    } catch (err) {
      failed(err);
    } finally {
      busy = false;
    }
  });
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Escape") return;
    e.preventDefault();
    if (page === "home") close();
    else goTo("home");
  });
  if (!bridge) {
    root.textContent = "请运行 BattBuddy.exe，或打开项目中的 prototype.html 体验原型。";
    return;
  }
  // Observe the transition WebView actually started. With reduced motion
  // there is no transition, so the handoff can happen immediately.
  async function afterTransition(property) {
    const animation = root.getAnimations().find((a) => a.transitionProperty === property);
    if (animation) {
      try {
        await animation.finished;
      } catch (error) {
        if (error.name !== "AbortError") throw error;
      }
    }
  }
  async function slideOut(id) {
    const current = () => dock.rolled && dock.rollId === id;
    if (id) {
      await afterTransition("background-color");
      if (!current()) return;
      const ready = await bridge.call("Dock.BeginSlide", id);
      if (!ready || !current()) return;
    }
    surface.classList.add("rolled");
    if (!id) return; // The browser prototype has no native window to hide.
    await afterTransition("transform");
    if (current()) await bridge.call("Dock.FinishRoll", id);
  }
  async function slideIn(id) {
    await afterTransition("transform");
    if (dock.rolled || dock.rollId !== id) return;
    if (id) await bridge.call("Dock.FinishExpand", id);
    else surface.classList.remove("revealing");
  }
  bridge.on("dock", (next) => {
    const settingsChanged = next.autoHide !== dock.autoHide || next.detached !== dock.detached;
    const start = next.rolled && (!dock.rolled || next.rollId !== dock.rollId);
    const coverGlass = start && dock.glass;
    const startReveal = next.rollId ? next.revealing && !dock.revealing : !next.rolled && dock.rolled;
    dock = next;
    if (next.workHeight > 0) surface.style.setProperty("--work-height", next.workHeight + "px");
    surface.dataset.edge = next.edge;
    surface.classList.toggle("glass", !!next.glass);
    root.inert = next.rolled;
    if (!next.rolled) {
      surface.classList.remove("rolled");
      if (!next.revealing) surface.classList.remove("covered", "revealing");
      if (startReveal) {
        surface.classList.add("revealing");
        slideIn(next.rollId).catch(failed);
      }
    } else if (start) {
      surface.classList.remove("revealing");
      surface.classList.toggle("covered", !!coverGlass);
      slideOut(next.rollId).catch(failed);
    }
    if (page === "settings" && settingsChanged) render();
  });
  let hoverTimer;
  function reveal() {
    clearTimeout(hoverTimer);
    if (dock.rolled) bridge.call("Dock.Reveal").catch(failed);
  }
  rail.addEventListener("pointerenter", (e) => {
    if (!e.buttons) hoverTimer = setTimeout(reveal, 90);
  });
  rail.addEventListener("pointerleave", () => clearTimeout(hoverTimer));
  rail.addEventListener("click", reveal);
  bridge.on("snapshot", (next) => {
    data = next;
    render();
  });
  bridge.on("home", () => goTo("home"));
  root.innerHTML = `<section class="loading">${logo} 正在读取设备…</section>`;
  call("Refresh").catch(failed);
})();
