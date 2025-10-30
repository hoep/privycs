# Complete Metrics Table Schema Analysis

## Overview
This document provides a comprehensive analysis of all timestamp-based metrics tables across 8 table groups, showing schema differences between 1min, 5min, and hourly aggregation intervals.

---

## 1. WIREGUARD_METRICS

### Key Schema Differences

#### Identifier Column:
- **1min/5min**: `agent_id` (text)
- **hourly**: `server_id` (text)

#### Timestamp Column:
- **1min/5min**: `time` (timestamp with time zone)
- **hourly**: `time` (timestamp with time zone)

#### Metrics Columns - Major Differences:

**1min/5min Schema:**
- bytes_received_avg (double precision)
- bytes_sent_avg (double precision)
- packets_received_avg (double precision)
- packets_sent_avg (double precision)
- last_handshake_time (timestamp with time zone)
- endpoint (text)
- allowed_ips (text[]) **← ARRAY COLUMN**
- persistent_keepalive_interval (integer)

**hourly Schema:**
- rx_bytes_sum (bigint)
- tx_bytes_sum (bigint)
- latest_handshake_avg (timestamp with time zone)
- persistent_keepalive_avg (integer)
- endpoint_ip (text)
- endpoint_port (integer)
- **NO packets metrics**
- **NO allowed_ips array**
- **endpoint split into ip/port**

#### Common Columns (all intervals):
- interface_name (text)
- peer_public_key (text)

#### Primary Keys:
- **1min**: (time, agent_id, interface_name, peer_public_key)
- **5min**: (time, agent_id, interface_name, peer_public_key)
- **hourly**: (time, server_id, interface_name, peer_public_key)

---

## 2. NETWORK_METRICS

### Key Schema Differences

#### Identifier Column:
- **ALL intervals**: `agent_id`
  - **1min**: text
  - **5min/hourly**: character varying(255)

#### Timestamp Column:
- **1min**: `time` (timestamp with time zone)
- **5min/hourly**: `time_bucket` (timestamp with time zone)

#### Metrics Columns - Major Differences:

**1min Schema:**
- bytes_received_avg (double precision)
- bytes_sent_avg (double precision)
- packets_received_avg (double precision)
- packets_sent_avg (double precision)
- errors_in_sum (bigint)
- errors_out_sum (bigint)
- drops_in_sum (bigint)
- drops_out_sum (bigint)
- row_count (bigint)

**5min/hourly Schema:**
- rx_bytes_sum (bigint)
- tx_bytes_sum (bigint)
- rx_packets_sum (bigint)
- tx_packets_sum (bigint)
- interface_status_mode (character varying(20))
- interface_speed_mbps_avg (integer)
- system_uptime_seconds_avg (integer)
- sample_count (integer)
- created_at (timestamp with time zone)
- **NO errors metrics**
- **NO drops metrics**

#### Interface Name Column:
- **1min**: interface_name (text)
- **5min/hourly**: interface_name (character varying(50))

#### Primary Keys:
- **1min**: (time, agent_id, interface_name)
- **5min**: (time_bucket, agent_id, interface_name)
- **hourly**: (time_bucket, agent_id, interface_name)

---

## 3. SYSTEM_METRICS

### Key Schema Differences

#### Identifier Column:
- **ALL intervals**: `agent_id`
  - **1min**: text
  - **5min/hourly**: character varying(255)

#### Timestamp Column:
- **1min**: `time` (timestamp with time zone)
- **5min/hourly**: `time_bucket` (timestamp with time zone)

#### Metrics Columns - Major Differences:

**1min Schema (11 metrics):**
- cpu_usage_avg (double precision)
- memory_usage_avg (double precision)
- disk_usage_avg (double precision)
- load_average_1m_avg (double precision)
- load_average_5m_avg (double precision)
- load_average_15m_avg (double precision)
- swap_usage_avg (double precision)
- io_read_bytes_avg (double precision)
- io_write_bytes_avg (double precision)
- row_count (bigint)

