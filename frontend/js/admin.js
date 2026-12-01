// Ne adminus nukreipiam: neprisijungę -> login, žaidėjai -> žaidimas
function redirect(path, reason) {
  toastNext(reason, false);
  location.href = path;
}

me.then((user) => {
  if (!user) redirect("/pages/login.html", "Prisijunk kaip administratorius.");
  else if (user.role !== "admin") redirect("/pages/game.html", "Šis puslapis skirtas tik administratoriams.");
}).catch(() => {}); // klaidą parodys lentelės užklausa

// Visos admin užklausos; klaidos atveju meta serverio pranešimą
async function api(method, path, body) {
  const res = await fetch("/api/admin" + path, {
    method,
    headers: body ? { "Content-Type": "application/json" } : {},
    body: body && JSON.stringify(body),
  }).catch(() => {
    throw new Error("Serveris nepasiekiamas, bandyk vėliau.");
  });
  const data = await res.json().catch(() => ({ message: "Serverio klaida." }));
  if (!data.success) throw Object.assign(new Error(data.message), { fields: data.fields });
  return data;
}

// Kol vyksta viena operacija, kitos ignoruojamos (dvigubi paspaudimai)
let busy = false;

function once(handler) {
  return async (event) => {
    if (event.type === "submit") event.preventDefault();
    if (busy) return;
    busy = true;
    try {
      await handler(event);
    } finally {
      busy = false;
    }
  };
}

function show(element, text, ok = false) {
  element.textContent = text;
  element.className = "form-message" + (ok ? " ok" : "");
}

function cell(row, value) {
  row.insertCell().textContent = value;
  return row.cells[row.cells.length - 1];
}

// target - ko veiksmas, kad vienodi mygtukai skirtųsi ekrano skaitytuvuose
function action(label, name, target, danger = false) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "row-btn" + (danger ? " danger" : "");
  button.dataset.action = name;
  button.textContent = label;
  button.setAttribute("aria-label", `${label}: ${target}`);
  return button;
}

const usersTable = document.getElementById("users");

