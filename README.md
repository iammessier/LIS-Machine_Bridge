# LIS Machine Bridge

A TCP/MLLP bridge for receiving HL7 lab results from clinical analyzers. Built in Go with no external dependencies, it listens for analyzer connections, parses observation result messages, logs them, and sends back HL7 acknowledgments.

The bridge sits between lab instruments and a Laboratory Information System (LIS). Today it implements the **analyzer → bridge** path: ingestion and ACK. Forwarding results to a LIS, persisting attachments to disk, and runtime configuration are not yet wired up.

## Supported analyzers

| Analyzer | Manufacturer | Message profile | Sample fixture |
|----------|--------------|-----------------|----------------|
| **BS240E** | — | Single `NM` result (e.g. glucose) | [`testdata/hl7/bs240e/glu.hl7`](testdata/hl7/bs240e/glu.hl7) |
| **BC760** (BC-7M Series) | Mindray | Full CBC + diff (`NM`, `ST`, `IS`) with BMP histogram/scattergram attachments (`ED`) | [`testdata/hl7/bc760/cbc.hl7`](testdata/hl7/bc760/cbc.hl7) |

Both instruments send `ORU^R01` over MLLP and expect an `ACK^R01` with `MSA|AA|<messageControlId>` in return. The ACK echoes the inbound message control ID and swaps MSH sender/receiver fields ([`internal/hl7/ack.go`](internal/hl7/ack.go), [`internal/hl7/encode_msh.go`](internal/hl7/encode_msh.go)).

## Features

- HL7 v2.3.1 over MLLP (Minimal Lower Layer Protocol)
- Inbound `ORU^R01` parsing for segments: **MSH**, **PID**, **OBR**, **OBX**, **MSA**
- OBX value-type handling for numeric/text results and **ED** (encapsulated data) attachments
- OBR sample ID resolution across analyzer-specific field layouts ([`OBR.SampleID()`](internal/hl7/helpers.go))
- Automatic `ACK^R01` generation with sender/receiver swap
- Concurrent per-connection handling ([`internal/server/server.go`](internal/server/server.go))
- Built-in simulator for local testing ([`cmd/simulator`](cmd/simulator))
- Reference HL7 captures for BS240E and BC760 ([`testdata/`](testdata/))
- Zero external Go dependencies ([`go.mod`](go.mod))

## Architecture

```mermaid
sequenceDiagram
    participant Analyzer as LabAnalyzer
    participant Bridge as lis_machine_bridge
    participant LIS as LIS

    Analyzer->>Bridge: MLLP ORU_R01
    Bridge->>Bridge: Parse and log
    Bridge->>Analyzer: MLLP ACK_R01
    Note over Bridge,LIS: LIS integration not built yet
```

### Project layout

```
lis-machine-bridge/
├── cmd/
│   ├── bridge/              # Server entry point
│   └── simulator/           # Test client (BS240E glucose sample)
├── testdata/
│   └── hl7/
│       ├── bs240e/          # BS240E glucose capture
│       └── bc760/           # BC760 CBC + graph capture
└── internal/
    ├── server/              # TCP listener, connection loop, logging, ACK dispatch
    ├── mllp/                # MLLP read/write framing
    ├── hl7/                 # Parse, encode, segment models, ACK builder, ED parser
    ├── service/
    │   └── storage/         # File persistence helpers (not yet wired in)
    └── simulator/           # Sample ORU payload and client
```

| Package | Role |
|---------|------|
| [`cmd/bridge`](cmd/bridge) | Server entry point |
| [`cmd/simulator`](cmd/simulator) | Test client (sends BS240E glucose sample) |
| [`internal/server`](internal/server) | TCP listener, connection loop, logging, ACK dispatch |
| [`internal/mllp`](internal/mllp) | MLLP read/write framing |
| [`internal/hl7`](internal/hl7) | Parse, encode, segment models, ACK builder, ED parser |
| [`internal/service/storage`](internal/service/storage) | File persistence helpers (`SaveBMP`) |
| [`internal/simulator`](internal/simulator) | Sample ORU payload and client |
| [`testdata/hl7/`](testdata/hl7/) | Real analyzer message captures for manual testing |

### Message flow

