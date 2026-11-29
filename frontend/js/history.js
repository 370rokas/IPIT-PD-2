// history.html - savo žaidimai, ?user=ID - vartotojo (adminui), ?game=ID - vieno žaidimo peržiūra
const params = new URLSearchParams(location.search);
const title = document.getElementById("title");
const historyStatus = document.getElementById("history-status");

const STATUS = { won: "Laimėta", lost: "Pralaimėta", in_progress: "Vyksta" };
const userQuery = new URLSearchParams({ user: params.get("user") ?? "" });
const time = (t) => (t ? new Date(t).toLocaleString("lt-LT") : "-");

async function load(path) {
  const res = await fetch("/api" + path);
  if (res.status === 401) {
    toastNext("Prisijunk, kad matytum žaidimus.", false);
    location.href = "/pages/login.html";
    return new Promise(() => {}); // puslapis keičiasi
  }
  const data = await res.json();
  if (!data.success) throw Object.assign(new Error(data.message), { fields: data.fields });
  return data;
}

const list = document.getElementById("history-list");

function showRows(games) {
  list.querySelector("tbody").replaceChildren();
  games.forEach((g) => {
    const row = list.querySelector("tbody").insertRow();
    [time(g.started_at), g.word ?? "?", STATUS[g.status], g.attempts].forEach(
      (v) => (row.insertCell().textContent = v)
    );
    const link = document.createElement("a");
    link.className = "link";
    link.href = "?game=" + g.id;
    link.textContent = "Peržiūrėti";
    link.setAttribute("aria-label", `Peržiūrėti: ${time(g.started_at)}, ${STATUS[g.status]}`);
    row.insertCell().appendChild(link);
  });
  list.hidden = games.length === 0;
}

function showList({ username, games }) {
  title.textContent = params.has("user") ? "Žaidimai: " + username : "Mano žaidimai";
  const done = games.filter((g) => g.status !== "in_progress").length;
  const won = games.filter((g) => g.status === "won").length;
  historyStatus.textContent = games.length
    ? `Baigta: ${done}, laimėta: ${won}` + (done ? ` (${Math.round((won / done) * 100)} %)` : "")
    : "Žaidimų dar nėra.";
  document.getElementById("change-password").hidden = params.has("user");
  showRows(games);
  document.getElementById("history-note").hidden = done === 0;
  filterForm.hidden = games.length === 0;
}

async function applyFilter() {
  const message = document.getElementById("filter-message");
  try {
    const { games } = await load("/games" + filterQuery() + "&" + userQuery);
    showRows(games);
    showFieldErrors(filterForm);
    message.textContent = games.length ? "" : "Žaidimų nerasta.";
  } catch (error) {
    message.textContent = errorText(error);
    showFieldErrors(filterForm, error.fields);
  }
}
onFilter(applyFilter);

function showGame({ own, game, guesses }) {
  title.textContent = "Žaidimas";
  historyStatus.hidden = true;

  Object.entries({
    Žaidėjas: game.username,
    Žodis: game.word ?? "? (žaidimas nebaigtas)",
    Rezultatas: STATUS[game.status],
    Bandymai: game.attempts,
    Pradėta: time(game.started_at),
    Baigta: time(game.finished_at),
  }).forEach(([name, value]) => {
    const row = document.getElementById("game-info").insertRow();
    const th = document.createElement("th");
    th.scope = "row";
    th.textContent = name;
    row.appendChild(th);
    row.insertCell().textContent = value;
  });

  guesses.forEach((g) =>
    [...g.guess].forEach((letter, i) => {
      const tile = document.createElement("div");
      tile.className = "tile";
      paintTile(tile, letter, g.result[i]);
      document.getElementById("game-board").appendChild(tile);
    })
  );

  document.getElementById("back").href = own ? "history.html" : "history.html?user=" + game.user_id;
  document.getElementById("history-game").hidden = false;
}

function errorText(error) {
  const network = error instanceof TypeError || error instanceof SyntaxError;
  return network ? "Serveris nepasiekiamas, bandyk vėliau." : error.message;
}

(async () => {
  try {
    if (params.has("game")) showGame(await load("/games/" + encodeURIComponent(params.get("game"))));
    else showList(await load("/games?" + userQuery));
  } catch (error) {
    historyStatus.textContent = errorText(error);
  }
})();
