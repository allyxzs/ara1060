# ARA 1060 — Monitor de Mobilidade Urbana

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="ARA 1060 logo">

**Uma central lima para velocidades de corredores, frequência de ônibus, bikes e alertas — local, trilíngue, sem depender de tráfego ao vivo.**

Interface trilíngue: inglês como padrão, com seletor PT/ES (preferência salva no navegador).

## O que faz

- Monitora corredores urbanos a partir de registros que você fornece: velocidade contra meta, ônibus/hora, contagem de bikes e incidentes por corredor.
- Classifica cada corredor ok / atenção / alerta com motivo explícito, além de velocidade média e índice de congestionamento 0–100.
- Painel escuro de central de tráfego com números grandes e controle de estresse que simula lentidão geral na cidade.
- Go, só biblioteca padrão; tudo roda em 127.0.0.1:10600.

## Demo (determinística, offline)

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

Exemplo de entrada: [`exemplo/corredores.json`](exemplo/corredores.json) — `./bin/ara1060 monitor exemplo/corredores.json`

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```console
./bin/ara1060 demo
./bin/ara1060 monitor exemplo/corredores.json
./bin/ara1060 serve
```

Then open <http://127.0.0.1:10600>.

## API JSON

- `GET /api/health` → `{"ok":true,"agente":"ara1060","porta":10600}`
- `GET /api/demo` → entrada demo + resultado
- `POST /api/monitor` com `{"corridors":[...]}` (veja `exemplo/corredores.json`) → status, alertas, índice de congestionamento

## Testes

```console
make check   # go vet + go test + diff do gráfico determinístico + demo + exemplo
```

## Privacidade

Local e privado por desenho: o servidor escuta só em 127.0.0.1, sem nuvem, sem conta, sem telemetria e sem requisições externas. Suas contagens nunca saem desta máquina.

## Limites honestos

Ele só conhece os registros que você alimenta — sem tráfego ao vivo, sem GPS, sem previsão. Os limiares de status (85% / 60% da velocidade-meta, incidentes) são regras simples para ajustar à sua cidade; as médias não são ponderadas entre corredores.

> Apenas apoio operacional — não substitui a gestão oficial de tráfego, dados da autoridade de transporte nem serviços de emergência.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
