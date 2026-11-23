const form = document.getElementById("auth-form");
const message = document.getElementById("form-message");

// Jau prisijungęs - iškart į žaidimą
fetch("/api/auth/me")
  .then((res) => res.ok && (location.href = "game.html"))
  .catch(() => {});

form.addEventListener("submit", async (e) => {
  e.preventDefault();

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
    data = { success: false, message: "Serveris nepasiekiamas, bandyk vėliau." };
  }

  if (data.success) {
    location.href = "game.html";
    return;
  }

  message.className = "form-message";
  message.textContent = data.message;
});
