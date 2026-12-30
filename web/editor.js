"use strict";
// Der Editor hat eine eigene Seite: Die Live-Ansicht würde beim Neuzeichnen Eingaben überschreiben.

const adresse = new URLSearchParams(location.search);
let quiz = { datei: adresse.get("datei") || "", stand: "", titel: "", fach: adresse.get("fach") || "", klasse: adresse.get("klasse") || "", zeit: 0, ohneTempo: false, notizen: [], fragen: [] };
let geaendert = false;
let sicher = "";    // Knopf, der auf die Bestätigung wartet

const liste = el("div", {});
const status = el("p", { role: "status" });
const titel = el("input", { type: "text", id: "titel", maxlength: 100, oninput: () => { quiz.titel = titel.value; merken(); } });
const speicherknopf = el("button", { type: "button", class: "haupt", onclick: speichern }, "Speichern");

const uploads = () => { speicherknopf.disabled = laeuft > 0; };

window.addEventListener("beforeunload", (e) => { if (geaendert) e.preventDefault(); });

function merken() {
  geaendert = true;
  if (sicher) { sicher = ""; zeichnen(); }
  melden("Noch nicht gespeichert.");
}

function melden(text, istFehler) {
  status.className = istFehler ? "fehler" : "leise";
  status.replaceChildren(...[].concat(text));
}

// ---------- Zeichnen ----------

function zeichnen(fokus) {
  liste.replaceChildren(...quiz.fragen.map(karte));
  if (fokus) (document.getElementById(fokus) || titel).focus();
}

function karte(f, nr) {
  const id = "f" + f.id;
  const schieben = (um, wort, zeichen) => el("button", {
    type: "button", class: "klein", id: id + wort, "aria-label": "Frage " + (nr + 1) + " nach " + wort, disabled: !quiz.fragen[nr + um],
    onclick: () => {
      quiz.fragen.splice(nr, 1); quiz.fragen.splice(nr + um, 0, f);
      merken(); zeichnen(id + (quiz.fragen[nr + 2 * um] ? wort : "text"));
    },
  }, zeichen);
  const weg = sicher === id;
  return el("section", { class: "karte" + (fehlerFrage === f ? " falsch" : ""), id, "aria-label": "Frage " + (nr + 1) },
    el("div", { class: "frage-kopf" }, el("h2", {}, "Frage " + (nr + 1)), artwahl(f, id, "Art der Frage " + (nr + 1)),
      schieben(-1, "oben", "↑"), schieben(1, "unten", "↓"),
      el("button", {
        type: "button", class: "klein", id: id + "weg", "aria-label": weg ? null : "Frage " + (nr + 1) + " löschen", onclick: () => {
          if (!weg) { sicher = id; return zeichnen(id + "weg"); }
          sicher = ""; quiz.fragen.splice(nr, 1); merken();
          const danach = quiz.fragen[nr] || quiz.fragen[nr - 1];
          zeichnen(danach ? "f" + danach.id + "text" : "titel");
        },
      }, weg ? "Wirklich löschen?" : "Löschen")),
    fehlerFrage === f && el("p", { class: "fehler", role: "alert" }, f.fehler),
    fragenfelder(f, id),
    el("div", { class: "zeitfeld" }, el("label", { for: id + "zeit" }, "Zeitlimit"),
      zeitwahl(id + "zeit", f.zeit, [[0, quiz.zeit ? "wie im ganzen Quiz (" + quiz.zeit + " Sekunden)" : "wie im ganzen Quiz (ohne)"], [-1, "ohne"]], (n) => { f.zeit = n; merken(); })));
}

// Auswahl für ein Zeitlimit. Von Hand eingetragene Zeiten bleiben wählbar.
function zeitwahl(id, wert, besondere, beiWahl) {
  const zeiten = [10, 15, 20, 30, 45, 60, 90, 120, 180, 300];
  if (wert > 0 && !zeiten.includes(wert)) zeiten.push(wert);
  const feld = el("select", { id, onchange: () => beiWahl(Number(feld.value)) },
    besondere.concat(zeiten.sort((a, b) => a - b).map((n) => [n, n + " Sekunden"]))
      .map(([n, text]) => el("option", { value: n, selected: n === wert }, text)));
  return feld;
}

function spielregeln() {
  const tempo = el("input", { type: "checkbox", checked: !quiz.ohneTempo, onchange: () => { quiz.ohneTempo = !tempo.checked; merken(); } });
  return el("section", { class: "karte" },
    el("div", { class: "zeitfeld" }, el("label", { for: "zeit" }, "Zeitlimit für alle Fragen"),
      zeitwahl("zeit", quiz.zeit, [[0, "ohne"]], (n) => { quiz.zeit = n; merken(); zeichnen("zeit"); })),
    el("p", { class: "leise" }, "Ist die Zeit um, löst das Quiz von selbst auf. Bei jeder Frage lässt sich etwas anderes einstellen."),
    el("label", { class: "wahl" }, tempo, "Schnelle richtige Antworten bekommen bis zu 5 Punkte extra"));
}

