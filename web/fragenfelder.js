"use strict";
// Eingabefelder einer Frage, gemeinsam für Frageneditor, Fragenpool und das Einreichen der Klasse.
// Die Seite selbst stellt merken(), zeichnen(fokus), melden(text, istFehler) und uploads() bereit.

const arten = {
  auswahl: "Vier Antworten", "wahr-falsch": "Wahr oder falsch", schaetzen: "Schätzfrage",
  bild: "Bilderrätsel", text: "Antwort eintippen", reihenfolge: "Reihenfolge", zeitstrahl: "Zeitstrahl", zuordnen: "Zuordnen",
  ton: "Hörfrage", puzzle: "Bild aufdecken",
};
let naechsteId = 1;
let laeuft = 0; // laufende Uploads und Aufnahmen
let fehlerFrage = null;
const fuerSchueler = document.body.classList.contains("schueler");

// Alle Felder bleiben erhalten, auch wenn die Frageart zwischendurch wechselt.
function neueFrage(art) {
  return { id: naechsteId++, art, weise: "auswahl", text: "", bild: "", erklaerung: "", antworten: ["", "", "", ""], richtig: [],
    wahr: null, zahl: "", genau: false, toleranz: "", einheit: "", loesungen: "", fach: "", klasse: "", thema: "", zeit: 0, notizen: [],
    schritte: ["", "", "", ""], paare: [["", ""], ["", ""], ["", ""], ["", ""]], ereignisse: [["", ""], ["", ""], ["", ""], ["", ""]], zeitenZeigen: true, ton: "", tonGeraete: false, takt: "5", vonHand: false };
}

function vomServer(e) {
  const f = neueFrage(e.typ);
  Object.assign(f, { text: e.text, bild: e.bild, erklaerung: e.erklaerung || "", zahl: e.zahl, toleranz: e.toleranz, genau: e.toleranz !== "", einheit: e.einheit, fach: e.fach, klasse: e.klasse, thema: e.thema, zeit: e.zeit, notizen: e.notizen || [] });
  f.loesungen = (e.loesungen || []).join("\n");
  if (e.typ === "auswahl") { f.antworten = e.antworten.concat(f.antworten).slice(0, Math.max(4, e.antworten.length)); f.richtig = e.richtig; }
  if (e.typ === "wahr-falsch") f.wahr = e.richtig[0] === 0;
  if (e.typ === "reihenfolge") f.schritte = e.antworten.slice();
  if (e.typ === "zuordnen") f.paare = e.links.map((l, i) => [l, e.antworten[i]]);
  if (e.typ === "zeitstrahl") { f.ereignisse = e.antworten.map((a, i) => [(e.links || [])[i] || "", a]); f.zeitenZeigen = e.zeitenZeigen; }
  f.ton = e.ton || ""; f.tonGeraete = Boolean(e.tonGeraete);
  f.vonHand = e.aufdecken === "von Hand";
  if (e.aufdecken && !f.vonHand) f.takt = e.aufdecken;
  f.art = artVon(e);
  if (mitWeise(f)) f.weise = e.typ;
  return f;
}

// Bilderrätsel, Hörfrage und Aufdecken gibt es zum Auswählen und zum Eintippen
const artVon = (e) => (e.typ !== "auswahl" && e.typ !== "text" ? e.typ : e.aufdecken ? "puzzle" : e.ton ? "ton" : e.bild ? "bild" : e.typ);
const mitWeise = (f) => ["bild", "ton", "puzzle"].includes(f.art);
const mussBild = (f) => f.art === "bild" || f.art === "puzzle";
const typ = (f) => (mitWeise(f) ? f.weise : f.art);
const dateiFehlt = (f) => (mussBild(f) && !f.bild ? "Hier fehlt das Bild" : f.art === "ton" && !f.ton ? "Hier fehlt der Ton" : "");

function zumServer(f) {
  const t = typ(f);
  return { typ: t, text: f.text, bild: f.bild, erklaerung: f.erklaerung, notizen: f.notizen, fach: f.fach, klasse: f.klasse, thema: f.thema, zeit: f.zeit, einheit: f.einheit, zahl: f.zahl,
    toleranz: f.genau ? f.toleranz.trim() || "0" : "",
    antworten: { auswahl: f.antworten, reihenfolge: f.schritte, zuordnen: f.paare.map((p) => p[1]), zeitstrahl: f.ereignisse.map((p) => p[1]) }[t] || [],
    links: { zuordnen: f.paare.map((p) => p[0]), zeitstrahl: f.ereignisse.map((p) => p[0]) }[t] || [], zeitenZeigen: t === "zeitstrahl" && f.zeitenZeigen,
    ton: f.ton, tonGeraete: f.tonGeraete, aufdecken: f.art !== "puzzle" ? "" : f.vonHand ? "von Hand" : f.takt.trim() || "?",
    richtig: t === "auswahl" ? f.richtig : f.wahr === null ? [] : [f.wahr ? 0 : 1],
    loesungen: f.loesungen.split("\n") };
}

