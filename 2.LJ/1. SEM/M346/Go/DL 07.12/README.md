# M346 Go – 07.12.2026: HTTP für Einsteiger

## Was ist überhaupt das Ziel?

Bis Übung 17 haben wir normale Konsolenprogramme geschrieben. Jetzt bauen wir eigene APIs: Programme, die dauerhaft laufen, über HTTP Anfragen entgegennehmen, diese verarbeiten und Antworten zurücksenden. Genau so kommunizieren auch Webanwendungen und viele Cloud-Dienste.

```mermaid
sequenceDiagram
    participant C as Client (curl, Browser, Go)
    participant S as Go-Server
    C->>S: GET /tempconv?from=C&to=F&temp=31.4
    Note over S: Temperatur berechnen
    S-->>C: 200 OK, 88.52
```

- **Server:** wartet auf Anfragen und verarbeitet sie.
- **Client:** stellt Anfragen und zeigt Antworten an.
- **localhost:** dein eigener Computer, nicht ein externer Cloud-Server.
- **Port:** unterscheidet die Dienste auf demselben Computer.
- **Endpoint:** eine Kombination aus HTTP-Methode und Pfad, z.B. GET /tempconv.
- **API:** die Schnittstelle, über welche Programme miteinander kommunizieren.

## Vorbereitung: Wie starte ich das Ganze?

Du brauchst Go 1.22 oder neuer. Öffne den Ordner DL 07.12 in VS Code und öffne zwei Terminals (am besten Git Bash).

```sh
go version
go build ./...
```

Der Build prüft, ob alle Programme kompilieren. Keine Ausgabe bedeutet normalerweise Erfolg.

**Terminal 1:** Starte den jeweiligen Server, z.B. go run ./ex18. Das Terminal bleibt belegt, weil der Server auf Anfragen wartet. Das ist normal!

**Terminal 2:** Sende die curl-Anfragen oder starte den passenden Go-Client. Beide Terminals müssen im richtigen Ordner sein.

Mit Ctrl+C im ersten Terminal beendest du den Server. Du kannst denselben Port nicht zweimal gleichzeitig belegen. Unter Windows PowerShell ggf. curl.exe anstatt curl verwenden; für time die Git Bash verwenden.

## HTTP-Crashkurs

| Methode | Bedeutung | Beispiel |
|---|---|---|
| GET | Daten lesen | Temperatur berechnen, Adresse abrufen |
| POST | Neue Daten erstellen | Adresse hinzufügen |
| PUT | Daten ersetzen | Adresse ändern |
| DELETE | Daten löschen | Adresse entfernen |

| Statuscode | Bedeutung |
|---|---|
| 200 OK | Anfrage erfolgreich |
| 201 Created | Neuer Datensatz erstellt |
| 204 No Content | Erfolgreich, aber kein Antwortinhalt |
| 400 Bad Request | Ungültige Eingabe |
| 404 Not Found | Ressource nicht gefunden |
| 405 Method Not Allowed | HTTP-Methode für diesen Pfad nicht erlaubt |

curl -i zeigt zusätzlich zu den eigentlichen Daten die HTTP-Header und den Statuscode.

## Übung 18 – Temperaturserver

**Lernziel:** Query-Parameter auslesen, Eingaben prüfen und berechnete Ergebnisse über HTTP zurückgeben.

Terminal 1:
```sh
go run ./ex18
```

Terminal 2:
```sh
curl -i 'http://localhost:1800/tempconv?from=C&to=F&temp=31.4'
curl -i 'http://localhost:1800/tempconv?from=F&to=C&temp=100.0'
curl -i 'http://localhost:1800/tempconv?from=C&to=K&temp=38.5'
curl -i 'http://localhost:1800/tempconv?from=X&to=F&temp=10'
curl -i 'http://localhost:1800/tempconv?from=C&to=F&temp=abc'
```

Erwartet: 200 mit 88.52, 37.78 und 311.65; die letzten zwei Anfragen ergeben 400.

Die erste URL kannst du auch im Browser öffnen.

Was passiert im Code?

1. http.HandleFunc registriert den Handler für GET /tempconv.
2. r.URL.Query() liest die Parameter hinter dem Fragezeichen (from, to, temp).
3. strconv.ParseFloat wandelt den Text in eine Zahl um.
4. Der erste switch rechnet in Celsius um, der zweite in die Zieleinheit.
5. fmt.Fprintf(w, ...) schreibt die Antwort an den Client. fmt.Println würde dagegen nur im Serverterminal ausgeben.
6. http.Error sendet bei falschen Eingaben einen Fehlerstatus.

