// Krillion Helper: watches the page for today's daily prompts and shows the
// accepted answers other players have given, rarest first, refreshed live.
(() => {
  "use strict";
  if (window.__krillionHelper) return;
  window.__krillionHelper = true;

  const REFRESH_MS = 45000; // Krillion's own page polls popularity at this rate.
  const SHOW_MAX = 300;

  const state = {
    date: null, prompts: [], counts: {}, asOf: null, error: "",
    current: null, // prompt id detected on screen, or null
    manual: null, // prompt id the user picked in the panel
    filter: "", collapsed: false, loading: false,
  };

  const norm = (s) => String(s || "").toLowerCase().replace(/[‘’]/g, "'").replace(/[“”]/g, '"').replace(/\s+/g, " ").trim();
  const clean = (s) => String(s ?? "").replace(/[\u0000-\u001f\u007f-\u009f]/g, " ").trim();

  async function getJSON(path) {
    const response = await fetch(path, { headers: { Accept: "application/json" }, cache: "no-store" });
    if (response.status === 403) throw new Error("Krillion isn't sharing answer counts for this day yet.");
    if (!response.ok) throw new Error(`Krillion returned HTTP ${response.status}.`);
    return response.json();
  }

  async function load() {
    if (state.loading) return;
    state.loading = true;
    try {
      const today = await getJSON("/api/today");
      if (!Array.isArray(today.prompts)) throw new Error("Krillion's prompt data changed shape.");
      const pop = await getJSON(`/api/answer-popularity?date=${encodeURIComponent(today.date)}`);
      if (pop.date !== today.date) throw new Error("The daily puzzle changed while loading. Retrying soon.");
      state.date = today.date;
      state.prompts = today.prompts.filter((p) => p && p.id && p.text).map((p) => ({ id: p.id, text: p.text, key: norm(p.text) }));
      state.counts = {};
      for (const p of state.prompts) {
        const answers = Object.entries((pop.prompts || {})[p.id] || {})
          .filter(([answer, n]) => answer.trim() && Number.isSafeInteger(n) && n > 0)
          .map(([answer, n]) => ({ answer, n }));
        answers.sort((a, b) => a.n - b.n || a.answer.localeCompare(b.answer));
        state.counts[p.id] = { answers, total: answers.reduce((sum, a) => sum + a.n, 0) };
      }
      state.asOf = pop.asOf ? new Date(pop.asOf) : new Date();
      state.error = "";
    } catch (error) {
      state.error = error.message || "Could not load answers.";
    } finally {
      state.loading = false;
      detect();
      render();
    }
  }

  // Find which of today's prompts is on screen. If several are (for example the
  // results screen), prefer the one drawn in the largest text.
  function detect() {
    if (!state.prompts.length || !document.body) return;
    const page = norm(document.body.innerText);
    const visible = state.prompts.filter((p) => page.includes(p.key));
    let found = null;
    if (visible.length === 1) {
      found = visible[0].id;
    } else if (visible.length > 1) {
      let best = 0;
      for (const p of visible) {
        const size = largestTextFor(p.key);
        if (size > best) { best = size; found = p.id; }
      }
      if (visible.length >= 5) found = null; // a summary of all rounds, not a live round
    }
    if (found !== state.current) {
      state.current = found;
      if (found) { state.manual = null; state.filter = ""; }
      render();
    }
  }

  function largestTextFor(key) {
    let best = 0;
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_ELEMENT, {
      acceptNode: (el) => (el === host ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT),
    });
    for (let el = walker.nextNode(); el; el = walker.nextNode()) {
      if (el.childElementCount > 8) continue;
      if (norm(el.textContent) !== key) continue;
      const rect = el.getBoundingClientRect();
      if (!rect.width || !rect.height) continue;
      best = Math.max(best, parseFloat(getComputedStyle(el).fontSize) || 0);
    }
    return best;
  }

  // React-controlled inputs need the native setter plus an input event.
  function fillGameInput(text) {
    const input = [...document.querySelectorAll("input[type=text], input:not([type]), textarea")]
      .find((el) => !host.contains(el) && el.offsetParent !== null && !el.disabled && !el.readOnly);
    if (!input) return false;
    const proto = input instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, "value").set.call(input, text);
    input.dispatchEvent(new Event("input", { bubbles: true }));
    input.focus();
    return true;
  }

  async function pick(answer) {
    let message;
    if (fillGameInput(answer)) message = `Typed “${answer}” into the game. Press Enter to submit.`;
    else {
      try { await navigator.clipboard.writeText(answer); message = `Copied “${answer}”.`; }
      catch { message = "Couldn't copy. Select the answer and copy it manually."; }
    }
    flash(message);
  }

  // ---- Panel UI (shadow DOM keeps the game's styles and ours apart) ----
  const host = document.createElement("div");
  host.id = "krillion-helper";
  const root = host.attachShadow({ mode: "open" });
  root.innerHTML = `
    <style>
      :host { all: initial; }
      .panel { position: fixed; right: 16px; bottom: 16px; z-index: 2147483647; width: 320px; max-width: calc(100vw - 32px);
        max-height: min(70vh, 560px); display: flex; flex-direction: column; overflow: hidden;
        font: 13px/1.35 system-ui, -apple-system, sans-serif; color: #e4edf1; background: #0b2130f2;
        border: 1px solid #34576a; border-radius: 12px; box-shadow: 0 12px 32px #0008; backdrop-filter: blur(6px); }
      .head { display: flex; align-items: center; gap: 8px; padding: 9px 12px; border-bottom: 1px solid #244354; cursor: pointer; user-select: none; }
      .title { flex: 1; font-weight: 700; letter-spacing: .08em; color: #f4c95d; font-size: 12px; }
      .status { color: #7895a8; font-size: 11px; }
      .tabs { display: flex; gap: 4px; padding: 8px 12px 0; }
      .tab { flex: 1; padding: 4px 0; border: 1px solid #244354; border-radius: 6px; background: none; color: #7895a8; font: inherit; cursor: pointer; }
      .tab.on { border-color: #f4c95d; color: #f4c95d; }
      .tab.live { box-shadow: inset 0 -2px #56d8ed; }
      .prompt { padding: 8px 12px 4px; font-weight: 600; }
      .meta { padding: 0 12px 6px; color: #7895a8; font-size: 11px; }
      input { box-sizing: border-box; width: calc(100% - 24px); margin: 0 12px 8px; padding: 7px 9px; border: 1px solid #244354; border-radius: 6px; background: #061623; color: #e4edf1; font: inherit; }
      input:focus { outline: 2px solid #56d8ed; outline-offset: 0; }
      ol { margin: 0; padding: 0 4px 6px; list-style: none; overflow-y: auto; }
      li button { display: flex; justify-content: space-between; gap: 10px; width: 100%; padding: 6px 8px; border: 0; border-radius: 6px;
        background: none; color: inherit; font: inherit; text-align: left; cursor: pointer; }
      li button:hover, li button:focus-visible { background: #173748; outline: none; }
      .n { flex-shrink: 0; color: #7895a8; font-variant-numeric: tabular-nums; }
      .note { padding: 8px 12px 12px; color: #7895a8; }
      .err { color: #f06479; }
      .toast { padding: 6px 12px; color: #56d8ed; font-size: 12px; border-top: 1px solid #244354; }
      .collapsed .body { display: none; }
    </style>
    <div class="panel"><div class="head"><span class="title">KRILLION HELPER</span><span class="status"></span><span class="chev">▾</span></div><div class="body"></div></div>`;
  const panel = root.querySelector(".panel");
  const body = root.querySelector(".body");
  root.querySelector(".head").addEventListener("click", () => { state.collapsed = !state.collapsed; render(); });

  let toastTimer;
  function flash(text) {
    let toast = root.querySelector(".toast");
    if (!toast) { toast = document.createElement("div"); toast.className = "toast"; panel.append(toast); }
    toast.textContent = text;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.remove(), 3500);
  }

  function el(tag, cls, text) {
    const node = document.createElement(tag);
    if (cls) node.className = cls;
    if (text != null) node.textContent = text;
    return node;
  }

  function render() {
    panel.classList.toggle("collapsed", state.collapsed);
    root.querySelector(".chev").textContent = state.collapsed ? "▸" : "▾";
    root.querySelector(".status").textContent = state.loading ? "updating…" : state.current ? "live" : "";
    if (state.collapsed) return;
    const hadFocus = root.activeElement && root.activeElement.tagName === "INPUT";
    body.replaceChildren();
    if (state.error) body.append(el("div", "note err", state.error));
    if (!state.prompts.length) { if (!state.error) body.append(el("div", "note", "Loading today's prompts…")); return; }

    const id = state.manual || state.current || state.prompts[0].id;
    const tabs = el("div", "tabs");
    state.prompts.forEach((p, i) => {
      const tab = el("button", "tab" + (p.id === id ? " on" : "") + (p.id === state.current ? " live" : ""), String(i + 1));
      tab.title = p.text;
      tab.addEventListener("click", () => { state.manual = p.id; state.filter = ""; render(); });
      tabs.append(tab);
    });
    body.append(tabs);

    const prompt = state.prompts.find((p) => p.id === id);
    const data = state.counts[id] || { answers: [], total: 0 };
    body.append(el("div", "prompt", clean(prompt.text)));
    const when = state.asOf ? state.asOf.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" }) : "";
    const source = state.current === id ? "on screen now" : "no daily prompt detected · pick a round";
    body.append(el("div", "meta", `${data.answers.length.toLocaleString()} accepted · ${data.total.toLocaleString()} players · as of ${when} · ${source}`));

    const search = el("input");
    search.type = "search";
    search.placeholder = "Filter answers…";
    search.value = state.filter;
    search.addEventListener("input", () => { state.filter = search.value; render(); });
    body.append(search);

    const q = norm(state.filter);
    const shown = q ? data.answers.filter((a) => norm(a.answer).includes(q)) : data.answers;
    const list = el("ol");
    for (const a of shown.slice(0, SHOW_MAX)) {
      const button = el("button");
      button.type = "button";
      button.title = "Click to type into the game (or copy)";
      const pct = data.total ? ((100 * a.n) / data.total).toFixed(2) : "0";
      button.append(el("span", "", clean(a.answer)), el("span", "n", `${a.n.toLocaleString()} · ${pct}%`));
      button.addEventListener("click", () => pick(clean(a.answer)));
      const li = el("li");
      li.append(button);
      list.append(li);
    }
    body.append(list);
    if (!shown.length) body.append(el("div", "note", data.answers.length ? "No answers match that filter." : "Nobody has answered this round yet."));
    else if (shown.length > SHOW_MAX) body.append(el("div", "note", `Showing the ${SHOW_MAX} rarest of ${shown.length.toLocaleString()}. Type to filter.`));

    if (hadFocus) { const again = root.querySelector("input"); again.focus(); again.setSelectionRange(again.value.length, again.value.length); }
  }

  // Watch the page for prompt changes without re-scanning on every tiny mutation.
  let pending = false;
  const observer = new MutationObserver(() => {
    if (pending) return;
    pending = true;
    setTimeout(() => { pending = false; detect(); }, 150);
  });

  function start() {
    document.documentElement.append(host);
    observer.observe(document.body, { childList: true, subtree: true, characterData: true });
    render();
    load();
    setInterval(() => { if (document.visibilityState === "visible") load(); }, REFRESH_MS);
    document.addEventListener("visibilitychange", () => { if (document.visibilityState === "visible") load(); });
  }

  if (document.body) start();
  else document.addEventListener("DOMContentLoaded", start, { once: true });
})();
