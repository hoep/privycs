# Frontend Metrics Query Strategy

## Übersicht

Das Frontend muss intelligent entscheiden, welche Tabelle (Raw / 1-Min / 5-Min / Hourly) basierend auf dem gewählten Zeitbereich abgefragt wird, um Performance zu optimieren und Datenvolumen zu reduzieren.

## Tabellen-Struktur

### Raw Data Tables (High-Frequency, Short Retention)
```
network_metrics_timeseries     → 1.34 GB (Retention: 7 Tage)
system_metrics_timeseries      → 510 MB  (Retention: 7 Tage)
wireguard_metrics_timeseries   → 5.52 GB (Retention: 7 Tage)
peer_traffic_metrics           → 8.21 GB (Retention: 7 Tage)
```
**Auflösung:** Sekunden/Minuten | **Verwendung:** Echtzeit-Monitoring

### 1-Min Aggregates (Medium-Frequency, Medium Retention)
```
network_metrics_1min           → 32 KB   (Retention: 30 Tage)
system_metrics_1min            → 32 KB   (Retention: 30 Tage)
wireguard_metrics_1min         → 40 KB   (Retention: 30 Tage)
peer_traffic_metrics_1min      → 3.22 MB (Retention: 30 Tage)
```
**Auflösung:** 1 Minute | **Verwendung:** Stunden- bis Tagesansichten

### 5-Min Aggregates (Low-Frequency, Long Retention)
```
network_metrics_5min           → 24 KB   (Retention: 90 Tage)
system_metrics_5min            → 16 KB   (Retention: 90 Tage)
wireguard_metrics_5min         → 40 KB   (Retention: 90 Tage)
peer_traffic_metrics_5min      → 32 KB   (Retention: 90 Tage)
```
**Auflösung:** 5 Minuten | **Verwendung:** Wochen- bis Monatsansichten

### Hourly Aggregates (Very-Low-Frequency, Very-Long Retention)
```
network_metrics_hourly         → 24 KB   (Retention: 1 Jahr)
system_metrics_hourly          → 16 KB   (Retention: 1 Jahr)
peer_traffic_metrics_hourly    → 32 KB   (Retention: 1 Jahr)
```
**Auflösung:** 1 Stunde | **Verwendung:** Monats- bis Jahresansichten

## Query Strategy Matrix

### Zeitbereich → Tabelle Mapping

| Zeitbereich | Optimale Tabelle | Begründung |
|-------------|------------------|------------|
| **Letzte 1 Stunde** | `*_timeseries` (Raw) | Sekündliche Daten für Echtzeit-Detail |
| **Letzte 6 Stunden** | `*_timeseries` (Raw) | Minutengenaue Analyse noch möglich |
| **Letzte 24 Stunden** | `*_1min` Aggregates | 1440 Datenpunkte (1 pro Minute) ausreichend |
| **Letzte 7 Tage** | `*_1min` oder `*_5min` | 5-Min reichen für Wochenansicht |
| **Letzte 30 Tage** | `*_5min` Aggregates | 8640 Datenpunkte (5-Min) für Monat |
| **Letzte 90 Tage** | `*_5min` oder `*_hourly` | Hourly empfohlen für Performance |
| **Letzte 365 Tage** | `*_hourly` Aggregates | 8760 Datenpunkte (1 pro Stunde) |

## Frontend Implementation

### Beispiel: Network Metrics API Call

```javascript
// frontend/src/services/metricsApi.js

export async function getNetworkMetrics(agentId, timeRange) {
  const now = new Date();
  const rangeMs = parseTimeRange(timeRange); // z.B. "1h", "24h", "7d", "30d"

  // Intelligente Tabellen-Auswahl
  let table, interval;

  if (rangeMs <= 6 * 60 * 60 * 1000) {
    // <= 6 Stunden: Raw Data
    table = 'network_metrics_timeseries';
    interval = '1 minute'; // Group by 1 minute für Chart
  } else if (rangeMs <= 24 * 60 * 60 * 1000) {
    // <= 24 Stunden: 1-Min Aggregates
    table = 'network_metrics_1min';
    interval = '5 minutes'; // Group by 5 min für Chart
  } else if (rangeMs <= 30 * 24 * 60 * 60 * 1000) {
    // <= 30 Tage: 5-Min Aggregates
    table = 'network_metrics_5min';
    interval = '1 hour'; // Group by 1 hour für Chart
  } else {
    // > 30 Tage: Hourly Aggregates
    table = 'network_metrics_hourly';
    interval = '1 day'; // Group by 1 day für Chart
  }

  // API Call mit table parameter
  const response = await api.get('/api/v1/metrics/network', {
    params: {
      agent_id: agentId,
      time_range: timeRange,
      source_table: table,
      interval: interval
    }
  });

  return response.data;
}
```

### Backend API Anpassung

Das Backend muss den `source_table` Parameter unterstützen:

```go
// cmd/gateway/handlers/metrics.go

func (h *MetricsHandler) GetNetworkMetrics(w http.ResponseWriter, r *http.Request) {
    agentID := r.URL.Query().Get("agent_id")
    timeRange := r.URL.Query().Get("time_range")
    sourceTable := r.URL.Query().Get("source_table")
    interval := r.URL.Query().Get("interval")

    // Default zu raw data wenn nicht angegeben
    if sourceTable == "" {
        sourceTable = "network_metrics_timeseries"
    }

    // Query von der richtigen Tabelle
    query := fmt.Sprintf(`
        SELECT
            time_bucket('%s', time) AS bucket,
            agent_id,
            interface_name,
            AVG(rx_bytes) AS avg_rx_bytes,
            AVG(tx_bytes) AS avg_tx_bytes
        FROM %s
        WHERE agent_id = $1
          AND time >= NOW() - INTERVAL '%s'
        GROUP BY bucket, agent_id, interface_name
        ORDER BY bucket DESC
    `, interval, sourceTable, timeRange)

    // Execute query...
}
```

