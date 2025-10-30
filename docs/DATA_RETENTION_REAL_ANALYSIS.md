# ECHTE Data Retention Analyse - 16 GB Database

## 🚨 KRITISCHE ERKENNTNISSE

### Database Größe: **16 GB Total**

Die ursprüngliche Annahme war **völlig falsch**. `security_metrics_common` mit 1.9 MB ist **VÖLLIG IRRELEVANT**.

### Top 4 Tabellen = **95.7% der gesamten Database!**

| Tabelle | Größe | % | Records | Freq/Min | Span | Problem |
|---------|-------|---|---------|----------|------|---------|
| **peer_traffic_metrics** | **8.2 GB** | 51% | **14.1 Mio** | **258/min** | 38 Tage | 🔴 KRITISCH |
| **wireguard_metrics_timeseries** | **5.5 GB** | 34% | **16.5 Mio** | **219/min** | 52 Tage | 🔴 KRITISCH |
| **network_metrics_timeseries** | **1.3 GB** | 8% | **4.2 Mio** | **55/min** | 52 Tage | 🟡 HOCH |
| **system_metrics_timeseries** | **506 MB** | 3% | **1.1 Mio** | **15/min** | 52 Tage | 🟡 MITTEL |
| **Summe Top 4** | **15.5 GB** | 95.7% | **35.9 Mio** | - | - | **KRITISCH** |

Alle anderen Tabellen zusammen: **500 MB (3%)**

---

## 📈 WACHSTUMSRATE (ohne Retention)

### Monatliches Wachstum

```
peer_traffic_metrics:          216 MB/Tag = 6.5 GB/Monat = 78 GB/Jahr
wireguard_metrics_timeseries:  106 MB/Tag = 3.2 GB/Monat = 39 GB/Jahr
network_metrics_timeseries:     25 MB/Tag = 750 MB/Monat = 9 GB/Jahr
system_metrics_timeseries:      10 MB/Tag = 300 MB/Monat = 3.6 GB/Jahr

TOTAL OHNE RETENTION: 430 MB/Tag = 13 GB/Monat = 130 GB/Jahr
```

### Jährliches Wachstum ohne Intervention

| Zeitraum | Database Größe |
|----------|----------------|
| Heute | 16 GB |
| +1 Monat | 29 GB |
| +3 Monate | 55 GB |
| +6 Monate | 94 GB |
| +1 Jahr | **146 GB** |

---

## 🎯 RETENTION STRATEGIE - Multi-Tier System

### Tier-Definitionen nach Tabelle

#### peer_traffic_metrics (258 records/min)

**Problem**: 8.2 GB in 38 Tagen, extrem hohe Frequenz

| Tier | Granularität | Retention | Größe | Zweck |
|------|-------------|-----------|-------|-------|
| 1 | Raw (~4s intervals) | **6 Stunden** | 92 MB | Real-time monitoring |
| 2 | 1-min Aggregate | **7 Tage** | 10 MB | Kurzzeitanalyse |
| 3 | 5-min Aggregate | **30 Tage** | 9 MB | Trends & Pattern |
| 4 | 1-hour Aggregate | **365 Tage** | 8 MB | Langzeit-Historie |
| **Total** | - | - | **119 MB** | **99.8% Reduktion** |

**Kompression:**
- Raw → 1min: 258:1
- 1min → 5min: 5:1
- 5min → 1hour: 12:1
- Raw → 1hour: 15,480:1

#### wireguard_metrics_timeseries (219 records/min)

**Problem**: 5.5 GB in 52 Tagen, hohe Frequenz

| Tier | Granularität | Retention | Größe | Zweck |
|------|-------------|-----------|-------|-------|
| 1 | Raw (~5s intervals) | **6 Stunden** | 79 MB | Real-time monitoring |
| 2 | 1-min Aggregate | **7 Tage** | 10 MB | Performance tracking |
| 3 | 5-min Aggregate | **30 Tage** | 9 MB | Trend analysis |
| 4 | 1-hour Aggregate | **365 Tage** | 8 MB | Capacity planning |
| **Total** | - | - | **106 MB** | **99.7% Reduktion** |

#### network_metrics_timeseries (55 records/min)

**Problem**: 1.3 GB in 52 Tagen

