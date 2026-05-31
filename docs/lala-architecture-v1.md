# LALA Memory Fabric — Architecture Specification v1

## Status: Draft
## Author: Dip

---

# 1. Summary

LALA is a typed, structured memory store for AI agent runtimes. It replaces unstructured vector-chunk memory with discrete, queryable record types and a full execution event log.

Core requirements:

1. Memory stored as typed records (FACT, CONSTRAINT, CAPABILITY, EVENT, DOCUMENT, TOOL_OUTPUT)
2. Every agent execution persisted as an ordered step sequence
3. Execution replay from stored steps without re-running inference
4. Memory retrieval traceable to source records
5. FTS5-based keyword retrieval — no embedding dependency in V1

---

# 2. Problem Statement

Existing agent memory implementations reduce all memory to:

```
Memory = chunk(document) → embed(chunk) → store(vector)
```

This model has the following failure modes:

**No retrieval explainability**: the system cannot identify which stored record caused a retrieval result, or why a similarity threshold was crossed.

**No execution replay**: agent runs are stateless beyond the final output. Decision chains, intermediate tool calls, tool outputs, and reasoning states are not persisted.

**No typed memory**: facts, constraints, capabilities, events, and decisions are all encoded uniformly as text chunks with no semantic differentiation at the storage layer.

**Retrieval is non-deterministic**: cosine similarity over embeddings produces different results across model versions, quantization levels, and embedding drift.

---

# 3. Requirements

### Functional

| ID  | Requirement |
|-----|-------------|
| G1  | Memory records must be stored as typed rows with explicit `memory_type` values |
| G2  | Every agent run must be persisted as an ordered sequence of typed steps in `agent_steps` |
| G3  | Given a `run_id`, the full execution must be reconstructable from stored steps |
| G4  | Every retrieval operation must return the source `memory_type` and `id` alongside the result |
| G5  | All memory operations must emit OpenTelemetry-compatible spans with `trace_id`, `span_id`, `parent_span_id` |

### Non-Functional

| ID   | Constraint |
|------|------------|
| NG1  | No embedding model dependency in V1 |
| NG2  | No graph database dependency in V1 |
| NG3  | Single-node SQLite only in V1 — no distributed store |

---

# 4. Architecture

```
Agent Runtime
     │
     ▼
Retrieval Engine          ← type-aware query planner
     │
     ▼
Memory Fabric
     │
     ├── Structured Memory Store    (memory_entries table)
     ├── Document Store             (documents table)
     └── Event Store                (agent_runs + agent_steps tables)
                                          │
                                          ▼
                                   Replay Engine      ← step reconstructor
                                          │
                                          ▼
                                    Trace Store        (traces table)
```

All components write to a single SQLite file. No network I/O for storage in V1.

---

# 5. Memory Type Definitions

All structured memory is stored in `memory_entries` with a discriminated `memory_type` column.

### FACT

Stable key-value assertion about a subject.

```json
{
  "type": "FACT",
  "subject": "user",
  "key": "database",
  "value": "postgresql"
}
```

### CONSTRAINT

A restriction applied to agent decision-making, with an explicit operation field.

```json
{
  "type": "CONSTRAINT",
  "subject": "user",
  "key": "cloud_provider",
  "value": "aws",
  "operation": "deny"
}
```

Valid `operation` values: `deny`, `require`, `limit`

### CAPABILITY

Records that a tool or system resource is available to the agent.

```json
{
  "type": "CAPABILITY",
  "tool": "kubectl"
}
```

### EVENT

An occurrence timestamped and associated with a run or agent context.

```json
{
  "type": "EVENT",
  "event": "deployment_completed"
}
```

### DOCUMENT

Raw unstructured text, stored separately in the `documents` table and indexed via FTS5.

```json
{
  "type": "DOCUMENT",
  "title": "deployment-guide",
  "content": "..."
}
```

### TOOL_OUTPUT

Serialized output from a tool call, associated with a `run_id` and `step_number`.

```json
{
  "type": "TOOL_OUTPUT",
  "tool": "kubectl",
  "result": "deployment created"
}
```

---

# 6. Storage

**Engine**: SQLite 3.x with FTS5 extension enabled.

Rationale:
- Single-file, zero-dependency deployment
- ACID-compliant with WAL mode for concurrent reads
- FTS5 available without external search infrastructure
- Portable across dev and production environments up to single-node scale limits

No network database, no external search engine, no embedding store required in V1.

---

# 7. Schema

### `memory_entries`

```sql
CREATE TABLE memory_entries (
    id          TEXT PRIMARY KEY,
    memory_type TEXT NOT NULL,   -- FACT | CONSTRAINT | CAPABILITY | EVENT | TOOL_OUTPUT
    subject     TEXT,
    key         TEXT,
    value       TEXT,
    source      TEXT,
    metadata    TEXT,            -- JSON blob for type-specific fields
    created_at  DATETIME NOT NULL DEFAULT (datetime('now'))
);
```

