"use strict";
// Der Editor hat eine eigene Seite: Die Live-Ansicht würde beim Neuzeichnen Eingaben überschreiben.

const arten = {
  auswahl: "Vier Antworten", "wahr-falsch": "Wahr oder falsch", schaetzen: "Schätzfrage",
  bild: "Bilderrätsel", text: "Antwort eintippen", reihenfolge: "Reihenfolge", zuordnen: "Zuordnen",
  ton: "Hörfrage", puzzle: "Bild aufdecken",
};
let quiz = { datei: new URLSearchParams(location.search).get("datei") || "", stand: "", titel: "", notizen: [], fragen: [] };
let naechsteId = 1;
let geaendert = false;
let laeuft = 0;     // laufende Uploads und Aufnahmen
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
    wahr: null, zahl: "", genau: false, toleranz: "", einheit: "", loesungen: "", notizen: [],
    schritte: ["", "", "", ""], paare: [["", ""], ["", ""], ["", ""], ["", ""]], ton: "", tonGeraete: false, takt: "5", vonHand: false };
}

function vomServer(e) {
  const f = neueFrage(e.typ);
  Object.assign(f, { text: e.text, bild: e.bild, zahl: e.zahl, toleranz: e.toleranz, genau: e.toleranz !== "", einheit: e.einheit, notizen: e.notizen || [] });
  f.loesungen = (e.loesungen || []).join("\n");
  if (e.typ === "auswahl") { f.antworten = e.antworten.concat(f.antworten).slice(0, Math.max(4, e.antworten.length)); f.richtig = e.richtig; }
  if (e.typ === "wahr-falsch") f.wahr = e.richtig[0] === 0;
  if (e.typ === "reihenfolge") f.schritte = e.antworten.slice();
  if (e.typ === "zuordnen") f.paare = e.links.map((l, i) => [l, e.antworten[i]]);
  f.ton = e.ton; f.tonGeraete = e.tonGeraete;
  f.vonHand = e.aufdecken === "von Hand";
  if (e.aufdecken && !f.vonHand) f.takt = e.aufdecken;
  if (e.typ === "auswahl" || e.typ === "text") {
    f.weise = e.typ;
    f.art = e.aufdecken ? "puzzle" : e.ton ? "ton" : e.bild ? "bild" : e.typ;
  }
  return f;
}

const mitWeise = (f) => ["bild", "ton", "puzzle"].includes(f.art);
const mussBild = (f) => f.art === "bild" || f.art === "puzzle";
const typ = (f) => (mitWeise(f) ? f.weise : f.art);

