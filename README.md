# LIS Machine Bridge

A TCP/MLLP bridge for bidirectional HL7 communication with clinical analyzers. Built in Go with no external dependencies, it routes inbound messages by type, processes results and order queries, and sends vendor-compliant HL7 responses.

The bridge sits between lab instruments and a Laboratory Information System (LIS). Each physical analyzer is assigned its own TCP listener on a dedicated port with an [`analyzers.Config`](internal/analyzers/config.go) identity — the bridge knows which instrument sent a message from the port it arrived on, not by inspecting HL7 headers.

## Supported analyzers

| Analyzer | Manufacturer | Default port | Capabilities | Sample fixtures |
|----------|--------------|--------------|--------------|-----------------|
| **BS240E** | Mindray | `5001` | Result upload (`ORU^R01`), order download (`QRY^Q02` → `QCK^Q02` + `DSR^Q03`) | [`glu.hl7`](testdata/hl7/bs240e/glu.hl7), [`query.hl7`](testdata/hl7/bs240e/query.hl7) |
| **BC760** (BC-7M Series) | Mindray | `5002` | Result upload (`ORU^R01`) with CBC + BMP attachments | [`cbc.hl7`](testdata/hl7/bc760/cbc.hl7) |

Multiple instruments of the same model can run as separate bridge instances on different ports (e.g. two BS240E analyzers on `:5001` and `:5003`), each with its own `analyzers.Config` for independent identity and processing rules.

## Features

- **Configuration-based analyzer identity** — one TCP listener per instrument ([`internal/bridge/manager.go`](internal/bridge/manager.go))
- **HL7 message router** — dispatches by MSH-9 to typed handlers ([`internal/handlers/router.go`](internal/handlers/router.go))
- **Result upload** — `ORU^R01` parse, normalize, log, `ACK^R01`
- **Order download (BS240E)** — `QRY^Q02` → `QCK^Q02` + `DSR^Q03` with 29 DSP rows ([`internal/analyzers/bs240e/response.go`](internal/analyzers/bs240e/response.go))
- **LIS business layer** — order lookup stub ([`internal/lis/service.go`](internal/lis/service.go)); PostgreSQL integration planned — see **[LIS Integration Plan](docs/LIS_INTEGRATION.md)** for full architecture, diagrams, SQL, and checklist
- HL7 v2.3.1 over MLLP
- OBX value-type handling including **ED** (encapsulated data) attachments
- OBR sample ID resolution across analyzer-specific field layouts
- Per-analyzer mappers for type-specific normalization
- Built-in simulator and reference HL7 captures ([`testdata/`](testdata/))
- Zero external Go dependencies ([`go.mod`](go.mod))

## Architecture

```mermaid
sequenceDiagram
    participant BS240E as BS240E_port_5001
    participant BC760 as BC760_port_5002
    participant Mgr as bridge_Manager
    participant LIS as lis_Service

    Mgr->>BS240E: TCP listener :5001
    Mgr->>BC760: TCP listener :5002

    BS240E->>Mgr: QRY_Q02 barcode query
    Mgr->>LIS: LookupBySampleID
    LIS-->>Mgr: Order patient tests
    Mgr->>BS240E: QCK_Q02 sample found
    Mgr->>BS240E: DSR_Q03 order download
    BS240E->>Mgr: ACK_Q03

    BC760->>Mgr: ORU_R01 results
    Mgr->>BC760: ACK_R01
```

### Project layout

```
lis-machine-bridge/
├── cmd/
│   ├── bridge/              # Entry point — starts bridge.Manager
│   └── simulator/           # Test client (BS240E glucose sample)
├── testdata/hl7/
│   ├── bs240e/              # Glucose result + order query captures
│   └── bc760/               # CBC + graph captures
└── internal/
    ├── bridge/              # Manager: one server per analyzer config
    ├── analyzers/           # Config, types, per-analyzer mappers + BS240E response builder
    ├── handlers/            # Message router (ORU, QRY, ACK handlers)
    ├── lis/                 # LIS business layer (order lookup)
    ├── server/              # Per-analyzer TCP listener, logging, MLLP send
    ├── mllp/                # MLLP read/write framing
    ├── hl7/                 # Parse, encode, segment models
    ├── service/storage/     # File persistence helpers (not yet wired in)
    └── simulator/           # Sample ORU payload and client
```