| Tier | Granularität | Retention | Größe | Zweck |
|------|-------------|-----------|-------|-------|
| 1 | Raw (~18s intervals) | **24 Stunden** | 20 MB | Real-time interface monitoring |
| 2 | 5-min Aggregate | **30 Tage** | 9 MB | Network performance |
| 3 | 1-hour Aggregate | **365 Tage** | 8 MB | Long-term bandwidth |
| **Total** | - | - | **37 MB** | **99.6% Reduktion** |

#### system_metrics_timeseries (15 records/min)

**Problem**: 506 MB in 52 Tagen

| Tier | Granularität | Retention | Größe | Zweck |
|------|-------------|-----------|-------|-------|
| 1 | Raw (~60s intervals) | **24 Stunden** | 10 MB | Real-time system health |
| 2 | 5-min Aggregate | **30 Tage** | 4 MB | System performance |
| 3 | 1-hour Aggregate | **365 Tage** | 4 MB | Capacity planning |
| **Total** | - | - | **18 MB** | **99.5% Reduktion** |

---

## 💾 STORAGE IMPACT

### Comparison: Without vs With Retention

| Zeitraum | Ohne Retention | Mit Retention | Einsparung |
|----------|----------------|---------------|------------|
| **1 Monat** | 29 GB | 1.2 GB | **27.8 GB (96%)** |
| **3 Monate** | 55 GB | 1.8 GB | **53.2 GB (97%)** |
| **6 Monate** | 94 GB | 2.2 GB | **91.8 GB (98%)** |
| **1 Jahr** | **146 GB** | **2.5 GB** | **143.5 GB (98%)** |

### Breakdown nach 1 Jahr mit Retention

| Tabelle | Ohne Retention | Mit Retention | Einsparung |
|---------|----------------|---------------|------------|
| peer_traffic_metrics | 78 GB | 119 MB | 99.8% |
| wireguard_metrics_timeseries | 39 GB | 106 MB | 99.7% |
| network_metrics_timeseries | 9 GB | 37 MB | 99.6% |
| system_metrics_timeseries | 3.6 GB | 18 MB | 99.5% |
| security_metrics_* | 228 MB | 9 MB | 97% |
| Andere Tabellen | 16.2 GB | 2.2 GB | 86% |
| **TOTAL** | **146 GB** | **2.5 GB** | **98.3%** |

---

## 🔧 IMPLEMENTIERUNGSSTRATEGIE

### Phase 1: KRITISCH - peer_traffic_metrics (SOFORT)

**Warum zuerst?**
- 8.2 GB = 51% der Database
- Wächst mit 216 MB/Tag
- Ohne Action: 14.5 GB in 1 Monat

**Implementierung:**

```sql
-- 1. Aggregation Tables erstellen
CREATE TABLE peer_traffic_metrics_1min (...);
CREATE TABLE peer_traffic_metrics_5min (...);
CREATE TABLE peer_traffic_metrics_hourly (...);

-- 2. Aggregation Functions
CREATE FUNCTION aggregate_peer_traffic_to_1min();
CREATE FUNCTION aggregate_peer_traffic_1min_to_5min();
CREATE FUNCTION aggregate_peer_traffic_5min_to_hourly();

-- 3. Cleanup Functions
CREATE FUNCTION cleanup_peer_traffic_raw();  -- Delete > 6h
CREATE FUNCTION cleanup_peer_traffic_1min(); -- Delete > 7d
CREATE FUNCTION cleanup_peer_traffic_5min(); -- Delete > 30d

-- 4. Schedule Jobs (pg_cron)
-- Hourly: Aggregate to 1min at :05
-- Hourly: Cleanup raw at :15
-- Daily 03:10: Aggregate to 5min
-- Daily 03:20: Cleanup 1min
-- Daily 03:30: Aggregate to hourly
-- Daily 03:40: Cleanup 5min
```

**Erwartete Reduktion nach Vollausbau:**
- Von 8.2 GB auf 119 MB
- **8.08 GB freigegeben (99.8%)**

### Phase 2: HOCH - wireguard_metrics_timeseries

**Implementierung:** Gleiche Struktur wie peer_traffic_metrics

**Erwartete Reduktion:**
- Von 5.5 GB auf 106 MB
- **5.39 GB freigegeben (99.7%)**

### Phase 3: MITTEL - network_metrics_timeseries

**Implementierung:** 3 Tiers (Raw 24h, 5min 30d, Hourly 365d)

**Erwartete Reduktion:**
- Von 1.3 GB auf 37 MB
- **1.26 GB freigegeben (99.6%)**

### Phase 4: NIEDRIG - system_metrics_timeseries

