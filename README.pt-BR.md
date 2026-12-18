[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2016 — Cenários de Robôs de Cuidado a Idosos

![logo](assets/logo.svg)

**Ajuda em casa que respeita dignidade e privacidade.**

## O que faz

Compara cenários de robôs de cuidado a idosos por benefício, risco de privacidade, dignidade e custo mensal, para famílias discutirem os trade-offs com honestidade.

> Auxílio de discussão de cenários apenas: não substitui decisões da família, profissionais de cuidado ou orientação médica.

Formato de entrada: JSON `{"items":[{"name": "...", `benefit_pct` (Benefício (%)), `privacy_risk_pct` (Risco de privacidade (%)), `dignity_pct` (Dignidade (%)), `monthly_cost` (Custo mensal)}]}`. Each item gets a 0–100 score, a level (`strong`/`steady`/`review`), flags, and índice de valor ajustado pela dignidade; the summary reports count, average, best item, items needing attention and total derived.

## Captura de tela

![print](assets/print.png)

## Demonstração (determinística, offline, dados fictícios)

```bash
./bin/ara2016 demo
./bin/ara2016 scenarios exemplo/items.json
./bin/ara2016 grafico assets/grafico.svg
./bin/ara2016 serve   # http://127.0.0.1:20160
./bin/ara2016 --version
```

```json
{
 "agent": "ara2016",
 "date": "2026-12-18",
 "items": [
  {
   "name": "Companheiro lembrete de remédios",
   "score": 80.6,
   "level": "strong",
   "derived": 76.3,
   "flags": [
    "strong"
   ]
  },
  {
   "name": "Detecção de quedas com sensores locais",
   "score": 79.0,
   "level": "strong",
   "derived": 78.8,
   "flags": []
  },
  {
   "name": "Robô de videochamada com a família",
   "score": 64.1,
   "level": "steady",
   "derived": 59.0,
   "flags": []
  },
  {
   "name": "Robô guia noturno de corredor",
   "score": 78.0,
   "level": "strong",
   "derived": 71.2,
   "flags": []
  },
  {
   "name": "Monitoramento por câmera sempre ligada",
   "score": 47.7,
   "level": "review",
   "derived": 40.1,
   "flags": [
    "watch:privacy_risk_pct"
   ]
  }
 ],
 "summary": {
  "count": 5,
  "average": 69.9,
  "best": "Companheiro lembrete de remédios",
  "caution": 2,
  "total_derived": 325.4
 }
}
```

## Gráfico de notas

![grafico](assets/grafico.svg)

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2016","porta":20160}`
- `GET /api/demo` → demo analysis JSON
- `POST /api/scenarios` with the input JSON above → analysis JSON

The web UI is fully trilingual (EN/PT/ES selector, preference saved in localStorage, English by default).

## Testes

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em 127.0.0.1:20160, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências.

## Limites honestos

As notas são estimativas ponderadas transparentes das quatro entradas, não medições. Valores derivados são estimativas de planejamento; valide com dados reais e profissionais qualificados antes de agir.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