### Zusatz: eigener Client

Während der Server läuft:
```sh
go run ./ex18-client -from C -to F -temp 31.4
```
Erwartet: 200 OK und 88.52.

flag liest Kommandozeilenargumente. url.Values erzeugt eine korrekt kodierte Query. client.Get sendet die Anfrage. Der Go-Client ersetzt curl, aber der Server bleibt derselbe.

## Übung 19 – FizzBuzz-Server

**Lernziel:** Einen Wert aus dem URL-Pfad lesen, eine Schleife ausführen und mehrere Zeilen zurückgeben.

Terminal 1:
```sh
go run ./ex19
```

Terminal 2:
```sh
curl -i http://localhost:1900/fizzbuzz/20
curl -i http://localhost:1900/fizzbuzz/-1
curl -i http://localhost:1900/fizzbuzz/abc
```

Erwartet beim ersten Aufruf: 20 Zeilen; die dritte ist Fizz, die fünfte Buzz, die fünfzehnte FizzBuzz, die letzte Buzz. Die anderen Aufrufe liefern 400.

Im Unterschied zu Übung 18 steht n direkt im Pfad. Die Route GET /fizzbuzz/{n} besitzt einen Platzhalter. r.PathValue("n") liefert dessen Textwert und strconv.Atoi wandelt ihn in int um. Die Schleife prüft zuerst Teilbarkeit durch 15, dann durch 3 und 5. Dadurch funktioniert auch FizzBuzz.

## Übung 20 – Fibonacci und Caching

**Lernziel:** Rekursion verstehen und erkennen, warum ein Cache wiederholte Berechnungen beschleunigt.

Terminal 1:
```sh
go run ./ex20
```

Terminal 2:
```sh
curl http://localhost:2000/fibonacci/10
time curl http://localhost:2000/fibonacci/40
time curl http://localhost:2000/fibonacci/cached/40
time curl http://localhost:2000/fibonacci/cached/40
curl -i http://localhost:2000/fibonacci/-1
```

Die erste Anfrage liefert 1, 1, 2, 3, 5, 8, 13, 21, 34, 55 (je eine Zahl pro Zeile). Die letzte liefert 400.

Rekursion bedeutet, dass eine Funktion sich selbst aufruft. Hier ist fib(0) = fib(1) = 1; für grössere Indizes gilt fib(n) = fib(n-1) + fib(n-2).

Beispiel fib(4):
```text
fib(4)
├── fib(3)
│   ├── fib(2)
│   │   ├── fib(1) = 1
│   │   └── fib(0) = 1
│   └── fib(1) = 1
└── fib(2)
    ├── fib(1) = 1
    └── fib(0) = 1
```

fib(2) wird mehrfach berechnet. Bei grossen n explodiert die Anzahl der Aufrufe. Mit einer Map werden bereits berechnete Werte gespeichert und wiederverwendet. Der Cache bleibt bis zum Serverneustart erhalten. Ein Mutex schützt ihn vor parallelen Zugriffen.

Vergleiche bei time die real-Zeit (gesamte verstrichene Zeit). Die gecachte Anfrage sollte deutlich schneller sein. Exakte Zeiten hängen vom Computer ab; beim zweiten gecachten Aufruf sind die Werte bereits vorhanden. Beide Endpoints geben dieselbe Zahlenfolge zurück, nicht unterschiedliche Zahlen. Die ungecachte Variante hat eine bewusst gewählte Obergrenze von 45; auch die gecachte Variante ist wegen Integer-Überlauf begrenzt.

## Übung 21 – Adressserver (CRUD)

**Lernziel:** Eine kleine REST-artige API schreiben, die Daten entgegennimmt, speichert, abfragt, ändert und löscht.

CRUD = Create, Read, Update, Delete. Das ist die Grundlage vieler Anwendungen, z.B. Kontaktlisten oder Benutzerverwaltung.

Terminal 1:
```sh
go run ./ex21
```

Terminal 2 (bei frisch gestartetem Server):

### 1. Adresse erstellen (Create)
```sh
curl -i -X POST http://localhost:2100/address -H 'Content-Type: application/json' -d '{"street":"Hauptstrasse","number":"1","zip":"6030","city":"Ebikon"}'
```
Erwartet: 201 Created, Body 0 (der Index der neuen Adresse).