| Package | Role |
|---------|------|
| [`cmd/bridge`](cmd/bridge) | Starts [`bridge.Manager`](internal/bridge/manager.go) with default analyzer configs |
| [`internal/bridge`](internal/bridge) | Owns one `server.Server` per analyzer config |
| [`internal/analyzers`](internal/analyzers) | `Config`, types, mapper factory |
| [`internal/analyzers/bs240e`](internal/analyzers/bs240e) | BS240E query normalization and `QCK`/`DSR` response builder |
| [`internal/handlers`](internal/handlers) | Routes by MSH-9 to result, query, and ack handlers |
| [`internal/lis`](internal/lis) | Order lookup (stub returns test data until PostgreSQL is added) |
| [`internal/server`](internal/server) | TCP listener, connection loop, logging |
| [`internal/hl7`](internal/hl7) | HL7 parse, encode, segment models |
| [`testdata/hl7/`](testdata/hl7/) | Real analyzer message captures |

### Analyzer identification

Analyzer identity is determined by **which port received the message**, not by inspecting HL7 content. This avoids unreliable detection when instruments leave MSH sender fields empty (BS240E) or use vendor-specific formats.

Each bridge instance is created from an [`analyzers.Config`](internal/analyzers/config.go):

| Field | Purpose |
|-------|---------|
| `ID` | Unique identifier (e.g. `bs240e-1`) |
| `Name` | Display name for logging and auditing |
| `Type` | Analyzer model (`BS240E`, `BC760`) — selects mapper and response builder |
| `Address` | Bind address (empty = all interfaces) |
| `Port` | Dedicated TCP port for this instrument |

Default configs: [`internal/analyzers/defaults.go`](internal/analyzers/defaults.go)

### Message routing

[`handlers.Router`](internal/handlers/router.go) inspects **MSH-9** (message type) and delegates:

| MSH-9 | Handler | Response |
|-------|---------|----------|
| `ORU^R01` | [`ResultHandler`](internal/handlers/result.go) | `ACK^R01` |
| `QRY^Q02` | [`QueryHandler`](internal/handlers/query.go) | BS240E: `QCK^Q02` + `DSR^Q03`; other: log only |
| `ACK^Q03` | [`AckHandler`](internal/handlers/ack.go) | None (analyzer confirms order download) |
| *(other)* | Logged as unsupported | No response |

```mermaid
flowchart TD
    inbound[Inbound MLLP] --> parse[hl7.Parse]
    parse --> router[handlers.Router]
    router -->|ORU_R01| result[ResultHandler]
    router -->|QRY_Q02| query[QueryHandler]
    router -->|ACK_Q03| ack[AckHandler]
    result --> ackR01[ACK_R01]
    query --> lis[lis.Service.LookupBySampleID]
    lis --> qck[BS240E QCK_Q02]
    qck --> dsr[BS240E DSR_Q03 with DSP rows]
    ack --> done[Log order complete]
```

### BS240E order download flow

When the BS240E scans a barcode, it sends `QRY^Q02`. The bridge responds per the BS240E LIS interface manual:

1. **Parse** — extract sample ID from QRD-8 (`WhoSubjectFilter`) or QRF-15 (`Barcode`)
2. **Lookup** — [`lis.Service.LookupBySampleID`](internal/lis/service.go) returns patient demographics and ordered tests
3. **QCK^Q02** — query acknowledgment (`QAK|SR|OK` if sample found, `NF` if not)
4. **DSR^Q03** — order download with 29 `DSP` rows (patient, sample, test info) and `DSC||` terminator
5. **ACK^Q03** — analyzer confirms receipt; bridge logs and does not reply

Outbound MSH identity matches vendor format: `BS240|LABAPP|LABAPP_LIS`.

**Key DSP rows** (sequence number = `DSP` set ID):

| Set ID | Field | Example |
|--------|-------|---------|
| 3 | Patient name | `DEMIGOD` |
| 21 | Bar code | `999999119R` |
| 26 | Sample type | `Serum` |
| 29 | Test ID | `Glu-G^^^` |

Bar code (21) and test ID (29) are required per the BS240E protocol.

### Message flow (results)

1. Analyzer connects to its dedicated TCP port.
2. Analyzer sends MLLP-framed `ORU^R01`.
3. Server parses, normalizes via analyzer mapper, logs results.
4. Server sends `ACK^R01` with `MSA|AA|<messageControlId>`.
5. Connection stays open for additional messages.

## HL7 data model

Central type: [`hl7.Message`](internal/hl7/message.go)

