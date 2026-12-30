"use strict";
// Der Editor hat eine eigene Seite: Die Live-Ansicht würde beim Neuzeichnen Eingaben überschreiben.

const arten = {
  auswahl: "Vier Antworten", "wahr-falsch": "Wahr oder falsch", schaetzen: "Schätzfrage",
  bild: "Bilderrätsel", text: "Antwort eintippen",
};
const adresse = new URLSearchParams(location.search);
let quiz = { datei: adresse.get("datei") || "", stand: "", titel: "", fach: adresse.get("fach") || "", klasse: adresse.get("klasse") || "", zeit: 0, ohneTempo: false, notizen: [], fragen: [] };
let naechsteId = 1;
let geaendert = false;
let laeuft = 0;     // laufende Bild-Uploads
let sicher = "";    // Knopf, der auf die Bestätigung wartet
let fehlerFrage = null;

const liste = el("div", {});
const status = el("p", { role: "status" });
const titel = el("input", { type: "text", id: "titel", maxlength: 100, oninput: () => { quiz.titel = titel.value; merken(); } });
const speicherknopf = el("button", { type: "button", class: "haupt", onclick: speichern }, "Speichern");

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

// Alle Felder bleiben erhalten, auch wenn die Frageart zwischendurch wechselt.
function neueFrage(art) {
  return { id: naechsteId++, art, weise: "auswahl", text: "", bild: "", antworten: ["", "", "", ""], richtig: [],
    wahr: null, zahl: "", genau: false, toleranz: "", einheit: "", loesungen: "", zeit: 0, notizen: [] };
}

function vomServer(e) {
  const f = neueFrage(e.typ);
  Object.assign(f, { text: e.text, bild: e.bild, zahl: e.zahl, toleranz: e.toleranz, genau: e.toleranz !== "", einheit: e.einheit, zeit: e.zeit, notizen: e.notizen || [] });
  f.loesungen = (e.loesungen || []).join("\n");
  if (e.typ === "auswahl") { f.antworten = e.antworten.concat(f.antworten).slice(0, Math.max(4, e.antworten.length)); f.richtig = e.richtig; }
  if (e.typ === "wahr-falsch") f.wahr = e.richtig[0] === 0;
  if (e.bild && (e.typ === "auswahl" || e.typ === "text")) { f.art = "bild"; f.weise = e.typ; }
  return f;
}

const typ = (f) => (f.art === "bild" ? f.weise : f.art);

function zumServer(f) {
  const t = typ(f);
  return { typ: t, text: f.text, bild: f.bild, zeit: f.zeit, notizen: f.notizen, einheit: f.einheit, zahl: f.zahl,
    toleranz: f.genau ? f.toleranz.trim() || "0" : "",
    antworten: t === "auswahl" ? f.antworten : [],
    richtig: t === "auswahl" ? f.richtig : f.wahr === null ? [] : [f.wahr ? 0 : 1],
    loesungen: f.loesungen.split("\n") };
}

// ---------- Zeichnen ----------

function zeichnen(fokus) {
  liste.replaceChildren(...quiz.fragen.map(karte));
  if (fokus) (document.getElementById(fokus) || titel).focus();
}

