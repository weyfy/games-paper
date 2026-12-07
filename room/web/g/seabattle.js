// Sea battle in the browser: draws one seat's view and sends taps as actions (games/seabattle).
"use strict";
const SeaBattle = (() => {
  const $ = (id) => document.getElementById(id);
  const signsTheirs = ["", "•", "✕", "■", "·", "▢"];
  const signsMine = ["", "", "•", "✕", "■"];
  let v = null;
  let sel = -1;   // the chosen ship while placing
  let dir = 0;    // its direction for the next placing: 0 across, 1 down

  function grid(el, codes, signs, onTap, last) {
    if (el.children.length !== 100) {
      el.replaceChildren();
      for (let i = 0; i < 100; i++) {
        const c = document.createElement("div");
        c.setAttribute("role", "gridcell");
        c.dataset.n = i;
        el.appendChild(c);
      }
    }
    for (let i = 0; i < 100; i++) {
      const c = el.children[i];
      c.className = "cell c" + codes[i] + (last.includes(i) ? " last" : "");
      c.textContent = signs[codes[i]];
      c.onclick = onTap ? () => onTap(i) : null;
    }
  }

  function shipAt(cell) {
    for (let k = 0; k < v.ships.length; k++) {
      const s = v.ships[k];
      if (s.at < 0) continue;
      for (let j = 0; j < s.len; j++) if ((s.dir === 0 ? s.at + j : s.at + 10 * j) === cell) return k;
    }
    return -1;
  }

  function counts(lens) {
    const by = {};
    for (const l of lens) by[l] = (by[l] || 0) + 1;
    return Object.keys(by).sort((a, b) => b - a).map((l) => by[l] + " × " + l).join(", ") || "none";
  }

  function render(view, st) {
    v = view;
    if (!v || !v.mine) return;
    const placing = v.phase === "place";
    if (!placing) sel = -1;
    $("status").textContent = v.status;
    grid($("mine"), v.mine, signsMine, placing ? tapMine : null, v.lastIn || []);
    if (placing && sel >= 0 && v.ships[sel].at >= 0) {
      const s = v.ships[sel];
      for (let j = 0; j < s.len; j++) $("mine").children[s.dir === 0 ? s.at + j : s.at + 10 * j].classList.add("sel");
    }
    const shoot = v.phase === "play" && v.myTurn && !st.ended;
    $("theirs").classList.toggle("target", shoot);
    grid($("theirs"), v.theirs, signsTheirs, shoot ? (i) => { if (v.theirs[i] === 0) Room.act({ shot: i }); } : null,
      v.lastOut >= 0 ? [v.lastOut] : []);
    $("left").textContent = "Afloat: " + counts(v.left);
    $("myLeft").textContent = "Afloat: " + counts(v.myLeft);
    $("place").hidden = !placing;
    if (placing) tray();
    $("over").hidden = v.phase !== "over";
    if (v.phase === "over") {
      $("overText").textContent = (v.result === "win" ? "✓ You win. " : "✗ You lose. ") +
        "Rounds: " + v.score[0] + " to " + v.score[1] + "." + (v.again ? " Waiting for the other player." : "");
      $("againBtn").disabled = v.again;
      $("againBtn").onclick = () => Room.act({ again: true });
    }
  }

  function tray() {
    const t = $("tray");
    t.replaceChildren();
    v.ships.forEach((s, k) => {
      const b = document.createElement("div");
      b.className = "ship" + (s.at >= 0 ? " placed" : "") + (k === sel ? " sel" : "");
      b.setAttribute("role", "button");
      b.title = "Ship of " + s.len;
      for (let j = 0; j < s.len; j++) b.appendChild(document.createElement("span"));
      b.onclick = () => { sel = k === sel ? -1 : k; if (sel >= 0 && v.ships[sel].at >= 0) dir = v.ships[sel].dir; render(v, { ended: "" }); };
      t.appendChild(b);
    });
    $("turnBtn").onclick = () => {
      if (sel < 0) { dir = 1 - dir; return; }
      if (v.ships[sel].at >= 0) Room.act({ turn: sel }); else dir = 1 - dir;
    };
    $("liftBtn").onclick = () => { if (sel >= 0 && v.ships[sel].at >= 0) Room.act({ lift: sel }); };
    $("randomBtn").onclick = () => { sel = -1; Room.act({ random: true }); };
    $("readyBtn").onclick = () => Room.act({ ready: true });
    $("readyBtn").disabled = v.ships.some((s) => s.at < 0);
  }

  function tapMine(i) {
    const k = shipAt(i);
    if (sel < 0 && k >= 0) { sel = k; dir = v.ships[k].dir; render(v, { ended: "" }); return; }
    if (sel < 0) {
      sel = v.ships.findIndex((s) => s.at < 0);
      if (sel < 0) return;
    }
    Room.act({ place: { ship: sel, at: i, dir } });
    const next = v.ships.findIndex((s, j) => s.at < 0 && j !== sel);
    sel = next;
  }

  return { render };
})();
