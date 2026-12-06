// Brings saved progress over from the old address (mikroi-mathimatikoi.web.app).
//
// Saves live in localStorage, which belongs to one web address. When the
// game moved to sxoliki-tsanta.web.app, the old address became a small page
// (redirect/public/index.html) that packs its localStorage into the URL
// fragment and sends the child here:
//
//   https://sxoliki-tsanta.web.app/#handoff=<base64url of {"v":1,"items":{key: value}}>
//
// The fragment never reaches a server. This script runs before the game
// loads, takes the saves in, and removes the fragment from the address bar.
//
// The old page sends its saves on every visit (it can't know whether an
// earlier hand-off worked). For each save this side keeps the progress
// score of the last hand-off it saw, and takes a save in only when it has
// more progress than both that last hand-off and the save already here.
// So: an old bookmark can't undo a reset or newer play here, and nothing
// earned on the old address is lost. An overwritten save is kept under
// "<key>_before_handoff".
(function () {
  "use strict";

  var match = /[#&]handoff=([A-Za-z0-9_-]*)/.exec(location.hash);
  if (!match) return;
  // Clean the address bar first, so a reload or a shared link never repeats it.
  history.replaceState(null, "", location.pathname + location.search);

  function decode(b64url) {
    var b64 = b64url.replace(/-/g, "+").replace(/_/g, "/");
    while (b64.length % 4) b64 += "=";
    var bin = atob(b64);
    var bytes = new Uint8Array(bin.length);
    for (var i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    return JSON.parse(new TextDecoder().decode(bytes));
  }

  function sum(obj, f) {
    var n = 0;
    if (obj && typeof obj === "object") {
      for (var k in obj) n += f(obj[k]) || 0;
    }
    return n;
  }

  // progress turns a save into a number that only grows with play. Each
  // part is a counter the game never lowers (see game/storage.go,
  // game/stats.go and glossagame/save.go). Unknown keys score 0.
  function progress(key, raw) {
    if (raw === null || raw === undefined) return -1;
    try {
      var s = JSON.parse(raw);
      if (key === "mikroi_mathimatikoi_save") {
        return (s.diamonds || 0) + (s.total_stars || 0) +
          sum(s.facts, function (f) { return f && f.seen; });
      }
      if (key === "glossa_save") {
        return (s.tickets || 0) +
          sum(s.letters, function (c) { return c && (c[0] || 0) + (c[1] || 0); });
      }
    } catch (e) {
      return 0;
    }
    return 0;
  }

  try {
    var data = decode(match[1]);
    if (!data || data.v !== 1 || !data.items) return;
    for (var key in data.items) {
      if (typeof data.items[key] !== "string" || /_before_handoff$|^handoff_seen:/.test(key)) continue;
      var incoming = data.items[key];
      var seenKey = "handoff_seen:" + key;
      var seen = localStorage.getItem(seenKey);
      var lastSeen = seen === null ? -1 : Number(seen);
      var here = localStorage.getItem(key);
      var score = progress(key, incoming);

      if (score > lastSeen && score > progress(key, here)) {
        if (here !== null && here !== incoming) {
          localStorage.setItem(key + "_before_handoff", here);
        }
        localStorage.setItem(key, incoming);
        console.info("handoff: took in", key, "(progress " + score + ")");
      }
      localStorage.setItem(seenKey, String(Math.max(score, lastSeen)));
    }
  } catch (e) {
    console.warn("handoff: could not read saves from the old address", e);
  }
})();
