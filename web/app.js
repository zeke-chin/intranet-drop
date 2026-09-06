(() => {
  const $ = (s, el = document) => el.querySelector(s);
  const $$ = (s, el = document) => [...el.querySelectorAll(s)];

  const ICONS = {
    menu: "M3,6H21V8H3V6M3,11H21V13H3V11M3,16H21V18H3V16Z",
    paste: "M19,20H5V4H7V7H17V4H19M12,2A2,2 0 0,1 14,4A2,2 0 0,1 12,6A2,2 0 0,1 10,4A2,2 0 0,1 12,2M19,2H14.82C14.4,0.84 13.3,0 12,0C10.7,0 9.6,0.84 9.18,2H5A2,2 0 0,0 3,4V20A2,2 0 0,0 5,22H19A2,2 0 0,0 21,20V4A2,2 0 0,0 19,2Z",
    devices: "M3,6H21V16H3M20,18A2,2 0 0,0 22,16V6A2,2 0 0,0 20,4H4A2,2 0 0,0 2,6V16A2,2 0 0,0 4,18H0V20H24V18H20Z",
    info: "M13,9H11V7H13M13,17H11V11H13M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2Z",
    wifi: "M12,21L15.6,16.2C14.6,15.45 13.35,15 12,15C10.65,15 9.4,15.45 8.4,16.2L12,21M12,3C7.95,3 4.21,4.34 1.2,6.6L3,9C5.5,7.12 8.62,6 12,6C15.38,6 18.5,7.12 21,9L22.8,6.6C19.79,4.34 16.05,3 12,3M12,9C9.3,9 6.81,9.89 4.8,11.4L6.6,13.8C8.1,12.67 9.97,12 12,12C14.03,12 15.9,12.67 17.4,13.8L19.2,11.4C17.19,9.89 14.7,9 12,9Z",
    wifiOff: "M23.64,7C23.19,6.66 18.71,3 12,3C10.68,3 9.45,3.14 8.31,3.38L18.43,13.5L23.64,7M3.41,1.31L2,2.72L4.05,4.77C1.91,5.76 0.59,6.82 0.36,7L12,21.5L15.91,16.63L17.59,18.31L19,16.9L3.41,1.31Z",
    close: "M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z",
    copy: "M19,21H8V7H19M19,5H8A2,2 0 0,0 6,7V21A2,2 0 0,0 8,23H19A2,2 0 0,0 21,21V7A2,2 0 0,0 19,5M16,1H4A2,2 0 0,0 2,3V17H4V3H16V1Z",
    download: "M5,20H19V18H5M19,9H15V3H9V9H5L12,16L19,9Z",
    chevronDown: "M7.41,8.58L12,13.17L16.59,8.58L18,10L12,16L6,10L7.41,8.58Z",
    chevronUp: "M7.41,15.41L12,10.83L16.59,15.41L18,14L12,8L6,14L7.41,15.41Z",
    plus: "M19,13H13V19H11V13H5V11H11V5H13V11H19V13Z",
    text: "M21,6V8H3V6H21M3,18H12V16H3V18M3,13H21V11H3V13Z",
    file: "M6,2A2,2 0 0,0 4,4V20A2,2 0 0,0 6,22H18A2,2 0 0,0 20,20V8L14,2H6M6,4H13V9H18V20H6V4Z",
    laptop: "M4,6H20V16H4M20,18A2,2 0 0,0 22,16V6A2,2 0 0,0 20,4H4A2,2 0 0,0 2,6V16A2,2 0 0,0 4,18H0V20H24V18H20Z",
    phone: "M17,19H7V5H17M17,1H7C5.89,1 5,1.89 5,3V21A2,2 0 0,0 7,23H17A2,2 0 0,0 19,21V3C19,1.89 18.1,1 17,1Z",
    windows: "M3,12V6.75L9,5.43V11.91L3,12M20,3V11.75L10,11.9V5.21L20,3M3,13L9,13.09V19.9L3,18.75V13M20,13.25V22L10,20.09V13.1L20,13.25Z",
    linux: "M12.5,2C11.86,2 11.41,2.16 11.06,2.47C10.7,2.78 10.5,3.19 10.5,3.67C10.5,4.06 10.64,4.5 10.86,5.03C9.93,5.23 8.5,6.04 8.5,8C8.5,8.5 8.58,9.11 8.72,9.75C7.5,10.86 6.5,12.72 6.5,15C6.5,16.04 6.77,17.12 7.19,18.13C6.46,18.45 6,19.16 6,20A2,2 0 0,0 8,22C8.31,22 8.61,21.94 8.89,21.81C9.83,22.24 10.89,22.5 12,22.5C13.11,22.5 14.17,22.24 15.11,21.81C15.39,21.94 15.69,22 16,22A2,2 0 0,0 18,20C18,19.16 17.54,18.45 16.81,18.13C17.23,17.12 17.5,16.04 17.5,15C17.5,12.72 16.5,10.86 15.28,9.75C15.42,9.11 15.5,8.5 15.5,8C15.5,6.04 14.07,5.23 13.14,5.03C13.36,4.5 13.5,4.06 13.5,3.67C13.5,3.19 13.3,2.78 12.94,2.47C12.59,2.16 12.14,2 12.5,2Z",
    apple: "M18.71,19.5C17.88,20.74 17,21.95 15.66,21.97C14.32,22 13.89,21.18 12.37,21.18C10.84,21.18 10.37,21.95 9.1,22C7.79,22.05 6.8,20.68 5.96,19.47C4.25,17 2.94,12.45 4.7,9.39C5.57,7.87 7.13,6.91 8.82,6.88C10.1,6.86 11.32,7.75 12.11,7.75C12.89,7.75 14.37,6.68 15.92,6.84C16.57,6.87 18.39,7.1 19.56,8.82C19.47,8.88 17.39,10.1 17.41,12.63C17.44,15.65 20.06,16.66 20.09,16.67C20.06,16.74 19.67,18.11 18.71,19.5M13,3.5C13.73,2.67 14.94,2.04 15.94,2C16.07,3.17 15.6,4.35 14.9,5.19C14.21,6.04 13.07,6.7 11.95,6.61C11.8,5.46 12.36,4.26 13,3.5Z",
    android: "M15,5H14V4H15M10,5H9V4H10M15.53,2.16L16.84,0.85C17.03,0.66 17.03,0.34 16.84,0.14C16.64,-0.05 16.32,-0.05 16.13,0.14L14.65,1.62C13.92,1.23 13,1 12,1C11,1 10.08,1.23 9.35,1.62L7.87,0.14C7.68,-0.05 7.36,-0.05 7.16,0.14C6.97,0.34 6.97,0.66 7.16,0.85L8.47,2.16C6.97,3.26 6,5 6,7H18C18,5 17.03,3.26 15.53,2.16M12,6C11.45,6 11,5.55 11,5C11,4.45 11.45,4 12,4C12.55,4 13,4.45 13,5C13,5.55 12.55,6 12,6M20,8H4C3.45,8 3,8.45 3,9V16C3,16.55 3.45,17 4,17H6V19A2,2 0 0,0 8,21H16A2,2 0 0,0 18,19V17H20C20.55,17 21,16.55 21,16V9C21,8.45 20.55,8 20,8Z",
  };

  function svg(name, size = 24) {
    const d = ICONS[name] || "";
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="${size}" height="${size}" fill="currentColor"><path d="${d}"/></svg>`;
  }

  const drawer = $("#drawer");
  const composer = $("#composer");
  const receivedEl = $("#received");
  const textEl = $("#text");
  const textCount = $("#textCount");
  const sendTextBtn = $("#sendTextBtn");
  const sendFileBtn = $("#sendFileBtn");
  const dropzone = $("#dropzone");
  const fileQueue = $("#fileQueue");
  const fileInput = $("#file");
  const progress = $("#progress");
  const toastEl = $("#toast");
  const connBtn = $("#connBtn");
  const fab = $("#fab");
  const dialActions = $("#dialActions");

  const state = {
    route: "/",
    config: { version: "0.1.0", text: { limit: 16384 }, file: { expire: 1, chunk: 1048576, limit: 104857600, quota: 1073741824 } },
    storage: { quota: 1073741824, used: 0, percent: 0 },
    items: [],
    devices: [],
    files: [],
    previews: [],
    ws: null,
    connecting: false,
    retry: 0,
    expanded: {},
  };

  function toast(msg) {
    toastEl.hidden = false;
    toastEl.textContent = msg;
    clearTimeout(toastEl._t);
    toastEl._t = setTimeout(() => { toastEl.hidden = true; }, 2200);
  }

  async function copyText(text) {
    if (navigator.clipboard?.writeText) {
      try {
        await navigator.clipboard.writeText(text);
        return;
      } catch {
        // Try the compatibility path when clipboard permission is denied.
      }
    }

    // LAN HTTP pages cannot use the Clipboard API.
    const active = document.activeElement;
    const selection = window.getSelection();
    const ranges = [];
    for (let i = 0; selection && i < selection.rangeCount; i++) {
      ranges.push(selection.getRangeAt(i).cloneRange());
    }
    const input = document.createElement("textarea");
    input.value = text;
    input.readOnly = true;
    input.style.cssText = "position:fixed;top:0;left:0;opacity:0;pointer-events:none;font-size:16px;";
    document.body.appendChild(input);
    try {
      input.focus({ preventScroll: true });
      input.select();
      input.setSelectionRange(0, input.value.length);
      if (!document.execCommand("copy")) throw new Error("Copy failed");
    } finally {
      input.remove();
      active?.focus({ preventScroll: true });
      if (selection) {
        selection.removeAllRanges();
        ranges.forEach((range) => selection.addRange(range));
      }
    }
  }

  function escapeHtml(s) {
    return String(s).replace(/[&<>"']/g, (c) => ({
      "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
    }[c]));
  }

  function prettySize(size) {
    const units = ["TB", "GB", "MB", "KB"];
    let unit = "Bytes";
    while (size >= 1024 && units.length) {
      size /= 1024;
      unit = units.pop();
    }
    return `${Math.floor(100 * size) / 100} ${unit}`;
  }

  function formatTimestamp(ts) {
    const d = new Date(ts * 1000);
    const pad = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  }

  function extOf(name) {
    const i = String(name || "").lastIndexOf(".");
    return i >= 0 ? name.slice(i + 1).slice(0, 4).toUpperCase() : "FILE";
  }

  function runeCount(s) {
    return [...s].length;
  }

  function setIcons() {
    $("#menuBtn").innerHTML = svg("menu");
    $("#composerClose").innerHTML = svg("close");
    fab.innerHTML = svg("plus");
    $$("[data-icon]").forEach((el) => { el.innerHTML = svg(el.dataset.icon); });
    const minis = $$(".fab--mini");
    if (minis[0]) minis[0].innerHTML = svg("file");
    if (minis[1]) minis[1].innerHTML = svg("text");
  }

  function routeFromHash() {
    const h = (location.hash || "#/").replace(/^#/, "") || "/";
    if (h.startsWith("/device")) return "/device";
    if (h.startsWith("/about")) return "/about";
    return "/";
  }

  function setRoute(route) {
    state.route = route;
    $("#page-home").hidden = route !== "/";
    $("#page-device").hidden = route !== "/device";
    $("#page-about").hidden = route !== "/about";
    $("#dial").hidden = route !== "/";
    $$(".nav-item").forEach((a) => a.classList.toggle("is-on", a.dataset.route === route));
    drawer.classList.remove("is-open");
    if (route !== "/") closeComposer();
  }

  function setConn(kind) {
    connBtn.classList.toggle("is-pending", kind === "connecting");
    connBtn.classList.toggle("is-off", kind === "down");
    if (kind === "up") {
      connBtn.innerHTML = svg("wifi");
      connBtn.title = "已连接";
      connBtn.setAttribute("aria-label", "已连接");
    } else if (kind === "connecting") {
      connBtn.innerHTML = svg("wifi");
      connBtn.title = "连接中";
      connBtn.setAttribute("aria-label", "连接中");
    } else {
      connBtn.innerHTML = svg("wifiOff");
      connBtn.title = "未连接，点击重连";
      connBtn.setAttribute("aria-label", "未连接，点击重连");
    }
  }

  function applyConfig() {
    const limit = state.config.text.limit || 0;
    textCount.textContent = `${runeCount(textEl.value)} / ${limit}`;
    $("#fileLimitLabel").textContent = prettySize(state.config.file.limit || 0);
    $("#aboutVersion").textContent = state.config.version || "";
    if (state.config.storage) applyStorage(state.config.storage);
    updateSendEnabled();
  }

  function applyStorage(data) {
    if (!data) return;
    state.storage = data;
    const used = Number(data.used) || 0;
    const quota = Number(data.quota) || state.config.file.quota || 0;
    const pct = quota > 0 ? Math.min(100, Number(data.percent) || (used * 100 / quota)) : 0;
    $("#usageUsed").textContent = prettySize(used);
    $("#usageQuota").textContent = prettySize(quota);
    $("#usagePct").textContent = (Math.round(pct * 10) / 10) + "%";
    $("#usageBar").style.width = pct + "%";
    const box = $("#usage");
    box.classList.toggle("is-warn", pct >= 80 && pct < 95);
    box.classList.toggle("is-full", pct >= 95);
  }

  async function loadStorage() {
    try {
      const res = await fetch("/api/storage");
      if (res.ok) applyStorage(await res.json());
    } catch {}
  }

  function updateSendEnabled() {
    const n = runeCount(textEl.value);
    const limit = state.config.text.limit || 0;
    textCount.textContent = `${n} / ${limit}`;
    textCount.classList.toggle("is-over", limit && n > limit);
    sendTextBtn.disabled = !textEl.value.trim() || (limit && n > limit);
    sendFileBtn.disabled = state.files.length === 0 || sendFileBtn.dataset.busy === "1";
  }

  function renderQueue() {
    const has = state.files.length > 0;
    fileQueue.hidden = !has;
    const label = $("#pickFileLabel");
    if (has) {
      label.textContent = "继续添加文件";
    } else {
      label.innerHTML = `选择要发送的文件<span class="desk-only">（支持拖拽和 Ctrl+V 粘贴截图）</span>`;
    }
    if (!has) {
      fileQueue.innerHTML = "";
      updateSendEnabled();
      return;
    }
    const total = state.files.reduce((a, f) => a + f.size, 0);
    const rows = state.files.map((f, i) => {
      const vis = state.previews[i]
        ? `<img src="${state.previews[i]}" alt="">`
        : `<span class="dropzone__ext">${escapeHtml(extOf(f.name))}</span>`;
      return `<div class="queue-item">
        ${vis}
        <div class="dropzone__meta">
          <strong title="${escapeHtml(f.name)}">${escapeHtml(f.name)}</strong>
          <span>${prettySize(f.size)}</span>
        </div>
        <button type="button" class="icon-btn" data-remove="${i}" aria-label="去掉" style="color:#757575">${svg("close")}</button>
      </div>`;
    }).join("");
    fileQueue.innerHTML = `
      <div class="queue-list">${rows}</div>
      <div class="queue-sum">共 ${state.files.length} 个 · ${prettySize(total)}</div>
    `;
    updateSendEnabled();
  }

  function revokePreview(i) {
    const url = state.previews[i];
    if (url) URL.revokeObjectURL(url);
  }

  function clearFiles() {
    state.previews.forEach((_, i) => revokePreview(i));
    state.previews = [];
    state.files = [];
    renderQueue();
  }

  function removeFile(i) {
    if (i < 0 || i >= state.files.length) return;
    revokePreview(i);
    state.files.splice(i, 1);
    state.previews.splice(i, 1);
    renderQueue();
  }

  function addFiles(list) {
    const incoming = [...list].filter(Boolean);
    if (!incoming.length) return;
    const limit = state.config.file.limit || 0;
    const accepted = [];
    let empty = false;
    let oversized = false;
    for (const f of incoming) {
      if (!f.size) {
        empty = true;
        continue;
      }
      if (limit && f.size > limit) {
        oversized = true;
        continue;
      }
      accepted.push(f);
    }
    if (empty) toast("不能发送空文件");
    if (oversized) toast(`文件大小超过限制（${prettySize(limit)}）`);
    if (!accepted.length) return;
    for (const f of accepted) {
      state.files.push(f);
      state.previews.push(f.type.startsWith("image/") ? URL.createObjectURL(f) : "");
    }
    renderQueue();
  }

  function renderList() {
    if (!state.items.length) {
      receivedEl.innerHTML = `<div class="empty">这里空空的</div>`;
      return;
    }
    receivedEl.innerHTML = state.items.map((it) => renderItem(it)).join("") +
      `<div class="empty">已经到底了哦～</div>`;
  }

  function renderItem(it) {
    const open = !!state.expanded[it.id];
    const chev = open ? "chevronUp" : "chevronDown";
    if (it.kind === "text") {
      const preview = (it.preview || it.body || "").trim();
      return `<article class="card" data-id="${it.id}">
        <div class="item">
          <div class="item__body" data-toggle="${it.id}">
            <div class="item__title">文本消息 ${svg(chev)}</div>
            <div class="item__preview">${escapeHtml(preview)}</div>
          </div>
          <div class="item__actions">
            <button type="button" class="icon-btn" data-copy="${it.id}" title="复制文本">${svg("copy")}</button>
            <button type="button" class="icon-btn" data-del="${it.id}" title="删除">${svg("close")}</button>
          </div>
        </div>
        ${open ? `<div class="item__expand">${escapeHtml(it.body || "")}</div>` : ""}
      </article>`;
    }
    const thumb = it.kind === "image"
      ? `<img class="thumb" src="/api/items/${it.id}/file" alt="" loading="lazy">`
      : "";
    const expand = open && it.kind === "image"
      ? `<div class="item__expand"><img src="/api/items/${it.id}/file" alt="${escapeHtml(it.filename || "")}"></div>`
      : "";
    return `<article class="card" data-id="${it.id}">
      <div class="item">
        ${thumb}
        <div class="item__body" data-toggle="${it.id}">
          <div class="item__title" title="${escapeHtml(it.filename || it.title || "")}">${escapeHtml(it.filename || it.title || "未命名")}</div>
          <div class="item__caption">${prettySize(it.size)} | 超额后 ${formatTimestamp(it.expires_at)} 可清理</div>
        </div>
        <div class="item__actions">
          ${it.kind === "image" ? `<button type="button" class="icon-btn" data-toggle="${it.id}" title="预览">${svg(open ? "chevronUp" : "chevronDown")}</button>` : ""}
          <a class="icon-btn" href="/api/items/${it.id}/file" download="${escapeHtml(it.filename || "")}" title="下载">${svg("download")}</a>
          <button type="button" class="icon-btn" data-del="${it.id}" title="删除">${svg("close")}</button>
        </div>
      </div>
      ${expand}
    </article>`;
  }

  function deviceTitle(d) {
    if (d.type === "desktop") return "桌面端设备";
    if (d.device) return d.device;
    if (d.type === "smartphone" || d.type === "mobile" || d.type === "tablet") return "移动端设备";
    return "其他类型设备";
  }

  function deviceIcon(d) {
    const os = (d.os || "").split(" ")[0];
    if (d.type === "desktop") {
      if (os === "Windows") return "windows";
      if (os === "GNU/Linux" || os === "Linux") return "linux";
      if (os === "Mac") return "apple";
      return "laptop";
    }
    if (d.type === "smartphone" || d.type === "mobile" || d.type === "tablet") {
      if (os === "Android") return "android";
      if (os === "iOS") return "apple";
      return "phone";
    }
    return "devices";
  }

  function renderDevices() {
    const summary = $("#deviceSummary");
    if (!state.ws) {
      summary.textContent = "未连接到服务器。";
      $("#deviceList").innerHTML = "";
      return;
    }
    const desktop = state.devices.filter((e) => e.type === "desktop").length;
    const mobile = state.devices.filter((e) => e.type === "smartphone" || e.type === "tablet" || e.type === "mobile").length;
    summary.textContent = `已有 ${state.devices.length} 个设备连接，桌面端设备 ${desktop} 个，移动端设备 ${mobile} 个。`;
    $("#deviceList").innerHTML = state.devices.map((d) => `
      <div class="device">
        <div class="device__icon">${svg(deviceIcon(d), 28)}</div>
        <div>
          <div class="device__title">${escapeHtml(deviceTitle(d))}</div>
          <div class="device__sub">${escapeHtml(d.os || "Unknown")} (${escapeHtml(d.browser || "Unknown")})</div>
        </div>
      </div>
    `).join("");
  }

  async function loadItems() {
    try {
      const res = await fetch("/api/items");
      const data = await res.json();
      state.items = data.items || [];
      renderList();
    } catch {
      toast("列表加载失败");
    }
  }

  async function loadConfig() {
    try {
      const res = await fetch("/api/config");
      if (res.ok) {
        state.config = await res.json();
        applyConfig();
      }
    } catch {}
  }

  function upsertItem(it) {
    if (!it || !it.id) return;
    const i = state.items.findIndex((x) => x.id === it.id);
    if (i >= 0) state.items[i] = it;
    else state.items.unshift(it);
  }

  function connect() {
    if (state.ws || state.connecting) return;
    state.connecting = true;
    setConn("connecting");
    const proto = location.protocol === "https:" ? "wss:" : "ws:";
    let ws;
    try {
      ws = new WebSocket(`${proto}//${location.host}/api/ws`);
    } catch {
      state.connecting = false;
      failure();
      return;
    }
    ws.onopen = () => {
      state.ws = ws;
      state.connecting = false;
      state.retry = 0;
      state.devices = [];
      setConn("up");
      toast("连接服务器成功");
      renderDevices();
    };
    ws.onclose = () => {
      if (state.ws && state.ws !== ws) return;
      state.ws = null;
      state.connecting = false;
      state.devices = [];
      renderDevices();
      failure();
    };
    ws.onerror = () => {};
    ws.onmessage = (e) => {
      let parsed;
      try { parsed = JSON.parse(e.data); } catch { return; }
      const ev = parsed.event;
      const data = parsed.data;
      if (ev === "config") {
        state.config = data;
        applyConfig();
      } else if (ev === "storage") {
        applyStorage(data);
      } else if (ev === "connect") {
        if (!state.devices.some((d) => d.id === data.id)) state.devices.push(data);
        renderDevices();
      } else if (ev === "disconnect") {
        state.devices = state.devices.filter((d) => d.id !== data.id);
        renderDevices();
      } else if (ev === "receive") {
        upsertItem(data);
        renderList();
      } else if (ev === "receiveMulti") {
        state.items = Array.isArray(data) ? data : [];
        renderList();
      } else if (ev === "revoke") {
        state.items = state.items.filter((x) => x.id !== data.id);
        delete state.expanded[data.id];
        renderList();
      }
    };
  }

  function disconnect() {
    const ws = state.ws;
    state.ws = null;
    state.connecting = false;
    if (ws) {
      ws.onclose = null;
      ws.close();
    }
    state.devices = [];
    renderDevices();
  }

  function failure() {
    setConn("down");
    if (state.retry++ < 3) {
      setTimeout(connect, 800 * state.retry);
    } else {
      toast("连接服务器失败，请点击右上角图标重试");
    }
  }

  async function postForm(fd) {
    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      xhr.open("POST", "/api/items");
      xhr.upload.onprogress = (ev) => {
        if (ev.lengthComputable) {
          progress.hidden = false;
          progress.firstElementChild.style.width = Math.round((ev.loaded / ev.total) * 100) + "%";
        }
      };
      xhr.onload = () => {
        let body = {};
        try { body = JSON.parse(xhr.responseText || "{}"); } catch {}
        if (xhr.status >= 200 && xhr.status < 300) resolve(body);
        else reject(new Error(body.error || "发送失败"));
      };
      xhr.onerror = () => reject(new Error("网络出错"));
      xhr.send(fd);
    });
  }

  async function sendText() {
    const text = textEl.value.trim();
    if (!text) return;
    sendTextBtn.disabled = true;
    progress.hidden = true;
    try {
      const fd = new FormData();
      fd.set("text", text);
      const data = await postForm(fd);
      toast("发送成功");
      textEl.value = "";
      updateSendEnabled();
      (data.items || []).forEach(upsertItem);
      renderList();
      loadStorage();
      closeComposer();
    } catch (err) {
      toast(err.message || "发送失败");
    } finally {
      updateSendEnabled();
    }
  }

  async function sendFiles() {
    if (!state.files.length) return;
    sendFileBtn.disabled = true;
    sendFileBtn.dataset.busy = "1";
    progress.hidden = false;
    progress.firstElementChild.style.width = "0%";
    try {
      const fd = new FormData();
      for (const f of state.files) fd.append("files", f, f.name);
      const data = await postForm(fd);
      toast("发送成功");
      clearFiles();
      (data.items || []).forEach(upsertItem);
      renderList();
      loadStorage();
      closeComposer();
    } catch (err) {
      toast(err.message || "发送失败");
    } finally {
      sendFileBtn.dataset.busy = "";
      progress.hidden = true;
      updateSendEnabled();
    }
  }

  function openComposer(mode) {
    composer.dataset.mode = mode;
    composer.classList.add("is-open");
    $("#composerTitle").textContent = mode === "file" ? "发送文件" : "发送文本";
    fab.classList.remove("is-open");
    dialActions.hidden = true;
    if (mode === "text") setTimeout(() => textEl.focus(), 200);
  }

  function closeComposer() {
    composer.classList.remove("is-open");
    composer.dataset.mode = "";
  }

  $("#menuBtn").onclick = () => drawer.classList.add("is-open");
  $("#scrim").onclick = () => drawer.classList.remove("is-open");
  $$(".nav-item").forEach((a) => {
    a.addEventListener("click", () => drawer.classList.remove("is-open"));
  });
  $("#composerClose").onclick = closeComposer;
  connBtn.onclick = () => {
    if (!state.ws && !state.connecting) {
      state.retry = 0;
      connect();
    }
  };

  textEl.oninput = updateSendEnabled;
  sendTextBtn.onclick = sendText;
  sendFileBtn.onclick = sendFiles;
  $("#pickFile").onclick = () => fileInput.click();
  fileInput.onchange = (e) => { addFiles(e.target.files); e.target.value = ""; };
  fileQueue.onclick = (e) => {
    const rm = e.target.closest("[data-remove]");
    if (rm) removeFile(Number(rm.dataset.remove));
  };

  dropzone.addEventListener("dragenter", (e) => { e.preventDefault(); dropzone.classList.add("is-drag"); });
  dropzone.addEventListener("dragover", (e) => { e.preventDefault(); dropzone.classList.add("is-drag"); });
  dropzone.addEventListener("dragleave", () => dropzone.classList.remove("is-drag"));
  dropzone.addEventListener("drop", (e) => {
    e.preventDefault();
    dropzone.classList.remove("is-drag");
    if (e.dataTransfer?.files?.length) addFiles(e.dataTransfer.files);
  });
  document.addEventListener("dragover", (e) => e.preventDefault());
  document.addEventListener("drop", (e) => e.preventDefault());
  document.addEventListener("paste", (e) => {
    const items = [...(e.clipboardData?.items || [])];
    if (!items.length || !items.every((it) => it.kind === "file")) return;
    e.preventDefault();
    addFiles(items.map((it) => it.getAsFile()).filter(Boolean));
  });

  receivedEl.onclick = async (e) => {
    const del = e.target.closest("[data-del]");
    if (del) {
      const res = await fetch("/api/items/" + del.dataset.del, { method: "DELETE" });
      if (res.ok) {
        state.items = state.items.filter((x) => x.id !== del.dataset.del);
        renderList();
        loadStorage();
        toast("已删除");
      } else toast("删除失败");
      return;
    }
    const copy = e.target.closest("[data-copy]");
    if (copy) {
      const it = state.items.find((x) => x.id === copy.dataset.copy);
      if (!it) return;
      try {
        await copyText(it.body || "");
        toast("复制成功");
      } catch {
        toast("复制失败，请展开文本后手动选择复制");
      }
      return;
    }
    const tog = e.target.closest("[data-toggle]");
    if (tog) {
      const id = tog.dataset.toggle;
      state.expanded[id] = !state.expanded[id];
      renderList();
    }
  };

  fab.onclick = () => {
    const open = dialActions.hidden;
    dialActions.hidden = !open;
    fab.classList.toggle("is-open", open);
  };
  $$(".fab--mini").forEach((b) => {
    b.onclick = () => openComposer(b.dataset.mode);
  });

  window.addEventListener("hashchange", () => setRoute(routeFromHash()));
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      drawer.classList.remove("is-open");
      closeComposer();
      dialActions.hidden = true;
      fab.classList.remove("is-open");
    }
  });

  setIcons();
  setRoute(routeFromHash());
  applyConfig();
  renderQueue();
  renderList();
  renderDevices();
  loadConfig().then(() => { loadItems(); loadStorage(); });
  connect();
})();
