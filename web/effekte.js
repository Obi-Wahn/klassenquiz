"use strict";
// Übergänge, Spannung vor der Lösung und Konfetti, für Beamer und Schülergeräte.

const LOESUNG_NACH = 1800; // Millisekunden zwischen „Auflösen“ und der Lösung, auf allen Geräten gleich
const PLATZ_NACH = { 3: 1500, 2: 1500, 1: 2600 };

// Wer am Gerät „Bewegung reduzieren“ eingestellt hat, sieht kein Konfetti und keine Übergänge.
const wenigBewegung = matchMedia("(prefers-reduced-motion: reduce)");

// ---------- Szenen: Eine Klasse am body schaltet die Animationen aus effekte.css ein ----------

let szene = null; // { name, beginn, dauer }
function szeneSpielen(name, dauer) {
  szeneBeenden();
  if (wenigBewegung.matches) return;
  szene = { name: "szene-" + name, beginn: performance.now(), dauer };
  document.body.classList.add(szene.name);
  szeneWeiter();
}

function szeneBeenden() {
  if (szene) document.body.classList.remove(szene.name);
  szene = null;
}

// Vor jedem Neuzeichnen: Neue Elemente steigen dort ein, wo die Animation gerade ist, statt von vorn zu beginnen.
function szeneWeiter() {
  if (!szene) return;
  const seit = performance.now() - szene.beginn;
  if (seit > szene.dauer) return szeneBeenden();
  document.body.style.setProperty("--seit", -Math.round(seit) + "ms");
}

// ---------- Pause vor der Lösung ----------

let pause = null; // { kennung, ansicht, uhr }

// Ruft danach einmal mit der dann neuesten Ansicht auf
function spannen(kennung, ansicht, dauer, danach) {
  pause = { kennung, ansicht };
  pause.uhr = setTimeout(() => {
    const neueste = pause.ansicht;
    pause = null;
    danach(neueste);
  }, dauer);
}

// true: Die Pause läuft noch, die Ansicht kommt danach dran. Bei einer anderen Kennung ist die Pause vorbei.
function nochGespannt(kennung, ansicht) {
  if (!pause) return false;
  if (pause.kennung === kennung) { pause.ansicht = ansicht; return true; }
  clearTimeout(pause.uhr);
  pause = null;
  return false;
}

// ---------- Konfetti ----------

let konfettiLauf = 0;
function konfettiWeg() {
  cancelAnimationFrame(konfettiLauf);
  document.querySelectorAll(".konfetti").forEach((k) => k.remove());
}

// orte: Stellen des Bildschirms, von denen es losfliegt, je [x, y, Richtung nach rechts von -1 bis 1], x und y von 0 bis 1
function konfetti(menge, orte) {
  konfettiWeg();
  if (wenigBewegung.matches) return;
  const flaeche = el("canvas", { class: "konfetti", "aria-hidden": "true" });
  const b = flaeche.width = innerWidth, h = flaeche.height = innerHeight; // ohne Retina-Auflösung, das schont den Raspi
  const stil = getComputedStyle(document.documentElement);
  const farben = ["--gold", "--gold", "--silber", "--bronze", "--haupt", "--gut-voll"].map((f) => stil.getPropertyValue(f).trim());
  const stift = flaeche.getContext("2d");
  const zufall = (von, bis) => von + Math.random() * (bis - von);
  const groesse = Math.max(7, h / 75);
  const teile = Array.from({ length: menge }, (_, i) => {
    const [x, y, seite] = orte[i % orte.length];
    return { x: x * b, y: y * h, vx: (seite * 0.45 + zufall(-0.3, 0.3)) * h, vy: -zufall(0.5, 1.35) * h,
      dreh: zufall(0, 6), tempo: zufall(-7, 7), kipp: zufall(0, 6), farbe: farben[i % farben.length], g: zufall(0.7, 1.3) * groesse };
  });
  document.body.append(flaeche);
  const beginn = performance.now();
  let letzte = beginn;
  (function bild(jetzt) {
    const dt = Math.min(0.05, Math.max(0, (jetzt - letzte) / 1000));
    const alter = (jetzt - beginn) / 1000;
    letzte = jetzt;
    stift.clearRect(0, 0, b, h);
    stift.globalAlpha = Math.min(1, Math.max(0, (5 - alter) / 0.8));
    let da = false;
    for (const t of teile) {
      t.vy += 1.1 * h * dt;
      t.vx *= 1 - 0.9 * dt;
      t.vy = Math.min(t.vy, 0.42 * h); // Papier fällt langsam
      t.x += t.vx * dt; t.y += t.vy * dt; t.dreh += t.tempo * dt; t.kipp += 6 * dt;
      if (t.y > h + 20) continue;
      da = true;
      stift.setTransform(Math.cos(t.dreh), Math.sin(t.dreh), -Math.sin(t.dreh), Math.cos(t.dreh), t.x, t.y);
      stift.scale(1, Math.cos(t.kipp));
      stift.fillStyle = t.farbe;
      stift.fillRect(-t.g / 2, -t.g / 3, t.g, t.g * 0.66);
    }
    stift.setTransform(1, 0, 0, 1, 0, 0);
    if (da && alter < 5) konfettiLauf = requestAnimationFrame(bild); else flaeche.remove();
  })(beginn);
}

