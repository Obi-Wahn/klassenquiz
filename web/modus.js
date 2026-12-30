"use strict";
// Heller und dunkler Modus. Läuft im Kopf der Seite, damit sie nicht erst hell aufblitzt.
// Ohne eigene Wahl gilt die Einstellung des Geräts. Der Beamer hat eine eigene Wahl und ist
// sonst hell, denn im hellen Klassenraum ist das besser zu lesen.
const modusName = location.pathname === "/beamer" ? "modus-beamer" : "modus";
const geraetDunkel = matchMedia("(prefers-color-scheme: dark)");

function gewaehlterModus() {
  try { return localStorage.getItem(modusName); } catch (e) { return null; } // Speicher gesperrt
}

function istDunkel() {
  const wahl = gewaehlterModus();
  return wahl ? wahl === "dunkel" : modusName === "modus" && geraetDunkel.matches;
}

function modusZeigen(dunkel) {
  document.documentElement.dataset.modus = dunkel ? "dunkel" : "hell";
  document.querySelectorAll(".modusknopf").forEach((k) => { k.textContent = modusText(); });
}

const modusText = () => (document.documentElement.dataset.modus === "dunkel" ? "Heller Modus" : "Dunkler Modus");

function modusKnopf() {
  return el("button", { type: "button", class: "leistenknopf modusknopf", onclick: () => {
    const dunkel = document.documentElement.dataset.modus !== "dunkel";
    try { localStorage.setItem(modusName, dunkel ? "dunkel" : "hell"); } catch (e) { /* gilt dann nur bis zum Neuladen */ }
    modusZeigen(dunkel);
  } }, modusText());
}

modusZeigen(istDunkel());
geraetDunkel.addEventListener("change", () => { if (!gewaehlterModus()) modusZeigen(istDunkel()); });
window.addEventListener("storage", (e) => { if (e.key === modusName) modusZeigen(istDunkel()); }); // in einem anderen Tab umgestellt