**5min/hourly Schema (18 metrics):**
- cpu_usage_percent_avg (numeric(5,2))
- cpu_usage_percent_max (numeric(5,2))
- cpu_cores (integer)
- memory_total_bytes (bigint)
- memory_used_bytes_avg (bigint)
- memory_used_bytes_max (bigint)
- memory_used_percent_avg (numeric(5,2))
- memory_used_percent_max (numeric(5,2))
- network_total_rx_bytes_sum (bigint)
- network_total_tx_bytes_sum (bigint)
- network_active_connections_avg (integer)
- vpn_active_connections_avg (integer)
- vpn_total_peers_max (integer)
- system_load_avg_1m_avg (numeric(4,2))
- system_load_avg_5m_avg (numeric(4,2))
- system_load_avg_15m_avg (numeric(4,2))
- sample_count (integer)
- created_at (timestamp with time zone)

#### Major Differences:
- **1min**: Simple double precision percentages, no absolute values
- **5min/hourly**: Both percentages AND absolute byte values, max values tracked
- **5min/hourly**: VPN-specific metrics (active_connections, total_peers)
- **5min/hourly**: Network totals included
- **1min**: Has disk_usage, swap_usage, io metrics
- **5min/hourly**: NO disk, swap, or IO metrics

#### Primary Keys:
- **1min**: (time, agent_id)
- **5min**: (time_bucket, agent_id)
- **hourly**: (time_bucket, agent_id)

---

## 4. SERVER_METRICS

### Key Schema Differences

#### Identifier Column:
- **ALL intervals**: `server_id` (text)

#### Timestamp Column:
- **ALL intervals**: `time` (timestamp with time zone)

#### Metrics Columns - IDENTICAL across all intervals:

**All Intervals Schema (14 columns):**
- cpu_percent_avg (double precision) DEFAULT 0
- cpu_load1_avg (double precision) DEFAULT 0
- cpu_load5_avg (double precision) DEFAULT 0
- cpu_load15_avg (double precision) DEFAULT 0
- memory_percent_avg (double precision) DEFAULT 0
- memory_used_avg (bigint) DEFAULT 0
- memory_available_avg (bigint) DEFAULT 0
- disk_percent_avg (double precision) DEFAULT 0
- disk_used_avg (bigint) DEFAULT 0
- disk_free_avg (bigint) DEFAULT 0
- network_rx_bytes_sum (bigint) DEFAULT 0
- network_tx_bytes_sum (bigint) DEFAULT 0
- sample_count (integer) DEFAULT 0

#### Notable:
- **PERFECTLY CONSISTENT** across all aggregation intervals
- Uses server_id (not agent_id)
- All metrics have DEFAULT 0
- Comprehensive coverage: CPU, memory, disk, network

#### Primary Keys:
- **ALL intervals**: (time, server_id)

---

## 5. CROWDSEC_METRICS

### Key Schema Differences

#### Identifier Column:
- **ALL intervals**: `server_id` (text)

#### Timestamp Column:
- **ALL intervals**: `time` (timestamp with time zone)

#### Metrics Columns - IDENTICAL across all intervals:

**All Intervals Schema (10 columns):**
- events_processed_avg (double precision) DEFAULT 0
- events_dropped_avg (double precision) DEFAULT 0
- decisions_total_avg (double precision) DEFAULT 0
- decisions_ban_avg (double precision) DEFAULT 0
- decisions_captcha_avg (double precision) DEFAULT 0
- scenarios_triggered_avg (double precision) DEFAULT 0
- api_requests_avg (double precision) DEFAULT 0
- api_errors_avg (double precision) DEFAULT 0
- sample_count (integer) DEFAULT 0

#### Notable:
- **PERFECTLY CONSISTENT** across all aggregation intervals
- Uses server_id (not agent_id)
- All metrics are averages (double precision)
- All metrics have DEFAULT 0
- CrowdSec-specific metrics only

#### Primary Keys:
- **ALL intervals**: (time, server_id)

---

## 6. PEER_TRAFFIC_METRICS

### Key Schema Differences

#### Identifier Columns:
- **ALL intervals**: agent_id, interface_name, peer_public_key (all character varying(255))