## Chart.js Konfiguration

### Adaptive Zeitskala

```javascript
// frontend/src/components/charts/NetworkChart.vue

const chartOptions = computed(() => {
  const rangeMs = parseTimeRange(selectedTimeRange.value);

  let timeUnit, displayFormat;

  if (rangeMs <= 6 * 60 * 60 * 1000) {
    // <= 6 Stunden: Minuten-Skala
    timeUnit = 'minute';
    displayFormat = 'HH:mm';
  } else if (rangeMs <= 7 * 24 * 60 * 60 * 1000) {
    // <= 7 Tage: Stunden-Skala
    timeUnit = 'hour';
    displayFormat = 'MMM DD HH:mm';
  } else if (rangeMs <= 30 * 24 * 60 * 60 * 1000) {
    // <= 30 Tage: Tages-Skala
    timeUnit = 'day';
    displayFormat = 'MMM DD';
  } else {
    // > 30 Tage: Wochen-Skala
    timeUnit = 'week';
    displayFormat = 'MMM DD';
  }

  return {
    scales: {
      x: {
        type: 'time',
        time: {
          unit: timeUnit,
          displayFormats: {
            [timeUnit]: displayFormat
          }
        }
      }
    }
  };
});
```

## Performance-Optimierung

### Datenpunkt-Reduktion

**Problem:** Zu viele Datenpunkte machen Charts langsam

**Lösung:** Adaptive Sampling basierend auf Zeitbereich

```javascript
function optimizeDataPoints(data, maxPoints = 500) {
  if (data.length <= maxPoints) return data;

  const step = Math.ceil(data.length / maxPoints);
  return data.filter((_, index) => index % step === 0);
}
```

### Caching Strategy

```javascript
// Cache für 5 Minuten
const metricsCache = new Map();

export async function getMetricsCached(params) {
  const cacheKey = JSON.stringify(params);
  const cached = metricsCache.get(cacheKey);

  if (cached && Date.now() - cached.timestamp < 5 * 60 * 1000) {
    return cached.data;
  }

  const data = await getNetworkMetrics(params);
  metricsCache.set(cacheKey, {
    data,
    timestamp: Date.now()
  });

  return data;
}
```

## Retention Policy Alignment

### Automatische Bereinigung

**Raw Data:** Nach 7 Tagen löschen
```sql
DELETE FROM network_metrics_timeseries
WHERE time < NOW() - INTERVAL '7 days';
```

**1-Min Aggregates:** Nach 30 Tagen löschen
```sql
DELETE FROM network_metrics_1min
WHERE time < NOW() - INTERVAL '30 days';
```

**5-Min Aggregates:** Nach 90 Tagen löschen
```sql
DELETE FROM network_metrics_5min
WHERE time < NOW() - INTERVAL '90 days';
```

**Hourly Aggregates:** Nach 1 Jahr löschen
```sql
DELETE FROM network_metrics_hourly
WHERE time < NOW() - INTERVAL '1 year';
```

## Monitoring & Alerting

### Storage Growth Tracking

Frontend sollte anzeigen:
- **Raw Data Growth:** MB/Tag
- **Aggregate Efficiency:** Compression Ratio
- **Query Performance:** Response Time pro Tabelle

### Dashboard Metrics

```
┌─────────────────────────────────────┐
│ Data Retention Dashboard            │
├─────────────────────────────────────┤
│ Raw Data:        8.2 GB (7 days)    │
│ 1-Min Aggs:      3.3 MB (30 days)   │
│ 5-Min Aggs:      112 KB (90 days)   │
│ Hourly Aggs:     104 KB (365 days)  │
│                                     │
│ Compression: 99.96% savings         │
│ Query Speed: <100ms (aggregates)    │
└─────────────────────────────────────┘
```

## Best Practices

1. **Immer die richtige Tabelle verwenden** - nicht Raw Data für 30-Tage-Ansichten
2. **Interval anpassen** - je länger der Zeitbereich, desto gröber die Gruppierung
3. **Datenpunkte limitieren** - maximal 500-1000 Punkte pro Chart
4. **Caching nutzen** - gleiche Queries innerhalb 5 Minuten aus Cache
5. **Progressive Loading** - erst Overview laden, dann Details bei Zoom

## Migration Path

1. ✅ Aggregate-Tabellen existieren bereits
2. ✅ Daten werden in Aggregates geschrieben
3. ⚠️ **TODO:** Backend API muss `source_table` Parameter unterstützen
4. ⚠️ **TODO:** Frontend muss intelligente Tabellen-Auswahl implementieren
5. ⚠️ **TODO:** Retention Jobs müssen alte Daten aus Raw Tables löschen

## Next Steps

1. **Backend API erweitern** mit `source_table` Parameter
2. **Frontend Charts anpassen** für adaptive Tabellen-Auswahl
3. **Retention Jobs aktivieren** für automatische Bereinigung
4. **Monitoring Dashboard** für Storage & Performance Tracking
