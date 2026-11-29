// Filtro forma -> "?name=..." (tušti laukai praleidžiami)
const filterForm = document.getElementById("filter-form");

function filterQuery() {
  const params = new URLSearchParams();
  new FormData(filterForm).forEach((value, name) => {
    if (!value.trim()) return;
    if (filterForm.elements[name].type === "date") {
      // Diena pagal naršyklės laiko juostą; "iki" diena įskaitoma
      const date = new Date(value + "T00:00");
      if (name === "to") date.setDate(date.getDate() + 1);
      value = date.toISOString();
    }
    params.set(name, value.trim());
  });
  return "?" + params;
}

function onFilter(render) {
  filterForm.addEventListener("submit", (event) => {
    event.preventDefault();
    render();
  });
  // reset įvykis suveikia prieš išvalant laukus
  filterForm.addEventListener("reset", () => setTimeout(render));
}