#### Timestamp Column:
- **ALL intervals**: `time_bucket` (timestamp with time zone)

#### Metrics Columns - IDENTICAL across all intervals:

**All Intervals Schema (10 columns):**
- rx_bytes_sum (bigint) DEFAULT 0
- tx_bytes_sum (bigint) DEFAULT 0
- connected_ip (inet)
- last_handshake_latest (timestamp with time zone)
- connected_percent (numeric(5,2))
- sample_count (integer) NOT NULL
- created_at (timestamp with time zone) DEFAULT now()

#### Notable:
- **PERFECTLY CONSISTENT** across all aggregation intervals
- Uses inet type for IP addresses
- Tracks connection percentage
- Has created_at audit column

#### Primary Keys:
- **ALL intervals**: (time_bucket, agent_id, interface_name, peer_public_key)

---

## 7. SECURITY_METRICS_COMMON

### Key Schema Differences

#### Identifier Column:
- **ALL intervals**: `server_id` (text)

#### Timestamp Column:
- **ALL intervals**: `time` (timestamp with time zone)

#### Metrics Columns - IDENTICAL across all intervals:

**All Intervals Schema (7 columns):**
- total_bans_avg (double precision) DEFAULT 0
- active_bans_avg (double precision) DEFAULT 0
- expired_bans_avg (double precision) DEFAULT 0
- firewall_rules_avg (double precision) DEFAULT 0
- blocked_packets_sum (bigint) DEFAULT 0
- sample_count (integer) DEFAULT 0

#### Notable:
- **PERFECTLY CONSISTENT** across all aggregation intervals
- Uses server_id (not agent_id)
- Mix of averages (double precision) and sums (bigint)
- All metrics have DEFAULT 0

#### Primary Keys:
- **ALL intervals**: (time, server_id)

---

## 8. SECURITY_METRICS_SOURCE_SPECIFIC

### Key Schema Differences

#### Identifier Columns:
- **ALL intervals**: server_id, source_ip (both text)

#### Timestamp Column:
- **ALL intervals**: `time` (timestamp with time zone)

#### Metrics Columns - IDENTICAL across all intervals:

**All Intervals Schema (6 columns):**
- attack_count_sum (bigint) DEFAULT 0
- blocked_attempts_sum (bigint) DEFAULT 0
- bytes_transferred_sum (bigint) DEFAULT 0
- sample_count (integer) DEFAULT 0

#### Notable:
- **PERFECTLY CONSISTENT** across all aggregation intervals
- Tracks per-source-IP metrics
- All metrics are sums (bigint)
- All metrics have DEFAULT 0

#### Primary Keys:
- **ALL intervals**: (time, server_id, source_ip)

---

## CRITICAL INCONSISTENCIES SUMMARY

### 1. Identifier Column Naming Inconsistency

**agent_id vs server_id:**
- wireguard_metrics: agent_id (1min/5min) → server_id (hourly)
- network_metrics: agent_id (all intervals)
- system_metrics: agent_id (all intervals)
- server_metrics: server_id (all intervals)
- crowdsec_metrics: server_id (all intervals)
- peer_traffic_metrics: agent_id (all intervals)
- security_metrics_*: server_id (all intervals)

### 2. Timestamp Column Naming Inconsistency

**time vs time_bucket:**
- wireguard_metrics: time (all intervals)
- network_metrics: time (1min) → time_bucket (5min/hourly)
- system_metrics: time (1min) → time_bucket (5min/hourly)
- server_metrics: time (all intervals)
- crowdsec_metrics: time (all intervals)
- peer_traffic_metrics: time_bucket (all intervals)
- security_metrics_*: time (all intervals)

### 3. Data Type Inconsistencies

**text vs character varying:**
- wireguard_metrics: text (all text columns)
- network_metrics: text (1min) → character varying(255/50) (5min/hourly)
- system_metrics: text (1min) → character varying(255) (5min/hourly)
- server_metrics: text (all intervals)
- peer_traffic_metrics: character varying(255) (all intervals)

