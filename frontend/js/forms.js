// Serverio klaidos prie konkrečių laukų. fields: { laukoVardas: "pranešimas" }
let errorCount = 0;

function showFieldErrors(container, fields = {}) {
  container.querySelectorAll(".field-error").forEach((el) => el.remove());
  container.querySelectorAll("[aria-invalid]").forEach((input) => {
    input.removeAttribute("aria-invalid");
    // Lieka tik nuolatinė užuomina, jei ji yra
    if (input.dataset.hint) input.setAttribute("aria-describedby", input.dataset.hint);
    else input.removeAttribute("aria-describedby");
  });

  Object.entries(fields).forEach(([name, text]) => {
    const input = container.querySelector(`[name="${name}"]`);
    if (!input) return;
    const error = document.createElement("span");
    error.className = "field-error";
    error.id = "field-error-" + ++errorCount;
    error.textContent = text;
    (input.closest("label") ?? input).after(error);
    input.dataset.hint ??= input.getAttribute("aria-describedby") ?? "";
    input.setAttribute("aria-invalid", "true");
    input.setAttribute("aria-describedby", error.id);
  });
  container.querySelector("[aria-invalid]")?.focus();
}
