const $ = (id) => document.getElementById(id),
  enc = new TextEncoder(),
  dec = new TextDecoder();
const id = crypto.randomUUID();
let deadline = 0,
  clockTimer,
  previousPot = 0,
  previousPhase = "",
  sound = false,
  audio,
  bots = [],
  client,
  key,
  topic,
  host = false,
  hostId,
  name,
  state,
  players = [],
  deck = [],
  q,
  round = 0,
  stage = 0,
  pot = 0,
  target = 0,
  pending = [],
  turn = "",
  phase = "lobby",
  result = "",
  raises = 0,
  seq = 0,
  last = 0;
const hex = (b) =>
  Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
const bytes = (s) => Uint8Array.from(s.match(/../g), (x) => parseInt(x, 16));
async function send(m) {
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const data = await crypto.subtle.encrypt(
    { name: "AES-GCM", iv },
    key,
    enc.encode(JSON.stringify({ ...m, from: id })),
  );
  client.publish(
    topic,
    JSON.stringify({ iv: hex(iv), data: hex(new Uint8Array(data)) }),
    { qos: 1 },
  );
}
function status(s) {
  $("status").textContent = s;
}
async function connect(create, solo = false) {
  $("setup").inert = true;
  try {
    status("Tisch wird vorbereitet …");
    name = $("name").value.trim();
    if (solo && !name) name = "Du";
    if (!name) throw Error("Bitte Namen eingeben");
    host = create;
    const code = create
      ? hex(crypto.getRandomValues(new Uint8Array(16)))
      : $("code").value.trim().toLowerCase();
    if (!/^[a-f0-9]{32}$/.test(code))
      throw Error("Ungültiger Einladungsschlüssel");
    key = await crypto.subtle.importKey("raw", bytes(code), "AES-GCM", false, [
      "encrypt",
      "decrypt",
    ]);
    topic =
      "guesspoker/web/v11/" +
      hex(new Uint8Array(await crypto.subtle.digest("SHA-256", bytes(code))));
    if (host) {
      deck = await fetch("./questions.json").then((r) => {
        if (!r.ok) throw Error("Fragen fehlen");
        return r.json();
      });
      const mode = $("questionMode").value;
      if (mode !== "standard") {
        let custom = JSON.parse(
          localStorage.getItem("guesspoker.customQuestions") || "[]",
        );
        if (!Array.isArray(custom)) custom = [];
        custom = custom.filter(
          (q) =>
            q &&
            typeof q.question === "string" &&
            q.question.trim() &&
            typeof q.answer === "number" &&
            Number.isFinite(q.answer) &&
            Array.isArray(q.hints) &&
            q.hints.length === 3 &&
            q.hints.every((h) => typeof h === "string" && h.trim()),
        );
        deck = mode === "custom" ? custom : deck.concat(custom);
      }
      if (!deck.length)
        throw Error("Keine Fragen vorhanden – bitte zuerst Fragen hinzufügen.");
      $("editor").hidden = true;
      players = [{ id, name, chips: 1000 }];
      hostId = id;
    }
    if (solo) {
      $("menu").hidden = $("copy").hidden = true;
      $("game").hidden = false;
      status("");
      for (let i = 0; i < Number($("bots").value); i++) addBot();
      start();
      return;
    }
    if (!window.mqtt)
      throw Error(
        "Multiplayer wird geladen. Bitte prüfe deine Verbindung und versuche es erneut.",
      );
    $("copy").onclick = async () => {
      try {
        await navigator.clipboard.writeText(code);
        status("Schlüssel kopiert");
      } catch {
        status("Bitte Schlüssel manuell kopieren");
      }
    };
    client = mqtt.connect("wss://broker.emqx.io:8084/mqtt", {
      clientId: id,
      clean: true,
      reconnectPeriod: 2000,
    });
    client.on("error", () => status("Verbindungsfehler"));
    client.on("offline", () => status("Verbindung unterbrochen"));
    client.on("connect", () =>
      client.subscribe(topic, { qos: 1 }, () => {
        status("Verbunden");
        if (host) broadcast();
        else send({ type: "join", name });
      }),
    );
    client.on("message", async (_, raw) => {
      try {
        const e = JSON.parse(raw);
        const m = JSON.parse(
          dec.decode(
            await crypto.subtle.decrypt(
              { name: "AES-GCM", iv: bytes(e.iv) },
              key,
              bytes(e.data),
            ),
          ),
        );
        if (m.from === id) return;
        if (host) handle(m);
        else if (
          m.type === "state" &&
          (!hostId || hostId === m.from) &&
          m.seq > last
        ) {
          hostId = m.from;
          last = m.seq;
          render(m);
        }
      } catch {}
    });
    $("menu").hidden = true;
    $("game").hidden = false;
    $("room").textContent = "Einladung: " + code;
  } catch (e) {
    status(e.message);
  } finally {
    $("setup").inert = false;
  }
}
$("host").onclick = () => connect(true);
$("join").onclick = () => connect(false);
function broadcast() {
  clearTimeout(clockTimer);
  deadline = phase === "guess" || phase === "bet" ? Date.now() + 45000 : 0;
  if (deadline) clockTimer = setTimeout(timeoutAction, 45000);
  const s = {
    type: "state",
    seq: ++seq,
    deadline,
    phase,
    round,
    stage,
    pot,
    target,
    turn,
    result,
    question: q?.question || "",
    hints: q?.hints.slice(0, stage) || [],
    players: players.map(({ guess, ...p }) => ({
      ...p,
      locked: guess !== undefined,
    })),
  };
  render(s);
  if (client) send(s).catch((e) => status(e.message));
  scheduleBot();
}
function addBot() {
  if (phase !== "lobby" || players.length >= 8) return;
  const bid = crypto.randomUUID();
  bots.push(bid);
  players.push({ id: bid, name: "Bot " + bots.length, chips: 1000 });
  broadcast();
}
let botTimer;
function scheduleBot() {
  clearTimeout(botTimer);
  if (!host) return;
  const p =
    phase === "guess"
      ? players.find(
          (p) => bots.includes(p.id) && !p.fold && p.guess === undefined,
        )
      : phase === "bet"
        ? players.find((p) => p.id === turn && bots.includes(p.id))
        : null;
  if (!p) return;
  botTimer = setTimeout(() => {
    if (phase === "guess") {
      const base = /jahr/i.test(q.question)
        ? 1900
        : /million/i.test(q.question)
          ? 100
          : 500;
      handle({
        type: "guess",
        from: p.id,
        value: Math.round(base * Math.exp((Math.random() - 0.5) * 5)),
      });
    } else if (phase === "bet") {
      handle({
        type: "act",
        from: p.id,
        seq,
        action: Math.random() < 0.08 ? "fold" : "call",
      });
    }
  }, 650);
}
function timeoutAction() {
  if (phase === "guess") {
    for (const p of players)
      if (!p.fold && p.guess === undefined) p.fold = true;
    if (players.every((p) => p.fold)) {
      for (const p of players) {
        p.chips += p.total;
      }
      phase = "show";
      result = "Keine Schätzung – Einsätze zurückgegeben";
      broadcast();
      return;
    }
    betting();
  } else if (phase === "bet") {
    const p = players.find((p) => p.id === turn);
    if (p)
      handle({
        type: "act",
        from: p.id,
        seq,
        action: target === p.bet ? "call" : "fold",
      });
  }
}
function start() {
  if (players.filter((p) => p.chips > 0).length < 2) return;
  round++;
  q = deck.splice(Math.floor(Math.random() * deck.length), 1)[0];
  if (!q) {
    phase = "end";
    result = "Keine Fragen mehr";
    broadcast();
    return;
  }
  stage = 0;
  pot = 0;
  target = 0;
  result = "";
  for (const p of players) {
    delete p.guess;
    p.fold = p.chips <= 0;
    p.bet = 0;
    p.total = Math.min(20, p.chips);
    p.chips -= p.total;
    pot += p.total;
  }
  phase = "guess";
  turn = "";
  broadcast();
}
function betting() {
  phase = "bet";
  target = 0;
  raises = 0;
  for (const p of players) p.bet = 0;
  pending = players.filter((p) => !p.fold && p.chips > 0).map((p) => p.id);
  advance();
}
function advance() {
  if (players.filter((p) => !p.fold).length <= 1) {
    settle();
    return;
  }
  pending = pending.filter((x) =>
    players.some((p) => p.id === x && !p.fold && p.chips > 0),
  );
  if (!pending.length) {
    if (stage === 3) {
      settle();
      return;
    }
    stage++;
    betting();
    return;
  }
  turn = pending[0];
  broadcast();
}
function settle() {
  const levels = [...new Set(players.map((p) => p.total))].sort(
    (a, b) => a - b,
  );
  let prev = 0;
  const awards = [];
  for (const l of levels) {
    const contributors = players.filter((p) => p.total >= l),
      amount = (l - prev) * contributors.length;
    prev = l;
    if (!amount) continue;
    const eligible = contributors.filter((p) => !p.fold);
    if (!eligible.length) {
      for (const p of contributors) p.chips += amount / contributors.length;
      continue;
    }
    const best = Math.min(...eligible.map((p) => Math.abs(p.guess - q.answer)));
    const winners = eligible.filter(
      (p) => Math.abs(p.guess - q.answer) === best,
    );
    winners.forEach((p, i) => {
      const n =
        Math.floor(amount / winners.length) +
        (i === 0 ? amount % winners.length : 0);
      p.chips += n;
      awards.push(p.name + " +" + n);
    });
  }
  phase = "show";
  turn = "";
  result =
    "Antwort: " +
    q.answer +
    " | " +
    players
      .filter((p) => p.guess !== undefined)
      .map((p) => p.name + ": " + p.guess)
      .join(" · ") +
    " | " +
    awards.join(", ");
  broadcast();
}
function handle(m) {
  if (
    m.type === "join" &&
    phase === "lobby" &&
    players.length < 8 &&
    !players.some((p) => p.id === m.from) &&
    typeof m.name === "string"
  ) {
    players.push({ id: m.from, name: m.name.slice(0, 24), chips: 1000 });
    broadcast();
    return;
  }
  const p = players.find((p) => p.id === m.from);
  if (!p) return;
  if (
    m.type === "guess" &&
    phase === "guess" &&
    !p.fold &&
    p.guess === undefined &&
    typeof m.value === "number" &&
    Number.isFinite(m.value)
  ) {
    p.guess = m.value;
    if (players.every((p) => p.fold || p.guess !== undefined)) betting();
    else broadcast();
  }
  if (m.type === "act" && phase === "bet" && turn === p.id && m.seq === seq) {
    const due = target - p.bet;
    let cost = 0;
    if (m.action === "fold") p.fold = true;
    else if (m.action === "call") cost = Math.min(due, p.chips);
    else if (
      m.action === "allin" &&
      p.chips > 0 &&
      (p.chips <= due ||
        (raises < 3 && players.some((x) => x !== p && !x.fold && x.chips > 0)))
    ) {
      cost = p.chips;
      if (cost > due) {
        target = p.bet + cost;
        raises++;
        pending = players
          .filter((x) => x !== p && !x.fold && x.chips > 0)
          .map((x) => x.id);
      }
    } else if (
      m.action === "raise" &&
      raises < 3 &&
      players.some((x) => x !== p && !x.fold && x.chips > 0) &&
      Number.isSafeInteger(m.value) &&
      m.value >= 20 &&
      due + m.value <= p.chips
    ) {
      cost = due + m.value;
      target += m.value;
      raises++;
      pending = players
        .filter((x) => x !== p && !x.fold && x.chips > 0)
        .map((x) => x.id);
    } else return;
    p.chips -= cost;
    p.bet += cost;
    p.total += cost;
    pot += cost;
    pending = pending.filter((x) => x !== p.id);
    advance();
  }
}
function tone(freq) {
  if (!sound || !audio) return;
  try {
    const o = audio.createOscillator(),
      g = audio.createGain();
    o.frequency.value = freq;
    g.gain.setValueAtTime(0.06, audio.currentTime);
    g.gain.exponentialRampToValueAtTime(0.001, audio.currentTime + 0.18);
    o.connect(g);
    g.connect(audio.destination);
    o.start();
    o.stop(audio.currentTime + 0.2);
  } catch {}
}
$("sound").onclick = () => {
  sound = !sound;
  if (sound) {
    audio ??= new AudioContext();
    audio.resume();
    tone(520);
  }
  $("sound").textContent = sound ? "🔊 Ton an" : "🔇 Ton aus";
};
setInterval(() => {
  const d = state?.deadline;
  $("clock").textContent = d
    ? "⏱ " + Math.max(0, Math.ceil((d - Date.now()) / 1000)) + " s"
    : "";
}, 250);
function action(m) {
  if (host) handle({ ...m, from: id });
  else send(m);
}
function button(label, fn) {
  const b = document.createElement("button");
  b.textContent = label;
  b.onclick = fn;
  $("controls").append(b);
}
function numberInput() {
  const n = document.createElement("input");
  n.type = "number";
  n.placeholder = "Deine Schätzung";
  n.onkeydown = (e) => {
    if (e.key === "Enter") n.nextElementSibling.click();
  };
  n.step = "any";
  $("controls").append(n);
  return n;
}
function render(s) {
  state = s;
  if (s.pot > previousPot && s.phase === "bet") {
    const el = $("pot");
    el.animate(
      [
        { transform: "scale(1)" },
        { transform: "scale(1.13)" },
        { transform: "scale(1)" },
      ],
      { duration: 350 },
    );
    tone(440);
  }
  if (s.phase === "show" && previousPhase !== "show") tone(660);
  previousPot = s.pot;
  previousPhase = s.phase;
  $("seats").replaceChildren();
  for (const p of s.players) {
    const el = document.createElement("div");
    el.className = "seat" + (s.turn === p.id ? " active" : "");
    el.textContent =
      p.name +
      " · " +
      p.chips +
      " Chips" +
      (!p.fold && p.chips === 0 ? " · ALL-IN" : "") +
      (p.fold ? " · Fold" : p.locked ? " · ✓" : "");
    $("seats").append(el);
  }
  $("pot").textContent = "Runde " + s.round + " · Pot " + s.pot;
  $("question").textContent = s.question;
  $("hints").replaceChildren(
    ...s.hints.map((h) => {
      const p = document.createElement("p");
      p.textContent = h;
      return p;
    }),
  );
  $("result").textContent = s.result;
  if (
    s.phase === "guess" &&
    s.players.some((p) => p.id === id && !p.fold && !p.locked) &&
    $("controls").querySelector("input")
  )
    return;
  $("controls").replaceChildren();
  const me = s.players.find((p) => p.id === id);
  if (host && s.phase === "lobby") button("Bot hinzufügen", addBot);
  if (host && s.phase === "lobby" && players.length === 8)
    $("controls").lastChild.disabled = true;
  if (
    host &&
    (s.phase === "lobby" || s.phase === "show") &&
    players.filter((p) => p.chips > 0).length < 2
  )
    $("controls").append(
      s.phase === "show"
        ? "Partie beendet"
        : "Warte auf Mitspieler oder füge einen Bot hinzu.",
    );
  else if (host && (s.phase === "lobby" || s.phase === "show"))
    button(s.phase === "lobby" ? "Spiel starten" : "Nächste Runde", start);
  if (s.phase === "guess" && me && !me.fold && !me.locked) {
    const n = numberInput();
    button("Schätzung abgeben", () => {
      if (n.value !== "") action({ type: "guess", value: Number(n.value) });
    });
  }
  if (s.phase === "bet" && s.turn === id && me) {
    button("Check / Call " + Math.min(me.chips, s.target - me.bet), () =>
      action({ type: "act", action: "call", seq: s.seq }),
    );
    button("All-in", () =>
      action({ type: "act", action: "allin", seq: s.seq }),
    );
    button("Fold", () => action({ type: "act", action: "fold", seq: s.seq }));
    const n = numberInput();
    n.min = 20;
    n.max = Math.max(0, me.chips - (s.target - me.bet));
    n.step = 1;
    n.placeholder = "Raise ab 20";
    button("Raise", () =>
      action({
        type: "act",
        action: "raise",
        value: Number(n.value),
        seq: s.seq,
      }),
    );
  }
}

for (const mode of ["solo", "create", "enter"]) {
  $(mode).onclick = () => {
    for (const b of document.querySelectorAll("nav button"))
      b.setAttribute("aria-pressed", b.id === mode);
    $("bots").parentElement.hidden = $("play").hidden = mode !== "solo";
    $("code").parentElement.hidden = $("join").hidden = mode !== "enter";
    $("questionMode").parentElement.hidden = mode === "enter";
    $("host").hidden = mode !== "create";
    status("");
  };
}
$("play").onclick = () => connect(true, true);
