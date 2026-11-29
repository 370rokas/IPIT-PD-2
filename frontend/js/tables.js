// Siaurame ekrane lentelių eilutės rodomos kaip kortelės (CSS .cards).
// data-label - stulpelio pavadinimas prie reikšmės; role - kad ekrano skaitytuvams
// lentelė liktų lentele, nors CSS ir pakeičia jos display. Plačiame ekrane role
// nereikia (ir HTML standartas jų ten neleidžia).
const cardLayout = matchMedia("(max-width: 800px)"); // kaip style.css

function setRole(element, role) {
  if (cardLayout.matches) element.setAttribute("role", role);
  else element.removeAttribute("role");
}

function labelTable(table) {
  const labels = [...table.tHead.rows[0].cells].map((th) => th.textContent);
  setRole(table, "table");
  [table.tHead, table.tBodies[0]].forEach((group) => setRole(group, "rowgroup"));
  [...table.rows].forEach((row) => {
    setRole(row, "row");
    [...row.cells].forEach((cell, i) => {
      setRole(cell, cell.tagName === "TH" ? "columnheader" : "cell");
      if (cell.tagName === "TD") cell.dataset.label = labels[i];
    });
  });
}

document.querySelectorAll("table.cards").forEach((table) => {
  labelTable(table);
  new MutationObserver(() => labelTable(table)).observe(table.tBodies[0], { childList: true });
  cardLayout.addEventListener("change", () => labelTable(table));
});