1. Analyzer connects to the bridge over TCP.
2. Analyzer sends an MLLP-framed `ORU^R01` message.
3. Bridge strips MLLP framing, parses HL7 segments, and logs raw and parsed data.
4. For each `OBX` segment, the bridge reads scalar values (`NM`, `ST`, `IS`, etc.) or decodes `ED` attachments (BMP histograms and scattergrams).
5. Bridge builds an `ACK^R01` with `MSA|AA|<messageControlId>`, encodes it with a fresh MSH timestamp, and sends it back over MLLP.
6. Connection stays open for additional messages until the analyzer disconnects.

## HL7 data model

The central type is [`hl7.Message`](internal/hl7/message.go):

| Field | Segment | Purpose |
|-------|---------|---------|
| `Header` | MSH | Message metadata, sender/receiver, type, version |
| `Patient` | PID | Patient ID and name |
| `Orders` | OBR | Placer/filler order numbers, specimen, collection time |
| `Results` | OBX | Test code, value or attachment, units, flags |
| `MSA` | MSA | Acknowledgment code (outbound ACK messages only) |

Unknown segments (e.g. `PV1` in BC760 messages) are silently skipped by the dispatcher ([`internal/hl7/dispatcher.go`](internal/hl7/dispatcher.go)).

### OBR sample ID

Analyzers place the sample identifier in different OBR fields. The bridge stores both and resolves via [`OBR.SampleID()`](internal/hl7/helpers.go):

| Field | HL7 position | BS240E example | BC760 example |
|-------|--------------|----------------|---------------|
| `PlacerOrderNumber` | OBR-2 | `600037975R` | *(empty)* |
| `FillerOrderNumber` | OBR-3 | `1` | `700025227` |

`SampleID()` returns `PlacerOrderNumber` when present, otherwise `FillerOrderNumber`.

### OBX value types

[`parseOBX`](internal/hl7/parser_segments.go) branches on `OBX-2` (value type):

| Value type | Handling |
|------------|----------|
| `NM` | Numeric — value stored in `OBX.Value` |
| `ST` | String — value stored in `OBX.Value` |
| `TX` | Text — value stored in `OBX.Value` |
| `FT` | Formatted text — value stored in `OBX.Value` |
| `CE` | Coded element — value stored in `OBX.Value` |
| `IS` | Coded value for status fields — value stored in `OBX.Value` (BC760 metadata OBX) |
| `ED` | Encapsulated data — parsed into `OBX.Attachment` |
| *(other)* | Treated as scalar — value stored in `OBX.Value` |

Named constants for `NM` through `ED` are in [`internal/hl7/constants.go`](internal/hl7/constants.go).

### ED attachments

For `ED` segments, [`parseED`](internal/hl7/parser_ed.go) splits `OBX-5` on `^` and base64-decodes the payload:

| Component | Field | Maps to |
|-----------|-------|---------|
| 1 | Source application | `ED.SourceApplication` |
| 2 | Type of data | `ED.Type` (e.g. `Image`) |
| 3 | Data subtype | `ED.Subtype` (e.g. `BMP`) |
| 4 | Encoding | `ED.Encoding` (e.g. `Base64`) |
| 5 | Data | `ED.Data` (decoded bytes) |

BC760 CBC messages include eight `ED` OBX segments at the end of the result set — WBC/RBC/PLT histograms, scattergrams, and diff plots. When an attachment is present, the server logger prints type, subtype, encoding, and byte size ([`internal/server/logger.go`](internal/server/logger.go)).

## Prerequisites

- Go **1.22.2+**

## Quick start

Start the bridge in one terminal:

```bash
go run ./cmd/bridge
```

In a second terminal, send the built-in BS240E glucose sample:

```bash
go run ./cmd/simulator
```

The bridge logs the connection, raw HL7 payload, parsed fields (message type, sample ID, test code/value/unit, attachment metadata when present), and the ACK it sends back.

### Build binaries

```bash
go build -o bridge ./cmd/bridge
go build -o simulator ./cmd/simulator
```

### Testing with captured messages

The simulator sends the BS240E glucose message only. To test BC760 CBC messages (114+ OBX segments with BMP attachments), replay a fixture from [`testdata/hl7/`](testdata/hl7/) using any MLLP client pointed at `localhost:5000`.

