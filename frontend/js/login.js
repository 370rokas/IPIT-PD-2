const form = document.getElementById("auth-form");
const message = document.getElementById("form-message");

form.addEventListener("submit", async (e) => {
  e.preventDefault();

  const res = await fetch("/api/auth/" + form.dataset.action, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      username: form.username.value,
      password: form.password.value,
    }),
  });
  const data = await res.json();

  if (data.success) {
    location.href = "game.html";
    return;
  }

  message.className = "form-message";
  message.textContent = data.message;
});