function karte(f, nr) {
  const id = "f" + f.id;
  const textfeld = el("textarea", { id: id + "text", rows: 2, maxlength: 500, oninput: () => { f.text = textfeld.value; merken(); } });
  textfeld.value = f.text;
  const auswahl = el("select", { id: id + "art", "aria-label": "Art der Frage " + (nr + 1), onchange: () => { f.art = auswahl.value; merken(); zeichnen(id + "art"); } },
    Object.entries(arten).map(([wert, name]) => el("option", { value: wert, selected: f.art === wert }, name)));
  const schieben = (um, wort, zeichen) => el("button", {
    type: "button", class: "klein", id: id + wort, "aria-label": "Frage " + (nr + 1) + " nach " + wort, disabled: !quiz.fragen[nr + um],
    onclick: () => {
      quiz.fragen.splice(nr, 1); quiz.fragen.splice(nr + um, 0, f);
      merken(); zeichnen(id + (quiz.fragen[nr + 2 * um] ? wort : "text"));
    },
  }, zeichen);
  const weg = sicher === id;
  return el("section", { class: "karte" + (fehlerFrage === f ? " falsch" : ""), id, "aria-label": "Frage " + (nr + 1) },
    el("div", { class: "frage-kopf" }, el("h2", {}, "Frage " + (nr + 1)), auswahl,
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
    el("label", { class: "feld", for: id + "text" }, "Frage"), textfeld,
    bildfeld(f, id),
    f.art === "bild" && el("fieldset", {}, el("legend", {}, "Wie antwortet die Klasse?"),
      radio(id + "weise", "wählt eine Antwort aus", f.weise === "auswahl", () => { f.weise = "auswahl"; merken(); zeichnen(id + "weise0"); }, 0),
      radio(id + "weise", "tippt die Antwort ein", f.weise === "text", () => { f.weise = "text"; merken(); zeichnen(id + "weise1"); }, 1)),
    { auswahl: antwortfelder, "wahr-falsch": wahrFalsch, schaetzen: schaetzfelder, text: loesungsfeld }[typ(f)](f, id),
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

function radio(gruppe, text, an, beiWahl, nr) {
  return el("label", { class: "wahl" }, el("input", { type: "radio", name: gruppe, id: gruppe + nr, checked: an, onchange: beiWahl }), text);
}

function eingabe(f, feld, id, mehr) {
  const e = el("input", { type: "text", id, autocomplete: "off", ...mehr, oninput: () => { f[feld] = e.value; merken(); } });
  e.value = f[feld];
  return e;
}

function antwortfelder(f, id) {
  return el("fieldset", {}, el("legend", {}, "Antworten"),
    el("p", { class: "leise" }, "Haken vor jede richtige Antwort setzen. Leere Felder fallen weg."),
    f.antworten.map((text, i) => {
      const haken = el("input", { type: "checkbox", checked: f.richtig.includes(i), "aria-label": "Antwort " + buchstabe(i) + " ist richtig",
        onchange: () => { f.richtig = f.richtig.filter((x) => x !== i).concat(haken.checked ? i : []); merken(); } });
      const feld = el("input", { type: "text", maxlength: 200, autocomplete: "off", "aria-label": "Antwort " + buchstabe(i), oninput: () => { f.antworten[i] = feld.value; merken(); } });
      feld.value = text;
      return el("div", { class: "antwortzeile farbe" + i }, haken, el("span", { class: "marke" }, buchstabe(i)), feld);
    }));
}

function wahrFalsch(f, id) {
  return el("fieldset", {}, el("legend", {}, "Die Aussage ist"),
    radio(id + "wf", "wahr", f.wahr === true, () => { f.wahr = true; merken(); }, 0),
    radio(id + "wf", "falsch", f.wahr === false, () => { f.wahr = false; merken(); }, 1));
}

function schaetzfelder(f, id) {
  return el("div", {},
    el("div", { class: "zahlen" },
      el("div", {}, el("label", { class: "feld", for: id + "zahl" }, "Richtige Zahl"), eingabe(f, "zahl", id + "zahl", { inputmode: "decimal", maxlength: 20 })),
      el("div", {}, el("label", { class: "feld", for: id + "einheit" }, "Einheit (freiwillig)"), eingabe(f, "einheit", id + "einheit", { placeholder: "z. B. km", maxlength: 20 }))),
    el("fieldset", {}, el("legend", {}, "Wer bekommt Punkte?"),
      radio(id + "genau", "Die drei nächsten Schätzungen (10, 6 und 3 Punkte)", !f.genau, () => { f.genau = false; merken(); zeichnen(id + "genau0"); }, 0),
      radio(id + "genau", "Alle, die höchstens so weit daneben liegen (10 Punkte):", f.genau, () => { f.genau = true; merken(); zeichnen(id + "toleranz"); }, 1),
      f.genau && eingabe(f, "toleranz", id + "toleranz", { inputmode: "decimal", maxlength: 20, placeholder: "z. B. 10", "aria-label": "Erlaubte Abweichung" })));
}

function loesungsfeld(f, id) {
  const feld = el("textarea", { id: id + "loesung", rows: 2, oninput: () => { f.loesungen = feld.value; merken(); } });
  feld.value = f.loesungen;
  return el("div", {}, el("label", { class: "feld", for: id + "loesung" }, "Richtige Antwort"), feld,
    el("p", { class: "leise" }, "Andere Schreibweisen, die auch gelten, je in eine eigene Zeile. Groß- und Kleinschreibung ist egal."));
}

// ---------- Bilder ----------

function bildfeld(f, id) {
  const wahl = el("input", { type: "file", accept: "image/*", id: id + "datei", class: "nur-vorlesen", onchange: () => wahl.files[0] && hochladen(f, id, wahl.files[0]) });
  return el("div", {}, el("p", { class: "feldname" }, f.art === "bild" ? "Bild" : "Bild (freiwillig)"),
    f.bild && el("img", { class: "bild", src: "/api/lehrkraft/bild?name=" + encodeURIComponent(f.bild), alt: "Gewähltes Bild" }),
    el("div", { class: "bildknoepfe" }, wahl,
      el("label", { class: "knopf klein", for: id + "datei" }, f.laedt ? "Lädt …" : f.bild ? "Anderes Bild" : "Bild auswählen"),
      f.bild && el("button", { type: "button", class: "klein", onclick: () => { f.bild = ""; merken(); zeichnen(id + "datei"); } }, "Bild entfernen")));
}

async function hochladen(f, id, datei) {
  laeuft++; f.laedt = true; speicherknopf.disabled = true;
  zeichnen(id + "datei");
  try {
    const antwort = await fetch("/api/lehrkraft/bild", { method: "POST", headers: { "Content-Type": "image/jpeg" }, body: await verkleinern(datei) })
      .catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm."); });
    const inhalt = await antwort.json().catch(() => ({}));
    if (antwort.status === 401) throw neuAnmelden();
    if (!antwort.ok) throw new Error(inhalt.fehler || "Das Bild ließ sich nicht hochladen.");
    f.bild = inhalt.bild;
    if (fehlerFrage === f) fehlerFrage = null;
    merken();
  } catch (e) { melden(e.knoten || e.message, true); }
  f.laedt = false; laeuft--; speicherknopf.disabled = laeuft > 0;
  zeichnen(id + "datei");
}

// Fotos vom iPad sind riesig. Beim Verkleinern fallen auch Aufnahmeort und Kameradaten weg.
async function verkleinern(datei) {
  const adresse = URL.createObjectURL(datei);
  try {
    const bild = new Image();
    await new Promise((gut, schlecht) => {
      bild.onload = gut;
      bild.onerror = () => schlecht(new Error("Dieses Bild kann der Browser nicht öffnen. Speichere es am besten als JPG oder PNG."));
      bild.src = adresse;
    });
    const breite = bild.naturalWidth || 1200, hoehe = bild.naturalHeight || 1200;
    const faktor = Math.min(1, 1600 / Math.max(breite, hoehe));
    const flaeche = el("canvas", {});
    flaeche.width = Math.max(1, Math.round(breite * faktor));
    flaeche.height = Math.max(1, Math.round(hoehe * faktor));
    const stift = flaeche.getContext("2d");
    stift.fillStyle = "#fff";
    stift.fillRect(0, 0, flaeche.width, flaeche.height);
    stift.drawImage(bild, 0, 0, flaeche.width, flaeche.height);
    const klein = await new Promise((fertig) => flaeche.toBlob(fertig, "image/jpeg", 0.88));
    if (!klein) throw new Error("Dieses Bild ließ sich nicht verkleinern.");
    return klein;
  } finally { URL.revokeObjectURL(adresse); }
}

// ---------- Laden, Speichern, Löschen ----------

function neuAnmelden() {
  const f = new Error("Bitte neu anmelden.");
  f.knoten = ["Du bist nicht mehr angemeldet. ", el("a", { href: "/lehrkraft", target: "_blank" }, "In einem neuen Tab anmelden"), ", dann hier noch einmal versuchen. Deine Eingaben bleiben stehen."];
  return f;
}

async function speichern() {
  const falsch = quiz.fragen.find((f) => f.art === "bild" && !f.bild);
  if (falsch) return frageFehler(falsch, "Hier fehlt das Bild");
  speicherknopf.disabled = true;
  geaendert = false; // Was ab jetzt getippt wird, zählt wieder als Änderung
  const abgeschickt = quiz.fragen.slice();
  try {
    const antwort = await fetch("/api/lehrkraft/speichern", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ datei: quiz.datei, stand: quiz.stand, titel: quiz.titel, fach: quiz.fach, klasse: quiz.klasse, zeit: quiz.zeit, ohneTempo: quiz.ohneTempo, notizen: quiz.notizen, fragen: abgeschickt.map(zumServer) }),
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
    el("h1", {}, quiz.datei ? "Quiz bearbeiten" : "Neues Quiz"),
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
    }, "＋ " + name))),
    el("div", { class: "speicherleiste" }, speicherknopf, status));
  loeschknopf();
  zeichnen();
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
  aufbauen();
  if (!quiz.datei) titel.focus();
})();
