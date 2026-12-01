for (const section of document.querySelectorAll("[data-transmission]")) {
  const selector = section.querySelector("select");
  const gears = section.querySelector("[data-factory-gears]");
  selector.addEventListener("change", () => {
    gears.hidden = gears.disabled = selector.value !== "mst_three_stage";
  });
}
