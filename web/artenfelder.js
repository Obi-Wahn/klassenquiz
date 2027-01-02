"use strict";
// Eingabefelder für Reihenfolge, Zuordnen, Zeitstrahl, Hörfrage und Bild aufdecken. Ergänzt fragenfelder.js.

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

function ereignisfelder(f, id) {
  return el("fieldset", {}, el("legend", {}, "Was steht am Zeitstrahl?"),
    radio(id + "zeiten", "Jahreszahlen oder Daten, die Ereignisse gehören dazu", f.zeitenZeigen, () => { f.zeitenZeigen = true; merken(); zeichnen(id + "zeiten0"); }, 0),
    radio(id + "zeiten", "nur Ereignisse, gesucht ist die Reihenfolge", !f.zeitenZeigen, () => { f.zeitenZeigen = false; merken(); zeichnen(id + "zeiten1"); }, 1),
    el("p", { class: "leise" }, "Das Älteste zuerst eintragen, die Klasse sieht die Ereignisse gemischt. Leere Zeilen fallen weg."
      + (f.zeitenZeigen ? "" : " Zeitangaben sind hier freiwillig und erscheinen erst mit der Lösung.")),
    f.ereignisse.map((e, i) => {
      const zeit = zeilenfeld(id + "zeitangabe" + i, e[0], "Zeitangabe " + (i + 1), (w) => { e[0] = w; });
      zeit.maxLength = 40;
      if (i === 0) zeit.placeholder = "z. B. 1492";
      return el("div", { class: "antwortzeile ereigniszeile" }, zeit, el("span", { class: "strahl", "aria-hidden": "true" }),
        zeilenfeld(id + "ereignis" + i, e[1], "Ereignis " + (i + 1), (w) => { e[1] = w; }));
    }),
    mehrZeilen(f.ereignisse, ["", ""], id + "zeitangabe", "＋ Ereignis"));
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
  laeuft++; uploads();
  recorder.start();
  melden("Aufnahme läuft, höchstens " + maxAufnahme / 60 + " Minuten.");
  zeichnen(id + "aufnahme");
}

async function tonHochladen(f, id, datei, umwandeln) {
  laeuft++; f.tonLaedt = true; uploads();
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
  f.tonLaedt = false; laeuft--; uploads();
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