| Field | Segment | Purpose |
|-------|---------|---------|
| `Header` | MSH | Message metadata, sender/receiver, type, version |
| `Patient` | PID | Patient ID and name |
| `Orders` | OBR | Placer/filler order numbers, specimen, collection time |
| `Results` | OBX | Test code, value or attachment, units, flags |
| `Query` | QRD | Query definition — barcode in `WhoSubjectFilter` (field 8) |
| `Filter` | QRF | Query filter — barcode fallback in `Barcode` (field 15) |
| `MSA` | MSA | Acknowledgment code (outbound ACK messages) |

Sample ID resolution: [`hl7.SampleIDFromQuery`](internal/hl7/query.go) checks QRD-8, then QRF-15, then QRF-5.

### OBR sample ID

| Field | HL7 position | BS240E example | BC760 example |
|-------|--------------|----------------|---------------|
| `PlacerOrderNumber` | OBR-2 | `600037975R` | *(empty)* |
| `FillerOrderNumber` | OBR-3 | `1` | `700025227` |

[`OBR.SampleID()`](internal/hl7/helpers.go) returns placer when present, otherwise filler.

### OBX value types

| Value type | Handling |
|------------|----------|
| `NM`, `ST`, `TX`, `FT`, `CE`, `IS` | Scalar value in `OBX.Value` |
| `ED` | Encapsulated data parsed into `OBX.Attachment` (base64-decoded) |
| *(other)* | Treated as scalar |

BC760 CBC messages include eight `ED` OBX segments (WBC/RBC/PLT histograms and scattergrams).

## Prerequisites

- Go **1.22.2+**

## Quick start

Start the bridge (listens on `:5001` for BS240E and `:5002` for BC760):

```bash
go run ./cmd/bridge
```

Send the built-in BS240E glucose sample:

```bash
go run ./cmd/simulator              # default: localhost:5001
go run ./cmd/simulator -port 5002   # BC760 listener
```

Build binaries:

```bash
go build -o bridge ./cmd/bridge
go build -o simulator ./cmd/simulator
```

### Testing with captured messages

Replay fixtures from [`testdata/hl7/`](testdata/hl7/) using any MLLP client:

| Fixture | Port | Description |
|---------|------|-------------|
| [`bs240e/glu.hl7`](testdata/hl7/bs240e/glu.hl7) | `5001` | Glucose result (`ORU^R01`) |
| [`bs240e/query.hl7`](testdata/hl7/bs240e/query.hl7) | `5001` | Barcode query (`QRY^Q02`) for `999999119R` |
| [`bc760/cbc.hl7`](testdata/hl7/bc760/cbc.hl7) | `5002` | Full CBC panel with BMP graphs |

Fixture files use `\n` line endings; MLLP framing (`0x0B` … `0x1C` `0x0D`) must be applied when sending over TCP.

### Verifying BS240E order download

1. Start the bridge and connect the BS240E to port `5001`
2. Scan barcode `999999119R` (or any barcode — stub returns Glu-G for all)
3. Bridge logs should show:
   - `Requested Sample ID: 999999119R`
   - `QCK^Q02` with `QAK|SR|OK`
   - `DSR^Q03` with `DSP|29||Glu-G^^^|||`
   - `ACK^Q03` received from analyzer (order download complete)

Run unit tests for the BS240E response builder:

```bash
go test ./internal/analyzers/bs240e/ -v
```

## Configuration

Analyzer configs are defined in [`analyzers.DefaultConfigs()`](internal/analyzers/defaults.go):

| ID | Name | Type | Port |
|----|------|------|------|
| `bs240e-1` | BS240E Chemistry | `BS240E` | `5001` |
| `bc760-1` | BC760 Hematology | `BC760` | `5002` |

To add another instrument, append a new `analyzers.Config` with a unique `ID` and `Port`, then restart the bridge.

| Setting | Default | Location |
|---------|---------|----------|
| Analyzer configs | See table above | [`internal/analyzers/defaults.go`](internal/analyzers/defaults.go) |
| Simulator host | `localhost` | `-host` flag in [`cmd/simulator/main.go`](cmd/simulator/main.go) |
| Simulator port | `5001` | `-port` flag in [`cmd/simulator/main.go`](cmd/simulator/main.go) |

There is no external config file or environment variable support yet.

## Protocol reference

