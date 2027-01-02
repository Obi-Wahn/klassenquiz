"use strict";
// Vorlage für ChatGPT, Claude und andere: Sie erklärt das Textformat, die Antwort kommt ins Textfeld.
// Das Klassenquiz selbst schickt nichts ins Internet, kopiert und eingefügt wird von Hand.

const kiWunsch = { thema: "", anzahl: 10, arten: ["auswahl", "wahr-falsch", "schaetzen", "text"], material: false };
const kiArten = { auswahl: "Vier Antworten", "wahr-falsch": "Wahr oder falsch", schaetzen: "Schätzfrage", text: "Antwort eintippen", reihenfolge: "Reihenfolge", zeitstrahl: "Zeitstrahl", zuordnen: "Zuordnen" };
let kiOffen = false;

function kiVorlage(hatFragen) {
  const gewaehlt = Object.keys(kiArten).filter((a) => kiWunsch.arten.includes(a));
  const regeln = {
    auswahl: "„+“ steht vor jeder richtigen, „-“ vor jeder falschen Antwort. 4 Antworten, davon meist genau eine richtig. Die richtige steht mal an erster, mal an anderer Stelle.",
    "wahr-falsch": "Die Frage ist eine Aussage. Darunter steht nur „Wahr“ oder „Falsch“.",
    schaetzen: "Nach „Schätzen:“ steht eine einzelne Zahl, danach die Einheit.",
    text: "Nach „Lösung:“ steht ein Wort oder ein kurzer Name. Jede weitere Schreibweise, die auch gilt, bekommt eine eigene Zeile „Lösung:“.",
    reihenfolge: "3 bis 6 nummerierte Zeilen in der richtigen Reihenfolge.",
    zeitstrahl: "Unter der Frage steht „Zeitstrahl: mit Jahreszahlen“, darunter 3 bis 6 nummerierte Zeilen, das Älteste zuerst. Hinter der Nummer stehen die Jahreszahl oder das Datum, dann „ = “ und das Ereignis. Im Ereignis selbst steht keine Jahreszahl, und keine Zeitangabe kommt doppelt vor.",
    zuordnen: "3 bis 6 Zeilen mit je einem Paar, dazwischen „ = “. Jede rechte Seite kommt nur einmal vor.",
  };
  return [
    "Erstelle " + kiWunsch.anzahl + " Quizfragen für den Unterricht.",
    "Thema: " + (kiWunsch.thema.trim() || "[bitte ergänzen]"),
    quiz.fach ? "Fach: " + quiz.fach : null,
    quiz.klasse ? "Klasse: " + quiz.klasse : null,
    kiWunsch.material && "Nutze nur Informationen aus dem Material, das ganz unten steht.",
    "",
    "Schreibe kurze, eindeutige Fragen auf Deutsch, sprachlich passend für die Klasse. Prüfe jede Lösung noch einmal. Bist du bei einer Tatsache nicht sicher, nimm eine andere Frage.",
    "",
    "Halte dich genau an dieses Textformat, ein Programm liest es ein:",
    "- Jede Frage beginnt mit „Frage:“ in einer neuen Zeile. Zwischen zwei Fragen steht eine Leerzeile.",
    "- Jede Angabe steht in genau einer Zeile, ohne Umbruch.",
    "- Nach den Antworten folgt „Erklärung:“ mit einem kurzen Satz, warum die Lösung stimmt.",
    "- Keine Nummern vor den Fragen, keine Überschriften, kein Fettdruck, keine Bilder.",
    hatFragen ? "- Schreibe keine Titelzeile." : "- Ganz oben steht „Titel:“ mit einem kurzen Titel, danach eine Leerzeile.",
    "- Gib nur die Fragen aus, in einem einzigen Codeblock, ohne Text davor oder danach.",
    "",
    "Verwende " + (gewaehlt.length > 1 ? "diese Fragearten gemischt:" : "diese Frageart:"),
    ...gewaehlt.flatMap((a) => ["", kiArten[a] + ": " + regeln[a], "Beispiel:", muster[a], "Erklärung: …"]),
    kiWunsch.material && "\nMaterial:\n[hier den Text einfügen]",
  ].filter((z) => typeof z === "string").join("\n");
}

