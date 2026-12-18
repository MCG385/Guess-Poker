# ♠ Guess Poker – Casino Edition (v4)

Deutschsprachiges Schätzfragen-Poker für 2–8 Personen im Terminal. Gespielt wird ausschließlich mit virtuellen Chips.

> Status: Die Dokumentation ist veröffentlicht. Der vollständige v4-Quellcode und die Fragendatenbank müssen noch in dieses Repository übertragen werden.

## Spielregeln

- 1.000 Startchips, 20 Chips Grundeinsatz pro Frage.
- Jeder gibt einmal eine verdeckte Schätzung ab. Danach ist sie gesperrt.
- Vier Setzrunden, dazwischen drei Vergleichshinweise.
- `C`: Check oder Call, `R`: Raise um 20 Chips, `F`: Fold (jeweils Enter).
- Maximal drei Raises pro Setzrunde. Kein All-in oder Sidepot.
- Die kleinste absolute Abweichung gewinnt; bei Gleichstand wird geteilt. Bleibt nur ein Spieler übrig, gewinnt er den Pot.

## Starten (v4-Paket, x86-64)

Windows: `Windows/GuessPoker.exe` im Windows Terminal starten. Die Datei ist unsigniert.

Ubuntu:

```bash
chmod +x Ubuntu/GuessPoker
./Ubuntu/GuessPoker
```

Empfohlen: dunkles Terminal mit mindestens 70 Spalten.

## Multiplayer

Online: Host erstellt eine Lobby und teilt den Code privat. Mitspieler wählen Online-Lobby beitreten. LAN: Host-IP und TCP-Port 7777 verwenden.

Online verwendet einen öffentlichen MQTT-Testbroker (`broker.emqx.io:8883`, TLS). Kein eigener dedizierter Server nötig, aber kein echtes P2P und keine Ende-zu-Ende-Verschlüsselung oder zuverlässige Authentifizierung. Nur für private Tests; Nachrichten können möglicherweise von Dritten gelesen oder manipuliert werden. Der Host muss verbunden bleiben.

## Projektstruktur des v4-Pakets

```text
Source/
  main.go          Spiellogik und LAN
  online.go        MQTT-Transport
  ui.go            Farbige Terminal-Oberfläche
  ansi_linux.go    Linux-Terminal
  ansi_windows.go  Windows-Terminal
  questions.json   Fragenpool
  go.mod
Windows/GuessPoker.exe
Ubuntu/GuessPoker
```

## Build aus dem vollständigen Quellcode

Go 1.23.2 oder neuer, keine externen Go-Bibliotheken.

```bash
cd Source
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../Ubuntu/GuessPoker .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o ../Windows/GuessPoker.exe .
```

## Fragenpool

Das v4-Paket enthält 1.587 Fragen mit jeweils drei Vergleichshinweisen. Ein eigener Pool kann als `questions.json` neben die ausführbare Datei gelegt werden. Einträge benötigen `question`, numerisches `answer` und drei Strings in `hints`. Die automatisch generierten Fragen sind nicht vollständig redaktionell geprüft. Antworten sind in den Binärdateien enthalten.

## Bekannte Einschränkungen

Windows-Laufzeit und vollständige Internet-Partien sind noch nicht verifiziert. Keine Animationen, automatische Größenanpassung oder Sidepots. Eine Lizenz wurde noch nicht festgelegt.
