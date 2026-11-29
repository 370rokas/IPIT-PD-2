// Spėjimo raidės rezultatas žodžiais, kad jis būtų perduodamas ne vien spalva
const RESULT = { G: "vieta teisinga", Y: "raidė yra kitur", B: "raidės nėra" };

function resultText(letter, state) {
  return letter.toUpperCase() + " - " + RESULT[state];
}

function paintTile(tile, letter, state) {
  tile.textContent = letter;
  tile.dataset.state = state;
  tile.title = RESULT[state];
  tile.setAttribute("role", "img");
  tile.setAttribute("aria-label", resultText(letter, state));
}
