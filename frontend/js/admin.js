const USERS_KEY = "zodle.admin.users";
const WORDS_KEY = "zodle.admin.words";

// Laikiną localStorage sluoksnį vėliau galima pakeisti backend API užklausomis
function read(key) {
  return JSON.parse(localStorage.getItem(key) || "[]");
}

function save(key, value) {
  localStorage.setItem(key, JSON.stringify(value));
}

function nextId(items) {
  // Naudojame didžiausią ID, kad ištrynus vartotoją ar žodį ID nesikartotų
  return Math.max(0, ...items.map((item) => Number(item.id) || 0)) + 1;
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

  // Užpildome lentelę įrašais, gautais iš laikinos duomenų saugyklos
  function renderUsers() {
    try {
      const users = read(USERS_KEY);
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
        cell(row, user.completed_rounds || 0);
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
    const now = new Date();
    // datetime-local laukui pateikiame laiką pagal vietinę laiko juostą
    now.setMinutes(now.getMinutes() - now.getTimezoneOffset());
    form.elements.created_at.value = now.toISOString().slice(0, 16);
    document.getElementById("add-user-message").textContent = "";
    dialog.showModal();
  });
  document.getElementById("cancel-add-user").addEventListener("click", () => dialog.close());

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const username = form.elements.username.value.trim();
    const error = document.getElementById("add-user-message");
    try {
      if (username.length < 3) throw new Error("Vartotojo vardą turi sudaryti bent 3 simboliai.");
      const users = read(USERS_KEY);
      if (users.some((user) => user.username.toLowerCase() === username.toLowerCase())) {
        throw new Error("Toks vartotojo vardas jau yra.");
      }
      // Slaptažodis šiame prototipe nesaugomas; jį vėliau apdoros backend
      users.push({
        id: nextId(users),
        username,
        role: form.elements.role.value,
        created_at: new Date().toISOString(),
        completed_rounds: 0,
      });
      save(USERS_KEY, users);
      form.reset();
      dialog.close();
      renderUsers();
    } catch (exception) {
      error.textContent = exception.message;
    }
  });

  // Rolės pakeitimas iškart išsaugomas vartotojo įraše
  usersTable.addEventListener("change", (event) => {
    const role = event.target.closest("select[data-id]");
    if (!role) return;
    const users = read(USERS_KEY);
    const user = users.find((item) => String(item.id) === role.dataset.id);
    if (user) {
      user.role = role.value;
      save(USERS_KEY, users);
    }
  });

  usersTable.addEventListener("click", (event) => {
    const remove = event.target.closest("[data-action='delete-user']");
    if (!remove || !confirm("Ištrinti šį vartotoją?")) return;
    save(USERS_KEY, read(USERS_KEY).filter((user) => String(user.id) !== remove.dataset.id));
    renderUsers();
  });

  renderUsers();
}

const wordsTable = document.getElementById("words");

if (wordsTable) {
  const body = wordsTable.tBodies[0];
  const message = document.getElementById("words-message");

  function renderWords() {
    try {
      const words = read(WORDS_KEY);
      body.replaceChildren();
      words.forEach((word) => {
        const row = body.insertRow();
        row.dataset.id = word.id;
        cell(row, word.id);
        cell(row, word.word);
        cell(row, word.times_solved || 0);
        const actions = cell(row, "");
        actions.className = "actions";
        actions.append(action("Redaguoti", "edit-word"), action("Ištrinti", "delete-word", true));
      });
      message.textContent = words.length ? "" : "Žodžių nėra.";
    } catch (error) {
      message.textContent = error.message;
    }
  }

  function cleanWord(value) {
    const word = value.trim().toLowerCase();
    // 5 zodziai
    if (Array.from(word).length !== 5 || !/^[a-ząčęėįšųūž]+$/.test(word)) {
      throw new Error("Žodyje galima naudoti tik raides; jis turi būti lygiai 5 raidžių.");
    }
    return word;
  }

  document.getElementById("new-word-form").addEventListener("submit", (event) => {
    event.preventDefault();
    try {
      const word = cleanWord(event.target.elements.word.value);
      const words = read(WORDS_KEY);
      if (words.some((item) => item.word === word)) throw new Error("Toks žodis jau yra.");
      words.push({ id: nextId(words), word, times_solved: 0 });
      save(WORDS_KEY, words);
      event.target.reset();
      renderWords();
    } catch (error) {
      message.textContent = error.message;
    }
  });

  // Vienas klausytojas aptarnauja visus dinamiškai sukurtus žodžių mygtukus
  wordsTable.addEventListener("click", (event) => {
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
      const words = read(WORDS_KEY);
      const word = words.find((item) => String(item.id) === id);
      if (button.dataset.action === "delete-word") {
        save(WORDS_KEY, words.filter((item) => item !== word));
      } else if (button.dataset.action === "save-word") {
        const value = cleanWord(row.cells[1].querySelector("input").value);
        if (words.some((item) => item !== word && item.word === value)) {
          throw new Error("Toks žodis jau yra.");
        }
        // Atnaujiname žodį, bet paliekame jo išsprendimų skaitiklį
        word.word = value;
        save(WORDS_KEY, words);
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
