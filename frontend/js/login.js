const form = document.getElementById("auth-form");
const message = document.getElementById("form-message");

// Jau prisijungęs - iškart į žaidimą
me.then((user) => user && (location.href = "game.html")).catch(() => {});

const submitBtn = form.querySelector('[type="submit"]');
// Grįžus naršyklės mygtuku "atgal" mygtukas vėl turi veikti
window.addEventListener("pageshow", () => (submitBtn.disabled = false));

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  if (submitBtn.disabled) return;
  submitBtn.disabled = true; // kad nebūtų pateikta du kartus

  let data;
  try {
    const res = await fetch("/api/auth/" + form.dataset.action, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        username: form.username.value,
        password: form.password.value,
      }),
    });
    data = await res.json();
  } catch {
    data = { offline: true, message: "Serveris nepasiekiamas, bandyk vėliau." };
  }

  if (data.success) {
    toastNext(form.dataset.action === "register" ? "Paskyra sukurta. Prisijungta." : "Prisijungta.");
    location.href = "game.html";
    return;
  }

  submitBtn.disabled = false;
  message.textContent = data.message;
  if (data.offline) return;
  form.password.value = ""; // kiti laukai lieka užpildyti
  showFieldErrors(form, data.fields);
  if (!data.fields) form.password.focus();
});
