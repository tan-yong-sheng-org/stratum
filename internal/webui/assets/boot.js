"use strict";
// boot.js - the boot: the theme, the first paint and the hash listener.

window.addEventListener("hashchange", function () {
  if (live) closeSheet();
  render();
});

setTheme(initialTheme());
render();