const artwahl = (f, id, name) => {
  const auswahl = el("select", { id: id + "art", "aria-label": name, onchange: () => { f.art = auswahl.value; merken(); zeichnen(id + "art"); } },
    Object.entries(arten).filter(([wert]) => !fuerSchueler || !["bild", "ton", "puzzle"].includes(wert))
      .map(([wert, text]) => el("option", { value: wert, selected: f.art === wert }, text)));
  return auswahl;
};

function textfeld(f, id) {
  const feld = el("textarea", { id: id + "text", rows: 2, maxlength: 500, oninput: () => { f.text = feld.value; merken(); } });
  feld.value = f.text;
  return feld;
}

// Alles unter der Kopfzeile: Text, Bild und die Antworten je nach Art
function fragenfelder(f, id) {
  return [
    el("label", { class: "feld", for: id + "text" }, fuerSchueler ? "Deine Frage" : "Frage"), textfeld(f, id),
    f.art === "ton" && tonfeld(f, id),
    !fuerSchueler && bildfeld(f, id),
    f.art === "puzzle" && aufdeckfeld(f, id),
    f.art !== "ton" && f.ton && tonfeld(f, id),
    mitWeise(f) && el("fieldset", {}, el("legend", {}, "Wie antwortet die Klasse?"),
      radio(id + "weise", "wählt eine Antwort aus", f.weise === "auswahl", () => { f.weise = "auswahl"; merken(); zeichnen(id + "weise0"); }, 0),
      radio(id + "weise", "tippt die Antwort ein", f.weise === "text", () => { f.weise = "text"; merken(); zeichnen(id + "weise1"); }, 1)),
    { auswahl: antwortfelder, "wahr-falsch": wahrFalsch, schaetzen: schaetzfelder, text: loesungsfeld, reihenfolge: schrittfelder, zuordnen: paarfelder, zeitstrahl: ereignisfelder }[typ(f)](f, id),
    erklaerungsfeld(f, id),
  ];
}