// ---------- Aus dem Fragenpool ----------

const poolbereich = el("div", {});

async function poolOeffnen() {
  let pool;
  try {
    const inhalt = await holen("/api/lehrkraft/fragen");
    pool = inhalt.pool;
    if (!pool.length) throw new Error(inhalt.fehler || "Der Fragenpool ist noch leer. Er füllt sich mit den Fragen, die du unter „Fragen der Klasse“ aufnimmst.");
  } catch (e) { return poolbereich.replaceChildren(el("p", { class: "fehler", role: "alert" }, e.knoten || e.message)); }
  const gewaehlt = new Set();
  const zu = () => { poolbereich.replaceChildren(); document.getElementById("ausPool").focus(); };
  const dazu = el("button", { type: "button", class: "haupt", disabled: true, onclick: () => {
    const neue = pool.filter((p) => gewaehlt.has(p.id)).map((p) => vomServer(p.frage));
    quiz.fragen.push(...neue);
    zu(); merken(); zeichnen("f" + neue[0].id + "text");
  } }, "Übernehmen");
  poolbereich.replaceChildren(el("section", { class: "karte", "aria-label": "Fragenpool" },
    poolliste(pool, gewaehlt, () => {
      dazu.disabled = !gewaehlt.size;
      dazu.textContent = gewaehlt.size ? mehrzahl(gewaehlt.size, "Frage", "Fragen") + " übernehmen" : "Übernehmen";
    }),
    el("div", { class: "aktionen" }, dazu, el("button", { type: "button", onclick: zu }, "Abbrechen"))));
  poolbereich.scrollIntoView({ block: "nearest" });
}

// ---------- Laden, Speichern, Löschen ----------

async function speichern() {
  speicherknopf.disabled = true;
  geaendert = false; // Was ab jetzt getippt wird, zählt wieder als Änderung
  if (textmodus) {
    try {
      await textUebernehmen();
    } catch (e) {
      geaendert = true;
      speicherknopf.disabled = laeuft > 0;
      return melden(["Noch nicht gespeichert. "].concat(e.knoten || e.message), true);
    }
  }
  const falsch = quiz.fragen.find(dateiFehlt);
  if (falsch) {
    geaendert = true;
    speicherknopf.disabled = laeuft > 0;
    return frageFehler(falsch, dateiFehlt(falsch));
  }
  const abgeschickt = quiz.fragen.slice();
  try {
    const antwort = await fetch("/api/lehrkraft/speichern", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(fuerServer(abgeschickt)),
    }).catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm. Es ist noch nichts gespeichert."); });
    const inhalt = await antwort.json().catch(() => ({}));
    if (antwort.status === 401) throw neuAnmelden();
    if (!antwort.ok) {
      geaendert = true;
      if (inhalt.frage !== undefined) return frageFehler(abgeschickt[inhalt.frage], inhalt.fehler);
      throw new Error(inhalt.fehler || "Das Speichern hat nicht geklappt.");
    }
    quiz.datei = inhalt.datei; quiz.stand = inhalt.stand;
    history.replaceState(null, "", "/lehrkraft/editor?datei=" + encodeURIComponent(quiz.datei));
    if (fehlerFrage) { fehlerFrage = null; zeichnen(); }
    loeschknopf();
    melden(geaendert ? "Gespeichert, danach noch geändert." : "✓ Gespeichert");
  } catch (e) {
    geaendert = true;
    melden(e.knoten || e.message, true);
  } finally { speicherknopf.disabled = laeuft > 0; }
}

function frageFehler(f, text) {
  if (textmodus) return melden("Noch nicht gespeichert. Frage " + (quiz.fragen.indexOf(f) + 1) + ": " + text.replace(/[.!]?$/, "."), true);
  fehlerFrage = f;
  f.fehler = text.replace(/[.!]?$/, ".");
  zeichnen();
  melden("Noch nicht gespeichert: Frage " + (quiz.fragen.indexOf(f) + 1) + " ist nicht vollständig.", true);
  const k = document.getElementById("f" + f.id);
  if (k) k.scrollIntoView({ block: "start" });
}