// Bereich über dem Textfeld, der Knopf „KI-Vorlage“ öffnet und schließt ihn
const kibereich = el("div", {});
function kiZeichnen() {
  const knopf = document.getElementById("ki-knopf");
  if (knopf) knopf.setAttribute("aria-expanded", String(kiOffen));
  if (!kiOffen) return kibereich.replaceChildren();
  const text = el("textarea", { id: "ki-text", rows: 7, readonly: true, "aria-label": "Vorlage" });
  const neu = () => { text.value = kiVorlage(/^\s*(Frage:|[+-]|\d+[.)])/im.test(textbox.value)); };
  const thema = el("input", { type: "text", id: "ki-thema", maxlength: 200, autocomplete: "off", placeholder: "z. B. Die Pflanzenzelle", oninput: () => { kiWunsch.thema = thema.value; neu(); } });
  thema.value = kiWunsch.thema;
  const anzahl = el("select", { id: "ki-anzahl", onchange: () => { kiWunsch.anzahl = Number(anzahl.value); neu(); } },
    [5, 10, 15, 20].map((n) => el("option", { value: n, selected: n === kiWunsch.anzahl }, n)));
  const haken = (text, an, beiWahl) => {
    const h = el("input", { type: "checkbox", checked: an, onchange: () => { beiWahl(h); neu(); } });
    return el("label", { class: "wahl" }, h, text);
  };
  const meldung = el("span", { class: "leise", role: "status" });
  kibereich.replaceChildren(el("section", { class: "karte kivorlage", "aria-label": "KI-Vorlage" },
    el("h2", {}, "Fragen von einer KI schreiben lassen"),
    el("p", { class: "leise" }, "Vorlage kopieren, in ChatGPT, Claude oder einer anderen KI einfügen und die Antwort unten ins Textfeld setzen. Das Klassenquiz selbst schickt nichts ins Internet."),
    el("div", { class: "zahlen" },
      el("div", {}, el("label", { class: "feld", for: "ki-thema" }, "Thema"), thema),
      el("div", {}, el("label", { class: "feld", for: "ki-anzahl" }, "Fragen"), anzahl)),
    el("fieldset", {}, el("legend", {}, "Fragearten"),
      el("div", { class: "kiarten" }, Object.entries(kiArten).map(([art, name]) => haken(name, kiWunsch.arten.includes(art), (h) => {
        const danach = kiWunsch.arten.filter((a) => a !== art).concat(h.checked ? art : []);
        if (danach.length) kiWunsch.arten = danach; else h.checked = true; // eine muss bleiben
      })))),
    haken("Ich füge eigenes Material an, zum Beispiel einen Text aus dem Unterricht", kiWunsch.material, (h) => { kiWunsch.material = h.checked; }),
    text,
    el("div", { class: "aktionen" }, el("button", { type: "button", class: "haupt", onclick: () => {
      text.focus(); text.select(); text.setSelectionRange(0, text.value.length); // das zweite braucht das iPad
      meldung.textContent = document.execCommand("copy") ? "✓ Vorlage kopiert" : "Die Vorlage ist markiert. Bitte mit Strg+C oder ⌘C kopieren.";
    } }, "Vorlage kopieren"), el("button", { type: "button", onclick: kiUmschalten }, "Schließen"), meldung),
    el("p", { class: "leise" }, "Bitte alle Fragen und Lösungen vor dem Unterricht prüfen, eine KI macht Fehler. Keine Namen oder andere Angaben über Kinder eingeben.")));
  neu();
}

function kiUmschalten() {
  kiOffen = !kiOffen;
  kiZeichnen();
  document.getElementById(kiOffen ? "ki-thema" : "ki-knopf").focus();
}