### `documents`

```sql
CREATE TABLE documents (
    id         TEXT PRIMARY KEY,
    title      TEXT,
    content    TEXT,
    metadata   TEXT,
    created_at DATETIME NOT NULL DEFAULT (datetime('now'))
);
```

### `agent_runs`

```sql
CREATE TABLE agent_runs (
    id          TEXT PRIMARY KEY,
    agent_id    TEXT NOT NULL,
    started_at  DATETIME NOT NULL,
    finished_at DATETIME,
    status      TEXT NOT NULL    -- running | completed | failed
);
```

### `agent_steps`

```sql
CREATE TABLE agent_steps (
    id          TEXT PRIMARY KEY,
    run_id      TEXT NOT NULL REFERENCES agent_runs(id),
    step_number INTEGER NOT NULL,
    step_type   TEXT NOT NULL,   -- see §13 for enum
    payload     TEXT NOT NULL,   -- JSON: full input/output for this step
    timestamp   DATETIME NOT NULL DEFAULT (datetime('now'))
);
```

### `traces`

```sql
CREATE TABLE traces (
    trace_id        TEXT NOT NULL,
    span_id         TEXT NOT NULL,
    parent_span_id  TEXT,        -- NULL for root span
    operation_name  TEXT NOT NULL,
    start_time      DATETIME NOT NULL,
    end_time        DATETIME
);
```

---

# 8. Full-Text Search

FTS5 virtual tables are kept in sync with their source tables via application-layer writes (no triggers in V1).

```sql
CREATE VIRTUAL TABLE memory_fts USING fts5(
    subject,
    key,
    value,
    content='memory_entries',
    content_rowid='rowid'
);
```

```sql
CREATE VIRTUAL TABLE document_fts USING fts5(
    title,
    content,
    content='documents',
    content_rowid='rowid'
);
```

Example query:

```sql
SELECT m.* FROM memory_entries m
JOIN memory_fts ON m.rowid = memory_fts.rowid
WHERE memory_fts MATCH 'postgresql';
```

No embedding model is invoked at query time.

---

# 9. Ingestion Pipeline

### Current (pre-LALA)

```
raw_document → chunk() → store(vector_db)
```

Information type is lost at ingestion. All records are structurally identical post-storage.

### V1 Pipeline

```
raw_input
    │
    ▼
Extractor          ← parses input, identifies candidate assertions
    │
    ▼
Classifier         ← assigns memory_type per extracted record
    │
    ▼
Memory Writer      ← writes to memory_entries or documents + updates FTS index
```

**Example**

Input: `"User uses PostgreSQL."`

Extractor output:
```json
{ "type": "FACT", "subject": "user", "key": "database", "value": "postgresql" }
```

Writer executes:
```sql
INSERT INTO memory_entries (id, memory_type, subject, key, value, created_at)
VALUES (?, 'FACT', 'user', 'database', 'postgresql', datetime('now'));

INSERT INTO memory_fts (subject, key, value) VALUES ('user', 'database', 'postgresql');
```

---

# 10. Retrieval Engine

The retrieval planner selects which `memory_type` values to query based on the incoming request context. It does not load all memory types for every query.

**Planner decision table**:

| Request Context        | Loaded Types                              |
|------------------------|-------------------------------------------|
| Action/execution task  | FACT, CONSTRAINT, CAPABILITY              |
| Document lookup        | DOCUMENT                                  |
| History/audit query    | EVENT, TOOL_OUTPUT                        |
| Full context build     | All types                                 |

**Example**

Query: `"Generate deployment plan"`

Planner selects: FACT, CONSTRAINT, CAPABILITY, DOCUMENT

Retrieved:
```
FACT:        database = postgresql
CONSTRAINT:  cloud_provider deny aws
CAPABILITY:  tool = kubectl
DOCUMENT:    title = deployment-guide
```

Each result includes its `id` and `memory_type` for traceability.

---

# 11. Agent Event Store

Every step of every agent run is written to `agent_steps` as a JSON payload with a monotonically increasing `step_number` within the `run_id` scope.

**Minimal step sequence for a tool invocation**:

```json
{ "run_id": "abc123", "step_number": 1, "step_type": "TOOL_CALL",    "payload": { "tool": "kubectl", "args": ["get", "pods"] } }
{ "run_id": "abc123", "step_number": 2, "step_type": "TOOL_RESULT",  "payload": { "tool": "kubectl", "stdout": "...", "exit_code": 0 } }
{ "run_id": "abc123", "step_number": 3, "step_type": "LLM_CALL",     "payload": { "prompt": "...", "context_snapshot": {} } }
{ "run_id": "abc123", "step_number": 4, "step_type": "LLM_RESPONSE", "payload": { "response": "..." } }
```