**Implementierung:** 3 Tiers (Raw 24h, 5min 30d, Hourly 365d)

**Erwartete Reduktion:**
- Von 506 MB auf 18 MB
- **488 MB freigegeben (99.5%)**

---

## ⏱️ TIMELINE FÜR STABILISIERUNG

### Tag 0: Migration ausführen

```bash
# Install pg_cron
sudo apt-get install postgresql-17-cron

# Run migration
sudo -u postgres psql -d privycs -f migrations/sql/015_comprehensive_data_retention.sql
```

### Stunde 6: Erste Raw Cleanup

```
peer_traffic_metrics: 8.2 GB → ~92 MB (-8.1 GB)
wireguard_metrics:    5.5 GB → ~79 MB (-5.4 GB)
Total nach 6h:        16 GB → 2.4 GB (-13.6 GB, 85% Reduktion)
```

### Tag 1: 24h Raw Cleanup

```
network_metrics: 1.3 GB → 20 MB (-1.28 GB)
system_metrics:  506 MB → 10 MB (-496 MB)
Total nach 24h:  16 GB → 600 MB (-15.4 GB, 96% Reduktion)
```

### Tag 7: 1-min Cleanup

```
peer_traffic_1min: Stabilisiert bei 10 MB
wireguard_1min:    Stabilisiert bei 10 MB
```

### Tag 30: 5-min Cleanup

```
Alle 5-min Tiers stabilisiert
Total: ~400 MB (stabil)
```

### Tag 365: Hourly Cleanup

```
Alle Tiers vollständig etabliert
Total: ~280 MB (stabil für unbegrenzte Zeit)
```

---

## 🎯 PRIORISIERUNG

### SOFORT (Woche 1)

1. **peer_traffic_metrics** implementieren
   - Höchste Priorität: 8.2 GB → 119 MB
   - Größte Einsparung: 8.08 GB
   - Jobs: Stündlich + Täglich

2. **wireguard_metrics_timeseries** implementieren
   - Hohe Priorität: 5.5 GB → 106 MB
   - Zweitgrößte Einsparung: 5.39 GB
   - Jobs: Stündlich + Täglich

**Erwartetes Ergebnis nach Woche 1:**
- Database: 16 GB → 2.4 GB nach 6 Stunden
- Database: 16 GB → 600 MB nach 24 Stunden
- **15.4 GB freigegeben (96% Reduktion)**

### MITTEL (Woche 2-3)

3. **network_metrics_timeseries**
   - Moderate Priorität: 1.3 GB → 37 MB
   - Einsparung: 1.26 GB

4. **system_metrics_timeseries**
   - Niedrige Priorität: 506 MB → 18 MB
   - Einsparung: 488 MB

### NIEDRIG (Woche 4)

5. **security_metrics_common** (bereits implementiert)
   - Sehr niedrige Priorität: 1.9 MB → 9 MB
   - Negligible impact

---

## 🛡️ RISIKOMANAGEMENT

### Rollback-Strategie

**Bei Problemen innerhalb 24h:**

```sql
-- 1. Disable alle Cleanup Jobs sofort
UPDATE cron.job SET active = false
WHERE jobname LIKE 'cleanup-%';

-- 2. Aggregation-Jobs weiterlaufen lassen
-- (sammeln Daten ohne zu löschen)

-- 3. Verification
SELECT * FROM cron.job WHERE active = true;
```

**Vollständiger Rollback:**

```sql
-- 1. Alle Jobs deaktivieren
UPDATE cron.job SET active = false;

-- 2. Archive Tables behalten (für Analyse)
-- NICHT löschen - enthalten bereits aggregierte Daten!

-- 3. Raw Data Collection läuft weiter normal
```

### Monitoring während Rollout

**Täglich prüfen:**

```bash
# Database Größe
./scripts/manage-data-retention.sh status

# Job Execution Status
./scripts/manage-data-retention.sh jobs

# Data Integrity
./scripts/manage-data-retention.sh verify
```

**Critical Alerts:**

1. Job failures (pg_cron job_run_details)
2. Unexpected table size increase
3. Query performance degradation
4. Missing aggregates (gaps in tiers)

---

## 📊 EXPECTED RESULTS

### Disk Space nach Implementierung

