"use strict";
(() => {
  const widget = document.getElementById("battery-widget");
  const list = document.createElement("div");
  list.className = "battery-list";
  widget.append(list);

  const symbols = {
    mouse: '<rect x="8" y="3" width="16" height="26" rx="8" fill="currentColor"/><path d="M16 7v5" stroke="#26323d" stroke-width="2.5"/>',
    keyboard: '<rect x="1" y="7" width="30" height="18" rx="3" fill="currentColor"/><path d="M5 11h23M5 15.5h23M5 20h2m18 0h2m-17 0h12" stroke="#283542" stroke-linecap="butt" stroke-width="2.4" stroke-dasharray="2.6 1.9 2.6 1.9 2.6 1.9 2.6 1.9 2.6 1.9 2.6 1.9"/><path d="M10 20h12" stroke="#283542" stroke-linecap="butt" stroke-width="2.4"/>',
    headphones: '<path d="M4 20v-4a12 12 0 1 1 24 0v4" stroke="currentColor" fill="none" stroke-width="3"/><rect x="2" y="15" width="8" height="13" rx="3"/><rect x="22" y="15" width="8" height="13" rx="3"/>',
    speaker: '<rect x="6" y="2" width="20" height="28" rx="4"/><circle cx="16" cy="9" r="2" fill="#283542"/><circle cx="16" cy="20" r="6" fill="#283542"/><circle cx="16" cy="20" r="3.7"/>',
    phone: '<rect x="8" y="2.5" width="16" height="27" rx="3.5" fill="none" stroke="currentColor" stroke-width="2.8"/><path d="M14 25.5h4" stroke="currentColor" stroke-width="2"/>',
    gamepad: '<path d="M9 7a6 6 0 0 0-6 5L1 23a3.5 3.5 0 0 0 6 3l5-5h8l5 5a3.5 3.5 0 0 0 6-3l-2-11a6 6 0 0 0-6-5Z"/><path d="M7 14h6m-3-3v6" stroke="#283542" stroke-width="2"/><circle cx="21" cy="15" r="1.6" fill="#283542"/><circle cx="25" cy="12" r="1.6" fill="#283542"/>',
    bluetooth: '<path d="M7 8l17 15-8 6V3l8 6L7 24" fill="none" stroke="currentColor" stroke-width="2.7"/>',
  };

  function item(device, threshold) {
    const el = document.createElement("div");
    const pct = device.level;
    const known = Number.isFinite(pct);
    const label = known ? pct + "%" : "—";
    const state = !known ? "unknown" : pct <= threshold ? "low" : "normal";
    el.className = "battery-item " + state;
    el.title = device.name + " · " + (known ? label : "暂无电量读数");
    el.setAttribute("aria-label", el.title);
    // Only trusted glyphs go into the SVG. Device names are plain text.
    el.innerHTML = `<svg viewBox="0 0 72 72" aria-hidden="true">
      <circle class="battery-track" cx="36" cy="36" r="32"/>
      <circle class="battery-arc" cx="36" cy="36" r="32" transform="rotate(-90 36 36)" pathLength="100"/>
      <g transform="translate(20 20)" fill="currentColor" stroke-linejoin="round" stroke-linecap="round">
        ${symbols[device.kind] || symbols.bluetooth}
      </g>
    </svg><strong></strong><span></span>`;
    const arc = el.querySelector(".battery-arc");
    if (known && pct > 0) arc.setAttribute("stroke-dasharray", pct + " 100");
    else arc.remove();
    el.querySelector("strong").textContent = label;
    el.querySelector("span").textContent = device.name;
    return el;
  }

  function render({ devices, threshold, failed }) {
    const n = devices?.length || 0;
    widget.dataset.count = n;
    const scroll = list.scrollTop;
    if (n) {
      list.replaceChildren(...devices.map((d) => item(d, threshold)));
      list.scrollTop = scroll;
    } else {
      list.replaceChildren(item({ kind: "bluetooth", name: failed ? "暂时无法读取电量" : "暂无已连接设备" }, threshold));
    }
  }
  if (window.mygo) window.mygo.on("batteries", render);
  else window.previewWidget = render;
})();