function erklaerungsfeld(f, id) {
  const feld = el("textarea", { id: id + "erklaerung", rows: 2, maxlength: 300, oninput: () => { f.erklaerung = feld.value; merken(); } });
  feld.value = f.erklaerung;
  return el("div", {}, el("label", { class: "feld", for: id + "erklaerung" }, "Erklärung (freiwillig)"), feld,
    el("p", { class: "leise" }, fuerSchueler ? "Warum stimmt die Antwort? Das erscheint später mit der Lösung."
      : "Warum stimmt die Antwort? Erscheint erst mit der Lösung, auf dem Beamer, den Geräten und beim Üben."));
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
    el("p", { class: "leise" }, "Haken vor jede richtige Antwort setzen. Leere Felder fallen weg, höchstens sechs Antworten gehen."),
    f.antworten.map((text, i) => {
      const haken = el("input", { type: "checkbox", checked: f.richtig.includes(i), "aria-label": "Antwort " + buchstabe(i) + " ist richtig",
        onchange: () => { f.richtig = f.richtig.filter((x) => x !== i).concat(haken.checked ? i : []); merken(); } });
      const feld = el("input", { type: "text", id: id + "antwort" + i, maxlength: 200, autocomplete: "off", "aria-label": "Antwort " + buchstabe(i), oninput: () => { f.antworten[i] = feld.value; merken(); } });
      feld.value = text;
      return el("div", { class: "antwortzeile farbe" + i }, haken, el("span", { class: "marke" }, buchstabe(i)), feld);
    }), mehrZeilen(f.antworten, "", id + "antwort", "＋ Antwort"));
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
    !fuerSchueler && el("fieldset", {}, el("legend", {}, "Wer bekommt Punkte?"),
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
  laeuft++; f.laedt = true; uploads();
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
  f.laedt = false; laeuft--; uploads();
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

function neuAnmelden() {
  const f = new Error("Bitte neu anmelden.");
  f.knoten = ["Du bist nicht mehr angemeldet. ", el("a", { href: "/lehrkraft", target: "_blank" }, "In einem neuen Tab anmelden"), ", dann hier noch einmal versuchen. Deine Eingaben bleiben stehen."];
  return f;
}

// ---------- Fragenpool ----------

function loesungKurz(e) {
  if (e.typ === "schaetzen") return e.zahl + (e.einheit ? " " + e.einheit : "");
  if (e.typ === "text") return e.loesungen.join(" / ");
  if (e.typ === "reihenfolge") return e.antworten.join(" → ");
  if (e.typ === "zeitstrahl") return e.antworten.map((a, i) => ((e.links || [])[i] ? e.links[i] + ": " : "") + a).join(" → ");
  if (e.typ === "zuordnen") return e.links.map((l, i) => l + " = " + e.antworten[i]).join(", ");
  return e.richtig.map((i) => e.antworten[i]).join(", ");
}

const zuordnung = (z) => [z.fach, z.klasse, z.thema].filter(Boolean).join(" · ");

// Fach, Klasse und Thema. Schreibt in ziel.
function zuordnungsfelder(ziel, id) {
  const feld = (name, titel, beispiel) => {
    const e = el("input", { type: "text", id: id + name, maxlength: 60, autocomplete: "off", placeholder: beispiel, oninput: () => { ziel[name] = e.value; merken(); } });
    e.value = ziel[name];
    return el("div", {}, el("label", { class: "feld", for: id + name }, titel), e);
  };
  return el("div", { class: "zuordnung" }, feld("fach", "Fach", "z. B. Biologie"), feld("klasse", "Klasse", "z. B. 7b"), feld("thema", "Thema", "z. B. Die Zelle"));
}

// Liste des Pools mit Kästchen. gewaehlt ist ein Set mit Kennungen, knoepfe(p) liefert Knöpfe je Frage.
// Der Filter bleibt über das Neuzeichnen hinweg stehen.
const poolfilter = { fach: "", klasse: "", thema: "" };
const poolwerte = (p, feld) => (feld === "klasse" ? p.frage.klasse.split(", ") : [p.frage[feld]]).filter(Boolean);
function poolliste(pool, gewaehlt, beiWahl, knoepfe) {
  const zeilen = el("ul", { class: "liste pool" });
  const fuellen = () => zeilen.replaceChildren(...pool.filter((p) =>
    Object.keys(poolfilter).every((feld) => !poolfilter[feld] || poolwerte(p, feld).includes(poolfilter[feld]))).map((p) => {
    const eigene = knoepfe && knoepfe(p);
    if (eigene instanceof Element) return el("li", { class: "offen" }, eigene); // wird gerade bearbeitet
    const haken = el("input", { type: "checkbox", id: "pool" + p.id, checked: gewaehlt.has(p.id),
      onchange: () => { if (haken.checked) gewaehlt.add(p.id); else gewaehlt.delete(p.id); beiWahl(); } });
    return el("li", {}, haken,
      el("label", { for: "pool" + p.id, class: "text" }, p.frage.text,
        el("span", { class: "leise" }, el("span", { class: "haken" }, "✓ "), loesungKurz(p.frage)),
        el("span", { class: "leise" }, [arten[artVon(p.frage)], zuordnung(p.frage)].filter(Boolean).join(" · "))),
      eigene && el("div", { class: "rechts" }, eigene));
  }));
  const filter = [["fach", "Fach"], ["klasse", "Klasse"], ["thema", "Thema"]].map(([feld, titel]) => {
    const werte = [...new Set(pool.flatMap((p) => poolwerte(p, feld)))].sort((a, b) => a.localeCompare(b, "de", { numeric: true }));
    if (!werte.includes(poolfilter[feld])) poolfilter[feld] = "";
    const wahl = el("select", { id: "pool-" + feld, onchange: () => { poolfilter[feld] = wahl.value; fuellen(); } },
      el("option", { value: "" }, "alle"), werte.map((w) => el("option", { value: w, selected: w === poolfilter[feld] }, w)));
    return werte.length > 0 && el("div", {}, el("label", { class: "feld", for: "pool-" + feld }, titel), wahl);
  });
  fuellen();
  return el("div", {}, el("div", { class: "zuordnung" }, filter), zeilen);
}

async function holen(pfad) {
  const antwort = await fetch(pfad).catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm."); });
  const inhalt = await antwort.json().catch(() => ({}));
  if (antwort.status === 401) throw neuAnmelden();
  if (!antwort.ok) throw new Error(inhalt.fehler || "Das hat nicht geklappt.");
  return inhalt;
}
