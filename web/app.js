const $ = (id) => document.getElementById(id);
const state = { result: null, selected: 0, filter: "", loading: false };

function clean(value) {
  return String(value ?? "").replace(/[\u0000-\u001f\u007f-\u009f]/g, " ").trim();
}

function notice(message, error = false) {
  const el = $("notice");
  el.textContent = message;
  el.classList.toggle("error", error);
  el.hidden = !message;
}

function validate(data) {
  if (!data || !Array.isArray(data.prompts) || data.prompts.length !== 7 || typeof data.date !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(data.date)) throw new Error("The daily data is incomplete.");
  for (const round of data.prompts) {
    if (typeof round.text !== "string" || !round.text.trim()) throw new Error("The prompt data is incomplete.");
    round.options = Array.isArray(round.options) ? round.options.filter((a) => typeof a.answer === "string" && a.answer.trim() && Number.isFinite(a.players)) : [];
  }
  return data;
}

const LIMIT = 10;

function plainText() {
  const data = state.result;
  const intro = data.demo ? "DEMO — illustrative answers, not today's puzzle" : `KRILLION · Dive #${data.dayNumber} · ${data.date}`;
  return [intro, ...data.prompts.map((round, index) => `${index + 1}. ${clean(round.text)}\n${round.options.slice(0, LIMIT).map((a) => `   ${clean(a.answer)} (${a.players})`).join("\n")}`)].join("\n\n");
}

async function copy(text) {
  try {
    await navigator.clipboard.writeText(text);
    notice("Copied to clipboard.");
  } catch {
    notice("Copy failed. Your browser may require a secure connection.", true);
  }
}

function renderList() {
  const list = $("round-list");
  list.replaceChildren();
  state.result.prompts.forEach((round, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "round-item" + (index === state.selected ? " active" : "");
    button.setAttribute("aria-current", index === state.selected ? "true" : "false");
    const number = document.createElement("span");
    number.className = "round-number";
    number.textContent = String(index + 1).padStart(2, "0");
    const description = document.createElement("span");
    const answer = document.createElement("strong");
    answer.textContent = round.options.length ? clean(round.options[0].answer) : "No answers yet";
    const prompt = document.createElement("small");
    prompt.textContent = clean(round.text);
    description.append(answer, prompt);
    const arrow = document.createElement("span");
    arrow.className = "round-arrow";
    arrow.setAttribute("aria-hidden", "true");
    arrow.textContent = "›";
    button.append(number, description, arrow);
    button.setAttribute("aria-label", `Round ${index + 1}: ${clean(round.text)}`);
    button.addEventListener("click", () => { state.selected = index; state.filter = ""; render(); });
    list.append(button);
  });
}

function element(tag, className, content) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  node.textContent = content;
  return node;
}

function renderDetail() {
  const round = state.result.prompts[state.selected];
  const query = state.filter.trim().toLowerCase();
  const options = query ? round.options.filter((a) => a.answer.toLowerCase().includes(query)) : round.options;
  const panel = $("answer-panel");
  panel.replaceChildren();
  const top = element("div", "detail-top", "");
  top.append(element("p", "eyebrow", `ROUND ${String(state.selected + 1).padStart(2, "0")} / 07 · ${Number(round.players).toLocaleString()} PLAYERS`));
  panel.append(top, element("p", "prompt", clean(round.text)), element("div", "separator", ""));
  panel.append(element("p", "answer-label", "◆ RAREST ACCEPTED ANSWERS · click to copy"));
  const search = document.createElement("input");
  search.type = "search";
  search.className = "option-search";
  search.placeholder = `Filter ${round.options.length.toLocaleString()} answers…`;
  search.value = state.filter;
  search.addEventListener("input", () => { state.filter = search.value; renderDetail(); const again = document.querySelector(".option-search"); again.focus(); again.setSelectionRange(again.value.length, again.value.length); });
  panel.append(search);
  const list = element("ol", "option-list", "");
  for (const a of options.slice(0, 200)) {
    const item = document.createElement("li");
    const button = element("button", "option", "");
    button.type = "button";
    button.append(element("span", "option-name", clean(a.answer)), element("span", "option-count", `${a.players.toLocaleString()} · ${(100 * a.players / Math.max(1, round.players)).toFixed(2)}%`));
    button.addEventListener("click", () => copy(clean(a.answer)));
    item.append(button);
    list.append(item);
  }
  panel.append(list);
  if (!options.length) panel.append(element("p", "detail-note", round.options.length ? "No answers match that filter." : "Nobody has answered this round yet."));
  else if (options.length > 200) panel.append(element("p", "detail-note", `Showing the 200 rarest of ${options.length.toLocaleString()}. Type to filter.`));
}

function updateReset() {
  const data = state.result;
  if (!data || data.demo || !data.resetsAt) { $("reset-time").textContent = ""; return; }
  const remaining = new Date(data.resetsAt).getTime() - Date.now();
  if (!Number.isFinite(remaining)) { $("reset-time").textContent = ""; return; }
  $("reset-time").textContent = remaining <= 0 ? "A new dive may be available · refresh" : `Resets in ${String(Math.floor(remaining / 3600000)).padStart(2, "0")}h ${String(Math.floor(remaining / 60000) % 60).padStart(2, "0")}m`;
}

function render() {
  const data = state.result;
  $("dive-title").textContent = data.demo ? "Illustrative dive" : `DIVE ${String(data.dayNumber).padStart(3, "0")}`;
  $("dive-meta").textContent = data.demo ? "Demo only · these are not today's answers" : `${data.date} · rarest answers first${data.asOf ? " · as of " + new Date(data.asOf).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" }) : ""}`;
  $("round-count").textContent = `${String(state.selected + 1).padStart(2, "0")} / 07`;
  $("copy-all").disabled = false;
  renderList();
  renderDetail();
  updateReset();
}

async function load() {
  if (state.loading) return;
  state.loading = true;
  $("refresh").disabled = true;
  notice("");
  try {
    const response = await fetch(`./data.json?v=${Date.now()}`, { cache: "no-store" });
    if (!response.ok) throw new Error(response.status === 404 ? "Today's answers have not been published yet. Try refreshing shortly." : `Could not load answers (HTTP ${response.status}).`);
    const data = validate(await response.json());
    state.result = data;
    state.selected = Math.min(state.selected, 6);
    render();
    if (data.demo) notice("Demo preview: these answers are illustrative.");
  } catch (error) {
    notice(error.message || "Could not load today's answers.", true);
    if (!state.result) {
      $("dive-title").textContent = "The current got away.";
      $("dive-meta").textContent = "Use refresh to try again.";
      $("answer-panel").replaceChildren(element("div", "empty-state", "Today's answers are unavailable right now."));
    }
  } finally {
    state.loading = false;
    $("refresh").disabled = false;
  }
}

$("refresh").addEventListener("click", load);
$("copy-all").addEventListener("click", () => { if (state.result) copy(plainText()); });
document.addEventListener("keydown", (event) => {
  if (!state.result || /^(INPUT|TEXTAREA|BUTTON)$/.test(document.activeElement?.tagName || "")) return;
  if (event.key >= "1" && event.key <= "7") { state.selected = Number(event.key) - 1; state.filter = ""; render(); }
});
setInterval(updateReset, 60000);
load();
