// Ne adminus nukreipiam: neprisijungę -> login, žaidėjai -> žaidimas
fetch("/api/auth/me")
  .then((res) => (res.ok ? res.json() : null))
  .then((data) => {
    if (!data) location.href = "/pages/login.html";
    else if (data.user.role !== "admin") location.href = "/pages/game.html";
  });

// Visos admin užklausos; klaidos atveju meta serverio pranešimą
async function api(method, path, body) {
  const res = await fetch("/api/admin" + path, {
    method,
    headers: body ? { "Content-Type": "application/json" } : {},
    body: body && JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({ message: "Serverio klaida." }));
  if (!data.success) throw new Error(data.message);
  return data;
}

function cell(row, value) {
  row.insertCell().textContent = value;
  return row.cells[row.cells.length - 1];
}

function action(label, name, danger = false) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "row-btn" + (danger ? " danger" : "");
  button.dataset.action = name;
  button.textContent = label;
  return button;
}

const usersTable = document.getElementById("users");

if (usersTable) {
  const body = usersTable.tBodies[0];
  const message = document.getElementById("users-message");
  const form = document.getElementById("add-user-form");
  const dialog = document.getElementById("add-user-dialog");

  // Užpildome lentelę įrašais iš serverio
  async function renderUsers() {
    try {
      const { users } = await api("GET", "/users");
      body.replaceChildren();
      users.forEach((user) => {
        const row = body.insertRow();
        cell(row, user.id);
        cell(row, user.username);

        const role = document.createElement("select");
        role.setAttribute("aria-label", "Rolė");
        role.dataset.id = user.id;
        ["player", "admin"].forEach((value) => role.add(new Option(value, value, false, value === user.role)));
        row.insertCell().appendChild(role);

        cell(row, new Date(user.created_at).toLocaleString("lt-LT"));
        cell(row, user.completed_rounds);
        const actions = cell(row, "");
        actions.className = "actions";
        const remove = action("Ištrinti", "delete-user", true);
        remove.dataset.id = user.id;
        actions.appendChild(remove);
      });
      message.textContent = users.length ? "" : "Vartotojų nėra.";
    } catch (error) {
      message.textContent = error.message;
    }
  }

  document.getElementById("add-user").addEventListener("click", () => {
    form.reset();
    document.getElementById("add-user-message").textContent = "";
    dialog.showModal();
  });
  document.getElementById("cancel-add-user").addEventListener("click", () => dialog.close());

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const error = document.getElementById("add-user-message");
    try {
      await api("POST", "/users", {
        username: form.elements.username.value.trim(),
        password: form.elements.password.value,
        role: form.elements.role.value,
      });
      form.reset();
      dialog.close();
      renderUsers();
    } catch (exception) {
      error.textContent = exception.message;
    }
  });

  // Rolės pakeitimas iškart išsaugomas; nepavykus lentelė perpiešiama su sena reikšme
  usersTable.addEventListener("change", async (event) => {
    const role = event.target.closest("select[data-id]");
    if (!role) return;
    try {
      await api("PATCH", "/users/" + role.dataset.id, { role: role.value });
      message.textContent = "";
    } catch (error) {
      await renderUsers();
      message.textContent = error.message;
    }
  });

  usersTable.addEventListener("click", async (event) => {
    const remove = event.target.closest("[data-action='delete-user']");
    if (!remove || !confirm("Ištrinti šį vartotoją?")) return;
    try {
      await api("DELETE", "/users/" + remove.dataset.id);
      renderUsers();
    } catch (error) {
      message.textContent = error.message;
    }
  });

  renderUsers();
}

const wordsTable = document.getElementById("words");

if (wordsTable) {
  const body = wordsTable.tBodies[0];
  const message = document.getElementById("words-message");

  async function renderWords() {
    try {
      const { words } = await api("GET", "/words");
      body.replaceChildren();
      words.forEach((word) => {
        const row = body.insertRow();
        row.dataset.id = word.id;
        cell(row, word.id);
        cell(row, word.word);
        cell(row, word.times_solved);
        const actions = cell(row, "");
        actions.className = "actions";
        actions.append(action("Redaguoti", "edit-word"), action("Ištrinti", "delete-word", true));
      });
      message.textContent = words.length ? "" : "Žodžių nėra.";
    } catch (error) {
      message.textContent = error.message;
    }
  }

  document.getElementById("new-word-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    try {
      // Validacija vyksta serveryje (api/admin.go bindWord)
      await api("POST", "/words", { word: event.target.elements.word.value });
      event.target.reset();
      renderWords();
    } catch (error) {
      message.textContent = error.message;
    }
  });

  // Vienas klausytojas aptarnauja visus dinamiškai sukurtus žodžių mygtukus
  wordsTable.addEventListener("click", async (event) => {
    const button = event.target.closest("button[data-action]");
    if (!button) return;
    const row = button.closest("tr");
    const id = row.dataset.id;

    if (button.dataset.action === "edit-word") {
      const input = document.createElement("input");
      input.value = row.cells[1].textContent;
      input.minLength = 5;
      input.maxLength = 5;
      input.pattern = "[A-Za-zĄČĘĖĮŠŲŪŽąčęėįšųūž]{5}";
      input.setAttribute("aria-label", "Žodis");
      row.cells[1].replaceChildren(input);
      row.cells[3].replaceChildren(action("Išsaugoti", "save-word"), action("Atšaukti", "cancel-word"));
      return;
    }
    if (button.dataset.action === "cancel-word") return renderWords();
    if (button.dataset.action === "delete-word" && !confirm("Ištrinti šį žodį?")) return;

    try {
      if (button.dataset.action === "delete-word") {
        await api("DELETE", "/words/" + id);
      } else if (button.dataset.action === "save-word") {
        await api("PATCH", "/words/" + id, { word: row.cells[1].querySelector("input").value });
      } else {
        return;
      }
      renderWords();
    } catch (error) {
      message.textContent = error.message;
    }
  });

  renderWords();
}
