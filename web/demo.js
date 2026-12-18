// Loaded exclusively by prototype.html. The executable doesn't embed this file.
"use strict";
(() => {
  const mouse = { id: "mouse", kind: "mouse", name: "MX Vertical", state: "connected", level: 79 };
  const headphones = {
    id: "audio",
    kind: "headphones",
    name: "EAH-AZ80",
    state: "connected",
    level: 100,
  };
  const devices = {
    full: [mouse, headphones],
    low: [
      { ...mouse, level: 12 },
      { ...headphones, level: 64 },
    ],
    idle: [mouse, { ...headphones, state: "offline", level: null }],
    many: [
      mouse,
      headphones,
      { id: "keyboard", name: "MX Keys Mini", state: "connected", level: 18, kind: "keyboard" },
      { id: "speaker", name: "SoundLink", state: "connected", level: null, kind: "speaker" },
      { id: "pad", name: "Xbox 无线手柄", state: "connected", level: 65, kind: "gamepad" },
      { id: "phone", name: "Pixel 9", state: "connected", level: 42, kind: "phone" },
      { id: "buds", name: "FreeBuds Pro", state: "connected", level: 58, kind: "headphones" },
      { id: "travel", name: "Pebble M350", state: "connected", level: 87, kind: "mouse" },
      { id: "keys", name: "Keychron K3", state: "connected", level: 34, kind: "keyboard" },
      { id: "mini", name: "SoundLink Mini", state: "connected", level: 96, kind: "speaker" },
    ],
    empty: [],
  };
  const surface = document.querySelector("#surface");
  const restore = document.querySelector("#restore");
  const count = document.querySelector("#count");
  count.max = devices.many.length;
  count.value = 8;
  const listeners = {};
  // Move within the browser viewport. The executable delegates its drag
  // loop, display coordinates and mouse hit testing to Windows.
  const dock = { edge: "", autoHide: true, rolled: false, detached: false };
  let drag,
    collapseTimer,
    x = 0,
    y = 0;

  function publishDock() {
    listeners.dock?.({ ...dock });
  }
  function place() {
    if (!dock.detached) return;
    const right = Math.max(0, innerWidth - surface.offsetWidth);
    const bottom = Math.max(0, innerHeight - surface.offsetHeight);
    const edge = drag ? "" : dock.edge;
    const left = edge === "left" ? 0 : edge === "right" ? right : Math.min(right, Math.max(0, x));
    const top = edge === "top" ? 0 : edge === "bottom" ? bottom : Math.min(bottom, Math.max(0, y));
    surface.style.left = left + "px";
    surface.style.top = top + "px";
  }
  function scheduleRoll() {
    clearTimeout(collapseTimer);
    if (drag || !dock.edge || !dock.autoHide || surface.hidden || dock.rolled) return;
    collapseTimer = setTimeout(() => {
      if (surface.matches(":hover")) return;
      dock.rolled = true;
      publishDock();
    }, 100);
  }
  function resetPosition() {
    clearTimeout(collapseTimer);
    dock.detached = dock.rolled = false;
    dock.edge = "";
    surface.classList.remove("moved");
    surface.parentElement.style.minHeight = "";
    surface.style.left = surface.style.top = "";
    publishDock();
  }
  surface.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 || !e.target.closest("header") || e.target.closest("button")) return;
    const { left, top } = surface.getBoundingClientRect();
    drag = {
      id: e.pointerId,
      offsetX: e.clientX - left,
      offsetY: e.clientY - top,
      startX: e.clientX,
      startY: e.clientY,
    };
    surface.setPointerCapture(e.pointerId);
    clearTimeout(collapseTimer);
  });
  surface.addEventListener("pointermove", (e) => {
    if (!drag || e.pointerId !== drag.id) return;
    if (!drag.moved && Math.hypot(e.clientX - drag.startX, e.clientY - drag.startY) < 3) return;
    drag.moved = true;
    if (!dock.detached) {
      surface.parentElement.style.minHeight = surface.offsetHeight + "px";
      dock.detached = true;
      surface.classList.add("moved");
    }
    x = e.clientX - drag.offsetX;
    y = e.clientY - drag.offsetY;
    place();
  });
  surface.addEventListener("lostpointercapture", (e) => {
    if (!drag || drag.id !== e.pointerId) return;
    const { moved } = drag;
    drag = null;
    if (moved) {
      const gaps = {
        top: y,
        left: x,
        right: innerWidth - x - surface.offsetWidth,
        bottom: innerHeight - y - surface.offsetHeight,
      };
      const nearest = Object.keys(gaps).sort((a, b) => gaps[a] - gaps[b])[0];
      dock.edge = gaps[nearest] <= 16 ? nearest : "";
      place();
      publishDock();
    }
    scheduleRoll();
  });
  surface.addEventListener("pointerleave", scheduleRoll);
  surface.addEventListener("pointerenter", () => clearTimeout(collapseTimer));
  new ResizeObserver(place).observe(surface);
  window.addEventListener("resize", place);
  const snapshot = {
    devices: [],
    preferences: { alerts: true, threshold: 20, pinned: "", desktopWidget: false },
    history: {},
    login: false,
  };
  const widget = document.getElementById("battery-widget");
  let widgetDrag;
  widget.addEventListener("pointerdown", (e) => {
    if (e.button !== 0 || e.target === widget.querySelector(".battery-list")) return;
    widgetDrag = { x: e.clientX - widget.offsetLeft, y: e.clientY - widget.offsetTop };
    widget.setPointerCapture(e.pointerId);
  });
  widget.addEventListener("pointermove", (e) => {
    if (!widgetDrag) return;
    widget.style.left = Math.max(0, Math.min(innerWidth - widget.offsetWidth, e.clientX - widgetDrag.x)) + "px";
    widget.style.top = Math.max(0, Math.min(innerHeight - widget.offsetHeight, e.clientY - widgetDrag.y)) + "px";
  });
  widget.addEventListener("lostpointercapture", () => { widgetDrag = null; });
  function publish() {
    snapshot.checked = new Date().toTimeString().slice(0, 8);
    widget.hidden = !snapshot.preferences.desktopWidget;
    if (!widget.hidden) {
      window.previewWidget({
        devices: snapshot.devices.filter((device) => device.state === "connected"),
        threshold: snapshot.preferences.threshold,
      });
    }
    listeners.snapshot?.(structuredClone(snapshot));
  }
  function showDevices(list) {
    snapshot.devices = list;
    snapshot.history = {};
    for (const dev of snapshot.devices) {
      if (dev.level === null) continue;
      snapshot.history[dev.id] = [23, 19, 16, 13, 8, 5, 0].map((n, i) => {
        const date = new Date();
        date.setDate(date.getDate() + i - 6);
        return { day: date.toLocaleDateString("sv-SE"), level: Math.min(dev.level + n, 100) };
      });
    }
    publish();
  }
  function resizeList() {
    document.querySelector("output").value = count.value + " 台";
    showDevices(devices.many.slice(0, count.valueAsNumber));
  }
  count.oninput = resizeList;
  function select(name) {
    resetPosition();
    surface.hidden = false;
    restore.hidden = true;
    document
      .querySelectorAll("[data-case]")
      .forEach((el) => el.setAttribute("aria-pressed", el.dataset.case === name));
    count.parentElement.hidden = name !== "many";
    listeners.home?.();
    if (name === "many") resizeList();
    else showDevices(devices[name]);
  }
  function hide() {
    clearTimeout(collapseTimer);
    surface.hidden = true;
    restore.hidden = false;
    restore.focus();
  }
  restore.onclick = () => {
    surface.hidden = false;
    dock.rolled = false;
    publishDock();
    place();
    scheduleRoll();
    restore.hidden = true;
    listeners.home?.();
  };
  document.querySelector("nav").onclick = (e) => {
    if (e.target.dataset.case) select(e.target.dataset.case);
  };
  window.demoBridge = {
    on(name, fn) {
      listeners[name] = fn;
    },
    window: { close: hide },
    async call(method, arg) {
      if (method === "Dock.Reset") return resetPosition();
      if (method === "Dock.SetAutoHide" || method === "Dock.Reveal") {
        if (method === "Dock.SetAutoHide") dock.autoHide = arg;
        dock.rolled = false;
        publishDock();
        scheduleRoll();
        return;
      }
      if (method === "Buddy.Quit") return hide();
      if (method === "Buddy.Configure") snapshot.preferences = arg;
      if (method === "Buddy.Startup") snapshot.login = arg;
      if (method === "Buddy.BluetoothSettings") return "正式版将打开 Windows 蓝牙设置";
      if (method === "Buddy.TestAlert") return "测试提醒 · 正式版通过 Windows 发送";
      publish();
    },
  };
  select("full");
})();