**double precision vs numeric vs bigint:**
- 1min tables: mostly double precision
- 5min/hourly tables: mix of numeric(5,2), numeric(4,2), bigint

### 4. Metric Naming Convention Inconsistencies

**bytes_received vs rx_bytes:**
- wireguard_metrics_1min: bytes_received_avg, bytes_sent_avg
- wireguard_metrics_hourly: rx_bytes_sum, tx_bytes_sum
- network_metrics_1min: bytes_received_avg, bytes_sent_avg
- network_metrics_5min: rx_bytes_sum, tx_bytes_sum

**Suffix Inconsistencies:**
- _avg (double precision) - indicates average
- _sum (bigint) - indicates sum
- _max (numeric/double precision) - indicates maximum
- _latest (timestamp) - indicates most recent

### 5. Array Columns

**Only in wireguard_metrics_1min and wireguard_metrics_5min:**
- allowed_ips (text[])

**Lost in hourly aggregation:**
- wireguard_metrics_hourly has NO allowed_ips column

### 6. Schema Completeness

**Consistent schemas (no changes across intervals):**
- server_metrics (PERFECT)
- crowdsec_metrics (PERFECT)
- peer_traffic_metrics (PERFECT)
- security_metrics_common (PERFECT)
- security_metrics_source_specific (PERFECT)

**Inconsistent schemas (major changes):**
- wireguard_metrics (agent_id→server_id, endpoint split, lost arrays)
- network_metrics (different column sets, added status/uptime)
- system_metrics (completely different metrics between 1min and 5min/hourly)

### 7. Default Values

**Consistent DEFAULT 0:**
- server_metrics (all metrics)
- crowdsec_metrics (all metrics)
- peer_traffic_metrics (rx/tx bytes)
- security_metrics_* (all metrics)
- wireguard_metrics_hourly (most metrics)

**No defaults:**
- wireguard_metrics_1min/5min
- network_metrics_1min
- system_metrics_1min

---

## RECOMMENDATIONS

### 1. Standardize Identifier Naming
- Choose either `agent_id` OR `server_id` consistently
- Current mix causes query complexity

### 2. Standardize Timestamp Column Naming
- Choose either `time` OR `time_bucket` consistently
- Recommend `time_bucket` for clarity in aggregation tables

### 3. Standardize Data Types
- Use character varying(255) consistently for identifiers
- Use bigint for all sum metrics
- Use numeric(5,2) for all percentage metrics
- Use double precision only for calculated averages

### 4. Standardize Metric Naming
- Choose rx/tx OR received/sent consistently
- Standardize suffixes: _avg, _sum, _max, _min, _latest

### 5. Handle Array Columns in Aggregations
- Document why allowed_ips is lost in hourly aggregation
- Consider array_agg() to preserve in aggregated tables

### 6. Add Missing Audit Columns
- Add created_at to all tables for consistency
- Consider updated_at for future updates

### 7. Document Schema Differences
- Create migration guide for 1min→5min→hourly queries
- Document which metrics are available at which intervals

---

## FILE REFERENCE

All schemas extracted from PostgreSQL database: privycs
User: privycs
Date: 2025-10-30

Commands used:
```sql
\d+ wireguard_metrics_1min
\d+ wireguard_metrics_5min
\d+ wireguard_metrics_hourly
\d+ network_metrics_1min
\d+ network_metrics_5min
\d+ network_metrics_hourly
\d+ system_metrics_1min
\d+ system_metrics_5min
\d+ system_metrics_hourly
\d+ server_metrics_1min
\d+ server_metrics_5min
\d+ server_metrics_hourly
\d+ crowdsec_metrics_1min
\d+ crowdsec_metrics_5min
\d+ crowdsec_metrics_hourly
\d+ peer_traffic_metrics_1min
\d+ peer_traffic_metrics_5min
\d+ peer_traffic_metrics_hourly
\d+ security_metrics_common_1min
\d+ security_metrics_common_5min
\d+ security_metrics_common_hourly
\d+ security_metrics_source_specific_1min
\d+ security_metrics_source_specific_5min
\d+ security_metrics_source_specific_hourly
```