---

# 12. Replay

Given a `run_id`, the replay engine:

1. Loads all rows from `agent_steps WHERE run_id = ?` ordered by `step_number`
2. Deserializes each `payload`
3. Reconstructs the context state at each step boundary
4. Emits a sequential timeline of: memory state → tool inputs → tool outputs → LLM inputs → LLM outputs

Replay does **not** re-invoke the LLM or any tool. All required data is read from `agent_steps.payload`.

```
run_id
  │
  ▼
SELECT * FROM agent_steps WHERE run_id = ? ORDER BY step_number ASC
  │
  ▼
for each step: deserialize payload, restore context
  │
  ▼
emit timeline: [{step_number, step_type, payload, timestamp}, ...]
```

**Fields required in payload for full replay**:

- `LLM_CALL.payload.prompt` — exact prompt sent
- `LLM_CALL.payload.context_snapshot` — memory state at call time
- `TOOL_CALL.payload.args` — exact tool invocation arguments
- `TOOL_RESULT.payload.stdout` / `.stderr` / `.exit_code`
- `LLM_RESPONSE.payload.response` — raw model output

---

# 13. Step Type Enum

```
LLM_CALL       — LLM invocation with full prompt and context snapshot
LLM_RESPONSE   — raw LLM output
MEMORY_READ    — retrieval query + result set
MEMORY_WRITE   — record written to memory_entries or documents
TOOL_CALL      — tool invocation with arguments
TOOL_RESULT    — tool stdout/stderr/exit_code
DECISION       — agent-internal branching point with reason
SYSTEM_EVENT   — lifecycle events (run started, run completed, error)
```

---

# 14. Observability

Every memory operation, tool call, and LLM invocation opens a span. Spans are written to the `traces` table.

```
agent_run (root span)
  ├── MEMORY_READ span
  │     └── FTS query span
  ├── TOOL_CALL span
  │     └── TOOL_RESULT span
  ├── LLM_CALL span
  │     └── LLM_RESPONSE span
  └── MEMORY_WRITE span
```

**Span fields** (OpenTelemetry-compatible):

| Field            | Type     | Notes                          |
|------------------|----------|--------------------------------|
| `trace_id`       | TEXT     | W3C trace-id format            |
| `span_id`        | TEXT     | W3C span-id format             |
| `parent_span_id` | TEXT     | NULL for root span             |
| `operation_name` | TEXT     | matches step_type              |
| `start_time`     | DATETIME |                                |
| `end_time`       | DATETIME | NULL while in-flight           |

Spans are stored in the `traces` table locally. Export to an OTLP collector is a V2 concern.

---

# 15. V2: Graph Layer (deferred)

Not implemented in V1. Schema defined here for forward compatibility.

```sql
CREATE TABLE nodes (
    id       TEXT PRIMARY KEY,
    type     TEXT NOT NULL,   -- e.g. technology, person, service
    metadata TEXT
);

CREATE TABLE edges (
    id        TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES nodes(id),
    target_id TEXT NOT NULL REFERENCES nodes(id),
    relation  TEXT NOT NULL   -- e.g. uses, depends_on, owns
);
```

Example data:

```json
{ "id": "user:dip",        "type": "person" }
{ "id": "tech:postgresql", "type": "technology" }
{ "source_id": "user:dip", "target_id": "tech:postgresql", "relation": "uses" }
```

Graph queries enable traversal-based retrieval that cannot be expressed as FTS queries.

---

# 16. V2: Vector Layer (deferred)

Vector embeddings are not introduced until all of the following are operational:

1. Structured memory store with all 6 memory types
2. Execution event store with full step logging
3. Replay engine verified against stored runs
4. Observability spans covering all operations
5. Graph layer (§15)

Vectors will be used for similarity search over `DOCUMENT` content only. `FACT`, `CONSTRAINT`, `CAPABILITY`, `EVENT`, and `TOOL_OUTPUT` records are not candidates for vector retrieval — their fields are discrete and queryable by exact match or FTS.

---

# 17. Repository Structure

```
lala/
├── ingestion/          # Extractor + Classifier + Memory Writer
│
├── memory/
│   ├── facts/
│   ├── constraints/
│   ├── capabilities/
│   ├── events/
│   ├── documents/
│   └── tool_outputs/
│
├── retrieval/          # Planner + type-aware query execution
│
├── replay/
│   ├── runs/           # Run lifecycle management
│   └── steps/          # Step serialization/deserialization
│
├── tracing/            # Span writer, OTel-compatible structs
│
├── storage/
│   └── sqlite/         # DB init, migrations, connection pool
│
└── api/                # External interface (HTTP or gRPC)
```