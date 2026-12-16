# Demo 010: Lokaler Observability-Stack (LGTM) & Go Hello World

Minimaler lokaler **Open-Source-Observability-Stack (LGTM: Loki, Grafana, Tempo, Mimir/Prometheus)** auf Basis von Docker Compose und **OpenTelemetry (OTel)** – inklusive einer kompakten **Hello-World-Anwendung in Go**, die alle vier **Golden Signals** (*Latency, Traffic, Errors, Saturation*) sowie das Zusammenspiel von **Metrics, Logs und Traces** zeigt.

---

## Die 5 Container im Überblick

```text
┌──────────────────────────────────────────────────────────┐
│ Go Demo-App: hello-observability (:8080)                 │
│  • GET /hello, /slow, /error   (Traces + Logs + Metrics) │
│  • GET /metrics                (Prometheus + Exemplars)  │
└──────┬─────────────────────┬─────────────────────┬───────┘
       │ Pull (/metrics)     │ OTLP/gRPC (:4317)   │ OTLP/HTTP (:3100)
       ▼                     ▼                     ▼
┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│  Prometheus  │      │    Tempo     │      │     Loki     │
│   (:9090)    │      │   (:3200)    │      │   (:3100)    │
│   Metrics    │      │    Traces    │      │     Logs     │
└──────┬───────┘      └──────┬───────┘      └──────┬───────┘
       └─────────────────────┼─────────────────────┘
                             ▼
                   ┌───────────────────┐
                   │  Grafana (:3000)  │
                   │ Dashboards/Explore│
                   └───────────────────┘
```

| Service | URL | Aufgabe |
| :--- | :--- | :--- |
| **Go Demo-App** | <http://localhost:8080/hello> | Beispiel-Service (~150 Zeilen Standard-Go) |
| **Grafana** | <http://localhost:3000> | Zentrale Oberfläche (kein Login nötig) |
| **Prometheus** | <http://localhost:9090> | Metriken & Exemplars |
| **Tempo** | `localhost:4317` / `:3200` | Distributed Tracing |
| **Loki** | `http://localhost:3100` | Zentrale Log-Sammlung |

---

## 1. Stack starten

```bash
cd 010
docker compose up --build -d
```

Anschließend das fertige **Four Golden Signals Dashboard** in Grafana öffnen:
- <http://localhost:3000/d/golden-signals-010>

---

## 2. Die 4 Golden Signals ausprobieren

### Traffic & Traces (`/hello`)
```bash
curl "http://localhost:8080/hello?name=HFT"
```
Gibt eine Begrüßung samt `trace_id` zurück. In **Grafana → Explore → Tempo** kann direkt nach dieser `trace_id` gesucht werden (zeigt den HTTP-Span + `db.lookup` Child-Span).

### Latency & Exemplars (`/slow`)
```bash
for i in $(seq 1 15); do
  curl "http://localhost:8080/slow"
done
```
Erzeugt künstlich langsame Antworten (`300–900 ms`). Im Grafana-Dashboard steigt `p95`/`p99` im Panel **1. Latency** sichtbar an. Ein Klick auf einen **Exemplar-Punkt** auf der Kurve springt direkt zum langsamen Trace in Tempo!

### Errors: `400` vs. `500` (`/error`)
```bash
# Unkritischer Client-Fehler (HTTP 400 -> WARN)
curl "http://localhost:8080/error?code=400"

# Kritischer Server-Fehler (HTTP 500 -> ERROR + roter Trace)
curl "http://localhost:8080/error?code=500"
```
Von einem fehlerhaften Trace in **Tempo** gelangt man über **"Logs for this trace"** mit einem Klick zur passenden Fehlermeldung in **Loki**.

### Saturation (Parallele Last)
```bash
for i in $(seq 1 20); do
  curl -s "http://localhost:8080/slow" > /dev/null &
done
wait
```
Startet 20 gleichzeitige langsame Anfragen – im Panel **4. Saturation** steigen `In-Flight Requests` und `Go Goroutines` sofort an.

---

## 3. Stoppen & Aufräumen

```bash
docker compose down
```
