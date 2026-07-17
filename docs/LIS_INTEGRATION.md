# LIS PostgreSQL Integration Plan

Integration blueprint for connecting **lis-machine-bridge** to the BodyScans LIS database (**schema v3.2**).

| | |
|---|---|
| **LIS repo** | [`schema_v3.2.sql`](https://github.com/iammessier/LIS/blob/main/schema_v3.2.sql), [`seed_dev_v3.2.sql`](https://github.com/iammessier/LIS/blob/main/seed_dev_v3.2.sql) |
| **Backend SRS** | [`docs/srs_backend.md`](https://github.com/iammessier/LIS/blob/main/docs/srs_backend.md) §5.1 |
| **Bridge contract** | External service; FastAPI **reads only** bridge tables |
| **Status** | Bridge: HL7/MLLP working, DB **not wired** |

---

## Table of contents

1. [System context](#1-system-context)
2. [Current vs target state](#2-current-vs-target-state)
3. [Database tables](#3-database-tables)
4. [PostgreSQL functions (contract)](#4-postgresql-functions-contract)
5. [Target Go architecture](#5-target-go-architecture)
6. [Configuration](#6-configuration)
7. [Flow diagrams](#7-flow-diagrams)
8. [SQL reference](#8-sql-reference)
9. [Field mappings](#9-field-mappings)
10. [Implementation checklist](#10-implementation-checklist)
11. [Testing plan](#11-testing-plan)
12. [Known gaps and notes](#12-known-gaps-and-notes)

---

## 1. System context

```mermaid
flowchart TB
    subgraph instruments [Lab instruments]
        BS240E[BS240E :5001]
        BC760[BC760 :5002]
    end

    subgraph bridge [lis-machine-bridge Go]
        MLLP[MLLP TCP listeners]
        HL7[HL7 parse / encode]
        HND[Message handlers]
        LIS[lis.Service]
        STO[store package]
    end

    subgraph postgres [PostgreSQL schema v3.2]
        MOD6[Module 6: analyzer_* tables]
        FN[DB functions]
        EHR[ehr_pathology]
        WF[workflow_events]
        ERR[error_log]
    end

    subgraph api [FastAPI backend read-only]
        INST[/instruments/health]
        RES[/results/worklist]
    end

    subgraph ui [Flutter client]
        TECH[Technician worklist]
    end

    BS240E <-->|MLLP| MLLP
    BC760 <-->|MLLP| MLLP
    MLLP --> HL7 --> HND --> LIS --> STO
    STO --> MOD6
    STO --> FN
    FN --> EHR
    FN --> WF
    FN --> ERR
    api --> MOD6
    api --> EHR
    ui --> api
```

**Design principle:** `analyzer_results` = raw OBX audit trail. **`ehr_pathology`** = official reportable result. Reports read only `ehr_pathology`.

**Design constraint:** No raw HL7 in the database — store structured `parsed_json` in `analyzer_messages` only.

---

## 2. Current vs target state

### Today (implemented)

| Area | Status |
|------|--------|
| MLLP TCP listeners per analyzer port | Done |
| HL7 v2.3.1 parse / encode | Done |
| `ORU^R01` → log + `ACK^R01` | Done |
| BS240E `QRY^Q02` → `QCK^Q02` + `DSR^Q03` | Done |
| `ACK^Q03` logging | Done |
| `lis.Service.LookupBySampleID` | **Stub** (always returns DEMIGOD + Glu-G) |
| PostgreSQL | **Not connected** |
| `analyzer_connections` on connect/disconnect | **Not implemented** |
| `write_analyzer_result()` calls | **Not implemented** |

### Target (this document)

| Area | Target |
|------|--------|
| Shared `pgxpool` connection to LIS PostgreSQL | Phase 1 |
| `analyzer_connections` lifecycle | Phase 2 |
| `ORU^R01` → `record_analyzer_message` + `write_analyzer_result` + `mark_analyzer_message_processed` | Phase 3 |
| Real order lookup for `QRY^Q02` | Phase 4 |
| Outbound message + `analyzer_orders` tracking | Phase 5 |
| BC760 ED attachments → `result_attachments` | Phase 6 |

---

## 3. Database tables

### 3.1 Tables the bridge writes directly

```mermaid
erDiagram
    instrument_instances ||--o{ analyzer_connections : instance_id
    instrument_instances ||--o{ analyzer_messages : instance_id
    analyzer_connections ||--o{ analyzer_messages : connection_id
    patient_sample ||--o{ analyzer_messages : patient_sample_id
    patient_sample ||--o{ analyzer_orders : patient_sample_id
    analyzer_messages ||--o{ analyzer_orders : message_id
    analyzer_messages ||--o{ analyzer_results : message_id
    specimen_tests ||--o{ analyzer_results : specimen_test_id

    analyzer_connections {
        bigserial connection_id PK
        int instance_id FK
        timestamptz connected_at
        timestamptz disconnected_at
        enum status
        varchar remote_ip
        int remote_port
    }

    analyzer_messages {
        bigserial message_id PK
        int instance_id FK
        bigint connection_id FK
        enum direction
        varchar message_type
        varchar message_control_id
        varchar barcode
        int patient_sample_id FK
        jsonb parsed_json
        enum status
    }

    analyzer_orders {
        bigserial order_id PK
        int patient_sample_id FK
        int instance_id FK
        bigint message_id FK
        timestamptz sent_at
        timestamptz acknowledged_at
        enum status
    }

    analyzer_results {
        bigserial result_id PK
        int specimen_test_id FK
        bigint message_id FK
        varchar analyzer_code
        text value
        varchar flag
        varchar unit
    }
```

| Table | When | Bridge action |
|-------|------|---------------|
| `analyzer_connections` | TCP accept / close | `INSERT` on connect; `UPDATE` on disconnect |
| `analyzer_messages` | Every inbound/outbound HL7 | Via `record_analyzer_message()` (IN) or direct `INSERT` (OUT) |
| `analyzer_results` | Each OBX segment | Via `write_analyzer_result()` |
| `analyzer_orders` | BS240E order download | `INSERT` pending → `UPDATE` sent/acknowledged |

### 3.2 Tables updated indirectly (via DB functions)

| Table | Trigger |
|-------|---------|
| `ehr_pathology` | `write_analyzer_result()` — sets `result_source='analyzer'`, `workflow_status='resulted'` |
| `specimen_tests` | `write_analyzer_result()` — status → `resulted` |
| `result_history` | Analyzer correction (OBX status `C`, value changed) |
| `critical_value_notifications` | `apply_reference_range_and_flags()` inside `write_analyzer_result()` |
| `workflow_events` | `result_imported` per successful OBX |
| `error_log` | QC lock, unmapped analyte, barcode mismatch, immutable ehr row (`source='hl7_worker'`) |

### 3.3 Tables the bridge reads only

| Table | Purpose |
|-------|---------|
| `instrument_instances` | Map bridge port → `instance_id` (startup) |
| `instrument_test_mapping` | `analyzer_code` ↔ `internal_test_code` |
| `patient_sample` | Barcode → tube |
| `specimen_tests` | Tube + test → `specimen_test_id` |
| `patient_visits` | Visit type, priority (order download) |
| `patients` | Name, gender (order download) |
| `sample_types` | Sample type name for DSR DSP 26 |
| `tests` | Join for mapping |
| `qc_instrument_locks` | Via `is_instrument_qc_locked()` |

### 3.4 Config managed by FastAPI (bridge consumes)

| Table | Managed by | Bridge uses |
|-------|------------|-------------|
| `instrument_master` | IT admin API | Indirect (via instances) |
| `instrument_instances` | IT admin API | `instance_id`, `ip`, `port` |
| `instrument_test_mapping` | IT admin API | Every result + order lookup |

---

## 4. PostgreSQL functions (contract)

From LIS SRS §5.1 — the bridge **must** call these; do not reimplement business logic in Go.

```mermaid
sequenceDiagram
    participant B as Bridge
    participant DB as PostgreSQL

    Note over B,DB: Inbound ORU^R01
    B->>DB: record_analyzer_message(...)
    DB-->>B: message_id, already_processed
    alt already_processed
        B->>B: Skip OBX, send ACK
    else new message
        loop each OBX status F or C
            B->>DB: write_analyzer_result(...)
            DB-->>B: true/false
        end
        B->>DB: mark_analyzer_message_processed(message_id)
    end
```

### `record_analyzer_message`

```sql
SELECT message_id, already_processed
FROM record_analyzer_message(
    p_instance_id           INTEGER,
    p_connection_id         BIGINT,      -- nullable
    p_message_control_id    VARCHAR,     -- MSH-10
    p_message_type          VARCHAR,     -- e.g. 'ORU^R01'
    p_barcode               VARCHAR,
    p_patient_sample_id     INTEGER,     -- nullable if barcode unknown
    p_parsed_json           JSONB
);
```

- Dedup: unique index on `(instance_id, message_control_id)` WHERE `direction='IN'`.
- If `already_processed = true` → skip OBX processing, still ACK.

### `write_analyzer_result`

```sql
SELECT write_analyzer_result(
    p_instance_id       INTEGER,
    p_message_id        BIGINT,
    p_barcode           VARCHAR,
    p_analyzer_code     VARCHAR,     -- OBX.3 e.g. 'Glu-G'
    p_value             TEXT,
    p_flag              VARCHAR,
    p_unit              VARCHAR,
    p_result_status     VARCHAR,     -- 'F' or 'C' only
    p_instrument_run_id VARCHAR,
    p_received_time     TIMESTAMPTZ
);
```

Returns `FALSE` when: wrong OBX status, QC locked, unmapped code, barcode not matched, ehr row immutable. Errors logged to `error_log` inside the function.

### `mark_analyzer_message_processed`

```sql
SELECT mark_analyzer_message_processed(p_message_id BIGINT);
```

---

## 5. Target Go architecture

### 5.1 Package layout (new / changed)

```
lis-machine-bridge/
├── cmd/bridge/main.go              # load config, connect DB, start Manager
├── docs/
│   └── LIS_INTEGRATION.md          # this file
├── internal/
│   ├── config/config.go            # NEW: env vars
│   ├── db/pool.go                  # NEW: pgxpool
│   ├── store/                      # NEW: all SQL
│   │   ├── connection.go
│   │   ├── message.go
│   │   ├── result.go
│   │   ├── order.go
│   │   └── parsed.go               # hl7.Message → JSONB
│   ├── lis/service.go              # CHANGE: delegate to store
│   ├── server/                     # CHANGE: connection_id tracking
│   ├── handlers/                   # CHANGE: pass connectionID, call IngestORU
│   ├── bridge/manager.go           # CHANGE: shared lis.Service + DB pool
│   └── analyzers/config.go         # CHANGE: add InstanceID
```

### 5.2 Dependency flow

```mermaid
flowchart LR
    main[cmd/bridge] --> cfg[config]
    main --> db[db/pool]
    main --> mgr[bridge.Manager]
    mgr --> srv[server.Server]
    srv --> hnd[handlers]
    hnd --> lis[lis.Service]
    lis --> sto[store]
    sto --> db
```

**Rule:** Handlers never import `store` or `pgx` directly — only `lis.Service`.

### 5.3 Extended `analyzers.Config`

```go
type Config struct {
    ID         string  // bridge-local: "bs240e-1"
    Name       string  // "BS240E Chemistry"
    Type       Type    // BS240E, BC760
    Address    string  // bind address (empty = all interfaces)
    Port       int     // TCP port — must match instrument_instances.port
    InstanceID int     // instrument_instances.instance_id — REQUIRED for DB
}
```

### 5.4 `store` interfaces

```go
type Store struct {
    pool *pgxpool.Pool
}

// ConnectionStore
OpenConnection(ctx, instanceID, remoteIP, remotePort) (connectionID int64, err error)
CloseConnection(ctx, connectionID int64, reason string) error

// MessageStore
RecordInbound(ctx, params) (messageID int64, alreadyProcessed bool, err error)
MarkProcessed(ctx, messageID int64) error
RecordOutbound(ctx, params) (messageID int64, err error)

// ResultStore
WriteAnalyzerResult(ctx, params) (ok bool, err error)

// OrderStore
LookupBySampleID(ctx, instanceID int, barcode string) (*lis.Order, error)
ResolvePatientSampleID(ctx, barcode string) (int, error)
```

### 5.5 `lis.Service` methods

```go
type Service struct {
    store *store.Store
}

IngestORU(ctx, instanceID int, connectionID int64, msg *hl7.Message, barcode string) (messageID int64, alreadyProcessed bool, err error)
LookupBySampleID(ctx, instanceID int, barcode string) (*Order, error)
```

---

## 6. Configuration

### 6.1 Environment variables

| Variable | Required | Example | Purpose |
|----------|----------|---------|---------|
| `DATABASE_URL` | Yes | `postgres://lis:lis@localhost:5432/lis?sslmode=disable` | PostgreSQL connection |
| `ATTACHMENTS_DIR` | Phase 6 | `/var/lis/attachments` | BC760 BMP files |
| `BRIDGE_LOG_RAW_HL7` | No | `false` | Log raw HL7 to stdout only (never DB) |

Per-analyzer instance ID (pick one approach):

| Variable | Example |
|----------|---------|
| `BRIDGE_BS240E_INSTANCE_ID` | `1` |
| `BRIDGE_BC760_INSTANCE_ID` | `2` |

Or resolve at startup:

```sql
SELECT instance_id FROM instrument_instances
WHERE port = $1 AND is_active = TRUE
LIMIT 1;
```

### 6.2 Dev seed alignment

From LIS `seed_dev_v3.2.sql`:

| Bridge config | DB row |
|---------------|--------|
| Port `5001` | `instrument_instances` serial `BS240E-DEV-001`, port `5001` |
| Analyzer code `Glu-G` | Maps to `internal_test_code` `GLU` |
| Port `5002` | BC760 instance (add seed row when testing hematology) |

### 6.3 New Go dependency

```
github.com/jackc/pgx/v5/pgxpool
```

First external dependency — acceptable for production PostgreSQL access.

---

## 7. Flow diagrams

### 7.1 End-to-end lab workflow (with bridge)

```mermaid
sequenceDiagram
    participant R as Reception / FastAPI
    participant DB as PostgreSQL
    participant C as Collection
    participant A as Analyzer
    participant B as Go Bridge
    participant T as Technician UI

    R->>DB: register_booking() → patient_sample + ehr_pathology pending
    C->>DB: collect / receive specimen

    A->>B: MLLP connect
    B->>DB: INSERT analyzer_connections

    alt BS240E order download
        A->>B: QRY^Q02 barcode
        B->>DB: SELECT order by barcode + mappings
        B->>A: QCK^Q02 + DSR^Q03
        A->>B: ACK^Q03
        B->>DB: UPDATE analyzer_orders acknowledged
    end

    A->>B: ORU^R01 results
    B->>DB: record_analyzer_message + write_analyzer_result × N
    B->>DB: mark_analyzer_message_processed
    B->>A: ACK^R01

    T->>DB: worklist poll (via FastAPI)
    Note over T,DB: ehr_pathology workflow_status = resulted
```

### 7.2 TCP connection lifecycle

```mermaid
stateDiagram-v2
    [*] --> Connected: analyzer TCP accept
    Connected --> Processing: MLLP messages
    Processing --> Processing: ORU / QRY / ACK
    Connected --> Disconnected: TCP close or error
    Disconnected --> [*]

    note right of Connected
        INSERT analyzer_connections
        status = connected
    end note

    note right of Disconnected
        UPDATE analyzer_connections
        disconnected_at, status, reason
    end note
```

### 7.3 Inbound `ORU^R01` (detailed)

```mermaid
flowchart TD
    A[MLLP read raw bytes] --> B[hl7.Parse]
    B --> C[Mapper.Normalize]
    C --> D[Extract barcode from OBR.SampleID]
    D --> E[Resolve patient_sample_id optional]
    E --> F[Build parsed_json no raw HL7]
    F --> G[record_analyzer_message]

    G --> H{already_processed?}
    H -->|yes| ACK[Send ACK^R01]
    H -->|no| I[For each OBX]

    I --> J{Status F or C?}
    J -->|no| I
    J -->|yes| K[write_analyzer_result]
    K --> L{ok?}
    L -->|false| M[Log warning error in error_log]
    L -->|true| I
    M --> I

    I --> N[mark_analyzer_message_processed]
    N --> ACK
    ACK --> O[Wait for next MLLP frame]
```

### 7.4 BS240E order download `QRY^Q02`

```mermaid
sequenceDiagram
    participant A as BS240E
    participant B as QueryHandler
    participant L as lis.Service
    participant DB as PostgreSQL

    A->>B: QRY^Q02
    B->>B: SampleIDFromQuery QRD-8 / QRF-15
    B->>L: LookupBySampleID(instanceID, barcode)
    L->>DB: JOIN patient_sample, specimen_tests, instrument_test_mapping
    DB-->>L: Order or nil

    alt sample not found
        B->>A: QCK^Q02 QAK SR NF
    else sample found
        B->>A: QCK^Q02 QAK SR OK
        B->>A: DSR^Q03 with 29 DSP rows
        A->>B: ACK^Q03
        B->>DB: UPDATE analyzer_orders acknowledged
    end
```

### 7.5 Error handling philosophy

```mermaid
flowchart LR
    subgraph bridge [Bridge always]
        ACK[Send HL7 ACK]
    end

    subgraph db [DB function]
        EL[INSERT error_log]
        RET[Return false]
    end

    QC[QC lock] --> EL --> RET --> ACK
    UNMAP[Unmapped analyte] --> EL --> RET --> ACK
    BAR[Barcode mismatch] --> EL --> RET --> ACK
```

Instruments must not hang waiting for ACK. Failures are recorded in `error_log` and surfaced via FastAPI `/error-log` and `/instruments/{id}/health`.

---

## 8. SQL reference

### 8.1 Connection lifecycle

```sql
-- OpenConnection
INSERT INTO analyzer_connections (instance_id, remote_ip, remote_port, status)
VALUES ($1, $2, $3, 'connected')
RETURNING connection_id;

-- CloseConnection
UPDATE analyzer_connections
SET disconnected_at = NOW(),
    status = 'disconnected',
    disconnect_reason = $2
WHERE connection_id = $1;
```

### 8.2 Resolve barcode → patient_sample_id

```sql
SELECT ps.patient_sample_id
FROM patient_sample ps
WHERE ps.barcode = $1
  AND ps.status NOT IN ('recollect', 'rejected')
ORDER BY ps.patient_sample_id DESC
LIMIT 1;
```

### 8.3 Order lookup (BS240E DSR)

```sql
SELECT
    ps.patient_sample_id,
    ps.barcode,
    ps.collection_time,
    p.name                          AS patient_name,
    p.gender::text                  AS sex,
    stype.name                      AS sample_type,
    pv.visit_type,
    pv.priority::text               AS priority,
    COALESCE(
        json_agg(DISTINCT itm.analyzer_code)
        FILTER (WHERE itm.analyzer_code IS NOT NULL),
        '[]'::json
    )                               AS analyzer_tests
FROM patient_sample ps
JOIN patient_visits pv   ON pv.booking_id = ps.booking_id
JOIN patients p          ON p.patient_id = pv.patient_id
LEFT JOIN sample_types stype ON stype.sample_type_id = ps.sample_type_id
JOIN specimen_tests st   ON st.patient_sample_id = ps.patient_sample_id
JOIN tests t             ON t.test_id = st.test_id
JOIN instrument_test_mapping itm
    ON itm.instance_id = $2
   AND itm.internal_test_code = t.internal_test_code
   AND itm.is_active = TRUE
WHERE ps.barcode = $1
  AND ps.status NOT IN ('recollect', 'rejected')
  AND st.status NOT IN ('cancelled')
  AND pv.status NOT IN ('cancelled')
GROUP BY ps.patient_sample_id, ps.barcode, ps.collection_time,
         p.name, p.gender, stype.name, pv.visit_type, pv.priority
ORDER BY ps.patient_sample_id DESC
LIMIT 1;
```

### 8.4 Outbound analyzer_orders (Phase 5)

```sql
-- Create pending order before DSR
INSERT INTO analyzer_orders (patient_sample_id, instance_id, status)
VALUES ($1, $2, 'pending')
RETURNING order_id;

-- After DSR sent
UPDATE analyzer_orders
SET status = 'sent', sent_at = NOW(), message_id = $2
WHERE order_id = $1;

-- On ACK^Q03
UPDATE analyzer_orders
SET status = 'acknowledged', acknowledged_at = NOW()
WHERE order_id = $1;
```

### 8.5 Resolve instance_id at startup

```sql
SELECT instance_id, serial_number, port
FROM instrument_instances
WHERE port = $1 AND is_active = TRUE;
```

---

## 9. Field mappings

### 9.1 ORU^R01 → `write_analyzer_result`

| HL7 source | Go field | DB parameter |
|------------|----------|--------------|
| OBR-2 or OBR-3 | `Orders[0].SampleID()` | `p_barcode` |
| OBX-3 | `Results[i].TestCode` | `p_analyzer_code` |
| OBX-5 | `Results[i].Value` | `p_value` |
| OBX-8 | `Results[i].Flag` | `p_flag` |
| OBX-6 | `Results[i].Unit` | `p_unit` |
| OBX-11 | `Results[i].Status` | `p_result_status` (`F`/`C` only) |
| OBR-3 filler | `Orders[0].FillerOrderNumber` | `p_instrument_run_id` |
| OBX-14 or now | `Results[i].ResultTime` | `p_received_time` |
| MSH-10 | `Header.MessageID` | via `record_analyzer_message` |

### 9.2 Order lookup → BS240E DSR DSP rows

| `lis.Order` field | DB source | DSP set ID |
|-------------------|-----------|------------|
| `SampleDisk` | default `"1"` | 1 |
| `SamplePosition` | default `"1"` | 2 |
| `PatientName` | `patients.name` | 3 |
| `Sex` | `patients.gender` M/F/O | 5 |
| `PatientType` | map `visit_type`: OPD→outpatient, IPD→inpatient | 15 |
| `PaymentType` | default `own` | 17 |
| `SampleID` | `patient_sample.barcode` | 21 |
| `SampleNumber` | default `"1"` | 22 |
| collection time | `patient_sample.collection_time` | 23 |
| `STAT` | `priority='stat'` → `Y`, else `N` | 24 |
| `Dilution` | default `"1"` | 25 |
| `SampleType` | `sample_types.name` | 26 |
| `Tests[0]` | `instrument_test_mapping.analyzer_code` + `^^^` | 29 |

**BS240E test code format:**

```go
func formatBS240ETestCode(code string) string {
    if strings.HasSuffix(code, "^^^") {
        return code
    }
    return code + "^^^"
}
```

**Multi-test tubes:** Current `dspRows` sends only `Tests[0]` to DSP 29. Phase 2 may require multiple DSP|29 rows per BS240E manual.

### 9.3 `parsed_json` shape (no raw HL7)

```json
{
  "message_type": "ORU^R01",
  "message_control_id": "3",
  "barcode": "600037975R",
  "obx_count": 1,
  "results": [
    {
      "test_code": "Glu-G",
      "test_name": "Glucose (GOD-POD Method)",
      "value": "87.884670",
      "unit": "mg/dL",
      "flag": "N",
      "status": "F"
    }
  ]
}
```

---

## 10. Implementation checklist

### Phase 1 — Foundation

- [ ] Add `github.com/jackc/pgx/v5` to `go.mod`
- [ ] Create `internal/config/config.go` — load `DATABASE_URL`, optional per-analyzer `InstanceID`
- [ ] Create `internal/db/pool.go` — connect, ping, graceful close
- [ ] Extend `analyzers.Config` with `InstanceID int`
- [ ] Update `analyzers.DefaultConfigs()` or startup resolver (port → `instance_id` from DB)
- [ ] Wire `cmd/bridge/main.go`: config → pool → shared `store` → shared `lis.Service`
- [ ] Update `bridge.Manager` to accept shared `*lis.Service`
- [ ] Add `.env.example` with `DATABASE_URL`

### Phase 2 — Connection tracking

- [ ] Create `internal/store/connection.go`
- [ ] Update `internal/server/connection.go` — `OpenConnection` on accept, `CloseConnection` on defer
- [ ] Pass `connectionID` into `handleMessage` → handlers
- [ ] Verify: connect simulator → row in `analyzer_connections`; disconnect → `disconnected_at` set

### Phase 3 — Result ingestion (`ORU^R01`)

- [ ] Create `internal/store/parsed.go` — `MessageToParsedJSON`
- [ ] Create `internal/store/message.go` — `RecordInbound`, `MarkProcessed`
- [ ] Create `internal/store/result.go` — `WriteAnalyzerResult`
- [ ] Create `internal/store/order.go` — `ResolvePatientSampleID` (barcode lookup)
- [ ] Implement `lis.Service.IngestORU`
- [ ] Update `handlers.ResultHandler` — call `IngestORU` before ACK
- [ ] Update `handlers.Router` / `Host` interface — pass `connectionID`, `raw []byte`
- [ ] Gate raw HL7 logging behind `BRIDGE_LOG_RAW_HL7`
- [ ] Verify: send `testdata/hl7/bs240e/glu.hl7` against registered visit → `analyzer_results` + `ehr_pathology.resulted`

### Phase 4 — Real order lookup (`QRY^Q02`)

- [ ] Implement `store.LookupBySampleID` SQL (§8.3)
- [ ] Map DB row → `lis.Order` (visit type, priority, test codes with `^^^`)
- [ ] Replace stub in `lis.Service.LookupBySampleID`
- [ ] Update `QueryHandler` to pass `instanceID`
- [ ] Verify: register visit with known barcode → query fixture → DSR with real patient name and mapped tests

### Phase 5 — Outbound tracking

- [ ] `store.RecordOutbound` — INSERT `analyzer_messages` direction=`OUT`
- [ ] Create/update `analyzer_orders` on DSR send
- [ ] Update `AckHandler` — mark order `acknowledged` on `ACK^Q03`
- [ ] Verify: full BS240E query cycle leaves rows in `analyzer_orders` + outbound messages

### Phase 6 — BC760 attachments

- [ ] After scalar OBX write, handle `ValueType=ED`
- [ ] Save BMP via `internal/service/storage/image.go`
- [ ] INSERT `result_attachments` linked to `ehr_result_id`
- [ ] Verify: `testdata/hl7/bc760/cbc.hl7` → files on disk + attachment rows

### Phase 7 — Production hardening

- [ ] YAML/JSON config file for analyzer definitions (replace hardcoded defaults)
- [ ] Docker Compose: bridge + postgres + LIS API
- [ ] CI: integration test against `schema_v3.2.sql` + `seed_dev_v3.2.sql`
- [ ] Health endpoint: `GET /healthz` with DB ping
- [ ] Metrics: messages processed, errors count
- [ ] README link to this document

---

## 11. Testing plan

### 11.1 Local setup

```bash
# Terminal 1 — LIS database
psql -f /path/to/LIS/schema_v3.2.sql
psql -f /path/to/LIS/seed_dev_v3.2.sql

# Terminal 2 — create a registered sample (example)
psql -c "SELECT book_package('INV001', 'EXEC_HEALTH');"
psql -c "SELECT * FROM register_booking('INV001');"
psql -c "SELECT barcode, patient_sample_id FROM patient_sample;"

# Terminal 3 — bridge
export DATABASE_URL=postgres://...
export BRIDGE_BS240E_INSTANCE_ID=1
go run ./cmd/bridge

# Terminal 4 — simulator (adjust barcode in fixture to match registered sample)
go run ./cmd/simulator
```

### 11.2 Verification queries

```sql
-- Connection
SELECT * FROM analyzer_connections ORDER BY connection_id DESC LIMIT 5;

-- Messages
SELECT message_id, message_type, barcode, status, parsed_json
FROM analyzer_messages ORDER BY message_id DESC LIMIT 5;

-- Raw + official results
SELECT ar.analyzer_code, ar.value, e.result_value, e.workflow_status
FROM analyzer_results ar
JOIN ehr_pathology e ON e.analyzer_result_id = ar.result_id
ORDER BY ar.result_id DESC LIMIT 10;

-- Errors
SELECT * FROM error_log WHERE source = 'hl7_worker' ORDER BY created_at DESC LIMIT 10;
```

### 11.3 Test matrix

| Fixture | Port | Precondition | Expected |
|---------|------|--------------|----------|
| `bs240e/glu.hl7` | 5001 | Registered sample, barcode match, GLU mapped | `ehr_pathology.workflow_status='resulted'` |
| `bs240e/glu.hl7` | 5001 | Wrong barcode | `error_log` BARCODE_NOT_MATCHED, still ACK |
| `bs240e/glu.hl7` | 5001 | QC lock active | `error_log` QC_INSTRUMENT_LOCKED, still ACK |
| `bs240e/query.hl7` | 5001 | Registered sample | QCK OK + DSR with real patient |
| `bs240e/query.hl7` | 5001 | Unknown barcode | QCK NF |
| `bc760/cbc.hl7` | 5002 | CBC visit registered | Scalar results in ehr; attachments phase 6 |

---

## 12. Known gaps and notes

### 12.1 LIS API vs bridge error source

`write_analyzer_result` writes `error_log.source = 'hl7_worker'`.

FastAPI `instrument_health` currently filters `source = 'analyzer'`. IT admin may not see bridge errors until the API filter is aligned (change in LIS repo, not bridge).

### 12.2 Not supported (by design)

| Item | Notes |
|------|-------|
| Inbound `ORM^O01` | BS240E uses `QRY^Q02` instead |
| Raw HL7 in DB | Use `parsed_json` only |
| BC760 order download | Results-only today |
| `AE`/`AR` negative ACKs | Always send `AA` ACK |

### 12.3 Idempotency

- Duplicate `message_control_id` → `record_analyzer_message` returns `already_processed=true`.
- Duplicate OBX → `write_analyzer_result` `ON CONFLICT DO NOTHING` on `analyzer_results`.

### 12.4 QC lock contract

When `is_instrument_qc_locked(instance_id)` is true, results are rejected at DB level. Bridge should still ACK. Technicians see lock on instrument health screen; results held until quality manager releases via FastAPI.

### 12.5 Related LIS use case

See LIS [`docs/use_cases.md`](https://github.com/iammessier/LIS/blob/main/docs/use_cases.md) **UC-08 Receive analyzer result** for the formal acceptance criteria this integration must satisfy.

---

## Quick reference card

```
┌─────────────────────────────────────────────────────────────────┐
│  CONNECT     → INSERT analyzer_connections                      │
│  ORU^R01     → record_analyzer_message                          │
│              → write_analyzer_result (per OBX F/C)                │
│              → mark_analyzer_message_processed                    │
│              → ACK^R01                                          │
│  QRY^Q02     → LookupBySampleID (PostgreSQL)                    │
│              → QCK^Q02 + DSR^Q03 (BS240E)                       │
│  ACK^Q03     → UPDATE analyzer_orders                           │
│  DISCONNECT  → UPDATE analyzer_connections                      │
│                                                                 │
│  Official result: ehr_pathology (NOT analyzer_results)          │
│  Config source:  instrument_instances + instrument_test_mapping │
└─────────────────────────────────────────────────────────────────┘
```

---

*Document version: 1.0 — targets LIS schema v3.2 and lis-machine-bridge as of 2026-07.*
