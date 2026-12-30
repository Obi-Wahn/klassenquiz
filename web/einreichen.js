"use strict";
// Die Klasse reicht eigene Fragen ein. Name und Code bleiben für die nächste Frage stehen.
let frage = neueFrage("auswahl");
let code = new URLSearchParams(location.search).get("code") || "";
let name = "";
let thema = "";
let geschafft = 0;
let geaendert = false;

const felder = el("div", {});
const status = el("p", { role: "status" });
const knopf = el("button", { class: "haupt" }, "Frage einreichen");

window.addEventListener("beforeunload", (e) => { if (geaendert) e.preventDefault(); });

function merken() { geaendert = true; melden(""); }
function uploads() {}
function melden(text, istFehler) {
  status.className = istFehler ? "fehler" : "leise";
  status.textContent = text;
}

function zeichnen(fokus) {
  felder.replaceChildren(
    el("label", { class: "feld", for: "fart" }, "Art der Frage"), artwahl(frage, "f", null),
    ...fragenfelder(frage, "f").filter(Boolean));
  if (fokus) document.getElementById(fokus).focus();
}

const zumQuiz = () => el("a", { href: "/schueler", class: "knopf klein" }, "← Zum Quiz");
const kopf = () => el("header", { class: "kopf" }, el("a", { href: "/schueler" }, "← Zum Quiz"), el("span", { class: "schub" }), modusKnopf());

function formular() {
  const feldCode = el("input", { type: "text", id: "code", inputmode: "numeric", autocomplete: "off", maxlength: 6, required: true, oninput: () => { code = feldCode.value; } });
  const feldName = el("input", { type: "text", id: "name", autocomplete: "off", spellcheck: "false", maxlength: 20, oninput: () => { name = feldName.value; } });
  feldCode.value = code; feldName.value = name;
  zeigen(
    kopf(),
    el("h1", {}, "Eigene Frage einreichen"),
    thema && el("p", {}, "Für ", el("strong", {}, thema)),
    el("form", { onsubmit: abschicken },
      el("section", { class: "karte" }, felder),
      el("section", { class: "karte angaben" },
        el("div", {}, el("label", { class: "feld", for: "code" }, "Code zum Einreichen"), feldCode),
        el("div", {}, el("label", { class: "feld", for: "name" }, "Dein Name (freiwillig)"), feldName),
        el("p", { class: "leise" }, "Den Namen sieht nur deine Lehrkraft. Er wird gelöscht, sobald sie deine Frage geprüft hat.")),
      el("div", { class: "aktionen" }, knopf), status));
  zeichnen();
}

async function abschicken(e) {
  e.preventDefault();
  if (knopf.disabled) return;
  knopf.disabled = true;
  melden("Wird abgeschickt …");
  try {
    await senden("/api/schueler/einreichen", { code, name, frage: zumServer(frage) });
    geaendert = false;
    geschafft++;
    danke();
  } catch (f) {
    melden(f.message.replace(/[.!?]?$/, "."), true);
  } finally { knopf.disabled = false; }
}

function danke() {
  const text = frage.text;
  const weiter = el("button", { type: "button", class: "haupt", onclick: () => {
    frage = neueFrage(frage.art); melden(""); formular(); document.getElementById("ftext").focus();
  } }, "Noch eine Frage einreichen");
  zeigen(kopf(),
    el("section", { class: "mitte" }, el("h1", {}, "Danke, deine Frage ist angekommen!"),
      el("p", {}, "„" + text + "“"),
      el("p", {}, "Deine Lehrkraft schaut sie sich an. Danach kann sie in einem Quiz vorkommen."),
      geschafft > 1 && el("p", { class: "leise" }, "Schon " + geschafft + " Fragen von dir."),
      el("p", {}, weiter)));
  weiter.focus();
}

(async () => {
  try {
    const info = await holen("/api/schueler/einreichen");
    if (!info.offen) {
      return zeigen(el("section", { class: "mitte" }, el("h1", {}, "Einreichen ist gerade geschlossen"),
        el("p", {}, "Frag deine Lehrkraft, wann du Fragen einreichen kannst."), el("p", {}, zumQuiz())));
    }
    thema = zuordnung(info);
    formular();
  } catch (f) {
    zeigen(el("section", { class: "mitte" }, el("p", { class: "fehler" }, f.message)));
  }
})();