function zumServer(f) {
  const t = typ(f);
  return { typ: t, text: f.text, bild: f.bild, notizen: f.notizen, einheit: f.einheit, zahl: f.zahl,
    toleranz: f.genau ? f.toleranz.trim() || "0" : "",
    antworten: { auswahl: f.antworten, reihenfolge: f.schritte, zuordnen: f.paare.map((p) => p[1]) }[t] || [],
    links: t === "zuordnen" ? f.paare.map((p) => p[0]) : [],
    ton: f.ton, tonGeraete: f.tonGeraete, aufdecken: f.art !== "puzzle" ? "" : f.vonHand ? "von Hand" : f.takt.trim() || "?",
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
    f.art === "ton" && tonfeld(f, id),
    bildfeld(f, id),
    f.art === "puzzle" && aufdeckfeld(f, id),
    f.art !== "ton" && f.ton && tonfeld(f, id),
    mitWeise(f) && el("fieldset", {}, el("legend", {}, "Wie antwortet die Klasse?"),
      radio(id + "weise", "wählt eine Antwort aus", f.weise === "auswahl", () => { f.weise = "auswahl"; merken(); zeichnen(id + "weise0"); }, 0),
      radio(id + "weise", "tippt die Antwort ein", f.weise === "text", () => { f.weise = "text"; merken(); zeichnen(id + "weise1"); }, 1)),
    { auswahl: antwortfelder, "wahr-falsch": wahrFalsch, schaetzen: schaetzfelder, text: loesungsfeld, reihenfolge: schrittfelder, zuordnen: paarfelder }[typ(f)](f, id));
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
  return el("div", {}, el("p", { class: "feldname" }, mussBild(f) ? "Bild" : "Bild (freiwillig)"),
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

// ---------- Reihenfolge, Zuordnen, Aufdecken ----------

const maxZeilen = 6;

function zeilenfeld(id, wert, name, beiEingabe) {
  const feld = el("input", { type: "text", id, maxlength: 200, autocomplete: "off", "aria-label": name, oninput: () => { beiEingabe(feld.value); merken(); } });
  feld.value = wert;
  return feld;
}

const mehrZeilen = (liste, leer, id, text) => liste.length < maxZeilen && el("button", {
  type: "button", class: "klein", onclick: () => { liste.push(leer); merken(); zeichnen(id + (liste.length - 1)); } }, text);

function schrittfelder(f, id) {
  return el("fieldset", {}, el("legend", {}, "Richtige Reihenfolge"),
    el("p", { class: "leise" }, "Von oben nach unten richtig eintragen, die Klasse sieht es gemischt. Leere Felder fallen weg."),
    f.schritte.map((text, i) => el("div", { class: "antwortzeile farbe" + i }, el("span", { class: "marke" }, i + 1),
      zeilenfeld(id + "schritt" + i, text, "Platz " + (i + 1), (w) => { f.schritte[i] = w; }))),
    mehrZeilen(f.schritte, "", id + "schritt", "＋ Schritt"));
}

function paarfelder(f, id) {
  return el("fieldset", {}, el("legend", {}, "Was gehört zusammen?"),
    el("p", { class: "leise" }, "Die rechte Seite sieht die Klasse gemischt. Leere Zeilen fallen weg."),
    f.paare.map((paar, i) => el("div", { class: "antwortzeile" },
      zeilenfeld(id + "paar" + i, paar[0], "Paar " + (i + 1) + ", links", (w) => { paar[0] = w; }), el("span", { class: "pfeil" }, "→"),
      zeilenfeld(id + "partner" + i, paar[1], "Paar " + (i + 1) + ", rechts", (w) => { paar[1] = w; }))),
    mehrZeilen(f.paare, ["", ""], id + "paar", "＋ Paar"));
}

function aufdeckfeld(f, id) {
  return el("fieldset", {}, el("legend", {}, "Wie wird das Bild aufgedeckt?"),
    el("p", { class: "leise" }, "Das Bild besteht aus 16 Teilen, eins ist gleich zu sehen. Anhalten und selbst aufdecken geht während der Frage immer."),
    radio(id + "hand", "von selbst, ein Teil alle so viele Sekunden:", !f.vonHand, () => { f.vonHand = false; merken(); zeichnen(id + "takt"); }, 0),
    !f.vonHand && el("div", { class: "kurz" }, eingabe(f, "takt", id + "takt", { inputmode: "numeric", maxlength: 3, "aria-label": "Sekunden je Teil" })),
    radio(id + "hand", "nur, wenn ich auf den Knopf drücke", f.vonHand, () => { f.vonHand = true; merken(); zeichnen(id + "hand1"); }, 1));
}

// ---------- Ton ----------

const maxTon = 20 << 20, maxAufnahme = 120; // Bytes, Sekunden
let aufnahme = null; // { frage, recorder }

function tonfeld(f, id) {
  const wahl = el("input", { type: "file", accept: "audio/*,.mp3,.m4a,.aac,.wav,.ogg", id: id + "tondatei", class: "nur-vorlesen", onchange: () => wahl.files[0] && tonHochladen(f, id, wahl.files[0]) });
  const nimmtAuf = aufnahme && aufnahme.frage === f;
  // Das Mikrofon gibt der Browser nur über https oder am Rechner selbst (localhost) frei
  const kannAufnehmen = navigator.mediaDevices && window.MediaRecorder;
  return el("div", {}, el("p", { class: "feldname" }, "Ton"),
    f.ton && el("div", {}, tonKnopf("/api/lehrkraft/ton?name=" + encodeURIComponent(f.ton))),
    el("div", { class: "bildknoepfe" }, wahl,
      el("label", { class: "knopf klein", for: id + "tondatei" }, f.tonLaedt ? "Lädt …" : f.ton ? "Andere Datei" : "Tondatei auswählen"),
      kannAufnehmen && (nimmtAuf || !aufnahme) && el("button", { type: "button", id: id + "aufnahme", class: "klein" + (nimmtAuf ? " nimmt-auf" : ""), onclick: () => (nimmtAuf ? aufnahme.recorder.stop() : aufnehmen(f, id)) },
        nimmtAuf ? "■ Aufnahme beenden" : "● Aufnehmen"),
      f.ton && el("button", { type: "button", class: "klein", onclick: () => { f.ton = ""; merken(); zeichnen(id + "tondatei"); } }, "Ton entfernen")),
    !kannAufnehmen && el("p", { class: "leise" }, "Selbst aufnehmen geht nur an dem Rechner, auf dem das Quiz läuft. Hier geht eine fertige Datei, zum Beispiel aus den Sprachmemos."),
    el("fieldset", {}, el("legend", {}, "Wo ist der Ton zu hören?"),
      radio(id + "wo", "nur vorne: Beamer und Seite der Lehrkraft", !f.tonGeraete, () => { f.tonGeraete = false; merken(); }, 0),
      radio(id + "wo", "auch auf den Schülergeräten, am besten mit Kopfhörern", f.tonGeraete, () => { f.tonGeraete = true; merken(); }, 1)));
}

async function aufnehmen(f, id) {
  let strom;
  try {
    strom = await navigator.mediaDevices.getUserMedia({ audio: true });
  } catch (e) { return melden("Das Mikrofon ist nicht freigegeben oder nicht angeschlossen.", true); }
  if (aufnahme) return strom.getTracks().forEach((t) => t.stop()); // doppelt geklickt
  const stuecke = [], recorder = new MediaRecorder(strom);
  const ende = setTimeout(() => recorder.stop(), maxAufnahme * 1000);
  recorder.ondataavailable = (e) => stuecke.push(e.data);
  recorder.onstop = async () => {
    clearTimeout(ende);
    strom.getTracks().forEach((t) => t.stop());
    aufnahme = null; laeuft--;
    await tonHochladen(f, id, new Blob(stuecke, { type: recorder.mimeType }), true);
  };
  aufnahme = { frage: f, recorder };
  laeuft++; speicherknopf.disabled = true;
  recorder.start();
  melden("Aufnahme läuft, höchstens " + maxAufnahme / 60 + " Minuten.");
  zeichnen(id + "aufnahme");
}

async function tonHochladen(f, id, datei, umwandeln) {
  laeuft++; f.tonLaedt = true; speicherknopf.disabled = true;
  zeichnen(id + "tondatei");
  const schicken = async (inhalt) => {
    const antwort = await fetch("/api/lehrkraft/ton", { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: inhalt })
      .catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm."); });
    if (antwort.status === 401) throw neuAnmelden();
    return { status: antwort.status, inhalt: await antwort.json().catch(() => ({})) };
  };
  try {
    let a = umwandeln || datei.size > maxTon ? null : await schicken(datei);
    if (!a || a.status === 422) a = await schicken(await zuWav(datei)); // was Safari nicht kann, z. B. OGG
    if (a.status !== 200) throw new Error(a.inhalt.fehler || "Der Ton ließ sich nicht hochladen.");
    f.ton = a.inhalt.ton;
    if (fehlerFrage === f) fehlerFrage = null;
    merken();
  } catch (e) { melden(e.knoten || e.message, true); }
  f.tonLaedt = false; laeuft--; speicherknopf.disabled = laeuft > 0;
  zeichnen(id + "tondatei");
}

// Wandelt in WAV (mono, 22 kHz) um. Das spielt jedes Gerät ab.
async function zuWav(datei) {
  const rate = 22050;
  let ton;
  const kontext = new (window.AudioContext || window.webkitAudioContext)();
  try {
    ton = await kontext.decodeAudioData(await datei.arrayBuffer());
  } catch (e) {
    throw new Error("Diesen Ton kann der Browser nicht öffnen. Speichere ihn am besten als MP3.");
  } finally { kontext.close(); }
  const laenge = Math.ceil(ton.duration * rate);
  if (laenge * 2 > maxTon - 44) throw new Error("Der Ton ist zu lang. Bitte vorher kürzen.");
  const rechner = new OfflineAudioContext(1, Math.max(1, laenge), rate);
  const quelle = rechner.createBufferSource();
  quelle.buffer = ton;
  quelle.connect(rechner.destination);
  quelle.start();
  const werte = (await rechner.startRendering()).getChannelData(0);
  const roh = new DataView(new ArrayBuffer(44 + werte.length * 2));
  const wort = (stelle, text) => [...text].forEach((z, i) => roh.setUint8(stelle + i, z.charCodeAt(0)));
  wort(0, "RIFF"); roh.setUint32(4, 36 + werte.length * 2, true); wort(8, "WAVEfmt ");
  roh.setUint32(16, 16, true); roh.setUint16(20, 1, true); roh.setUint16(22, 1, true);
  roh.setUint32(24, rate, true); roh.setUint32(28, rate * 2, true); roh.setUint16(32, 2, true); roh.setUint16(34, 16, true);
  wort(36, "data"); roh.setUint32(40, werte.length * 2, true);
  werte.forEach((w, i) => roh.setInt16(44 + i * 2, Math.max(-1, Math.min(1, w)) * 32767, true));
  return new Blob([roh]);
}

// ---------- Laden, Speichern, Löschen ----------

function neuAnmelden() {
  const f = new Error("Bitte neu anmelden.");
  f.knoten = ["Du bist nicht mehr angemeldet. ", el("a", { href: "/lehrkraft", target: "_blank" }, "In einem neuen Tab anmelden"), ", dann hier noch einmal versuchen. Deine Eingaben bleiben stehen."];
  return f;
}

async function speichern() {
  const falsch = quiz.fragen.find((f) => mussBild(f) && !f.bild || f.art === "ton" && !f.ton);
  if (falsch) return frageFehler(falsch, falsch.art === "ton" ? "Hier fehlt der Ton" : "Hier fehlt das Bild");
  speicherknopf.disabled = true;
  geaendert = false; // Was ab jetzt getippt wird, zählt wieder als Änderung
  const abgeschickt = quiz.fragen.slice();
  try {
    const antwort = await fetch("/api/lehrkraft/speichern", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ datei: quiz.datei, stand: quiz.stand, titel: quiz.titel, notizen: quiz.notizen, fragen: abgeschickt.map(zumServer) }),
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

function aufbauen() {
  titel.value = quiz.titel;
  zeigen(
    el("header", { class: "kopf" }, el("a", { href: "/lehrkraft", class: "knopf klein" }, "← Zur Quiz-Auswahl"), loeschen),
    el("h1", {}, quiz.datei ? "Quiz bearbeiten" : "Neues Quiz"),
    el("label", { for: "titel", class: "feld" }, "Titel"), titel,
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
