"use strict";
// Töne für den Beamer. Der Browser rechnet sie selbst aus, es gibt also keine Tondateien und keine fremden Rechte.

// Baut die Klänge auf einem AudioContext auf
function klangwerk(ctx) {
  const summe = ctx.createDynamicsCompressor(); // fängt Spitzen ab, wenn viel gleichzeitig klingt
  const laut = ctx.createGain();
  laut.gain.value = 0.75;
  laut.connect(summe).connect(ctx.destination);
  const rauschen = ctx.createBuffer(1, ctx.sampleRate, ctx.sampleRate);
  const werte = rauschen.getChannelData(0);
  for (let i = 0; i < werte.length; i++) werte[i] = Math.random() * 2 - 1;
  let spur = null; // alles, was zum laufenden Klang gehört

  function huelle(start, dauer, staerke, anstieg) {
    const g = ctx.createGain();
    g.gain.setValueAtTime(0.0001, start);
    g.gain.linearRampToValueAtTime(staerke, start + anstieg);
    g.gain.exponentialRampToValueAtTime(0.0001, start + dauer);
    g.connect(spur);
    return g;
  }
  function note(hoehe, start, dauer, staerke, welle = "triangle") {
    const o = ctx.createOscillator();
    o.type = welle;
    o.frequency.value = 440 * 2 ** ((hoehe - 69) / 12); // 60 = c'
    o.connect(huelle(start, dauer, staerke, 0.008));
    o.start(start);
    o.stop(start + dauer);
  }
  // Blechbläser: zwei leicht verstimmte Sägezähne, der Filter öffnet sich beim Anblasen
  function blech(hoehe, start, dauer, staerke) {
    const filter = ctx.createBiquadFilter();
    filter.type = "lowpass";
    filter.frequency.setValueAtTime(500, start);
    filter.frequency.linearRampToValueAtTime(2600, start + 0.06);
    filter.frequency.linearRampToValueAtTime(1300, start + dauer);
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
  const becken = (start, dauer, staerke) => zischen(start, dauer, staerke, "highpass", 5000, 7000);

  const klaenge = {
    // Neue Frage: ein Wischen, dann drei Töne aufwärts
    frage(t) {
      zischen(t, 0.5, 0.35, "bandpass", 300, 3500, 0.3);
      [67, 72, 76].forEach((h, i) => note(h, t + 0.35 + i * 0.1, 0.6, 0.35));
    },
    // Trommelwirbel, der lauter wird
    trommel(t, sekunden) {
      const schlaege = Math.round(sekunden * 20);
      for (let i = 0; i < schlaege; i++) {
        const wann = t + i / 20, staerke = 0.12 + 0.4 * (i / schlaege) ** 2;
        zischen(wann, 0.09, staerke, "bandpass", 1800, 900);
        note(i % 2 ? 45 : 43, wann, 0.1, staerke * 0.8, "sine");
      }
    },
    loesung(t) {
      becken(t, 1.2, 0.2);
      [72, 76, 79, 84].forEach((h, i) => note(h, t + i * 0.07, 1.3, 0.3));
      note(48, t, 1, 0.3);
    },
    // Zwischenstand: je Platz ein Ton, von unten nach oben
    stand(t, plaetze) {
      const leiter = [72, 74, 76, 79, 81, 84].slice(-Math.max(1, plaetze));
      leiter.forEach((h, i) => { note(h, t + i * 0.16, 0.5, 0.3); zischen(t + i * 0.16, 0.05, 0.12, "highpass", 3000, 5000); });
    },
    platz3(t) {
      becken(t, 1, 0.2);
      [[67, 0], [67, 0.16], [72, 0.32]].forEach(([h, d]) => blech(h, t + d, d === 0.32 ? 0.9 : 0.18, 0.22));
      blech(64, t + 0.32, 0.9, 0.15);
    },
    platz2(t) {
      becken(t, 1.2, 0.22);
      [[67, 0], [72, 0.16], [76, 0.32]].forEach(([h, d]) => blech(h, t + d, d === 0.32 ? 1.1 : 0.18, 0.22));
      [67, 72].forEach((h) => blech(h, t + 0.32, 1.1, 0.14));
    },
    // Die große Fanfare
    platz1(t) {
      becken(t, 1.4, 0.25);
      [[67, 0, 0.13], [67, 0.15, 0.13], [67, 0.3, 0.13], [72, 0.45, 0.42], [67, 0.9, 0.2], [72, 1.12, 0.2], [76, 1.34, 0.2]]
        .forEach(([h, d, l]) => { blech(h, t + d, l + 0.08, 0.22); blech(h - 12, t + d, l + 0.08, 0.12); });
      becken(t + 1.6, 2.6, 0.32);
      [60, 67, 72, 76, 79].forEach((h) => blech(h, t + 1.6, 2.2, 0.13));
      [84, 88, 91, 96, 91, 96].forEach((h, i) => note(h, t + 1.75 + i * 0.12, 0.8, 0.12));
      note(36, t + 1.6, 1.8, 0.4, "sine");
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
