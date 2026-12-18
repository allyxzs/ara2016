[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2016 — Elder Care Robot Scenarios

![logo](assets/logo.svg)

**Help at home that respects dignity and privacy.**

## What it does

Compares elder care robot scenarios by benefit, privacy risk, dignity and monthly cost, so families can discuss trade-offs honestly.

> Scenario discussion aid only: it does not replace family decisions, care professionals or medical advice.

Input format: JSON `{"items":[{"name": "...", `benefit_pct` (Benefit (%)), `privacy_risk_pct` (Privacy risk (%)), `dignity_pct` (Dignity (%)), `monthly_cost` (Monthly cost)}]}`. Each item gets a 0–100 score, a level (`strong`/`steady`/`review`), flags, and dignity-adjusted value index; the summary reports count, average, best item, items needing attention and total derived.

## Screenshot

![print](assets/print.png)

## Demo (deterministic, offline, fictional data)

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
   "name": "Medication reminder companion",
   "score": 80.6,
   "level": "strong",
   "derived": 76.3,
   "flags": [
    "strong"
   ]
  },
  {
   "name": "Fall detection with local sensors",
   "score": 79.0,
   "level": "strong",
   "derived": 78.8,
   "flags": []
  },
  {
   "name": "Video-call family robot",
   "score": 64.1,
   "level": "steady",
   "derived": 59.0,
   "flags": []
  },
  {
   "name": "Night-time hallway guide light robot",
   "score": 78.0,
   "level": "strong",
   "derived": 71.2,
   "flags": []
  },
  {
   "name": "Always-on camera monitoring",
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
  "best": "Medication reminder companion",
  "caution": 2,
  "total_derived": 325.4
 }
}
```

## Score chart

![grafico](assets/grafico.svg)

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2016","porta":20160}`
- `GET /api/demo` → demo analysis JSON
- `POST /api/scenarios` with the input JSON above → analysis JSON

The web UI is fully trilingual (EN/PT/ES selector, preference saved in localStorage, English by default).

## Tests

```bash
make check
```

## Privacy

Local and private: the server binds only to 127.0.0.1:20160, no external network, no CDN, no telemetry, standard library only, zero dependencies.

## Honest limits

Scores are transparent weighted estimates from the four inputs, not measurements. Derived values are planning estimates; validate with real data and qualified professionals before acting.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
