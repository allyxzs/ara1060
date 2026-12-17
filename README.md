# ARA 1060 — Urban Mobility Monitor

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="ARA 1060 logo">

**A lime-lit control room for corridor speeds, bus frequency, bike counts and alerts — local, trilingual, no live-traffic dependency.**

Trilingual interface: English by default, with PT/ES selector (preference saved in your browser).

## What it does

- Monitors urban corridors from snapshots you supply: speed vs target, buses/hour, bike counts and incidents per corridor.
- Classifies each corridor ok / warn / alert with a stated reason, plus average speed and a 0–100 congestion index.
- Dark traffic-centre dashboard with big numbers and a stress slider that simulates a citywide slowdown.
- Go, standard library only; everything runs on 127.0.0.1:10600.

## Demo (deterministic, offline)

```console
$ ./bin/ara1060 demo
Urban Mobility Monitor — corridor snapshot
Average speed: 29.8 km/h · congestion index: 24/100 · buses/hour: 139 · bikes counted: 1835
Status: 2 ok · 3 warn · 1 alert

Corridor           Mode       Speed     Target    Ratio  Status
Av. Central        bus         24         30     0.80  warn (below_target)
Marginal Norte     car         38         60     0.63  warn (incident)
Ciclovia do Rio    bike        18         20     0.90  ok (flowing)
Av. Paulista       bus         16         28     0.57  alert (slow)
Anel Viário        car         52         70     0.74  warn (below_target)
Linha Verde BRT    brt         31         35     0.89  ok (flowing)

Alerts:
  ! Anel Viário:warn:below_target
  ! Av. Central:warn:below_target
  ! Av. Paulista:alert:slow
  ! Marginal Norte:warn:incident

Note: snapshot you supplied — this agent does not fetch live traffic.
```

Example input: [`exemplo/corredores.json`](exemplo/corredores.json) — `./bin/ara1060 monitor exemplo/corredores.json`

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

```console
./bin/ara1060 demo
./bin/ara1060 monitor exemplo/corredores.json
./bin/ara1060 serve
```

Then open <http://127.0.0.1:10600>.

## JSON API

- `GET /api/health` → `{"ok":true,"agente":"ara1060","porta":10600}`
- `GET /api/demo` → demo input + result
- `POST /api/monitor` with `{"corridors":[...]}` (see `exemplo/corredores.json`) → statuses, alerts, congestion index

## Tests

```console
make check   # go vet + go test + deterministic chart diff + demo + example
```

## Privacy

Local and private by design: the server binds only to 127.0.0.1, there is no cloud, no account, no telemetry and no external request. Your counts never leave this machine.

## Honest limits

It only knows the snapshots you feed it — no live traffic, no GPS, no prediction. Status thresholds (85% / 60% of target speed, incident counts) are simple rules you should tune to your city; averages are unweighted across corridors.

> Operational aid only — it does not replace official traffic management, transit authority data or emergency services.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
