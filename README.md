# LIS Machine Bridge

A TCP/MLLP bridge for receiving HL7 lab results from clinical analyzers. Built in Go with no external dependencies, it listens for analyzer connections, parses observation result messages, logs them, and sends back HL7 acknowledgments.

The project targets the **BS240E** analyzer and is designed to sit between lab instruments and a Laboratory Information System (LIS). Today it implements the **analyzer → bridge** path: ingestion and ACK. Forwarding results to a LIS, persisting attachments to disk, and runtime configuration are not yet wired up.

## Features

- HL7 v2.3.1 over MLLP (Minimal Lower Layer Protocol)
- Inbound `ORU^R01` parsing for segments: **MSH**, **PID**, **OBR**, **OBX**, **MSA**
- OBX value-type handling for numeric/text results and **ED** (encapsulated data) attachments
- Automatic `ACK^R01` generation with sender/receiver swap ([`internal/hl7/ack.go`](internal/hl7/ack.go))
- Concurrent per-connection handling ([`internal/server/server.go`](internal/server/server.go))
- Built-in simulator for local testing ([`cmd/simulator`](cmd/simulator))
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
│   └── simulator/           # Test client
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
| [`cmd/simulator`](cmd/simulator) | Test client |
| [`internal/server`](internal/server) | TCP listener, connection loop, logging, ACK dispatch |
| [`internal/mllp`](internal/mllp) | MLLP read/write framing |
| [`internal/hl7`](internal/hl7) | Parse, encode, segment models, ACK builder, ED parser |
| [`internal/service/storage`](internal/service/storage) | File persistence helpers (`SaveBMP`) |
| [`internal/simulator`](internal/simulator) | Sample ORU payload and client |

### Message flow

1. Analyzer connects to the bridge over TCP.
2. Analyzer sends an MLLP-framed `ORU^R01` message.
3. Bridge strips MLLP framing, parses HL7 segments, and logs raw and parsed data.
4. For each `OBX` segment, the bridge reads scalar values (`NM`, `ST`, etc.) or decodes `ED` attachments (e.g. BMP images).
5. Bridge builds an `ACK^R01` with `MSA|AA|<messageControlId>`, encodes it, and sends it back over MLLP.
6. Connection stays open for additional messages until the analyzer disconnects.

## HL7 data model

The central type is [`hl7.Message`](internal/hl7/message.go):

| Field | Segment | Purpose |
|-------|---------|---------|
| `Header` | MSH | Message metadata, sender/receiver, type, version |
| `Patient` | PID | Patient ID and name |
| `Orders` | OBR | Sample ID, specimen, collection time |
| `Results` | OBX | Test code, value or attachment, units, flags |
| `MSA` | MSA | Acknowledgment code (outbound ACK messages only) |

### OBX value types

[`parseOBX`](internal/hl7/parser_segments.go) branches on `OBX-2` (value type). Supported constants are defined in [`internal/hl7/constants.go`](internal/hl7/constants.go):

| Value type | Handling |
|------------|----------|
| `NM` | Numeric — value stored in `OBX.Value` |
| `ST` | String — value stored in `OBX.Value` |
| `TX` | Text — value stored in `OBX.Value` |
| `FT` | Formatted text — value stored in `OBX.Value` |
| `CE` | Coded element — value stored in `OBX.Value` |
| `ED` | Encapsulated data — parsed into `OBX.Attachment` |

For `ED` segments, [`parseED`](internal/hl7/parser_ed.go) splits `OBX-5` on `^` and base64-decodes the payload:

| Component | Field | Maps to |
|-----------|-------|---------|
| 1 | Source application | `ED.SourceApplication` |
| 2 | Type of data | `ED.Type` (e.g. `Image`) |
| 3 | Data subtype | `ED.Subtype` (e.g. `BMP`) |
| 4 | Encoding | `ED.Encoding` (e.g. `Base64`) |
| 5 | Data | `ED.Data` (decoded bytes) |

When an attachment is present, the server logger prints type, subtype, encoding, and byte size ([`internal/server/logger.go`](internal/server/logger.go)).

## Prerequisites

- Go **1.22.2+**

## Quick start

Start the bridge in one terminal:

```bash
go run ./cmd/bridge
```

In a second terminal, send a sample result message with the simulator:

```bash
go run ./cmd/simulator
```

The bridge logs the connection, raw HL7 payload, parsed fields (message type, sample ID, test code/value/unit, attachment metadata when present), and the ACK it sends back.

### Build binaries

```bash
go build -o bridge ./cmd/bridge
go build -o simulator ./cmd/simulator
```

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

### Not supported

- ASTM
- HTTP/REST, gRPC, FHIR
- Inbound orders (`ORM^O01`)
- Error acknowledgments (`AE`/`AR` — constants exist but are not sent)

### Example message

The simulator sends this sample `ORU^R01` (glucose result on sample `600037975R`):

```
MSH|^~\&|||||20260528122129||ORU^R01|3|P|2.3.1
PID|1|||||||O|||||||||||||||||||||||
OBR|1|600037975R|1|^|N|20260528115302|20260528115240|20260528115240||1^1||||20260528115240|Serum
OBX|1|NM|Glu-G|Glucose (GOD-POD Method)|87.884670|mg/dL|-|N|||F||87.884670|20260528122129|||0||
```

An `ED`-type OBX for a BMP attachment would look like:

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
- Simulator ACK verification (`receive()` exists but is not called)
- Tests, Docker, and CI

## Development

Verify the project compiles:

```bash
go build ./...
```

Module path: `github.com/iammessier/lis-machine-bridge`

The project uses only the Go standard library — no `go mod download` step is needed beyond installing the Go toolchain.
