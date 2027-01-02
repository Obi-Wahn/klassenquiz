"use strict";
// Ein ganzer Durchlauf im echten Browser: Quiz schreiben, spielen, Siegerehrung, üben.
//   npm install --no-save playwright && npx playwright install chromium && node tests/browser/durchlauf.cjs
const { chromium } = require("playwright");
const { execFileSync, spawn } = require("node:child_process");
const assert = require("node:assert/strict");
const fs = require("node:fs"), os = require("node:os"), path = require("node:path");

const wurzel = path.join(__dirname, "..", ".."), port = process.env.PORT || "8611", basis = "http://localhost:" + port;
const ordner = fs.mkdtempSync(path.join(os.tmpdir(), "klassenquiz-"));
const programm = path.join(ordner, process.platform === "win32" ? "quiz.exe" : "quiz"), daten = path.join(ordner, "daten");
const quizDatei = (name) => fs.readFileSync(path.join(daten, "quizze", name), "utf8");

async function schritt(name, tun) {
  try { await tun(); console.log("ok   " + name); } catch (e) { console.log("FEHLER bei: " + name); throw e; }
}

(async () => {
  execFileSync("go", ["build", "-o", programm, "."], { cwd: wurzel, stdio: "inherit" });
  execFileSync(programm, ["-daten", daten, "-pin-stdin"], { input: "4711\n" });
  const server = spawn(programm, ["-daten", daten, "-port", port, "-kein-browser"], { stdio: "ignore" });
  const browser = await chromium.launch();
  try {
    for (let i = 0; ; i++) {
      if (await fetch(basis + "/api/info").then((a) => a.ok, () => false)) break;
      assert(i < 50, "Der Server startet nicht");
      await new Promise((f) => setTimeout(f, 100));
    }
    const schief = [];
    const seite = async (pfad, optionen, kontext) => {
      const s = await (kontext || await browser.newContext({ viewport: { width: 1100, height: 900 }, reducedMotion: "reduce", ...optionen })).newPage();
      s.setDefaultTimeout(process.env.CI ? 15000 : 5000);
      s.on("pageerror", (e) => schief.push(pfad + ": " + e.message));
      s.on("dialog", (d) => d.accept());
      await s.goto(basis + pfad);
      return s;
    };
    const lehrer = await seite("/lehrkraft");
    const knopf = (s, name, genau = true) => s.getByRole("button", { name, exact: genau });
    const liste = () => lehrer.locator(".fragenliste .text").allTextContents();
    const speichern = async () => { await knopf(lehrer, "Speichern").click(); await lehrer.getByText("✓ Gespeichert").waitFor(); };

    await schritt("Anmelden", async () => {
      await lehrer.fill("#pin", "4711");
      await knopf(lehrer, "Anmelden").click();
      await lehrer.getByText("Deine Quizze").waitFor();
    });

    await schritt("Neues Quiz mit Erklärung", async () => {
      await lehrer.goto(basis + "/lehrkraft/editor");
      await lehrer.fill("#titel", "Probe");
      await lehrer.click("#dazu"); await lehrer.click("#art-wahr-falsch");
      await lehrer.getByLabel("Frage", { exact: true }).fill("Wale sind Fische.");
      await lehrer.getByLabel("falsch", { exact: true }).check();
      await lehrer.getByLabel("Erklärung (freiwillig)").fill("Wale sind Säugetiere.");
    });

    await schritt("Entwurf übersteht das Neuladen", async () => {
      await lehrer.getByText("Entwurf gesichert").waitFor();
      await lehrer.reload();
      await lehrer.locator(".fragenliste").getByText("Wale sind Fische.").waitFor();
      assert.equal(await lehrer.getByLabel("Erklärung (freiwillig)").inputValue(), "Wale sind Säugetiere.");
      await lehrer.goto(basis + "/lehrkraft");
      await lehrer.getByRole("link", { name: "Probe weiterschreiben" }).click();
      await lehrer.locator(".fragenliste").getByText("Wale sind Fische.").click();
    });

    await schritt("Duplizieren", async () => {
      await knopf(lehrer, "Duplizieren").click();
      await lehrer.getByLabel("Frage", { exact: true }).fill("Haie sind Fische.");
      await lehrer.getByLabel("wahr", { exact: true }).check();
      await lehrer.getByLabel("Erklärung (freiwillig)").fill("");
      assert.deepEqual(await liste(), ["Wale sind Fische.", "Haie sind Fische."]);
    });

    await schritt("Fragen aus einem anderen Quiz", async () => {
      await lehrer.click("#ausQuiz");
      await lehrer.selectOption("#quizwahl", "beispiel-allgemeinwissen.txt");
      await lehrer.locator(".pool li", { hasText: "Australien" }).getByRole("checkbox").check();
      await knopf(lehrer, "1 Frage übernehmen").click();
      assert.match((await liste())[2], /Australien/);
    });

    await schritt("Fragen ziehen", async () => {
      const mitte = async (n, was) => { const b = await lehrer.locator(".fragenliste li").nth(n).locator(was).boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; };
      const [x, y] = await mitte(2, ".griff"), [, ziel] = await mitte(0, ".griff");
      await lehrer.mouse.move(x, y); await lehrer.mouse.down();
      await lehrer.mouse.move(x, ziel - 12, { steps: 6 }); await lehrer.waitForTimeout(60);
      await lehrer.mouse.up();
      assert.match((await liste())[0], /Australien/);
      await speichern();
      const text = quizDatei("quiz-probe.txt");
      assert(text.indexOf("Australien") < text.indexOf("Wale") && text.indexOf("Wale") < text.indexOf("Haie"), text);
      assert.match(text, /Falsch\nErklärung: Wale sind Säugetiere\./);
      assert.equal(await lehrer.evaluate(() => Object.keys(localStorage).filter((k) => k.includes("entwurf")).length), 0);
    });

    await schritt("Entwurf eines gespeicherten Quiz", async () => {
      await lehrer.fill("#titel", "Probe neu").catch(async () => { await lehrer.getByText("Titel und Einstellungen").click(); await lehrer.fill("#titel", "Probe neu"); });
      await lehrer.getByText("Entwurf gesichert").waitFor();
      await lehrer.reload();
      await lehrer.getByText("Hier liegt noch ein Entwurf").waitFor();
      await knopf(lehrer, "Entwurf verwerfen und Quiz öffnen").click();
      await lehrer.locator(".speicherkopf .name", { hasText: /^Probe/ }).waitFor();
      // Ändert sich die Datei inzwischen, überschreibt der Entwurf sie nicht
      await lehrer.getByText("Titel und Einstellungen").click();
      await lehrer.fill("#titel", "Alt");
      await lehrer.getByText("Entwurf gesichert").waitFor();
      fs.appendFileSync(path.join(daten, "quizze", "quiz-probe.txt"), "# später\n");
      await lehrer.reload();
      await knopf(lehrer, "Entwurf weiterschreiben").click();
      await speichern();
      assert.match(quizDatei("quiz-alt-entwurf.txt"), /Titel: Alt \(Entwurf\)/);
      assert.match(quizDatei("quiz-probe.txt"), /Titel: Probe\n[^]*später/);
    });

    await schritt("KI-Vorlage und Antwort aus dem Chat", async () => {
      await lehrer.goto(basis + "/lehrkraft/editor?ansicht=text");
      await knopf(lehrer, "KI-Vorlage").click();
      await lehrer.fill("#ki-thema", "Wale");
      for (const art of ["Reihenfolge", "Zeitstrahl", "Zuordnen"]) await lehrer.getByLabel(art, { exact: true }).check();
      const vorlage = await lehrer.inputValue("#ki-text");
      assert.match(vorlage, /Thema: Wale\n/);
      await knopf(lehrer, "Vorlage kopieren").click();
      await lehrer.getByText("✓ Vorlage kopiert").waitFor();
      // Alle Beispiele der Vorlage liest das Programm auch wirklich
      const beispiele = [...vorlage.matchAll(/Beispiel:\n([^]*?Erklärung: …)/g)].map((m) => m[1]);
      assert.equal(beispiele.length, 7);
      await lehrer.fill("#quiztext", "```text\nTitel: KI\n\n" + beispiele.join("\n\n") + "\n```");
      await lehrer.getByText("✓ 7 Fragen erkannt").waitFor();
      await lehrer.getByText("Entwurf gesichert").waitFor();
      await lehrer.reload();
      assert.match(await lehrer.inputValue("#quiztext"), /Titel: KI/);
      await speichern();
    });

    const kind = await seite("/schueler", { viewport: { width: 1080, height: 735 }, hasTouch: true });
    const zweites = await seite("/schueler", { viewport: { width: 390, height: 760 } });
    const beamer = await seite("/beamer", { viewport: { width: 1280, height: 720 } });
    // Die Seite nimmt ein Tippen direkt nach einem Wechsel absichtlich nicht an
    const weiter = async (name) => { await knopf(lehrer, name).waitFor(); await lehrer.waitForTimeout(550); await knopf(lehrer, name).click(); };
    await schritt("Spielen, mit Neuladen mitten in der Frage", async () => {
      await lehrer.goto(basis + "/lehrkraft");
      await knopf(lehrer, "Probe starten").click();
      const code = await lehrer.locator(".code").textContent();
      for (const [s, name] of [[kind, "Mia"], [zweites, "Ben"]]) {
        await s.fill("#code", code); await s.fill("#name", name);
        await knopf(s, "Mitmachen").click();
        await s.getByText("Du bist dabei!").waitFor();
      }
      await weiter("Erste Frage zeigen");
      await kind.getByRole("button", { name: /Canberra/ }).click();
      await kind.getByText("Antwort ist angekommen").waitFor();
      await kind.reload();
      await kind.getByText("Antwort ist angekommen").waitFor(); // die Antwort steht noch
      assert.equal(await beamer.getByText("Erklärung:").count(), 0);
      await zweites.getByRole("button", { name: /Sydney/ }).click();
      await weiter("Auflösen");
      for (const s of [kind, zweites, beamer, lehrer]) await s.getByText("Erklärung:").waitFor();
      await kind.getByText("Richtig!").waitFor();
      await zweites.getByText("Leider falsch").waitFor();
      await weiter("Zwischenstand zeigen");
      await beamer.getByText("Zwischenstand").waitFor();
      for (const letzte of [false, true]) {
        await weiter("Nächste Frage");
        await weiter("Auflösen");
        if (!letzte) await weiter("Zwischenstand zeigen");
      }
    });

    await schritt("Siegerehrung und Üben", async () => {
      await weiter("Siegerehrung: Platz 1 zeigen"); // Ben hat keine Punkte
      await weiter("Tabelle zeigen");
      await beamer.getByText("Herzlichen Glückwunsch!").waitFor();
      await zweites.getByRole("button", { name: "Alle Fragen üben" }).click();
      await zweites.getByRole("button", { name: /Canberra/ }).click();
      await zweites.getByText("Richtig!").waitFor();
      await zweites.getByText("Erklärung:").waitFor();
    });

    await schritt("Sechs Antworten im Editor", async () => {
      await lehrer.goto(basis + "/lehrkraft/editor");
      await lehrer.fill("#titel", "Sechs");
      await lehrer.click("#dazu"); await lehrer.click("#art-auswahl");
      await lehrer.getByLabel("Frage", { exact: true }).fill("Welche Zahlen sind Primzahlen?");
      await knopf(lehrer, "＋ Antwort").click(); await knopf(lehrer, "＋ Antwort").click();
      assert.equal(await knopf(lehrer, "＋ Antwort").count(), 0);
      for (const [i, z] of ["2", "4", "9", "11", "15", "21"].entries()) await lehrer.getByLabel("Antwort " + "ABCDEF"[i], { exact: true }).fill(z);
      for (const b of "AD") await lehrer.getByLabel("Antwort " + b + " ist richtig").check();
      await speichern();
      const text = quizDatei("quiz-sechs.txt");
      assert.match(text, /\+ 2\n- 4\n- 9\n\+ 11\n- 15\n- 21/);
      fs.writeFileSync(path.join(daten, "quizze", "quiz-sechs.txt"), text + "\nFrage: Was ist zu sehen?\nBild: probe.png\nAufdecken: von Hand\nLösung: Demo\n");
      fs.copyFileSync(path.join(wurzel, "docs", "bilder", "demo.png"), path.join(daten, "quizze", "bilder", "probe.png"));
    });

    await schritt("Unvollständige Auswahl, Lösung nur für eine Frage, wieder hereinkommen", async () => {
      await lehrer.goto(basis + "/lehrkraft");
      await knopf(lehrer, "Fertig, Ergebnisse löschen").click();
      await knopf(lehrer, "Wirklich beenden, obwohl noch geübt wird?").click();
      await knopf(lehrer, "Sechs starten").click();
      const code = await lehrer.locator(".code").textContent();
      const beitreten = async (s) => { await s.fill("#code", code); await s.fill("#name", "Mia"); await knopf(s, "Mitmachen").click(); };
      await beitreten(kind);
      await kind.getByText("Du bist dabei!").waitFor();
      await weiter("Erste Frage zeigen");
      assert.equal(await kind.getByText("Noch nicht abgeschickt!").count(), 0);
      await kind.locator(".antwort", { hasText: "11" }).click();
      await kind.getByText("Noch nicht abgeschickt!").waitFor();
      await knopf(kind, "Antwort abschicken").click();
      await kind.getByText("Antwort ist angekommen").waitFor();

      // Anderer Browser: Der Name ist vergeben, die Lehrkraft lässt Mia mit ihrer Antwort herein
      const neues = await seite("/schueler", { viewport: { width: 390, height: 760 } });
      await beitreten(neues);
      await knopf(neues, "Das bin ich, ich war schon dabei").click();
      await neues.getByText("Sag deiner Lehrkraft Bescheid").waitFor();
      await knopf(lehrer, "Mia ablehnen").click();
      await neues.getByText("Als Mia geht es gerade nicht").waitFor();
      await beitreten(neues);
      await knopf(neues, "Das bin ich, ich war schon dabei").click();
      await lehrer.getByText("gerade noch auf einem anderen Gerät").waitFor();
      await knopf(lehrer, "Mia hereinlassen").click();
      await neues.getByText("Antwort ist angekommen").waitFor();
      await kind.getByText("Mitmachen beim Quiz").waitFor();

      await knopf(lehrer, "Lösung nur hier zeigen").click();
      await lehrer.locator(".vorab").getByText("✓ A 2, D 11").waitFor();
      await weiter("Auflösen");
      await neues.getByText("Noch nicht vollständig: 1 von 2 gefunden").waitFor();
      await neues.getByText("fehlt bei dir").waitFor();
      await weiter("Zwischenstand zeigen"); await weiter("Nächste Frage");
      await knopf(lehrer, "Lösung nur hier zeigen").waitFor();
      await lehrer.getByText("1 von 16 Teilen sichtbar").waitFor();
      await knopf(lehrer, "Nächstes Teil zeigen").dblclick();
      await lehrer.getByText("2 von 16 Teilen sichtbar").waitFor();
      await lehrer.waitForTimeout(300);
      assert.equal(await lehrer.getByText("2 von 16 Teilen sichtbar").count(), 1);
    });

    await schritt("Zeitstrahl: im Editor anlegen, mit und ohne Jahreszahlen spielen", async () => {
      await lehrer.goto(basis + "/lehrkraft/editor");
      await lehrer.fill("#titel", "Strahl");
      for (const mit of [true, false]) {
        await lehrer.click("#dazu"); await lehrer.click("#art-zeitstrahl");
        await lehrer.getByLabel("Frage", { exact: true }).fill(mit ? "Was geschah wann?" : "Was war zuerst?");
        for (const [i, [zeit, was]] of [["1492", "Kolumbus"], ["1517", "Luther"], ["1789", "Revolution"]].entries()) {
          await lehrer.getByLabel("Zeitangabe " + (i + 1), { exact: true }).fill(zeit);
          await lehrer.getByLabel("Ereignis " + (i + 1), { exact: true }).fill(was);
        }
        if (!mit) await lehrer.getByLabel(/^nur Ereignisse/).check();
      }
      await speichern();
      const zeilen = "1. 1492 = Kolumbus\n2. 1517 = Luther\n3. 1789 = Revolution\n";
      const text = quizDatei("quiz-strahl.txt");
      assert(text.includes("Zeitstrahl: mit Jahreszahlen\n" + zeilen) && text.includes("Zeitstrahl: nur Ereignisse\n" + zeilen), text);

      await lehrer.goto(basis + "/lehrkraft");
      await knopf(lehrer, "Quiz abbrechen").click();
      await knopf(lehrer, "Wirklich abbrechen und alles löschen?").click();
      await knopf(lehrer, "Strahl starten").click();
      await kind.fill("#code", await lehrer.locator(".code").textContent()); await kind.fill("#name", "Mia");
      await knopf(kind, "Mitmachen").click();
      await kind.getByText("Du bist dabei!").waitFor();
      await weiter("Erste Frage zeigen");
      await kind.getByText("Was geschah hier? 1492").waitFor();
      await beamer.getByText("1492").waitFor();
      await knopf(kind, "1789: noch offen").click(); // eine Stelle selbst wählen
      await knopf(kind, "Revolution").click();
      await knopf(kind, "Kolumbus").click(); // der letzte Platz ergibt sich
      await knopf(kind, "1517: Luther, wieder herausnehmen").waitFor();
      await kind.getByText("Noch nicht abgeschickt!").waitFor();
      await knopf(kind, "Antwort abschicken").click();
      await kind.getByText("Antwort ist angekommen").waitFor();
      assert.equal(await kind.getByText("Noch nicht abgeschickt!").count(), 0);
      await weiter("Auflösen");
      await kind.getByText("Richtig!").waitFor();
      await weiter("Zwischenstand zeigen"); await weiter("Nächste Frage");
      await kind.getByText("Was kommt hierhin? Platz 1").waitFor();
      for (const s of [kind, beamer]) assert.equal(await s.getByText("1492").count(), 0);
      await knopf(kind, "Luther").click(); await knopf(kind, "Kolumbus").click();
      await knopf(kind, "Antwort abschicken").click();
      await kind.getByText("Antwort ist angekommen").waitFor();
      await weiter("Auflösen");
      await kind.getByText("Teilweise richtig: 1 von 3").waitFor();
      for (const s of [kind, beamer, lehrer]) await s.getByText("1492", { exact: true }).waitFor();
    });
    assert.deepEqual(schief, []);
  } finally {
    await browser.close();
    server.kill();
    await new Promise((f) => (server.exitCode !== null || server.signalCode ? f() : server.once("exit", f)));
    fs.rmSync(ordner, { recursive: true, force: true });
  }
})().catch((e) => { console.error(e); process.exit(1); });
