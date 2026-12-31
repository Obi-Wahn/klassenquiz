"use strict";
// Eingereichte Fragen prüfen und den Fragenpool verwalten. Wie der Editor ohne Live-Ansicht,
// damit neue Fragen beim Bearbeiten nichts überschreiben.
let stand = null;          // zuletzt vom Server
let karten = [];           // eingereichte Fragen, mit den Änderungen der Lehrkraft
let offen = null;          // Poolfrage, die gerade bearbeitet wird: { id, f }
const gewaehlt = new Set();
const wofuer = { fach: "", klasse: "", thema: "" }; // für das nächste Einreichen
let sicher = "";           // Knopf, der auf die Bestätigung wartet
let neue = 0;              // seit dem letzten Laden eingereicht

const oben = el("section", { class: "karte" });
const pruefliste = el("div", {});
const poolbereich = el("div", {});
const neueFragen = el("p", { role: "status" });
const status = el("p", { role: "status" });

const ungesichert = () => !!(offen && offen.f.geaendert) || karten.some((k) => k.f.geaendert);
window.addEventListener("beforeunload", (e) => { if (ungesichert()) e.preventDefault(); });

function melden(text, istFehler) {
  status.className = istFehler ? "fehler" : "leise";
  status.replaceChildren(...[].concat(text));
}
function merken() { melden(""); }
function uploads() { document.querySelectorAll(".sichern").forEach((k) => { k.disabled = laeuft > 0; }); }

// tun schickt eine Aktion ab. Ein Fehler zu einer Frage steht an ihrer Karte.
async function tun(pfad, daten, f) {
  if (f && dateiFehlt(f)) return kartenFehler(f, dateiFehlt(f));
  try {
    const antwort = await fetch("/api/lehrkraft/" + pfad, {
      method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(daten),
    }).catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm."); });
    const inhalt = await antwort.json().catch(() => ({}));
    if (antwort.status === 401) throw neuAnmelden();
    if (antwort.status === 422 && f) return kartenFehler(f, inhalt.fehler);
    if (!antwort.ok) throw new Error(inhalt.fehler || "Das hat nicht geklappt.");
    return true;
  } catch (e) { melden(e.knoten || e.message, true); return false; }
}

function kartenFehler(f, text) {
  fehlerFrage = f;
  f.fehler = text.replace(/[.!]?$/, ".");
  zeichnen("f" + f.id + "text");
  return false;
}

// laden behält Änderungen an Karten, die noch zu prüfen sind.
async function laden() {
  try { stand = await holen("/api/lehrkraft/fragen"); } catch (e) {
    if (!karten.length) zeigen(el("h1", {}, "Fragen der Klasse"), el("p", { class: "fehler" }, e.knoten || e.message));
    else melden(e.knoten || e.message, true);
    return false;
  }
  const alt = new Map(karten.map((k) => [k.id, k]));
  karten = stand.eingereicht.map((e) => alt.get(e.id) || { id: e.id, name: e.name, f: vomServer(e.frage) });
  const da = new Set(stand.pool.map((p) => p.id));
  gewaehlt.forEach((id) => { if (!da.has(id)) gewaehlt.delete(id); });
  neue = 0;
  return true;
}

async function neuLaden(fokus) { if (await laden()) zeichnen(fokus); }

// Nur nachsehen, nicht neu zeichnen: Vielleicht tippt die Lehrkraft gerade.
setInterval(async () => {
  if (document.hidden || !stand) return;
  const frisch = await holen("/api/lehrkraft/fragen").catch(() => null);
  if (!frisch) return;
  const bekannt = new Set(karten.map((k) => k.id));
  const n = frisch.eingereicht.filter((e) => !bekannt.has(e.id)).length;
  if (n !== neue) { neue = n; hinweis(); }
  if (stand.offen && frisch.adresse !== stand.adresse) { stand.adresse = frisch.adresse; oben.replaceChildren(...einreichen().filter(Boolean)); }
}, 8000);

