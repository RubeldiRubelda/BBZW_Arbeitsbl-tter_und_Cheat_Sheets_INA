# M346 Go – 07.12.2026

Go 1.22 oder neuer (HTTP-Routing mit PathValue). Jede Übung hat ein eigenes main-Paket.

`go build ./...` im Ordner DL 07.12.

| Übung | Start | Beispiel |
|---|---|---|
| 18 | go run ./ex18 | curl 'http://localhost:1800/tempconv?from=C&to=F&temp=31.4' |
| 19 | go run ./ex19 | curl http://localhost:1900/fizzbuzz/20 |
| 20 | go run ./ex20 | curl http://localhost:2000/fibonacci/10 |
| 21 | go run ./ex21 | curl http://localhost:2100/address |

Clients in einem zweiten Terminal:

```sh
go run ./ex18-client -from C -to F -temp 31.4
time curl http://localhost:2000/fibonacci/40
time curl http://localhost:2000/fibonacci/cached/40
go run ./ex21-client -action add -street Hauptstrasse -number 1 -zip 6030 -city Ebikon
go run ./ex21-client -action get -index 0
go run ./ex21-client -action list
go run ./ex21-client -action replace -index 0 -street Bahnhofstrasse -number 2 -zip 6003 -city Luzern
go run ./ex21-client -action remove -index 0
```

Der Adressserver speichert nur im RAM. Indizes verschieben sich beim Löschen. Das ursprüngliche Adressbeispiel war nicht abrufbar; das JSON-Modell ist daher selbst definiert. Fibonacci hat eine Obergrenze gegen sehr lange Berechnungen und Integer-Überlauf. 
