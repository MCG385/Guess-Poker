# Guess Poker v3

Ein deutschsprachiges Schätzfragen-Pokerspiel für 2–8 Personen im Terminal. Jeder startet mit 1.000 Chips. Schätzungen sind verdeckt; nach jeder Setzrunde folgt ein Vergleichshinweis. Die kleinste absolute Abweichung gewinnt den Pot unter den verbliebenen Spielern.

## Starten (64-Bit x86)

Windows: ZIP entpacken und `Windows/GuessPoker.exe` starten (unsigniert).

Ubuntu: im entpackten Projektordner:

```bash
chmod +x Ubuntu/GuessPoker
./Ubuntu/GuessPoker
```

## Multiplayer

1. Host wählt Online-Lobby hosten, gibt Name und Spielerzahl ein und teilt den Lobby-Code privat.
2. Mitspieler wählen Online-Lobby beitreten und geben den Code ein.
3. Sobald alle verbunden sind, beginnt das Spiel. Alternativ LAN-Modus mit Host-IP und TCP-Port 7777.

Online verwendet den öffentlichen MQTT-Testbroker `broker.emqx.io:8883` über TLS. Kein eigener Server, keine Portfreigabe normalerweise erforderlich. Kein echtes P2P, keine Ende-zu-Ende-Verschlüsselung, keine garantierte Verfügbarkeit oder Authentifizierung. Andere Broker-Nutzer können Nachrichten möglicherweise lesen oder manipulieren. Nur für private Tests ohne echte Geldeinsätze. Host muss verbunden bleiben.

## Fragen

1.587 deutsche Fragen mit je drei Vergleichshinweisen; pro Partie bis zu zehn zufällig ausgewählte Fragen. Der Pool enthält automatisch generierte geografische und mathematische Fragen, keine vollständig redaktionell geprüfte Datenbank. Quellenangaben stehen in den JSON-Einträgen. Antworten sind in den Binärdateien enthalten.

`Source/questions.json` ist der eingebettete Standardpool. Optional kann eine eigene `questions.json` neben die ausführbare Datei gelegt werden; der Host lädt diese beim Spielstart ohne Neukompilierung. Jeder Eintrag benötigt `question`, numerisches `answer` und drei Strings in `hints`.

## Selbst bauen

Go gemäß `Source/go.mod` installieren. Keine externen Go-Bibliotheken erforderlich.

```bash
cd Source
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../Ubuntu/GuessPoker .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o ../Windows/GuessPoker.exe .
```

## Teststand

Beide Builds erfolgreich; Linux-Startmenü geprüft. Fragenanzahl, eindeutige Fragetexte und drei Hinweise je Frage geprüft. Windows-Ausführung und vollständige LAN-/Internet-Partie nicht getestet. Keine Lizenz festgelegt.

## v4 – Terminal-Pokertisch
ANSI-Farben, Spielerplätze, aktiver Spieler, Pot, Gebot und drei verdeckte Hinweise. Schätzungen werden einmal pro Frage angenommen und danach beim Host gesperrt. C = Check/Call, R = Raise (+20), F = Fold; jeweils mit Enter. Maximal drei Raises je Setzrunde; kein All-in/Sidepot. Host bestätigt die nächste Frage mit Enter. Online weiterhin experimentell über öffentlichen MQTT-Broker. Windows-Laufzeit und Internet nicht getestet. Empfohlen: Terminal mit mindestens 70 Spalten. Keine Animationen oder automatische Größenanpassung in diesem Build.