| Aspect | Details |
|--------|---------|
| Transport | TCP + MLLP (start `0x0B`, end `0x1C` + `0x0D`) |
| Inbound | `ORU^R01`, `QRY^Q02`, `ACK^Q03` |
| Outbound | `ACK^R01`, `QCK^Q02`, `DSR^Q03` |
| BS240E LIS identity | `BS240\|LABAPP\|LABAPP_LIS` |
| Character set | `ASCII` |

### Not supported

- ASTM
- HTTP/REST, gRPC, FHIR
- Inbound orders via `ORM^O01`
- Error acknowledgments (`AE`/`AR`)
- BC760 order download (`QRY^Q02`)
- Segments beyond MSH, PID, OBR, OBX, QRD, QRF, MSA, ERR, QAK, DSP, DSC (e.g. `PV1` is ignored)

### Example messages

**BS240E glucose result** ([`testdata/hl7/bs240e/glu.hl7`](testdata/hl7/bs240e/glu.hl7)):

```
MSH|^~\&|||||20260528122129||ORU^R01|3|P|2.3.1
PID|1|||||||O|||||||||||||||||||||||
OBR|1|600037975R|1|^|N|20260528115302|20260528115240|20260528115240||1^1||||20260528115240|Serum
OBX|1|NM|Glu-G|Glucose (GOD-POD Method)|87.884670|mg/dL|-|N|||F||87.884670|20260528122129|||0||
```

**BS240E order query** ([`testdata/hl7/bs240e/query.hl7`](testdata/hl7/bs240e/query.hl7)):

```
MSH|^~\&|||||20260701185824||QRY^Q02|1|P|2.3.1||||||ASCII|||
QRD|20260701185824|R|D|3|||RD|999999119R|OTH|||T|
QRF||||||RCT|COR|ALL||
```

**BS240E order response** (generated by bridge, excerpt):

```
MSH|^~\&|BS240|LABAPP|LABAPP_LIS||<ts>||QCK^Q02|P|2.3.1||||1||ASCII|||
MSA|AA|1|Message accepted|||0|
ERR|0|
QAK|SR|OK|
MSH|^~\&|BS240|LABAPP|LABAPP_LIS||<ts>||DSR^Q03|1|P|2.3.1||||||ASCII|||
MSA|AA|1|Message accepted|||0|
ERR|0|
QAK|SR|OK|
QRD|<ts>|R|D|3|||RD|999999119R|OTH|||T|
QRF||||||RCT|COR|ALL||
DSP|3||DEMIGOD|||
DSP|21||999999119R|||
DSP|26||Serum|||
DSP|29||Glu-G^^^|||
DSC||
```

**BC760 CBC** ([`testdata/hl7/bc760/cbc.hl7`](testdata/hl7/bc760/cbc.hl7)), excerpt:

```
MSH|^~\&|LabXpert|Mindray|||20260619180745||ORU^R01|5335|P|2.3.1||||||UNICODE
OBR|1||700025227|00001^Automated Count^99MRC|||20260619173101|||||||||||||||||HM|NotValidated|||||||User
OBX|11|NM|6690-2^WBC^LN||8.84|10*3/uL|4.00-10.00|N|||F
OBX|115|ED|15008^WBC Histogram. BMP^99MRC||^Image^BMP^Base64^<base64-data>
```

## Service layer

| Package | Status |
|---------|--------|
| [`internal/lis`](internal/lis) | Order lookup stub — returns test patient + `Glu-G^^^` for any barcode |
| [`internal/service/storage`](internal/service/storage) | `SaveBMP` helper — not yet wired into result handler |

Result persistence stubs in [`internal/server/handler.go`](internal/server/handler.go) (`saveRawMessage`, `storeResults`, `audit`) are not yet implemented.

## LIS database integration

Full integration spec (diagrams, table map, SQL, phased checklist): **[docs/LIS_INTEGRATION.md](docs/LIS_INTEGRATION.md)**

## Roadmap

- PostgreSQL integration in [`lis.Service`](internal/lis/service.go) — follow [docs/LIS_INTEGRATION.md](docs/LIS_INTEGRATION.md)
- Forward `ORU^R01` results to a LIS backend
- Persist BMP attachments via [`SaveBMP`](internal/service/storage/image.go)
- External config file (YAML/JSON) for analyzer definitions
- Simulator fixture replay for `query.hl7` and `cbc.hl7`
- BC760 bidirectional support if required
- Docker and CI

## Development

```bash
go build ./...
go test ./...
```

Module path: `github.com/iammessier/lis-machine-bridge`

The project uses only the Go standard library.
