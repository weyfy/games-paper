// The browser side of the game room: the same API as the tablet helper (link/proto.go).
// One held request waits for changes. When the page is hidden, the request ends and nothing runs.
"use strict";
const Room = (() => {
  const $ = (id) => document.getElementById(id);
  const game = "seabattle";
  let token = sessionStorage.getItem("token") || "";
  let st = null;          // the last state
  let n = 0;              // the last action number the room took
  let busy = false;       // an action is on its way
  let poller = null;      // the AbortController of the held request
  let fails = 0;
  const backoff = [0, 2, 5, 15, 30, 60];

  function note(text) {
    $("note").textContent = text || "";
    $("note").hidden = !text;
  }

  async function call(method, path, body) {
    const h = {};
    if (token) h["Authorization"] = "Bearer " + token;
    if (body !== undefined) h["Content-Type"] = "application/json";
    const opt = { method, headers: h, cache: "no-store" };
    if (body !== undefined) opt.body = JSON.stringify(body);
    if (path.startsWith("/api/view")) { poller = new AbortController(); opt.signal = poller.signal; }
    const r = await fetch(path, opt);
    const j = await r.json().catch(() => ({ error: "The room sent something odd." }));
    if (!r.ok) { const e = new Error(j.error || ("The room answered " + r.status)); e.status = r.status; throw e; }
    return j;
  }

  function setToken(t) {
    token = t;
    if (t) sessionStorage.setItem("token", t); else sessionStorage.removeItem("token");
  }

  async function begin(path, body) {
    note("");
    try {
      const t = await call("POST", path, body);
      // A Poker code typed here: the Poker page takes the seat (it keeps its token under its own name).
      // The Poker page sits down with the name typed here (P7: it sat as "Player N").
      if (t.game === "poker") {
        try { localStorage.setItem("pokerName", $("name").value.trim().slice(0, 16)); } catch (e) { /* not kept */ }
        sessionStorage.setItem("pokerToken", t.token); location.href = "/poker.html"; return;
      }
      setToken(t.token);
      st = null; n = 0;
      show();
      poll(0);
    } catch (e) { note(e.message); }
  }

  function show() {
    $("start").hidden = !!token;
    $("game").hidden = !token;
    if (!st) { $("status").textContent = token ? "Connecting to the room." : ""; }
  }

  async function poll(since) {
    if (!token || document.hidden) return;
    if (poller) poller.abort();
    const wait = backoff[Math.min(fails, backoff.length - 1)];
    if (wait) await new Promise((ok) => setTimeout(ok, wait * 1000));
    if (!token || document.hidden) return;
    try {
      const s = await call("GET", "/api/view?since=" + since);
      fails = 0;
      take(s);
      if (!s.ended) poll(s.seq);
    } catch (e) {
      if (e.name === "AbortError") return;
      if (e.status === 410 || e.status === 401) { ended("This game is no longer in the room."); return; }
      fails++;
      if (fails >= backoff.length) { note("The room does not answer. Reload the page to try again."); return; }
      note("The room does not answer. Trying again.");
      poll(since);
    }
  }

  function take(s) {
    st = s;
    if (s.n > n) n = s.n;
    note("");
    const card = $("linkCard"), text = $("linkText"), code = $("codeLine");
    let msg = "";
    const other = s.peers.filter((p, i) => i !== s.seat);
    if (s.ended === "left") msg = "The game has ended.";
    else if (s.ended === "closed") msg = "The room closed this game.";
    else if (other.includes("waiting")) msg = "Waiting for the second player. On the other screen, type this code:";
    else if (other.includes("away")) msg = "The other player is gone for now. Wait, or end the game.";
    card.hidden = !msg;
    text.textContent = msg;
    code.hidden = !s.code;
    code.textContent = s.code ? s.code.slice(0, 3) + " " + s.code.slice(3) : "";
    $("endBtn").hidden = !!s.ended;
    $("leaveBtn").hidden = !!s.ended;
    show();
    SeaBattle.render(s.view, s);
  }

  function ended(text) {
    st = null;
    setToken("");
    show();
    note(text);
  }

  async function act(a) {
    if (busy || !st || st.ended) return;
    busy = true;
    try {
      const s = await call("POST", "/api/act", { n: n + 1, act: a });
      n = s.n;
      take(s);
    } catch (e) {
      if (e.status === 422) { n++; note(e.message); }
      else if (e.status === 409) { poll(0); }
      else if (e.status === 410) { ended("This game is no longer in the room."); }
      else note(e.message);
    } finally { busy = false; }
  }

  async function leave() {
    try { await call("POST", "/api/leave", {}); } catch (e) { /* the table may be gone already */ }
    if (poller) poller.abort();
    ended("You ended the game.");
  }

  // The rules: plain lines of rules.md; "# " and "## " are headings, "- " list lines. Text only, no markup.
  async function rules() {
    const box = $("rules");
    if (!box.hidden) { box.hidden = true; return; }
    try {
      const r = await fetch("/api/rules?game=" + game, { cache: "no-store" });
      const text = await r.text();
      box.replaceChildren();
      let list = null;
      for (const line of text.split("\n")) {
        let el = null;
        if (line.startsWith("## ")) { el = document.createElement("h2"); el.textContent = line.slice(3); list = null; }
        else if (line.startsWith("# ")) { el = document.createElement("h2"); el.textContent = line.slice(2); list = null; }
        else if (line.startsWith("- ")) {
          if (!list) { list = document.createElement("ul"); box.appendChild(list); }
          const li = document.createElement("li"); li.textContent = line.slice(2); list.appendChild(li); continue;
        } else if (line.trim() !== "") { el = document.createElement("p"); el.textContent = line; list = null; }
        else { list = null; }
        if (el) box.appendChild(el);
      }
      box.hidden = false;
      box.scrollIntoView();
    } catch (e) { note("The rules did not load."); }
  }

  function init() {
    try { $("name").value = localStorage.getItem("pokerName") || ""; } catch (e) { /* no storage */ }
    $("joinBtn").onclick = () => {
      const c = $("code").value.replace(/\D/g, "");
      if (c.length !== 6) { note("A code has six digits."); return; }
      begin("/api/join", { code: c });
    };
    $("code").addEventListener("keydown", (e) => { if (e.key === "Enter") $("joinBtn").click(); });
    $("soloBtn").onclick = () => begin("/api/new", { game, opts: { mode: "tablet", level: Number($("level").value) } });
    $("hostBtn").onclick = () => begin("/api/new", { game, opts: { mode: "linked" } });
    $("endBtn").onclick = leave;
    $("leaveBtn").onclick = leave;
    $("newBtn").onclick = () => { if (st && !st.ended) leave(); else ended(""); };
    $("rulesBtn").onclick = rules;
    // Hidden page: end the held request. Shown again: fetch the table at once.
    document.addEventListener("visibilitychange", () => {
      if (document.hidden) { if (poller) poller.abort(); }
      else if (token) { fails = 0; poll(0); }
    });
    const m = location.hash.match(/^#(\d{6})$/);
    if (m && !token) { $("code").value = m[1]; history.replaceState(null, "", "/"); begin("/api/join", { code: m[1] }); return; }
    show();
    if (token) poll(0);
  }
  document.addEventListener("DOMContentLoaded", init);
  return { act };
})();