const loeschen = el("div", {});
function loeschknopf(frage) {
  loeschen.replaceChildren(...(!quiz.datei ? [] : [el("button", {
    type: "button", class: "klein", onclick: async () => {
      if (!frage) { loeschknopf(true); return loeschen.firstChild.focus(); }
      try {
        await senden("/api/lehrkraft/loeschen", { datei: quiz.datei });
        geaendert = false;
        location.href = "/lehrkraft";
      } catch (e) { melden(e.message, true); }
    },
  }, frage ? "Wirklich das ganze Quiz löschen?" : "Quiz löschen")]));
}

// Vorschläge beim Tippen, damit nicht „Mathe“ und „Mathematik“ nebeneinander entstehen
let bekannt = {};
const vorschlaege = (id) => el("datalist", { id }, (bekannt[id] || []).map((w) => el("option", { value: w })));

function aufbauen() {
  titel.value = quiz.titel;
  zeigen(
    el("header", { class: "kopf" }, el("a", { href: "/lehrkraft", class: "knopf klein" }, "← Zur Quiz-Auswahl"), loeschen),
    el("div", { class: "frage-kopf" }, el("h1", {}, quiz.datei ? "Quiz bearbeiten" : "Neues Quiz"),
      el("button", { type: "button", id: "ansicht", onclick: textmodus ? zuDenFeldern : zumText }, textmodus ? "Ansicht mit Feldern" : "Als Text schreiben")),
    ...(textmodus ? textansicht() : felderansicht()),
    el("div", { class: "speicherleiste" }, speicherknopf, status));
  loeschknopf();
  if (!textmodus) zeichnen();
}

function felderansicht() {
  return [
    el("label", { for: "titel", class: "feld" }, "Titel"), titel,
    el("div", { class: "zahlen gleich" },
      el("div", {}, el("label", { for: "fach", class: "feld" }, "Fach (freiwillig)"), eingabe(quiz, "fach", "fach", { list: "faecher", maxlength: 40 })),
      el("div", {}, el("label", { for: "klasse", class: "feld" }, "Klasse (freiwillig)"), eingabe(quiz, "klasse", "klasse", { list: "klassen", maxlength: 60, placeholder: "z. B. 7 oder 7a, 7b" }))),
    vorschlaege("faecher"), vorschlaege("klassen"),
    spielregeln(),
    liste,
    el("h2", {}, "Frage hinzufügen"),
    el("div", { class: "aktionen" }, Object.entries(arten).map(([art, name]) => el("button", {
      type: "button", onclick: () => {
        const f = neueFrage(art);
        quiz.fragen.push(f); merken(); zeichnen("f" + f.id + "text");
        document.getElementById("f" + f.id).scrollIntoView({ block: "start" });
      },
    }, "＋ " + name)),
      el("button", { type: "button", id: "ausPool", onclick: poolOeffnen }, "＋ Aus dem Fragenpool")),
    poolbereich,
  ];
}

(async () => {
  bekannt = await fetch("/api/lehrkraft/faecher").then((a) => (a.ok ? a.json() : {})).catch(() => ({}));
  if (quiz.datei) {
    const antwort = await fetch("/api/lehrkraft/quiz?datei=" + encodeURIComponent(quiz.datei)).catch(() => null);
    const inhalt = antwort ? await antwort.json().catch(() => ({})) : {};
    if (!antwort || !antwort.ok) {
      return zeigen(el("h1", {}, "Das Quiz lässt sich nicht öffnen"),
        el("p", { class: "fehler" }, inhalt.fehler || "Keine Verbindung zum Quiz-Programm."),
        el("p", {}, el("a", { href: "/lehrkraft", class: "knopf" }, "← Zur Quiz-Auswahl")));
    }
    quiz = { ...inhalt, notizen: inhalt.notizen || [], fragen: inhalt.fragen.map(vomServer) };
  }
  // Vom Fragenpool her: neues Quiz mit den angekreuzten Fragen
  const ausPool = (adresse.get("pool") || "").split(",").filter(Boolean);
  let fehler = "";
  if (!quiz.datei && ausPool.length) {
    try {
      const { pool } = await holen("/api/lehrkraft/fragen");
      quiz.fragen = pool.filter((p) => ausPool.includes(p.id)).map((p) => vomServer(p.frage));
    } catch (e) { fehler = e.knoten || e.message; }
  }
  const importiert = adresse.get("import") && sessionStorage.getItem("importtext");
  sessionStorage.removeItem("importtext");
  if (importiert) {
    textOeffnen(importiert);
    merken();
    return;
  }
  aufbauen();
  if (quiz.fragen.length && !quiz.datei) merken();
  if (adresse.get("ansicht") === "text") return zumText();
  if (fehler) melden(fehler, true);
  if (!quiz.datei) titel.focus();
})();
