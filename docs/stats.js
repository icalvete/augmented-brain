// Site statistics. GoatCounter counts the visits (no cookies, nothing personal kept);
// this file adds the clicks that matter as GoatCounter events: copying the install
// command, picking the Windows tab, changing language and every link that leaves the site.
// Open any page with #no-stats to stop counting this browser, and with #stats to count it again.
(function () {
  try {
    if (location.hash === "#no-stats") {
      localStorage.setItem("skipgc", "t");
      alert("This browser is no longer counted in the site statistics.");
    } else if (location.hash === "#stats") {
      localStorage.removeItem("skipgc");
      alert("This browser is counted again in the site statistics.");
    }
  } catch (e) {}

  var COPIES = { c1: "install-copy-unix", c1w: "install-copy-windows" };

  function eventFor(el) {
    if (el.matches("button.copy")) return COPIES[el.dataset.copy] || "copy-" + el.dataset.copy;
    if (el.matches("button[data-os]")) return "install-tab-" + (el.dataset.os === "win" ? "windows" : "unix");
    if (el.dataset.lang) return "lang-" + el.dataset.lang;
    if (el.host && el.host !== location.host) return "out-" + el.host + el.pathname.replace(/\/$/, "");
    return null;
  }

  document.addEventListener("click", function (e) {
    var gc = window.goatcounter;
    if (!gc || !gc.count || !e.target.closest) return;
    var el = e.target.closest("a[href], button.copy, button[data-os]");
    if (!el) return;
    var name = eventFor(el);
    if (!name) return;
    gc.count({ path: name, title: (el.textContent || "").trim().slice(0, 80), event: true });
  });
})();