### 2. Adresse lesen (Read)
```sh
curl -i http://localhost:2100/address/0
curl -i http://localhost:2100/address
```
Erwartet: 200 OK, einmal ein JSON-Objekt, einmal eine JSON-Liste mit der Adresse.

### 3. Adresse ersetzen (Update)
```sh
curl -i -X PUT http://localhost:2100/address/0 -H 'Content-Type: application/json' -d '{"street":"Bahnhofstrasse","number":"2","zip":"6003","city":"Luzern"}'
curl -i http://localhost:2100/address/0
```
Erwartet: 204 No Content beim PUT, danach die geänderte Adresse beim GET.

### 4. Adresse löschen (Delete)
```sh
curl -i -X DELETE http://localhost:2100/address/0
curl -i http://localhost:2100/address/0
curl -i http://localhost:2100/address
```
Erwartet: 204, danach 404 und zuletzt 200 mit [].

### 5. Fehler testen
```sh
curl -i -X POST http://localhost:2100/address -H 'Content-Type: application/json' -d 'not-json'
curl -i -X DELETE http://localhost:2100/address/999
```
Erwartet: 400 und 404.

JSON ist ein Textformat zur Übertragung strukturierter Daten. Die Address-Struktur definiert die Felder. json.NewDecoder(r.Body).Decode(&a) wandelt die empfangenen JSON-Daten in eine Go-Struktur um; json.NewEncoder(w).Encode(...) macht den umgekehrten Weg. Ein Slice speichert die Adressen im Arbeitsspeicher. Beim Löschen rücken die nachfolgenden Indizes nach. Nach einem Serverneustart sind die Daten weg (keine Datenbank). Ein Mutex schützt das Slice vor parallelen Zugriffen.

### Zusatz: eigener Adressclient

Starte mit einem leeren Adressserver (oder verwende den tatsächlich ausgegebenen Index):
```sh
go run ./ex21-client -action add -street Hauptstrasse -number 1 -zip 6030 -city Ebikon
go run ./ex21-client -action get -index 0
go run ./ex21-client -action list
go run ./ex21-client -action replace -index 0 -street Bahnhofstrasse -number 2 -zip 6003 -city Luzern
go run ./ex21-client -action remove -index 0
```

Der Client übersetzt die action in die passende HTTP-Methode, erzeugt bei add/replace einen JSON-Body und zeigt Status und Antwort an. Er speichert die Adressen nicht selbst. Der Client kann beendet werden, ohne dass der Server seine Daten verliert.

## Go-Spickzettel

| Code | Bedeutung |
|---|---|
| http.ListenAndServe("localhost:1800", nil) | Server starten |
| http.HandleFunc("GET /tempconv", tempconv) | Route registrieren |
| r.URL.Query().Get("temp") | Query-Parameter auslesen |
| r.PathValue("n") | Pfad-Parameter auslesen |
| strconv.Atoi(text) | String zu int |
| strconv.ParseFloat(text, 64) | String zu float64 |
| fmt.Fprintln(w, value) | HTTP-Antwort schreiben |
| http.Error(w, "Invalid", 400) | Fehlerantwort senden |
| w.WriteHeader(204) | Statuscode ohne Inhalt setzen |
| json.NewDecoder(r.Body).Decode(&a) | JSON aus Anfrage lesen |
| json.NewEncoder(w).Encode(a) | JSON-Antwort senden |
| flag.Parse() | Kommandozeilenparameter verarbeiten |

## Was sollte ich am Ende erklären können?

- Warum braucht es Client und Server?
- Was unterscheidet Query-Parameter von Pfad-Parametern?
- Warum liefert eine falsche Eingabe 400 statt eines Absturzes?
- Warum ist ein Cache schneller als naive Rekursion?
- Welche vier HTTP-Methoden gehören zu CRUD?
- Warum verschwinden Adressen nach dem Neustart?
- Was unterscheidet die Ausgabe mit fmt.Println von einer HTTP-Antwort?

Hinweise zur Musterlösung: Das ursprüngliche Adressbeispiel lag nicht vor; deshalb wurde das JSON-Modell selbst definiert (alle vier Felder sind Strings). Die Testausgaben oben sind erwartete Ergebnisse anhand des Codes, keine ausgeführten Integrationstests.
