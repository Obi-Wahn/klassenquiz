"use strict";
// Entwürfe des Frageneditors. Sie liegen nur in diesem Browser (localStorage), damit nach einem Absturz
// oder einem leeren Akku nichts verloren ist. Gespeichert wird das Quiz weiterhin nur mit „Speichern“.
// Schlüssel: der Dateiname des Quiz, bei einem neuen Quiz „neu-…“.

const entwurfVorn = "klassenquiz-entwurf:";

const entwurfLesen = (schluessel) => {
  try {
    const e = JSON.parse(localStorage.getItem(entwurfVorn + schluessel));
    return e && e.quiz && Array.isArray(e.quiz.fragen) ? e : null;
  } catch (e) { return null; } // Speicher gesperrt oder Unsinn darin
};

// Liefert false, wenn der Browser nichts speichern lässt.
function entwurfSchreiben(schluessel, inhalt) {
  try { localStorage.setItem(entwurfVorn + schluessel, JSON.stringify(inhalt)); return true; } catch (e) { return false; }
}

function entwurfLoeschen(schluessel) {
  try { localStorage.removeItem(entwurfVorn + schluessel); } catch (e) { /* dann liegt dort auch keiner */ }
}

// Alle Entwürfe, der neueste zuerst: [{ schluessel, zeit, quiz }]
function entwuerfe() {
  try {
    return Object.keys(localStorage).filter((k) => k.startsWith(entwurfVorn)).map((k) => k.slice(entwurfVorn.length))
      .map((schluessel) => ({ schluessel, ...entwurfLesen(schluessel) })).filter((e) => e.quiz)
      .sort((a, b) => b.zeit - a.zeit);
  } catch (e) { return []; }
}

function entwurfZeit(zeit) {
  const d = new Date(zeit), uhrzeit = d.toLocaleTimeString("de-DE", { hour: "2-digit", minute: "2-digit" }) + " Uhr";
  return d.toDateString() === new Date().toDateString() ? "heute, " + uhrzeit
    : d.toLocaleDateString("de-DE", { day: "numeric", month: "long" }) + ", " + uhrzeit;
}
