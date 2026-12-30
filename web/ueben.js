"use strict";
// Üben im eigenen Tempo nach dem Quiz (Schülergeräte)

const uebe = (was, pos) => async (e) => {
  e.currentTarget.disabled = true;
  try {
    await senden("/api/schueler/ueben", { was, pos });
  } catch (f) {
    zeichnen(f.message);
  }
};

const zaehler = (a) => el("p", { class: "zaehler" }, a.ueben
  ? "Üben: Frage " + (a.ueben.pos + 1) + " von " + a.ueben.von
  : "Frage " + (a.frage.nr + 1) + " von " + a.frage.von);

const uebungsfehler = (text) => text && el("p", { class: "fehler", role: "alert" }, text);

// Knöpfe am Ende des Quiz
function uebenAnbieten(a, fehler) {
  return el("div", { class: "uebenwahl" },
    el("p", {}, a.falsche ? "Willst du die Fragen noch einmal üben?" : "Alles richtig! Willst du trotzdem noch einmal üben?"),
    a.falsche > 0 && a.falsche < a.fragen && el("button", { class: "haupt", onclick: uebe("falsche") }, "Nur meine falschen üben (" + a.falsche + ")"),
    el("button", { class: a.falsche === a.fragen ? "haupt" : "", onclick: uebe("alles") }, "Alle Fragen üben"),
    el("p", { class: "leise" }, "Du übst allein und in deinem Tempo. Dein Platz ändert sich dadurch nicht."),
    uebungsfehler(fehler));
}

// Unter der Auflösung geht es beim Üben von Hand weiter
function uebenWeiter(a, fehler) {
  if (!a.ueben) return false;
  const letzte = a.ueben.pos + 1 === a.ueben.von;
  return el("div", { class: "uebenwahl" },
    el("button", { id: "weiter", class: "haupt", onclick: uebe("weiter", a.ueben.pos) }, letzte ? "Zum Ergebnis" : "Nächste Frage"),
    uebungsfehler(fehler));
}

function uebungsende(a, fehler) {
  const u = a.ueben, falsch = u.von - u.richtig;
  zeigen(kopf(a), el("section", { class: "mitte" },
    el("h1", {}, falsch ? "Durchgang geschafft!" : "Alles richtig!"),
    el("p", { class: "gross" }, u.richtig + " von " + u.von + " richtig"),
    el("div", { class: "uebenwahl" },
      falsch > 0 && falsch < u.von && el("button", { class: "haupt", onclick: uebe("falsche") }, "Nur die falschen noch einmal (" + falsch + ")"),
      el("button", { class: falsch === u.von ? "haupt" : "", onclick: uebe("alles") }, "Alle Fragen üben"),
      el("button", { class: falsch ? "" : "haupt", onclick: uebe("schluss") }, "Fertig"),
      uebungsfehler(fehler))));
}
