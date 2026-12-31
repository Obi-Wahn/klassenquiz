"use strict";
// Töne für den Beamer. Der Browser rechnet sie selbst aus, es gibt also keine Tondateien und keine fremden Rechte.

// Baut die Klänge auf einem AudioContext auf
function klangwerk(ctx) {
  const summe = ctx.createDynamicsCompressor(); // fängt Spitzen ab, wenn viel gleichzeitig klingt
  const laut = ctx.createGain();
  laut.gain.value = 0.75;
  // Höhen etwas zurück, Tiefen etwas vor: klingt wärmer
  const tiefen = ctx.createBiquadFilter(), hoehen = ctx.createBiquadFilter();
  tiefen.type = "lowshelf"; tiefen.frequency.value = 280; tiefen.gain.value = 4;
  hoehen.type = "highshelf"; hoehen.frequency.value = 3000; hoehen.gain.value = -7;
  laut.connect(tiefen).connect(hoehen).connect(summe).connect(ctx.destination);
  const rauschen = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
  const werte = rauschen.getChannelData(0);
  for (let i = 0; i < werte.length; i++) werte[i] = Math.random() * 2 - 1;
  // Nachhall wie in einem kleinen Saal: ausklingendes Rauschen
  const saal = ctx.createBuffer(2, Math.round(ctx.sampleRate * 1.4), ctx.sampleRate);
  for (let k = 0; k < 2; k++) {
    const d = saal.getChannelData(k);
    for (let i = 0; i < d.length; i++) d[i] = (Math.random() * 2 - 1) * (1 - i / d.length) ** 3;
  }
  const hall = ctx.createConvolver(), hallAnteil = ctx.createGain();
  hall.buffer = saal;
  hallAnteil.gain.value = 0.3;
  hall.connect(hallAnteil).connect(laut);
  let spur = null; // alles, was zum laufenden Klang gehört

  function huelle(start, dauer, staerke, anstieg) {
    const g = ctx.createGain();
    g.gain.setValueAtTime(0.0001, start);
    g.gain.linearRampToValueAtTime(staerke, start + anstieg);
    g.gain.exponentialRampToValueAtTime(0.0001, start + dauer);
    g.connect(spur);
    return g;
  }
  function schwingen(hoehe, start, dauer, staerke, welle, verstimmt = 0) {
    const o = ctx.createOscillator();
    o.type = welle;
    o.frequency.value = 440 * 2 ** ((hoehe - 69) / 12); // 60 = c'
    o.detune.value = verstimmt;
    o.connect(huelle(start, dauer, staerke, 0.012));
    o.start(start);
    o.stop(start + dauer);
  }
  // Zwei leicht verstimmte Stimmen und eine Oktave darunter, das macht den Ton voll
  function note(hoehe, start, dauer, staerke) {
    schwingen(hoehe, start, dauer, staerke * 0.6, "triangle", -5);
    schwingen(hoehe, start, dauer, staerke * 0.6, "triangle", 5);
    schwingen(hoehe - 12, start, dauer * 1.2, staerke * 0.6, "sine");
  }
  // Blechbläser: zwei leicht verstimmte Sägezähne, der Filter öffnet sich beim Anblasen
  function blech(hoehe, start, dauer, staerke) {
    const filter = ctx.createBiquadFilter();
    filter.type = "lowpass";
    filter.frequency.setValueAtTime(350, start);
    filter.frequency.linearRampToValueAtTime(1900, start + 0.06);
    filter.frequency.linearRampToValueAtTime(900, start + dauer);
    filter.connect(huelle(start, dauer, staerke, 0.03));
    for (const verstimmt of [-6, 6]) {
      const o = ctx.createOscillator();
      o.type = "sawtooth";
      o.frequency.value = 440 * 2 ** ((hoehe - 69) / 12);
      o.detune.value = verstimmt;
      o.connect(filter);
      o.start(start);
      o.stop(start + dauer);
    }
  }
  function zischen(start, dauer, staerke, art, von, bis, anstieg = 0.004) {
    const q = ctx.createBufferSource();
    q.buffer = rauschen;
    q.loop = true;
    const filter = ctx.createBiquadFilter();
    filter.type = art;
    filter.frequency.setValueAtTime(von, start);
    filter.frequency.exponentialRampToValueAtTime(bis, start + dauer);
    q.connect(filter).connect(huelle(start, dauer, staerke, anstieg));
    q.start(start, Math.random() * 0.5);
    q.stop(start + dauer);
  }
  const becken = (start, dauer, staerke) => zischen(start, dauer, staerke, "highpass", 3000, 4500);

  const klaenge = {
    // Neue Frage: ein Wischen, dann drei Töne aufwärts
    frage(t) {
      zischen(t, 0.5, 0.3, "bandpass", 180, 1600, 0.3);
      [55, 60, 64].forEach((h, i) => note(h, t + 0.35 + i * 0.1, 0.9, 0.4));
    },
    // Trommelwirbel, der lauter wird, darunter Paukenschläge
    trommel(t, sekunden) {
      const schlaege = Math.round(sekunden * 20);
      for (let i = 0; i < schlaege; i++) {
        const wann = t + i / 20, staerke = 0.12 + 0.4 * (i / schlaege) ** 2;
        zischen(wann, 0.09, staerke * 0.8, "bandpass", 1000, 500);
        schwingen(i % 2 ? 50 : 48, wann, 0.14, staerke, "triangle");
      }
    },
    loesung(t) {
      becken(t, 1.2, 0.14);
      [48, 55, 60, 64, 67].forEach((h, i) => note(h, t + i * 0.06, 1.6, 0.26));
    },
    // Zwischenstand: je Platz ein Ton, von unten nach oben
    stand(t, plaetze) {
      const leiter = [55, 57, 60, 62, 64, 67].slice(-Math.max(1, plaetze));
      leiter.forEach((h, i) => { note(h, t + i * 0.16, 0.7, 0.36); zischen(t + i * 0.16, 0.06, 0.12, "bandpass", 900, 500); });
    },
    platz3(t) {
      becken(t, 1, 0.14);
      [[55, 0], [55, 0.16], [60, 0.32]].forEach(([h, d]) => blech(h, t + d, d === 0.32 ? 1.1 : 0.2, 0.26));
      [48, 52].forEach((h) => blech(h, t + 0.32, 1.1, 0.17));
    },
    platz2(t) {
      becken(t, 1.2, 0.15);
      [[55, 0], [60, 0.16], [64, 0.32]].forEach(([h, d]) => blech(h, t + d, d === 0.32 ? 1.3 : 0.2, 0.26));
      [48, 55, 60].forEach((h) => blech(h, t + 0.32, 1.3, 0.14));
    },
    // Die große Fanfare
    platz1(t) {
      becken(t, 1.4, 0.16);
      [[55, 0, 0.13], [55, 0.15, 0.13], [55, 0.3, 0.13], [60, 0.45, 0.42], [55, 0.9, 0.2], [60, 1.12, 0.2], [64, 1.34, 0.2]]
        .forEach(([h, d, l]) => { blech(h, t + d, l + 0.1, 0.24); blech(h - 12, t + d, l + 0.1, 0.16); });
      becken(t + 1.6, 2.4, 0.2);
      [43, 48, 55, 60, 64, 67].forEach((h) => blech(h, t + 1.6, 2.4, 0.13));
      [60, 64, 67, 72, 67, 72].forEach((h, i) => note(h, t + 1.75 + i * 0.12, 0.9, 0.12));
      schwingen(36, t + 1.6, 1.8, 0.45, "triangle");
    },
  };

  function still() {
    if (!spur) return;
    spur.gain.setTargetAtTime(0, ctx.currentTime, 0.03); // weich ausblenden, sonst knackt es
    spur = null;
  }
  return {
    still,
    spielen(name, ...mehr) {
      still();
      spur = ctx.createGain();
      spur.connect(laut);
      spur.connect(hall);
      klaenge[name](ctx.currentTime + 0.03, ...mehr);
    },
  };
}

