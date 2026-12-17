# ARA 1060 — Monitor de Movilidad Urbana

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="ARA 1060 logo">

**Una central lima para velocidades de corredores, frecuencia de buses, bicis y alertas — local, trilingüe, sin depender del tráfico en vivo.**

Interfaz trilingüe: inglés por defecto, con selector PT/ES (preferencia guardada en el navegador).

## Qué hace

- Monitorea corredores urbanos desde registros que tú aportas: velocidad contra meta, buses/hora, conteo de bicis e incidentes por corredor.
- Clasifica cada corredor ok / atención / alerta con motivo explícito, además de velocidad media e índice de congestión 0–100.
- Panel oscuro de central de tráfico con números grandes y control de estrés que simula lentitud general en la ciudad.
- Go, solo biblioteca estándar; todo corre en 127.0.0.1:10600.

## Demo (determinista, sin conexión)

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

Ejemplo de entrada: [`exemplo/corredores.json`](exemplo/corredores.json) — `./bin/ara1060 monitor exemplo/corredores.json`

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```console
./bin/ara1060 demo
./bin/ara1060 monitor exemplo/corredores.json
./bin/ara1060 serve
```

Then open <http://127.0.0.1:10600>.

## API JSON

- `GET /api/health` → `{"ok":true,"agente":"ara1060","porta":10600}`
- `GET /api/demo` → entrada demo + resultado
- `POST /api/monitor` con `{"corridors":[...]}` (ver `exemplo/corredores.json`) → estados, alertas, índice de congestión

## Pruebas

```console
make check   # go vet + go test + diff del gráfico determinista + demo + ejemplo
```

## Privacidad

Local y privado por diseño: el servidor escucha solo en 127.0.0.1, sin nube, sin cuenta, sin telemetría y sin peticiones externas. Tus conteos nunca salen de esta máquina.

## Límites honestos

Solo conoce los registros que le das — sin tráfico en vivo, sin GPS, sin predicción. Los umbrales de estado (85% / 60% de la velocidad meta, incidentes) son reglas simples para ajustar a tu ciudad; los promedios no están ponderados entre corredores.

> Solo apoyo operativo — no reemplaza la gestión oficial del tráfico, los datos de la autoridad de transporte ni los servicios de emergencia.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
