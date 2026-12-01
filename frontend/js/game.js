const board = document.getElementById("board");
const keyboard = document.getElementById("keyboard");
const intro = document.getElementById("intro");
const statusEl = document.getElementById("status");
const definitionEl = document.getElementById("definition");
const announce = document.getElementById("announce");
const newGameBtn = document.getElementById("new-game");

const KEYS = [
  ["ą", "č", "ę", "ė", "į", "š", "ų", "ū", "ž"],
  ["q", "w", "e", "r", "t", "y", "u", "i", "o", "p"],
  ["a", "s", "d", "f", "g", "h", "j", "k", "l"],
  ["Enter", "z", "x", "c", "v", "b", "n", "m", "Backspace"],
];
const LETTERS = new Set(KEYS.flat().filter((k) => k.length === 1));

// Backend rezultatas (pvz. "GYBBG") -> data-state (G/Y/B), spalvos CSS'e
const RANK = { B: 1, Y: 2, G: 3 };

let wordLength = 0;
let row = 0; // kelintas bandymas dabar
let current = ""; // dabar rašomas žodis
let busy = false; // laukiam atsakymo iš serverio
let over = true; // žaidimas baigtas / dar neprasidėjo

// Ekrano klaviatūra
KEYS.forEach((keys) => {
  const line = document.createElement("div");
  line.className = "key-row";

  keys.forEach((key) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "key";
    btn.dataset.key = key;
    btn.textContent = key === "Backspace" ? "⌫" : key;
    if (key === "Backspace") btn.setAttribute("aria-label", "Ištrinti raidę");
    line.appendChild(btn);
  });

  keyboard.appendChild(line);
});

// Spaudžiant pele fokusas lieka vietoje, kad Enter toliau pateiktų spėjimą
keyboard.addEventListener("mousedown", (e) => e.preventDefault());

keyboard.addEventListener("click", (e) => {
  const key = e.target.closest(".key");
  if (key) press(key.dataset.key);
});

document.addEventListener("keydown", (e) => {
  if (e.ctrlKey || e.metaKey || e.altKey) return;
  if (e.target.closest("a, button:not(.key)")) return; // leisti Enter ant kitų mygtukų
  if (e.key === "Enter" && e.target.closest(".key")) return; // Tab'u pasirinktas klavišas
  const key = e.key.length === 1 ? e.key.toLowerCase() : e.key;
  if (key === "Enter" || key === "Backspace" || LETTERS.has(key)) {
    e.preventDefault(); // kitaip Enter dar ir "paspaustų" fokusuotą klavišą
    press(key);
  }
});

newGameBtn.addEventListener("click", startGame);

function setStatus(msg, ok = false) {
  statusEl.textContent = msg;
  statusEl.className = "form-message" + (ok ? " ok" : "");
}

// Paaiškinimą serveris atsiunčia tik prieš paskutinį spėjimą ir žaidimui pasibaigus
function setDefinition(text) {
  definitionEl.textContent = text ? "Paaiškinimas: " + text : "";
}

async function api(path, body) {
  const res = await fetch("/api" + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: body && JSON.stringify(body),
  });
  if (res.status === 401) {
    toastNext("Prisijunk, kad galėtum žaisti.", false);
    location.href = "login.html";
    return new Promise(() => {}); // puslapis keičiasi, toliau nieko nedarom
  }
  return res.json();
}

function tile(r, i) {
  return board.children[r].children[i];
}

function buildBoard(rows, cols) {
  board.replaceChildren();
  board.style.setProperty("--cols", cols); // CSS gali naudot grid-template-columns
  for (let r = 0; r < rows; r++) {
    const line = document.createElement("div");
    line.className = "board-row";
    for (let i = 0; i < cols; i++) {
      const t = document.createElement("div");
      t.className = "tile";
      line.appendChild(t);
    }
    board.appendChild(line);
  }
}

function drawCurrent() {
  for (let i = 0; i < wordLength; i++) {
    tile(row, i).textContent = current[i] ?? "";
  }
}

// Nuspalvina eilutę ir klaviatūros klavišus (G > Y > B, niekada nepablogina)
function paint(r, guess) {
  [...guess.guess].forEach((ch, i) => {
    const res = guess.result[i];
    const t = tile(r, i);
    paintTile(t, ch, res);

    const key = keyboard.querySelector(`[data-key="${ch}"]`);
    if (key && (RANK[key.dataset.state] ?? 0) < RANK[res]) {
      key.dataset.state = res;
      key.setAttribute("aria-label", resultText(ch, res));
    }
  });
}

function press(key) {
  if (busy || over) return;
  if (key === "Enter") return submit();
  if (key === "Backspace") current = current.slice(0, -1);
  else if (current.length < wordLength) current += key;
  drawCurrent();
}

// Tęsia aktyvų žaidimą arba pradeda naują
async function startGame() {
  busy = true;
  newGameBtn.hidden = true;
  setStatus("");
  try {
    const data = await api("/game");
    if (!data.success) return setStatus(data.message);

    wordLength = data.word_length;
    row = 0;
    current = "";
    over = false;
    keyboard.querySelectorAll(".key").forEach((k) => {
      if (k.dataset.state) k.removeAttribute("aria-label");
      delete k.dataset.state;
    });
    announce.textContent = "";
    buildBoard(data.max_attempts, wordLength);
    data.guesses.forEach((g) => paint(row++, g));
    setDefinition(data.definition);
    intro.textContent = `Atspėk ${wordLength} raidžių žodį per ${data.max_attempts} bandymus.`;
  } catch {
    setStatus("Serveris nepasiekiamas.");
  } finally {
    busy = false;
  }
}

async function submit() {
  if (current.length < wordLength) return setStatus("Per mažai raidžių.");
  busy = true;
  try {
    const data = await api("/game/guess", { guess: current });
    if (!data.success) {
      // Serveris spėjimą jau turi (pvz. nutrūko ryšys) - parodom tikrą lentos būseną
      if (data.code === "repeat") await startGame();
      if (data.code === "no_game") {
        over = true;
        newGameBtn.hidden = false;
      }
      return setStatus(data.message);
    }

    paint(row++, data.guess);
    announce.textContent =
      `${row} bandymas: ` + [...data.guess.guess].map((ch, i) => resultText(ch, data.guess.result[i])).join(", ");
    current = "";
    setStatus("");
    setDefinition(data.definition);

    if (data.status !== "in_progress") {
      over = true;
      const word = data.word.toUpperCase();
      if (data.status === "won") setStatus("Atspėjai! Žodis: " + word, true);
      else setStatus("Nepavyko. Žodis buvo: " + word);
      newGameBtn.hidden = false;
    }
  } catch {
    setStatus("Serveris nepasiekiamas.");
  } finally {
    busy = false;
  }
}

startGame();