if (usersTable) {
  const body = usersTable.tBodies[0];
  const message = document.getElementById("users-message");
  const form = document.getElementById("add-user-form");
  const dialog = document.getElementById("add-user-dialog");

  // Užpildome lentelę įrašais iš serverio
  async function renderUsers(success = "") {
    try {
      const { users } = await api("GET", "/users" + filterQuery());
      body.replaceChildren();
      users.forEach((user) => {
        const row = body.insertRow();
        cell(row, user.id);
        const link = document.createElement("a");
        link.className = "link";
        link.href = "/pages/history.html?user=" + user.id;
        link.textContent = user.username;
        row.insertCell().appendChild(link);

        const role = document.createElement("select");
        role.setAttribute("aria-label", "Rolė: " + user.username);
        role.dataset.id = user.id;
        Object.entries({ player: "Žaidėjas", admin: "Administratorius" }).forEach(([value, label]) =>
          role.add(new Option(label, value, false, value === user.role))
        );
        row.insertCell().appendChild(role);

        cell(row, new Date(user.created_at).toLocaleString("lt-LT"));
        cell(row, user.completed_rounds);
        const actions = cell(row, "");
        actions.className = "actions";
        const remove = action("Ištrinti", "delete-user", user.username, true);
        remove.dataset.id = user.id;
        remove.dataset.name = user.username;
        const password = action("Slaptažodis", "set-password", user.username);
        password.dataset.id = user.id;
        password.dataset.name = user.username;
        const rename = action("Pervadinti", "rename-user", user.username);
        rename.dataset.id = user.id;
        rename.dataset.name = user.username;
        actions.append(rename, password, remove);
      });
      show(message, success || (users.length ? "" : "Vartotojų nerasta."), Boolean(success));
      showFieldErrors(filterForm);
    } catch (error) {
      show(message, error.message);
      showFieldErrors(filterForm, error.fields);
    }
  }

  document.getElementById("add-user").addEventListener("click", () => {
    form.reset();
    document.getElementById("add-user-message").textContent = "";
    showFieldErrors(form);
    dialog.showModal();
  });
  document.getElementById("cancel-add-user").addEventListener("click", () => dialog.close());

  form.addEventListener("submit", once(async () => {
    const error = document.getElementById("add-user-message");
    try {
      const username = form.elements.username.value.trim();
      await api("POST", "/users", {
        username,
        password: form.elements.password.value,
        role: form.elements.role.value,
      });
      form.reset();
      dialog.close();
      await renderUsers(`Vartotojas „${username}“ pridėtas.`);
    } catch (exception) {
      error.textContent = exception.message;
      if (exception.fields) form.elements.password.value = ""; // kiti laukai lieka užpildyti
      showFieldErrors(form, exception.fields);
    }
  }));

  const pwDialog = document.getElementById("password-dialog");
  const pwForm = document.getElementById("password-form");
  const pwError = document.getElementById("password-message");
  document.getElementById("cancel-password").addEventListener("click", () => pwDialog.close());

  pwForm.addEventListener("submit", once(async () => {
    try {
      await api("PUT", "/users/" + pwForm.dataset.id + "/password", { password: pwForm.elements.password.value });
      pwForm.reset();
      pwDialog.close();
      show(message, `Vartotojo „${pwForm.dataset.name}“ slaptažodis pakeistas, jo sesijos užbaigtos.`, true);
    } catch (error) {
      pwError.textContent = error.message;
      showFieldErrors(pwForm, error.fields);
    }
  }));

  const renameDialog = document.getElementById("rename-dialog");
  const renameForm = document.getElementById("rename-form");
  const renameError = document.getElementById("rename-message");
  document.getElementById("cancel-rename").addEventListener("click", () => renameDialog.close());

  renameForm.addEventListener("submit", once(async () => {
    try {
      const username = renameForm.elements.username.value.trim();
      await api("PUT", "/users/" + renameForm.dataset.id + "/username", { username });
      renameDialog.close();
      await renderUsers(`Vartotojas „${renameForm.dataset.name}“ pervadintas į „${username}“.`);
    } catch (error) {
      renameError.textContent = error.message;
      showFieldErrors(renameForm, error.fields);
    }
  }));

  // Rolės pakeitimas iškart išsaugomas; nepavykus lentelė perpiešiama su sena reikšme
  usersTable.addEventListener("change", async (event) => {
    const role = event.target.closest("select[data-id]");
    if (!role) return;
    role.disabled = true;
    try {
      await api("PATCH", "/users/" + role.dataset.id, { role: role.value });
      show(message, "Rolė pakeista, vartotojas turės prisijungti iš naujo.", true);
    } catch (error) {
      await renderUsers();
      show(message, error.message);
    } finally {
      role.disabled = false;
    }
  });

  usersTable.addEventListener("click", once(async (event) => {
    const password = event.target.closest("[data-action='set-password']");
    if (password) {
      pwForm.reset();
      pwError.textContent = "";
      showFieldErrors(pwForm);
      pwForm.dataset.id = password.dataset.id;
      pwForm.dataset.name = password.dataset.name;
      document.getElementById("password-title").textContent = "Naujas slaptažodis: " + password.dataset.name;
      pwDialog.showModal();
      return;
    }
    const rename = event.target.closest("[data-action='rename-user']");
    if (rename) {
      renameForm.elements.username.value = rename.dataset.name;
      renameError.textContent = "";
      showFieldErrors(renameForm);
      renameForm.dataset.id = rename.dataset.id;
      renameForm.dataset.name = rename.dataset.name;
      document.getElementById("rename-title").textContent = "Naujas vardas: " + rename.dataset.name;
      renameDialog.showModal();
      return;
    }
    const remove = event.target.closest("[data-action='delete-user']");
    if (!remove || !confirm(
      `Ištrinti vartotoją „${remove.dataset.name}“? Bus ištrinti ir visi jo žaidimai bei spėjimai. Atkurti jų nebus galima.`
    )) return;
    try {
      await api("DELETE", "/users/" + remove.dataset.id);
      await renderUsers(`Vartotojas „${remove.dataset.name}“ ištrintas.`);
    } catch (error) {
      show(message, error.message);
    }
  }));

  onFilter(() => renderUsers());
  renderUsers();
}