Example fixture paths:

- [`testdata/hl7/bs240e/glu.hl7`](testdata/hl7/bs240e/glu.hl7) — single glucose result
- [`testdata/hl7/bc760/cbc.hl7`](testdata/hl7/bc760/cbc.hl7) — full CBC panel with histogram/scattergram graphs

Fixture files use `\n` line endings; MLLP framing must be applied when sending over TCP.

## Configuration

There is no config file or environment variable support today.

| Setting | Default | Location |
|---------|---------|----------|
| Listen address | `:5000` | [`cmd/bridge/main.go`](cmd/bridge/main.go) |
| Simulator target | `localhost:5000` | [`cmd/simulator/main.go`](cmd/simulator/main.go) |

To change ports or hosts, edit the source directly.

## Protocol reference

| Aspect | Details |
|--------|---------|
| Transport | TCP + MLLP framing (start `0x0B`, end `0x1C` + `0x0D`) |
| Inbound message | `ORU^R01` (HL7 2.3.1) |
| Outbound message | `ACK^R01` with `MSA\|AA\|<messageControlId>` |
| Parsed OBX fields | Test code, name, value, unit, reference range, flag, status, attachment |
| ACK MSH | Swaps inbound sender/receiver; timestamp set to current time at encode |

### Not supported

- ASTM
- HTTP/REST, gRPC, FHIR
- Inbound orders (`ORM^O01`)
- Error acknowledgments (`AE`/`AR` — constants exist but are not sent)
- Segments beyond MSH, PID, OBR, OBX, MSA (e.g. `PV1` is ignored)

### Example messages

**BS240E glucose** ([`testdata/hl7/bs240e/glu.hl7`](testdata/hl7/bs240e/glu.hl7)) — sample `600037975R`:

```
MSH|^~\&|||||20260528122129||ORU^R01|3|P|2.3.1
PID|1|||||||O|||||||||||||||||||||||
OBR|1|600037975R|1|^|N|20260528115302|20260528115240|20260528115240||1^1||||20260528115240|Serum
OBX|1|NM|Glu-G|Glucose (GOD-POD Method)|87.884670|mg/dL|-|N|||F||87.884670|20260528122129|||0||
```

**BC760 CBC** ([`testdata/hl7/bc760/cbc.hl7`](testdata/hl7/bc760/cbc.hl7)) — sample `700025227`, excerpt:

```
MSH|^~\&|LabXpert|Mindray|||20260619180745||ORU^R01|5335|P|2.3.1||||||UNICODE
PID|1||^^^^MR
OBR|1||700025227|00001^Automated Count^99MRC|||20260619173101|||||||||||||||||HM|NotValidated|||||||User
OBX|11|NM|6690-2^WBC^LN||8.84|10*3/uL|4.00-10.00|N|||F
OBX|115|ED|15008^WBC Histogram. BMP^99MRC||^Image^BMP^Base64^<base64-encoded-bmp-data>
```

An `ED`-type OBX for a BMP attachment follows this pattern:

```
OBX|2|ED|Chart||^Image^BMP^Base64^<base64-encoded-bmp-data>
```

## Service layer

[`internal/service/storage`](internal/service/storage) holds persistence helpers that are not yet called from the message handler:

- [`SaveBMP`](internal/service/storage/image.go) — writes decoded attachment bytes to a file on disk

The handler still has commented stubs for the full persistence pipeline ([`internal/server/handler.go`](internal/server/handler.go)):

```go
// s.saveRawMessage(msg)
// s.storeResults(msg)
// s.audit(msg)
```

## Roadmap

- Forward results to a LIS (`storeResults`, `saveRawMessage`, `audit` in handler)
- Wire `SaveBMP` into the handler for `ED` attachments
- Configurable listen address and CLI flags
- Simulator support for replaying `testdata/` fixtures (BC760 CBC)
- Simulator ACK verification (`receive()` exists but is not called)
- Parse additional segments (`PV1`) and OBR test code fields
- Automated tests, Docker, and CI

## Development

Verify the project compiles:

```bash
go build ./...
```

Module path: `github.com/iammessier/lis-machine-bridge`

The project uses only the Go standard library — no `go mod download` step is needed beyond installing the Go toolchain.
