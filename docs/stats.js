// Site statistics, with no cookies and nothing personal kept.
// GoatCounter counts the visits; PostHog (EU, cookieless mode) adds paths, funnels and
// clicks. This file loads PostHog and sends the clicks that matter to both as events:
// copying the install command, picking the Windows tab, changing language and every
// link that leaves the site.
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
    // Take the mark out of the address, so reloading does not show the message again.
    if (location.hash === "#no-stats" || location.hash === "#stats") {
      history.replaceState(null, "", location.pathname + location.search);
    }
  } catch (e) {}

  var skip = false;
  try { skip = localStorage.getItem("skipgc") === "t"; } catch (e) {}

  if (!skip) {
    // PostHog's own loader snippet, as its documentation gives it.
    !function(t,e){var o,n,p,r;e.__SV||(window.posthog=e,e._i=[],e.init=function(i,s,a){function g(t,e){var o=e.split(".");2==o.length&&(t=t[o[0]],e=o[1]),t[e]=function(){t.push([e].concat(Array.prototype.slice.call(arguments,0)))}}(p=t.createElement("script")).type="text/javascript",p.crossOrigin="anonymous",p.async=!0,p.src=s.api_host.replace(".i.posthog.com","-assets.i.posthog.com")+"/static/array.js",(r=t.getElementsByTagName("script")[0]).parentNode.insertBefore(p,r);var u=e;for(void 0!==a?u=e[a]=[]:a="posthog",u.people=u.people||[],Object.defineProperty(u,"toString",{configurable:!0,enumerable:!0,writable:!0,value:function(t){var e="posthog";return"posthog"!==a&&(e+="."+a),t||(e+=" (stub)"),e}}),Object.defineProperty(u.people,"toString",{configurable:!0,enumerable:!0,writable:!0,value:function(){return u.toString(1)+".people (stub)"}}),o="init capture register register_once register_for_session unregister unregister_for_session getFeatureFlag getFeatureFlagResult isFeatureEnabled reloadFeatureFlags updateEarlyAccessFeatureEnrollment getEarlyAccessFeatures on onFeatureFlags onSessionId getSurveys getActiveMatchingSurveys renderSurvey canRenderSurvey getNextSurveyStep identify setPersonProperties group resetGroups setPersonPropertiesForFlags resetPersonPropertiesForFlags setGroupPropertiesForFlags resetGroupPropertiesForFlags reset get_distinct_id getGroups get_session_id get_session_replay_url alias set_config startSessionRecording stopSessionRecording sessionRecordingStarted captureException loadToolbar get_property getSessionProperty createPersonProfile opt_in_capturing opt_out_capturing has_opted_in_capturing has_opted_out_capturing clear_opt_in_out_capturing debug".split(" "),n=0;n<o.length;n++)g(u,o[n]);e._i.push([i,s,a])},e.__SV=1)}(document,window.posthog||[]);
    window.posthog.init("phc_mhFC2VahU8JCcJd9pCLHXwmmszG9zFyNLC2gBWvyRzip", {
      api_host: "https://eu.i.posthog.com",
      defaults: "2026-08-30",
      cookieless_mode: "always",
      disable_session_recording: true,
      disable_surveys: true
    });
  }

  var COPIES = { c1: "install-copy-unix", c1w: "install-copy-windows" };

  function eventFor(el) {
    if (el.matches("button.copy")) return COPIES[el.dataset.copy] || "copy-" + el.dataset.copy;
    if (el.matches("button[data-os]")) return "install-tab-" + (el.dataset.os === "win" ? "windows" : "unix");
    if (el.dataset.lang) return "lang-" + el.dataset.lang;
    if (el.host && el.host !== location.host) return "out-" + el.host + el.pathname.replace(/\/$/, "");
    return null;
  }

  document.addEventListener("click", function (e) {
    if (skip || !e.target.closest) return;
    var el = e.target.closest("a[href], button.copy, button[data-os]");
    if (!el) return;
    var name = eventFor(el);
    if (!name) return;
    var label = (el.textContent || "").trim().slice(0, 80);
    var gc = window.goatcounter;
    if (gc && gc.count) gc.count({ path: name, title: label, event: true });
    if (window.posthog && window.posthog.capture) window.posthog.capture(name, { label: label });
  });
})();