const wordsTable = document.getElementById("words");

if (wordsTable) {
  const body = wordsTable.tBodies[0];
  const message = document.getElementById("words-message");

  async function renderWords(success = "") {
    try {
      const { words } = await api("GET", "/words" + filterQuery());
      body.replaceChildren();
      words.forEach((word) => {
        const row = body.insertRow();
        row.dataset.id = word.id;
        cell(row, word.id);
        cell(row, word.word);
        cell(row, word.definition);
        cell(row, word.times_solved);
        const actions = cell(row, "");
        actions.className = "actions";
        actions.append(action("Redaguoti", "edit-word", word.word), action("Ištrinti", "delete-word", word.word, true));
      });
      show(message, success || (words.length ? "" : "Žodžių nerasta."), Boolean(success));
      showFieldErrors(filterForm);
    } catch (error) {
      show(message, error.message);
      showFieldErrors(filterForm, error.fields);
    }
  }

  document.getElementById("new-word-form").addEventListener("submit", once(async (event) => {
    try {
      // Validacija vyksta serveryje (api/admin.go bindWord)
      const { word } = await api("POST", "/words", {
        word: event.target.elements.word.value,
        definition: event.target.elements.definition.value,
      });
      event.target.reset();
      showFieldErrors(event.target);
      await renderWords(`Žodis „${word.word}“ pridėtas.`);
    } catch (error) {
      show(message, error.message);
      showFieldErrors(event.target, error.fields);
    }
  }));

  // Vienas klausytojas aptarnauja visus dinamiškai sukurtus žodžių mygtukus
  wordsTable.addEventListener("click", once(async (event) => {
    const button = event.target.closest("button[data-action]");
    if (!button) return;
    const row = button.closest("tr");
    const id = row.dataset.id;

    if (button.dataset.action === "edit-word") {
      const word = row.cells[1].textContent;
      const input = document.createElement("input");
      input.value = word;
      input.name = "word";
      input.minLength = 5;
      input.maxLength = 5;
      input.pattern = "[A-Za-zĄČĘĖĮŠŲŪŽąčęėįšųūž]{5}";
      input.setAttribute("aria-label", "Žodis: " + word);
      const definition = document.createElement("input");
      definition.value = row.cells[2].textContent;
      definition.name = "definition";
      definition.maxLength = 200;
      definition.setAttribute("aria-label", "Paaiškinimas: " + word);
      row.cells[1].replaceChildren(input);
      row.cells[2].replaceChildren(definition);
      row.cells[4].replaceChildren(action("Išsaugoti", "save-word", word), action("Atšaukti", "cancel-word", word));
      input.focus();
      return;
    }
    if (button.dataset.action === "cancel-word") return renderWords();
    if (button.dataset.action === "delete-word" && !confirm(`Ištrinti žodį „${row.cells[1].textContent}“? Atkurti jo nebus galima.`)) return;

    try {
      if (button.dataset.action === "delete-word") {
        await api("DELETE", "/words/" + id);
        await renderWords(`Žodis „${row.cells[1].textContent}“ ištrintas.`);
      } else if (button.dataset.action === "save-word") {
        await api("PATCH", "/words/" + id, {
          word: row.querySelector("[name=word]").value,
          definition: row.querySelector("[name=definition]").value,
        });
        await renderWords("Žodis pakeistas.");
      }
    } catch (error) {
      show(message, error.message);
      showFieldErrors(row, error.fields);
    }
  }));

  onFilter(() => renderWords());
  renderWords();
}