// ---------- Freigabe ----------
// Browser lassen Töne meist erst zu, wenn jemand die Seite einmal angeklickt hat.

const toene = (() => {
  let ctx = null, werk = null, an = false;
  const Art = window.AudioContext || window.webkitAudioContext;
  const laeuft = () => ctx !== null && ctx.state === "running";
  const auffrischen = () => document.querySelectorAll(".tonfreigabe").forEach((k) => { k.hidden = !an || laeuft(); });
  function wecken() {
    if (!an || laeuft() || !Art) return;
    if (!ctx) {
      ctx = new Art();
      werk = klangwerk(ctx);
      ctx.onstatechange = auffrischen;
    }
    ctx.resume().catch(() => {});
  }
  for (const e of ["click", "keydown"]) document.addEventListener(e, wecken);
  document.addEventListener("visibilitychange", () => { if (!document.hidden) wecken(); });
  return {
    schalten(neu) {
      if (an === Boolean(neu)) return;
      an = Boolean(neu);
      if (an) wecken(); else if (werk) werk.still();
    },
    // Gesperrte Töne fallen aus, sie sollen nicht später gesammelt nachkommen
    spielen(name, ...mehr) { if (an && laeuft()) werk.spielen(name, ...mehr); },
    still() { if (werk) werk.still(); },
    freigabe: () => Art && el("button", { type: "button", class: "tonfreigabe", hidden: !an || laeuft() }, "🔊 Töne einschalten"),
  };
})();
