(() => {
  const root = document.documentElement;
  const authored = root.getAttribute("data-bs-theme");
  const theme = authored === "light" || authored === "dark"
    ? authored
    : window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  root.setAttribute("data-bs-theme", theme);
  root.style.colorScheme = theme;
  window.addEventListener("load", () => {
    document.querySelectorAll("[data-adminlte-preloader]").forEach((element) => {
      element.hidden = true;
    });
  }, { once: true });
})();
