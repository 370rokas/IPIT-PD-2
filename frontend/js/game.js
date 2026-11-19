// Kol kas veikia tik klaviatūra, kita pažymėta WIP
const board = document.getElementById("board");
const keyboard = document.getElementById("keyboard");
const intro = document.getElementById("intro");
const statusEl = document.getElementById("status");
const newGameBtn = document.getElementById("new-game");
const logoutBtn = document.getElementById("logout");

const KEYS = [
  ["ą", "č", "ę", "ė", "į", "š", "ų", "ū", "ž"],
  ["q", "w", "e", "r", "t", "y", "u", "i", "o", "p"],
  ["a", "s", "d", "f", "g", "h", "j", "k", "l"],
  ["Enter", "z", "x", "c", "v", "b", "n", "m", "Backspace"],
];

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
    line.appendChild(btn);
  });

  keyboard.appendChild(line);
});

// WIP: dalys, kurios dar nedarytos
intro.textContent = "Žaidimas kuriamas. Kol kas veikia tik klaviatūra.";
board.style.display = "none";
statusEl.textContent = "WIP: žaidimo lenta ir spėjimai bus čia.";

newGameBtn.hidden = false;
newGameBtn.disabled = true;
newGameBtn.textContent = "Naujas žodis (WIP)";

logoutBtn.disabled = true;
logoutBtn.textContent = "Atsijungti (WIP)";
