// Poker in the browser: the room's API (link/proto.go) and one seat's view of games/poker (view.go).
// One held request waits for changes; a hidden page ends it and nothing runs. Every text goes in as textContent.
"use strict";
const Poker = (() => {
  const $ = (id) => document.getElementById(id);
  const game = "poker";
  const key = "pokerToken";
  // Another game's code typed here: its page, and where that page keeps its token.
  const pages = { seabattle: { key: "token", path: "/" } };
  let token = sessionStorage.getItem(key) || "";
  let st = null;          // the last state from the room
  let v = null;           // its view: what this seat sees
  let n = 0;              // the last action number the room took
  let busy = false;       // an action is on its way
  let poller = null;      // the AbortController of the held request
  let fails = 0;
  let sat = false;        // the sit action went out for this token
  let botsSet = false;    // the opener picked a number of seats the room plays
  let endArmed = 0;       // End the game needs a second tap within 4 s
  const backoff = [0, 2, 5, 15, 30, 60];
  const rankShort = { A: "A", T: "10", J: "J", Q: "Q", K: "K" };
  const rankWord = { A: "ace", T: "ten", J: "jack", Q: "queen", K: "king", 2: "two", 3: "three", 4: "four",
    5: "five", 6: "six", 7: "seven", 8: "eight", 9: "nine" };
  const suitSign = { S: "♠", H: "♥", D: "♦", C: "♣" };
  const suitWord = { S: "spades", H: "hearts", D: "diamonds", C: "clubs" };

  function el(tag, cls, text) {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }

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
    if (t) sessionStorage.setItem(key, t); else sessionStorage.removeItem(key);
  }

  function myName() {
    const s = $("name").value.trim().slice(0, 16);
    try { localStorage.setItem("pokerName", s); } catch (e) { /* private mode: the name is not kept */ }
    return s;
  }

  async function begin(path, body) {
    note("");
    try {
      const t = await call("POST", path, body);
      if (t.game && t.game !== game) {
        const p = pages[t.game];
        if (p) { sessionStorage.setItem(p.key, t.token); location.href = p.path; return; }
        note("This code belongs to a game this page can not show.");
        return;
      }
      setToken(t.token);
      st = null; v = null; n = 0; sat = false; botsSet = false;
      show();
      poll(0);
    } catch (e) { note(e.message); }
  }

  function show() {
    $("start").hidden = !!token;
    $("game").hidden = !token;
    if (!st) $("status").textContent = token ? "Connecting to the room." : "";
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
    v = s.view;
    if (s.n > n) n = s.n;
    note("");
    let msg = "";
    if (s.ended === "left") msg = "The game has ended.";
    else if (s.ended === "closed") msg = "The room closed this game.";
    $("linkCard").hidden = !msg;
    $("linkText").textContent = msg;
    show();
    render(s);
    // A seat taken with a code sits down with its name before the deal.
    if (v && v.phase === "lobby" && v.seats[v.seat] && v.seats[v.seat].kind === "" && !sat && !s.ended) {
      sat = true;
      act({ sit: myName() });
    }
  }

  function ended(text) {
    st = null; v = null;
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
    ended("You left the table.");
  }

  // A card: two letters from the room, rank and suit ("TH" is the ten of hearts).
  function card(c) {
    const ok = typeof c === "string" && c.length === 2 && rankWord[c[0]] && suitSign[c[1]];
    const d = el("div", "pc" + (ok && (c[1] === "H" || c[1] === "D") ? " red" : ""));
    d.append(el("b", "", ok ? (rankShort[c[0]] || c[0]) : "?"), el("i", "", ok ? suitSign[c[1]] : "?"));
    d.setAttribute("role", "img");
    d.setAttribute("aria-label", ok ? rankWord[c[0]] + " of " + suitWord[c[1]] : "a card");
    return d;
  }
  function back() {
    const d = el("div", "pc back");
    d.setAttribute("role", "img");
    d.setAttribute("aria-label", "a hidden card");
    return d;
  }

  function seatWord(p) {
    switch (p.state) {
      case "folded": return "Folded";
      case "allin": return "All in";
      case "out": return "Out of chips";
      case "left": return "Left the table";
      case "waiting": return "Sits out this hand";
    }
    return p.last ? p.last.charAt(0).toUpperCase() + p.last.slice(1) : "";
  }

  function potText() {
    const ps = v.pots || [], out = [];
    let bets = 0;
    for (const s of v.seats) bets += s.bet || 0;
    for (let i = 0; i < ps.length; i++) out.push((i === 0 ? "Pot " : "Side pot ") + ps[i].amount);
    if (out.length === 0) return "Pot " + bets;
    return out.join("   ") + (bets > 0 ? "   bets " + bets : "");
  }

  function raiseText(r) {
    switch (r.kind) {
      case "min": return (v.betWord || "Raise") + " " + r.to;
      case "half": return "Half pot " + r.to;
      case "pot": return "Pot " + r.to;
    }
    return "All in " + r.to;
  }

  function button(text, strong, a) {
    const b = el("button", strong ? "strong" : "", text);
    b.type = "button";
    b.onclick = () => act(a);
    return b;
  }

  function render(s) {
    if (!v || !Array.isArray(v.seats)) return;
    const me = v.seat, lobby = v.phase === "lobby", over = v.phase === "over";
    const mine = v.seats[me] || { kind: "", cards: [] };
    $("game").dataset.phase = v.phase;
    $("status").textContent = v.status;
    $("status").hidden = over; // the end card says it once (P7)

    // Before the deal: who sits, the code, and for the opener the deal.
    $("lobby").hidden = !lobby;
    if (lobby) {
      $("codeText").hidden = !s.code;
      $("codeLine").hidden = !s.code;
      $("codeLine").textContent = s.code ? s.code.slice(0, 3) + " " + s.code.slice(3) : "";
      const ul = $("sitting");
      ul.replaceChildren();
      let seated = 0;
      v.seats.forEach((p, i) => {
        if (!p.kind) return;
        seated++;
        ul.append(el("li", "", p.name + (i === me ? " (you)" : "") + (i === 0 ? ", opens the table" : "")));
      });
      const opener = me === 0 && !s.ended;
      $("dealBox").hidden = !opener;
      if (opener) {
        const sel = $("bots"), free = 6 - seated;
        const want = botsSet ? Math.min(Number(sel.value), free) : (seated === 1 ? Math.min(3, free) : 0);
        if (sel.options.length !== free + 1) {
          sel.replaceChildren();
          for (let k = 0; k <= free; k++) {
            sel.append(el("option", "", k === 0 ? "no seats the room plays" : k === 1 ? "1 seat the room plays" : k + " seats the room plays"));
            sel.options[k].value = String(k);
          }
        }
        sel.value = String(want);
      }
    }

    // The table: every seat that plays, the board, the pots.
    $("seats").hidden = lobby;
    $("table").hidden = lobby;
    const box = $("seats");
    box.replaceChildren();
    if (!lobby) {
      v.seats.forEach((p, i) => {
        if (!p.kind) return;
        const turn = v.phase === "play" && v.turn === i;
        const won = p.won > 0 && (v.phase === "show" || over);
        const d = el("div", "seat");
        if (i === me) d.classList.add("me");
        if (turn) d.classList.add("turn");
        if (won) d.classList.add("won");
        if (p.state === "folded" || p.state === "out" || p.state === "left" || p.state === "waiting") d.classList.add("idle");
        const h = el("h3");
        if (turn) h.append(el("span", "", "▶"));
        if (p.button) h.append(el("span", "badge", "D"));
        h.append(el("span", "", p.name + (i === me ? " (you)" : "")));
        d.append(h);
        d.append(el("p", "", p.chips + " chips" + (p.bet ? "   bet " + p.bet : "")));
        const w = i !== me && p.hand ? "" : seatWord(p); // shown cards carry their name below
        if (w) d.append(el("p", "", w));
        if (won) d.append(el("p", "hand", "✓ Wins " + p.won));
        if (i !== me && s.peers && s.peers[i] === "away") d.append(el("p", "away", "Away"));
        if (i !== me) {
          const cs = el("div", "cards");
          for (const c of p.cards || []) cs.append(card(c));
          for (let k = 0; k < (p.hidden || 0); k++) cs.append(back());
          if (p.hand) cs.append(el("span", "hand", p.hand));
          if (cs.childNodes.length) d.append(cs);
        }
        box.append(d);
      });
      const b = $("board");
      b.replaceChildren();
      for (const c of v.board || []) b.append(card(c));
      for (let k = (v.board || []).length; k < 5; k++) b.append(el("div", "pc slot"));
      $("pots").textContent = potText();
      $("blinds").textContent = "Hand " + v.hand + ". Blinds " + v.blinds[0] + " and " + v.blinds[1] + "." +
        (v.nextRise > 0 ? " They double in " + v.nextRise + (v.nextRise === 1 ? " hand." : " hands.") : "");
    }

    // My own cards, large, and the name of my hand.
    const oc = $("ownCards");
    oc.replaceChildren();
    for (const c of mine.cards || []) oc.append(card(c));
    $("ownHand").textContent = v.myHand || "";
    $("own").hidden = lobby || (mine.cards || []).length === 0;

    // What I may do now.
    const acts = $("acts");
    acts.replaceChildren();
    if (!s.ended && v.myTurn) {
      if (v.canFold) acts.append(button("Fold", false, { fold: true }));
      if (v.canCheck) acts.append(button("Check", true, { check: true }));
      if (v.canCall) acts.append(button("Call " + v.toCall, true, { call: true }));
      for (const r of v.raises || []) acts.append(button(raiseText(r), false, { raise: r.kind }));
    }
    if (!s.ended && v.phase === "show" && mine.kind === "person" && !mine.ready) {
      acts.append(button("Next hand", true, { next: true }));
    }

    // The end: the ranking.
    $("over").hidden = !over;
    if (over) {
      $("overText").textContent = v.result === "win" ? "You win the game" : v.status;
      const ol = $("ranking");
      ol.replaceChildren();
      for (const i of v.ranking || []) {
        const p = v.seats[i];
        if (p) ol.append(el("li", "", p.name + (i === me ? " (you)" : "") + ", " + p.chips + " chips"));
      }
      $("againBtn").hidden = me !== 0 || !!s.ended;
    }

    const log = $("log");
    log.replaceChildren();
    for (const line of v.log || []) log.append(el("li", "", line));
    $("endBtn").hidden = !!s.ended || me !== 0 || !(v.phase === "play" || v.phase === "show");
    $("leaveBtn").textContent = s.ended ? "Back to the start" : "Leave the table";
  }

  // The rules: plain lines of rules.md; "# " and "## " are headings, "- " list lines. Text only, no markup.
  async function rules() {
    const box = $("rules");
    if (!box.hidden) { box.hidden = true; return; }
    try {
      const r = await fetch("/api/rules?game=" + game, { cache: "no-store" });
      if (!r.ok) throw new Error("no rules");
      const text = await r.text();
      box.replaceChildren();
      let list = null;
      for (const line of text.split("\n")) {
        let e = null;
        if (line.startsWith("## ")) { e = el("h2", "", line.slice(3)); list = null; }
        else if (line.startsWith("# ")) { e = el("h2", "", line.slice(2)); list = null; }
        else if (line.startsWith("- ")) {
          if (!list) { list = el("ul"); box.append(list); }
          list.append(el("li", "", line.slice(2)));
          continue;
        } else if (line.trim() !== "") { e = el("p", "", line); list = null; }
        else { list = null; }
        if (e) box.append(e);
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
      myName();
      begin("/api/join", { code: c });
    };
    $("code").addEventListener("keydown", (e) => { if (e.key === "Enter") $("joinBtn").click(); });
    $("hostBtn").onclick = () => {
      const opts = { mode: "linked" }, name = myName();
      if (name) opts.name = name;
      begin("/api/new", { game, opts });
    };
    $("soloBtn").onclick = () => begin("/api/new", { game, opts: { mode: "tablet",
      bots: Number($("soloBots").value), level: Number($("soloLevel").value) } });
    $("bots").onchange = () => { botsSet = true; };
    $("dealBtn").onclick = () => act({ deal: { bots: Number($("bots").value), level: Number($("level").value),
      rise: $("rise").value === "1" } });
    $("againBtn").onclick = () => act({ again: true });
    $("newBtn").onclick = () => { if (st && !st.ended) leave(); else ended(""); };
    $("endBtn").onclick = () => {
      if (Date.now() - endArmed > 4000) {
        endArmed = Date.now();
        $("endBtn").textContent = "Tap again to end the game";
        setTimeout(() => { $("endBtn").textContent = "End the game"; }, 4000);
        return;
      }
      endArmed = 0;
      $("endBtn").textContent = "End the game";
      act({ end: true });
    };
    $("leaveBtn").onclick = () => { if (st && st.ended) ended(""); else leave(); };
    $("rulesBtn").onclick = rules;
    // Hidden page: end the held request. Shown again: fetch the table at once.
    document.addEventListener("visibilitychange", () => {
      if (document.hidden) { if (poller) poller.abort(); }
      else if (token) { fails = 0; poll(0); }
    });
    const m = location.hash.match(/^#(\d{6})$/);
    if (m && !token) { $("code").value = m[1]; history.replaceState(null, "", "/poker.html"); begin("/api/join", { code: m[1] }); return; }
    show();
    if (token) poll(0);
  }
  document.addEventListener("DOMContentLoaded", init);
  return { act };
})();