function hinweis() {
  neueFragen.replaceChildren(...(neue ? [el("button", { type: "button", onclick: () => neuLaden() },
    mehrzahl(neue, "neue Frage", "neue Fragen") + " anzeigen")] : []));
}

// ---------- Zeichnen ----------

function zeichnen(fokus) {
  oben.replaceChildren(...einreichen().filter(Boolean));
  hinweis();
  pruefliste.replaceChildren(el("h2", {}, "Zu prüfen (" + karten.length + ")"),
    ...(karten.length ? karten.map(pruefkarte) : [el("p", { class: "leise" }, "Gerade wartet keine Frage.")]));
  poolZeichnen();
  uploads();
  const ziel = fokus && document.getElementById(fokus);
  if (ziel) ziel.focus();
}

function einreichen() {
  if (!stand.offen) {
    return [el("h2", {}, "Einreichen ist geschlossen"),
      el("p", {}, "Öffne es, damit deine Klasse eigene Fragen mit Antworten schicken kann."),
      zuordnungsfelder(wofuer, "neu"),
      el("p", { class: "leise" }, "Alles freiwillig. Die Klasse sieht es beim Einreichen, und du findest die Fragen damit im Pool wieder."),
      el("div", { class: "aktionen" }, el("button", { type: "button", class: "haupt", onclick: async () => {
        if (await tun("einreichen", { offen: true, ...wofuer })) neuLaden("schliessen");
      } }, "Einreichen öffnen"))];
  }
  return [el("h2", {}, "Einreichen ist offen" + (zuordnung(stand) ? ": " + zuordnung(stand) : "")),
    el("div", { class: "einreichcode" },
      stand.adresse && el("img", { class: "qr klein-qr", src: "/api/qr.svg?einreichen&code=" + stand.code, alt: "QR-Code zum Einreichen" }),
      el("div", {}, stand.adresse ? el("p", { class: "adresse" }, stand.adresse.replace(/^http:\/\//, "")) : keinNetz(),
        el("p", {}, "Code ", el("strong", { class: "code" }, stand.code)))),
    el("div", { class: "aktionen" },
      el("button", { type: "button", id: "schliessen", onclick: async () => {
        if (await tun("einreichen", { offen: false })) neuLaden("neufach");
      } }, "Einreichen schließen"),
      el("a", { href: "/beamer", target: "klassenquiz-beamer", class: "knopf" }, "Auf dem Beamer zeigen ↗"))];
}

// bestaetigen macht aus einem Knopf einen, der erst beim zweiten Klick handelt.
function bestaetigen(id, text, frage, aktion, name) {
  const an = sicher === id;
  return el("button", { type: "button", id, class: "klein", "aria-label": an || !name ? null : name, onclick: () => {
    if (!an) { sicher = id; return zeichnen(id); }
    sicher = ""; aktion();
  } }, an ? frage : text);
}

function karteUm(f, id, kopf, ...knoepfe) {
  const k = el("section", { class: "karte" + (fehlerFrage === f ? " falsch" : ""), "aria-label": f.text || "Frage" },
    el("div", { class: "frage-kopf" }, kopf, artwahl(f, id, "Art der Frage")),
    fehlerFrage === f && el("p", { class: "fehler", role: "alert" }, f.fehler),
    fragenfelder(f, id), zuordnungsfelder(f, id), el("div", { class: "aktionen" }, knoepfe));
  k.addEventListener("input", () => { f.geaendert = true; });
  return k;
}

function pruefkarte(k) {
  const id = "f" + k.f.id;
  const fertig = () => {
    const i = karten.indexOf(k);
    const danach = karten[i + 1] || karten[i - 1];
    neuLaden(danach && "f" + danach.f.id + "text");
  };
  return karteUm(k.f, id, el("h3", {}, k.name ? "Von " + k.name : "Ohne Namen"),
    el("button", { type: "button", class: "haupt sichern", onclick: async (e) => {
      e.target.disabled = true;
      if (await tun("aufnehmen", { id: k.id, frage: zumServer(k.f) }, k.f)) { melden("✓ In den Fragenpool aufgenommen."); fertig(); }
      else e.target.disabled = false;
    } }, "In den Fragenpool aufnehmen"),
    bestaetigen(id + "weg", "Ablehnen", "Wirklich ablehnen und löschen?", async () => {
      if (await tun("ablehnen", { id: k.id })) { melden("Frage abgelehnt und gelöscht."); fertig(); }
    }));
}

function poolZeichnen() {
  const neuesQuiz = el("a", { class: "knopf haupt" });
  const zaehlen = () => {
    neuesQuiz.hidden = !gewaehlt.size;
    // Haben alle dasselbe Fach oder dieselbe Klasse, bekommt sie auch das Quiz
    const gleich = (feld) => {
      const werte = new Set(stand.pool.filter((p) => gewaehlt.has(p.id)).map((p) => p.frage[feld]));
      return werte.size === 1 ? [...werte][0] : "";
    };
    neuesQuiz.href = "/lehrkraft/editor?" + new URLSearchParams({ pool: [...gewaehlt].join(","), fach: gleich("fach"), klasse: gleich("klasse") });
    neuesQuiz.textContent = "Neues Quiz mit " + mehrzahl(gewaehlt.size, "Frage", "Fragen") + " erstellen";
  };
  zaehlen();
  poolbereich.replaceChildren(...[el("h2", {}, "Fragenpool (" + stand.pool.length + ")"),
    stand.fehler && el("p", { class: "fehler", role: "alert" }, stand.fehler),
    !stand.pool.length && el("p", { class: "leise" }, "Hier sammeln sich die Fragen, die du aufnimmst."),
    stand.pool.length > 0 && el("p", { class: "leise" }, "Fragen ankreuzen und daraus ein Quiz machen. In ein vorhandenes Quiz kommen sie im Frageneditor über „Aus dem Fragenpool“."),
    stand.pool.length > 0 && poolliste(stand.pool, gewaehlt, zaehlen, poolknoepfe),
    el("div", { class: "aktionen" }, neuesQuiz)].filter(Boolean));
}

function poolknoepfe(p) {
  if (offen && offen.id === p.id) {
    const f = offen.f, id = "f" + f.id;
    return karteUm(f, id, el("h3", {}, "Frage bearbeiten"),
      el("button", { type: "button", class: "haupt sichern", onclick: async () => {
        if (await tun("pool-aendern", { id: p.id, frage: zumServer(f) }, f)) { offen = null; melden("✓ Gespeichert"); neuLaden(); }
      } }, "Speichern"),
      el("button", { type: "button", onclick: () => { offen = null; zeichnen("bearbeiten" + p.id); } }, "Abbrechen"));
  }
  return [
    el("button", { type: "button", class: "klein", id: "bearbeiten" + p.id, "aria-label": "Bearbeiten: " + p.frage.text, disabled: !!offen, onclick: () => {
      offen = { id: p.id, f: vomServer(p.frage) }; zeichnen("f" + offen.f.id + "text");
    } }, "Bearbeiten"),
    bestaetigen("weg" + p.id, "Löschen", "Wirklich löschen?", async () => {
      if (await tun("pool-loeschen", { id: p.id })) { melden("Frage gelöscht."); neuLaden(); }
    }, "Löschen: " + p.frage.text)];
}

(async () => {
  if (!(await laden())) return;
  zeigen(leiste("Fragen der Klasse", 0, kontoAnzeige(stand.konto)),
    el("h1", {}, "Fragen der Klasse"), oben, neueFragen, pruefliste, poolbereich,
    el("div", { class: "speicherleiste" }, status));
  zeichnen();
})();
