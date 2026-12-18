[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2016 — Escenarios de Robots de Cuidado a Mayores

![logo](assets/logo.svg)

**Ayuda en casa que respeta dignidad y privacidad.**

## Qué hace

Compara escenarios de robots de cuidado a mayores por beneficio, riesgo de privacidad, dignidad y costo mensual, para que las familias discutan los compromisos con honestidad.

> Ayuda de discusión de escenarios solamente: no sustituye decisiones familiares, profesionales de cuidado ni consejo médico.

Formato de entrada: JSON `{"items":[{"name": "...", `benefit_pct` (Beneficio (%)), `privacy_risk_pct` (Riesgo de privacidad (%)), `dignity_pct` (Dignidad (%)), `monthly_cost` (Costo mensual)}]}`. Each item gets a 0–100 score, a level (`strong`/`steady`/`review`), flags, and índice de valor ajustado por dignidad; the summary reports count, average, best item, items needing attention and total derived.

## Captura de pantalla

![print](assets/print.png)

## Demostración (determinística, sin conexión, datos ficticios)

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
   "name": "Compañero recordatorio de medicamentos",
   "score": 80.6,
   "level": "strong",
   "derived": 76.3,
   "flags": [
    "strong"
   ]
  },
  {
   "name": "Detección de caídas con sensores locales",
   "score": 79.0,
   "level": "strong",
   "derived": 78.8,
   "flags": []
  },
  {
   "name": "Robot de videollamada con la familia",
   "score": 64.1,
   "level": "steady",
   "derived": 59.0,
   "flags": []
  },
  {
   "name": "Robot guía nocturno de pasillo",
   "score": 78.0,
   "level": "strong",
   "derived": 71.2,
   "flags": []
  },
  {
   "name": "Monitoreo con cámara siempre encendida",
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
  "best": "Compañero recordatorio de medicamentos",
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

## Pruebas

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en 127.0.0.1:20160, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias.

## Límites honestos

Las notas son estimaciones ponderadas transparentes de las cuatro entradas, no mediciones. Los valores derivados son estimaciones de planificación; valida con datos reales y profesionales cualificados antes de actuar.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
