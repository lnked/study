// The static home page is also the shell for signed-in hash routes.
// Do not paint the guest landing page while React restores the session.
if (
  ["/", "/index.html"].includes(location.pathname) &&
  location.hash &&
  location.hash !== "#program"
) {
  document.documentElement.classList.add("study-resuming");
}
// Restore the browser preference before the stylesheet and React load.
try {
  if (localStorage.getItem("study:theme") === "dark") {
    document.documentElement.classList.add("study-dark");
    document.querySelector('meta[name="theme-color"]').content = "#121f20";
  }
} catch {
  // Storage may be disabled. The page still supports manual changes.
}