// ---------- Beamer ----------

// Große Einblendung vor einer Frage. Sie liegt über der Seite und verschwindet von selbst.
function einblenden(oben, gross) {
  einblendungWeg();
  if (wenigBewegung.matches) return;
  const tafel = el("div", { class: "einblendung", "aria-hidden": "true" }, el("div", {}, oben, el("strong", {}, gross)));
  tafel.addEventListener("animationend", (e) => { if (e.target === tafel) tafel.remove(); });
  document.body.append(tafel);
}
const einblendungWeg = () => document.querySelectorAll(".einblendung").forEach((e) => e.remove());

const neuerPlatz = (a) => (a.podest ? Math.min(...a.podest.map((r) => r.platz)) : 0);
const standDerSeite = (a) => [a.phase, a.code, a.frage && a.frage.nr, a.phase === "siegerehrung" && neuerPlatz(a)].join();

let vorige = null;
// Entscheidet bei jeder neuen Ansicht, ob nur neu gezeichnet wird oder ein Übergang kommt.
function regie(a, zeichnen) {
  const v = vorige, kennung = standDerSeite(a);
  vorige = a;
  toene.schalten(a.toene);
  if (nochGespannt(kennung, a)) return;
  document.body.classList.remove("spannung");
  if (!v || standDerSeite(v) === kennung) return zeichnen(a); // frisch geladen oder nur eine Kleinigkeit neu
  szeneBeenden();
  einblendungWeg();
  konfettiWeg();
  toene.still();

  if (a.phase === "frage") {
    toene.spielen("frage");
    if (a.effekte) {
      const f = a.frage, letzte = f.von > 1 && f.nr + 1 === f.von;
      szeneSpielen("frage", 2200);
      einblenden(letzte ? "Letzte Frage" : "Frage", f.nr + 1);
    }
  } else if (a.phase === "aufloesung" && v.phase === "frage") {
    const zeigen = (neu) => {
      document.body.classList.remove("spannung");
      toene.spielen("loesung");
      if (neu.effekte) szeneSpielen("loesung", 1500);
      zeichnen(neu);
    };
    if (!a.effekte) return zeigen(a);
    // Die Frage bleibt so lange stehen, wie sie ist
    laufendeUhr = null;
    document.body.classList.add("spannung");
    toene.spielen("trommel", LOESUNG_NACH / 1000);
    return spannen(kennung, a, LOESUNG_NACH, zeigen);
  } else if (a.phase === "zwischenstand") {
    toene.spielen("stand", (a.rangliste || []).length);
    if (a.effekte) szeneSpielen("stand", 2000);
  } else if (a.phase === "siegerehrung") {
    const platz = neuerPlatz(a);
    const ehren = (neu) => {
      document.body.classList.remove("spannung");
      toene.spielen("platz" + platz);
      if (neu.effekte) {
        szeneSpielen("platz" + platz, 1500);
        const mitte = { 1: 0.5, 2: 0.2, 3: 0.8 }[platz];
        if (platz === 1) konfetti(260, [[0, 0.95, 1], [1, 0.95, -1], [0.5, 0.5, 0]]);
        else konfetti(platz === 2 ? 70 : 50, [[mitte, 0.6, 0]]);
      }
      zeichnen(neu);
    };
    if (!a.effekte) return ehren(a);
    document.body.classList.add("spannung");
    toene.spielen("trommel", PLATZ_NACH[platz] / 1000);
    zeichnen({ ...a, podest: a.podest.filter((r) => r.platz > platz), gesucht: platz });
    return spannen(kennung, a, PLATZ_NACH[platz], ehren);
  } else if (a.phase === "ende" && a.effekte) {
    szeneSpielen("tabelle", 2500);
  }
  zeichnen(a);
}
