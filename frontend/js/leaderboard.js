const table = document.getElementById("leaderboard");
const tableWrap = table.parentElement;
const lbStatus = document.getElementById("lb-status");

fetch("/api/leaderboard")
  .then((res) => res.json())
  .then((data) => {
    if (!data.success) throw new Error(data.message);
    if (data.rows.length === 0) {
      lbStatus.textContent = "Dar niekas nesužaidė nė vieno žaidimo.";
      return;
    }

    data.rows.forEach((r, i) => {
      const tr = table.tBodies[0].insertRow();
      [i + 1, r.username, r.wins, r.played, r.avg_attempts ?? "-"].forEach(
        (v) => (tr.insertCell().textContent = v) // textContent - jokio XSS per vardus
      );
    });
    table.hidden = false;
    tableWrap.hidden = false;
    lbStatus.hidden = true;

    const date = document.getElementById("lb-date");
    date.textContent = "Duomenys: " + new Date().toLocaleString("lt-LT");
    date.hidden = false;
    document.getElementById("lb-note").hidden = false;
    const print = document.getElementById("print");
    print.addEventListener("click", () => window.print());
    print.hidden = false;
  })
  .catch(() => (lbStatus.textContent = "Nepavyko užkrauti lentelės."));
