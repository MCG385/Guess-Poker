# ♠ Guess Poker – Casino Overhaul

Ein deutschsprachiges Schätzfragen-Pokerspiel im Terminal. Spiele offline gegen Bots oder im Mehrspielermodus mit insgesamt 2–8 Spielern. Standardmäßig startet jeder mit 1.000 Spielchips. Schätzungen sind verdeckt; nach jeder Setzrunde folgt ein Vergleichshinweis. Bei der Auswertung zählt, wie nah die Schätzungen an der richtigen Antwort liegen.

## Download und Start (Linux und Windows, x86-64)

Lade die passende Programmdatei unter [Guess Poker – Latest build](https://github.com/MCG385/Guess-Poker/releases/tag/latest-build) herunter. Unter **Assets** findest du die fertigen Programme. Du brauchst weder das Quellcode-Archiv noch Go.

- **Windows:** `GuessPoker.exe` herunterladen und starten. Die Datei ist nicht signiert.
- **Linux:** `GuessPoker` herunterladen. Öffne ein Terminal im Downloadordner und führe aus:

  ```bash
  chmod +x GuessPoker
  ./GuessPoker
  ```

## Offline gegen Bots spielen

1. Im Hauptmenü **7) Gegen Bots** wählen und deinen Namen eingeben.
2. Die Spielerzahl zählt dich mit: **2** bedeutet du und ein Bot, **8** bedeutet du und sieben Bots.
3. Bei den Einstellungen übernimmt Enter den angezeigten Standardwert. Für eine kurze Proberunde bei **Fragen pro Partie** eine **1** eingeben.
4. Bei **Alle Spieler bereit** mit Enter starten. Du brauchst weder eine Internetverbindung noch einen Lobby-Code.

## Multiplayer

1. Host wählt Online-Lobby hosten, gibt Name und Spielerzahl ein und teilt den Lobby-Code privat.
2. Mitspieler wählen Online-Lobby beitreten und geben den Code ein.
3. Sobald alle verbunden sind, beginnt das Spiel. Alternativ LAN-Modus mit Host-IP und TCP-Port 7777.

Online verwendet den öffentlichen MQTT-Testbroker `broker.emqx.io:8883` über TLS. Kein eigener Server, keine Portfreigabe normalerweise erforderlich. Kein echtes P2P, keine Ende-zu-Ende-Verschlüsselung, keine garantierte Verfügbarkeit oder Authentifizierung. Andere Broker-Nutzer können Nachrichten möglicherweise lesen oder manipulieren. Nur für private Tests ohne echte Geldeinsätze. Host muss verbunden bleiben.

## Fragen

87 ausgewählte deutsche Allgemeinwissensfragen mit je drei kurzen Vergleichshinweisen; pro Partie standardmäßig zehn zufällig ausgewählte Fragen. Schwerpunkte sind bekannte Personen, Bauwerke, Sport, Filme, Geschichte und Natur. Ungefähre Werte sind als solche gekennzeichnet; die Antworten wurden nicht einzeln anhand externer Quellen verifiziert. Antworten sind in den Binärdateien enthalten.

`Source/questions.json` ist der eingebettete Standardpool. Optional kann eine eigene `questions.json` neben die ausführbare Datei gelegt werden; das Spiel lädt diese beim Start einer Partie ohne Neukompilierung. Jeder Eintrag benötigt `question`, numerisches `answer` und drei Strings in `hints`.

### Eigene Fragen hinzufügen (ohne Neukompilierung)

1. Kopiere `Source/questions.json` als `questions.json` in denselben Ordner wie `GuessPoker` oder `GuessPoker.exe`.
2. Öffne diese Kopie in einem Texteditor (z. B. VS Code oder nano).
3. Ergänze vor der abschließenden eckigen Klammer einen neuen Eintrag. Trenne ihn vom vorherigen Eintrag mit einem Komma.
4. Speichere die Datei als UTF-8 und starte eine neue Partie gegen Bots oder als Host. Im Mehrspielermodus braucht nur der Host die Datei.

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
python3 -m json.tool questions.json > /dev/null
```

Eine externe Datei ersetzt den gesamten Standardpool, sie wird nicht automatisch ergänzt. Deshalb zuerst den vorhandenen Pool kopieren, wenn du Fragen hinzufügen statt ersetzen möchtest. Ohne externe Datei nutzt das Spiel den eingebetteten Pool. Ungültiges JSON, ein leerer Pool oder Fragen ohne genau drei Hinweise führen zum Abbruch. Die Anzahl der Fragen wird vor der Partie eingestellt (1–87, begrenzt durch den verfügbaren Pool).

### Fragen zum Standardpool beitragen

Bearbeite `Source/questions.json`, prüfe deine neuen Fragen und reiche die Änderung als Pull Request ein oder committe sie direkt, wenn du Schreibrechte hast. Damit Änderungen auch in den eingebetteten Standardpool der EXE und Linux-Datei gelangen, müssen diese neu gebaut werden.

## Selbst bauen

GitHub Actions baut mit Go 1.24. Die Abhängigkeiten stehen in `Source/go.mod` und werden beim Bauen bei Bedarf heruntergeladen.

```bash
cd Source
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../Ubuntu/GuessPoker .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o ../Windows/GuessPoker.exe .
```

## Teststand

GitHub Actions führt die Go-Tests unter Linux aus und baut die Programme für Linux und Windows (x86-64). Der Workflow testet keine vollständige interaktive Partie unter Windows und keine vollständige LAN- oder Online-Partie.
