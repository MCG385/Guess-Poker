# ♠ Guess Poker v5 – Casino Overhaul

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

87 ausgewählte deutsche Allgemeinwissensfragen mit je drei kurzen Vergleichshinweisen; pro Partie standardmäßig zehn zufällig ausgewählte Fragen. Schwerpunkte sind bekannte Personen, Bauwerke, Sport, Filme, Geschichte und Natur. Ungefähre Werte sind als solche gekennzeichnet; die Antworten wurden nicht einzeln anhand externer Quellen verifiziert. Antworten sind in den Binärdateien enthalten.

`Source/questions.json` ist der eingebettete Standardpool. Optional kann eine eigene `questions.json` neben die ausführbare Datei gelegt werden; der Host lädt diese beim Spielstart ohne Neukompilierung. Jeder Eintrag benötigt `question`, numerisches `answer` und drei Strings in `hints`.

### Eigene Fragen hinzufügen (ohne Neukompilierung)

1. Kopiere `Source/questions.json` in den Ordner der ausführbaren Datei: unter Windows nach `Windows/questions.json`, unter Ubuntu nach `Ubuntu/questions.json`.
2. Öffne diese Kopie in einem Texteditor (z. B. VS Code oder nano).
3. Ergänze vor der abschließenden eckigen Klammer einen neuen Eintrag. Trenne ihn vom vorherigen Eintrag mit einem Komma.
4. Speichere die Datei als UTF-8 und starte eine neue Lobby als Host. Nur der Host benötigt den angepassten Fragenpool.

Beispiel für eine vollständige kleine JSON-Datei:

```json
[
  {
    "question": "Wie viele Knochen hat ein erwachsener Mensch typischerweise?",
    "answer": 206,
    "hints": [
      "Mehr als – Wie viele Felder hat ein Schachbrett?",
      "Weniger als – Wie viele Tage hat ein normales Kalenderjahr?",
      "Mehr als – Wie viele Mitgliedstaaten hat die UNO seit 2011?"
    ]
  },
  {
    "question": "Wie viele Minuten hat ein Tag?",
    "answer": 1440,
    "hints": [
      "Mehr als ein normales Kalenderjahr Tage hat.",
      "Weniger als ein Tag Sekunden hat.",
      "Weniger als zwei Tage zusammen Minuten haben."
    ]
  }
]
```

| Feld | Bedeutung |
| --- | --- |
| `question` | Fragetext inklusive Einheit, falls nötig |
| `answer` | Richtige Antwort als Zahl, ohne Anführungszeichen oder Einheit |
| `hints` | Genau drei Hinweise als Texte |
| `category`, `source` | Optionale Angaben zur Kategorie und Quelle |

Dezimalzahlen verwenden einen Punkt (z. B. `12.5`). JSON erlaubt keine Kommentare und kein Komma nach dem letzten Eintrag. Hinweise sollen echte Wissensvergleiche sein, deren Zahlenwert nicht direkt genannt wird. Prüfe, dass alle Vergleiche stimmen, und mache spätere Hinweise möglichst präziser.

Unter Ubuntu kannst du die JSON-Syntax prüfen:

```bash
python3 -m json.tool Ubuntu/questions.json > /dev/null
```

Eine externe Datei ersetzt den gesamten Standardpool, sie wird nicht automatisch ergänzt. Deshalb zuerst den vorhandenen Pool kopieren, wenn du Fragen hinzufügen statt ersetzen möchtest. Ohne externe Datei nutzt das Spiel den eingebetteten Pool. Ungültiges JSON, ein leerer Pool oder Fragen ohne genau drei Hinweise führen zum Abbruch. Die Anzahl der Fragen wird beim Hosten eingestellt (1–87, begrenzt durch den verfügbaren Pool).

### Fragen zum Standardpool beitragen

Bearbeite `Source/questions.json`, prüfe deine neuen Fragen und reiche die Änderung als Pull Request ein oder committe sie direkt, wenn du Schreibrechte hast. Damit Änderungen auch in den eingebetteten Standardpool der EXE und Linux-Datei gelangen, müssen diese neu gebaut werden.

## Selbst bauen

Go gemäß `Source/go.mod` installieren. Keine externen Go-Bibliotheken erforderlich.

```bash
cd Source
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../Ubuntu/GuessPoker .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o ../Windows/GuessPoker.exe .
```

## v5 – Neue Einstellungen und Bedienung

Beim Hosten können Startchips, Grundeinsatz, Mindest-Raise und Fragenanzahl eingestellt werden. Enter übernimmt den Standardwert. Beim Raise wird der zusätzliche Betrag abgefragt; X bricht die Betragseingabe ab. Der Höchstbetrag berücksichtigt die verfügbaren Chips der übrigen aktiven Spieler. Weiterhin maximal drei Raises je Setzrunde, kein All-in mit Sidepots. Eingaben werden mit Enter bestätigt.

Die neue ANSI-Oberfläche zeigt den grünen Tisch, goldene Pot-Anzeige, farbige Spielerplätze und den eigenen Platz unten. Empfohlen sind mindestens 80 Spalten. Die v5-Änderungen sind noch nicht kompiliert oder im Multiplayer getestet; vorhandene Binärdateien können noch v4 sein. Pfeiltastensteuerung, Animationen und automatische Größenanpassung sind noch nicht implementiert.

## Teststand

Beide Builds erfolgreich; Linux-Startmenü geprüft. Fragenanzahl, eindeutige Fragetexte und drei Hinweise je Frage geprüft. Windows-Ausführung und vollständige LAN-/Internet-Partie nicht getestet. Keine Lizenz festgelegt.

## v4 – Terminal-Pokertisch
ANSI-Farben, Spielerplätze, aktiver Spieler, Pot, Gebot und drei verdeckte Hinweise. Schätzungen werden einmal pro Frage angenommen und danach beim Host gesperrt. C = Check/Call, R = Raise mit frei wählbarem Betrag, F = Fold; jeweils mit Enter. Maximal drei Raises je Setzrunde; kein All-in/Sidepot. Host bestätigt die nächste Frage mit Enter. Online weiterhin experimentell über öffentlichen MQTT-Broker. Windows-Laufzeit und Internet nicht getestet. Empfohlen: Terminal mit mindestens 70 Spalten. Keine Animationen oder automatische Größenanpassung in diesem Build.
