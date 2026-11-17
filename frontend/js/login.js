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

  message.className = data.success ? "form-message ok" : "form-message";
  message.textContent = data.success ? "Sėkmingai" : data.message;
});
