// Operacijos rezultato pranešimas apačioje kairėje; klaidos rodomos ilgiau
function toast(text, ok = true) {
  document.querySelector(".toast")?.remove();
  const p = document.createElement("p");
  p.className = "toast" + (ok ? " ok" : "");
  p.setAttribute("role", "status");
  document.body.append(p);
  p.textContent = text;
  setTimeout(() => p.remove(), ok ? 5000 : 12000);
}

// Pranešimas, parodomas po nukreipimo į kitą puslapį
function toastNext(text, ok = true) {
  try {
    sessionStorage.setItem("toast", JSON.stringify({ text, ok }));
  } catch {}
}

try {
  const saved = JSON.parse(sessionStorage.getItem("toast"));
  sessionStorage.removeItem("toast");
  if (saved) toast(saved.text, saved.ok);
} catch {}

// Telefone meniu suskleidžiamas po mygtuku
const menuBtn = document.querySelector(".menu-btn");

function toggleMenu(open) {
  menuBtn.setAttribute("aria-expanded", open);
}

toggleMenu(false);
menuBtn.hidden = false;
menuBtn.addEventListener("click", () => toggleMenu(menuBtn.getAttribute("aria-expanded") !== "true"));
document.querySelector("nav").addEventListener("keydown", (e) => {
  if (e.key !== "Escape" || menuBtn.getAttribute("aria-expanded") !== "true") return;
  toggleMenu(false);
  menuBtn.focus();
});

// Didelio kontrasto tema, įsimenama slapuke "theme" (1 metai, be asmens duomenų)
const themeBtn = document.createElement("button");
themeBtn.type = "button";
themeBtn.className = "link";
themeBtn.textContent = "Didelis kontrastas";

function setTheme(contrast) {
  document.documentElement.dataset.theme = contrast ? "contrast" : "";
  themeBtn.setAttribute("aria-pressed", contrast);
}

setTheme(/(^|; )theme=contrast(;|$)/.test(document.cookie));
themeBtn.addEventListener("click", () => {
  const contrast = document.documentElement.dataset.theme !== "contrast";
  document.cookie = `theme=contrast; Max-Age=${contrast ? 365 * 24 * 60 * 60 : 0}; Path=/; SameSite=Lax`;
  setTheme(contrast);
});
document.querySelector("footer").append(themeBtn);

// Pažymi atidarytą puslapį navigacijoje
function markCurrent() {
  document.querySelectorAll("nav a").forEach((a) => {
    const admin = "/pages/admin/";
    const inAdmin = a.pathname.startsWith(admin) && location.pathname.startsWith(admin);
    const isLogout = a.getAttribute("href") === "#";
    if (!isLogout && (inAdmin || a.pathname === location.pathname)) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  });
}
markCurrent();

// Prisijungus: "Prisijungti" -> "Žaisti", pridedama "Atsijungti" nuoroda
// Prideda meniu punktą gale arba po nurodytos nuorodos
function addLink(href, text, after) {
  const item = document.createElement("li");
  const link = document.createElement("a");
  link.href = href;
  link.textContent = text;
  item.append(link);
  if (after) after.parentElement.after(item);
  else document.querySelector("nav ul").append(item);
  return link;
}

let loggingOut = false;

async function logout() {
  if (loggingOut) return;
  loggingOut = true;
  try {
    const res = await fetch("/api/auth/logout", { method: "POST" });
    if (!res.ok) throw new Error();
  } catch {
    loggingOut = false;
    return toast("Nepavyko atsijungti: serveris nepasiekiamas.", false);
  }
  toastNext("Atsijungta.");
  location.href = "/pages/login.html";
}

// Prisijungęs vartotojas arba null; naudoja ir kitų puslapių scenarijai
const me = fetch("/api/auth/me").then(async (res) => {
  if (!res.ok) throw new Error();
  return (await res.json()).user;
});

me.then((user) => {
  if (!user) return;
  const nav = document.querySelector("nav");

  const loginLink = nav.querySelector('a[href$="login.html"]');
  if (loginLink) {
    loginLink.href = "/pages/game.html";
    loginLink.textContent = "Žaisti (" + user.username + ")";

    addLink("/pages/history.html", "Mano žaidimai", loginLink);
  }

  // Admin puslapių teises vis tiek tikrina serveris
  if (user.role === "admin") addLink("/pages/admin/admin.html", "Administravimas");

  addLink("#", "Atsijungti").addEventListener("click", (e) => {
    e.preventDefault();
    logout();
  });
  markCurrent();
}).catch(() => {}); // backend nepasiekiamas - nav lieka kaip yra

document.getElementById("logout")?.addEventListener("click", logout);
