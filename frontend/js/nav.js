// Prisijungus: "Log in" -> "Žaisti", pridedama "Atsijungti" nuoroda
async function logout() {
  await fetch("/api/auth/logout", { method: "POST" });
  location.href = "/pages/login.html";
}

fetch("/api/auth/me")
  .then((res) => (res.ok ? res.json() : null))
  .then((data) => {
    if (!data) return;
    const nav = document.querySelector("nav");

    const loginLink = nav.querySelector('a[href$="login.html"]');
    if (loginLink) {
      loginLink.href = "/pages/game.html";
      loginLink.textContent = "Žaisti (" + data.user.username + ")";
    }

    const out = document.createElement("a");
    out.href = "#";
    out.textContent = "Atsijungti";
    out.addEventListener("click", (e) => {
      e.preventDefault();
      logout();
    });
    nav.appendChild(out);
  })
  .catch(() => {}); // backend nepasiekiamas - nav lieka kaip yra

document.getElementById("logout")?.addEventListener("click", logout);