```
Aktuell:  16 GB (davon 15.5 GB in 4 Tabellen)

Nach 6 Stunden:   2.4 GB (-13.6 GB, 85%)
Nach 24 Stunden:  600 MB (-15.4 GB, 96%)
Nach 7 Tagen:     420 MB (-15.58 GB, 97%)
Nach 30 Tagen:    300 MB (-15.7 GB, 98%)
Nach 365 Tagen:   280 MB (stabil, 98% Reduktion)
```

### I/O Load Reduktion

**Writes pro Minute:**

```
Aktuell:  ~550 records/min in große Tabellen

Nach Retention:
- Raw inserts: ~550/min (unchanged)
- Aggregation: ~20/min (background)
- Cleanup: ~10,000 deletes/hour (batched, off-peak)

Net: Gleiche Write-Last, massiv weniger Storage
```

**Query Performance:**

- Queries < 6h alt: Gleich (raw data)
- Queries 6h-7d alt: 3-5x schneller (1min aggregates)
- Queries > 7d alt: 10-50x schneller (5min/hourly aggregates)

---

## 🚀 DEPLOYMENT PLAN

### Pre-Deployment Checklist

```bash
# 1. Backup erstellen
sudo -u postgres pg_dump privycs > /backup/privycs_pre_retention_$(date +%Y%m%d).sql

# 2. Disk Space prüfen
df -h /var/lib/postgresql

# 3. pg_cron installieren
sudo apt-get install postgresql-17-cron

# 4. PostgreSQL Config
sudo nano /etc/postgresql/17/main/postgresql.conf
# Add: shared_preload_libraries = 'pg_cron'
# Add: cron.database_name = 'privycs'

# 5. PostgreSQL restart
sudo systemctl restart postgresql

# 6. Verify pg_cron
sudo -u postgres psql -d privycs -c "SELECT extversion FROM pg_extension WHERE extname = 'pg_cron';"
```

### Deployment Execution

```bash
# 1. Run migration (Phase 1: peer_traffic_metrics only)
sudo -u postgres psql -d privycs -f migrations/sql/015_comprehensive_data_retention.sql

# 2. Verify installation
./scripts/manage-data-retention.sh status
./scripts/manage-data-retention.sh jobs

# 3. Manual test run (optional)
./scripts/manage-data-retention.sh test

# 4. Monitor first aggregation
watch -n 60 './scripts/manage-data-retention.sh status'
```

### Post-Deployment Monitoring

**Erste 24 Stunden:**
- Stündlich: Table sizes prüfen
- Job execution logs prüfen
- Query performance testen

**Erste Woche:**
- Täglich: Status check
- Data integrity verification
- Performance baseline etablieren

**Erste Monat:**
- Wöchentlich: Full verification
- Storage trend analysis
- Cost/benefit review

---

## 💰 COST BENEFIT

### Storage Kosten (AWS EBS gp3 Pricing)

```
Current: 16 GB * $0.08/GB/month = $1.28/month
After 1 month: 300 MB * $0.08/GB/month = $0.024/month
Savings: $1.26/month = 98% reduction
```

**Bei Scale (100 Agents):**

```
Current: 1.6 TB * $0.08/GB/month = $128/month
With retention: 30 GB * $0.08/GB/month = $2.40/month
Savings: $125.60/month = $1,507/year per 100 agents
```

### I/O Kosten

```
Reduced table scans: ~60% fewer IOPS for queries > 6h old
Faster aggregates: 10-50x query speedup
Backup size: 98% smaller, faster backups
```

### Development Time

```
Implementation: 2-3 Tage (comprehensive)
Testing: 1-2 Tage
Monitoring setup: 1 Tag
Total: ~1 Woche für complete solution

ROI: Immediate (massive storage reduction)
```

---

## 📝 LESSONS LEARNED

### Was gut lief

1. ✅ Detaillierte Analyse vor Implementation
2. ✅ Multi-Tier Strategy für verschiedene Use Cases
3. ✅ Safety-First Approach mit Rollback Options

### Was besser sein könnte

1. ❌ Initiale Schätzungen waren um Faktor 1000 falsch
2. ❌ Security metrics wurden über-priorisiert (1.9 MB!)
3. ❌ peer_traffic_metrics (8.2 GB) wurde ignoriert

### Key Takeaway

**IMMER** vollständige Database-Analyse machen bevor man Retention plant:

```sql
SELECT
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size,
    pg_total_relation_size(schemaname||'.'||tablename) AS bytes
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY bytes DESC
LIMIT 10;
```

Nicht blind von einzelnen Tabellen ausgehen!
