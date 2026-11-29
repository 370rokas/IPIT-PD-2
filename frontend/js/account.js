const form = document.getElementById("password-form");
const message = document.getElementById("form-message");
const submitBtn = form.querySelector('[type="submit"]');

function toLogin() {
  toastNext("Prisijunk, kad galėtum keisti slaptažodį.", false);
  location.href = "/pages/login.html";
}

me.then((user) => user || toLogin()).catch(() => {});

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  if (submitBtn.disabled) return;
  submitBtn.disabled = true; // kad nebūtų pateikta du kartus
  message.textContent = "";

  try {
    const res = await fetch("/api/auth/password", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ current: form.current.value, password: form.password.value }),
    });
    if (res.status === 401) return toLogin();
    const data = await res.json();
    showFieldErrors(form, data.fields);
    if (data.success) {
      form.reset();
      toast("Slaptažodis pakeistas.");
    } else {
      message.textContent = data.message;
    }
  } catch {
    message.textContent = "Serveris nepasiekiamas, bandyk vėliau.";
  } finally {
    submitBtn.disabled = false;
  }
});
