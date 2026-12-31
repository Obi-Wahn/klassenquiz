"use strict";
// Einträge einer Liste an eine andere Stelle ziehen: mit der Maus am ganzen Eintrag, mit Finger oder Stift am Griff.
// Beim Ziehen verschiebt sich nur die Anzeige. Erst beim Loslassen meldet umziehen(von, nach) den neuen Platz.

const griff = () => el("span", { class: "griff", "aria-hidden": "true", title: "Zum Verschieben ziehen" }, "⠿");

function sortierbar(liste, umziehen) {
  liste.addEventListener("pointerdown", (e) => {
    const zeile = e.target.closest("li");
    const amGriff = e.target.closest(".griff");
    if (!zeile || e.button || !e.isPrimary || (e.pointerType !== "mouse" && !amGriff)) return;
    if (amGriff) e.preventDefault(); // sonst markiert die Maus Text
    ziehen(liste, zeile, e, umziehen);
  });
}

function ziehen(liste, zeile, start, umziehen) {
  const zeilen = [...liste.children], von = zeilen.indexOf(zeile);
  const roller = [liste, liste.parentElement].find((k) => k.scrollHeight > k.clientHeight + 1 && getComputedStyle(k).overflowY === "auto");
  const gerollt = roller ? roller.scrollTop : 0, seite = scrollY;
  const oben = zeilen.map((z) => z.getBoundingClientRect().top), hoehe = zeilen.map((z) => z.offsetHeight);
  let y = start.clientY, nach = von, laeuftSchon = false, bild = 0;

  function zeichneZug() {
    if (roller) { // am Rand rollt die Liste mit
      const r = roller.getBoundingClientRect(), rand = 44;
      const unten = Math.min(r.bottom, innerHeight);
      if (y < r.top + rand) roller.scrollTop -= Math.ceil((r.top + rand - y) / 5);
      if (y > unten - rand) roller.scrollTop += Math.ceil((y - unten + rand) / 5);
    }
    const weg = y - start.clientY + (roller ? roller.scrollTop - gerollt : 0) + scrollY - seite;
    const mitte = oben[von] + weg + hoehe[von] / 2;
    nach = von;
    while (nach > 0 && mitte < oben[nach - 1] + hoehe[nach - 1] / 2) nach--;
    while (nach < zeilen.length - 1 && mitte > oben[nach + 1] + hoehe[nach + 1] / 2) nach++;
    zeilen.forEach((z, i) => {
      const ruecken = i === von ? weg : i > von && i <= nach ? -hoehe[von] : i < von && i >= nach ? hoehe[von] : 0;
      z.style.transform = ruecken ? "translateY(" + ruecken + "px)" : "";
    });
    bild = requestAnimationFrame(zeichneZug);
  }
  function bewegt(e) {
    if (e.pointerId !== start.pointerId) return;
    y = e.clientY;
    if (laeuftSchon || Math.abs(y - start.clientY) < 6) return; // ein Klick mit etwas Zittern bleibt ein Klick
    laeuftSchon = true;
    liste.classList.add("sortiert");
    zeile.classList.add("gezogen");
    zeichneZug();
  }
  function fertig(e) {
    if (e.type === "keydown" ? e.key !== "Escape" : e.pointerId !== start.pointerId) return;
    for (const art of ["pointermove", "pointerup", "pointercancel", "keydown"]) removeEventListener(art, art === "pointermove" ? bewegt : fertig);
    cancelAnimationFrame(bild);
    if (!laeuftSchon) return;
    liste.classList.remove("sortiert");
    zeile.classList.remove("gezogen");
    zeilen.forEach((z) => { z.style.transform = ""; });
    // Das Loslassen löst noch einen Klick aus, der soll die Frage nicht öffnen
    const schlucken = (k) => { k.stopPropagation(); k.preventDefault(); };
    addEventListener("click", schlucken, { capture: true, once: true });
    const vorbei = () => setTimeout(() => removeEventListener("click", schlucken, { capture: true }), 0);
    if (e.type === "keydown") addEventListener("pointerup", vorbei, { once: true }); else vorbei(); // nach Escape ist die Maus noch unten
    if (e.type === "pointerup" && nach !== von && zeile.isConnected) umziehen(von, nach);
  }
  addEventListener("pointermove", bewegt);
  for (const art of ["pointerup", "pointercancel", "keydown"]) addEventListener(art, fertig);
}
