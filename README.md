
<div align="center">

# AI Classroom

### Intelligent Learning. Reliable AI. Observable Systems.

An AI-powered learning platform that transforms passive video consumption into an interactive, multilingual, and personalized educational experience.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3776AB?style=for-the-badge&logo=python&logoColor=white)
![FastAPI](https://img.shields.io/badge/FastAPI-009688?style=for-the-badge&logo=fastapi&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=for-the-badge&logo=typescript&logoColor=white)

![Kafka](https://img.shields.io/badge/Apache_Kafka-231F20?style=for-the-badge&logo=apachekafka&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)

![Prometheus](https://img.shields.io/badge/Prometheus-E6522C?style=flat-square&logo=prometheus&logoColor=white)
![Grafana](https://img.shields.io/badge/Grafana-F46800?style=flat-square&logo=grafana&logoColor=white)
![Loki](https://img.shields.io/badge/Loki-Logs-F5A800?style=flat-square)
![Tempo](https://img.shields.io/badge/Tempo-Tracing-7B61FF?style=flat-square)
![Alloy](https://img.shields.io/badge/Grafana_Alloy-Telemetry-F46800?style=flat-square)
![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-425CC7?style=flat-square&logo=opentelemetry)

![Gemini](https://img.shields.io/badge/Google_Gemini-4285F4?style=flat-square&logo=googlegemini&logoColor=white)
![Groq](https://img.shields.io/badge/Groq-LLM_Inference-F55036?style=flat-square)
![JWT](https://img.shields.io/badge/JWT-Authentication-000000?style=flat-square&logo=jsonwebtokens)
![Whisper](https://img.shields.io/badge/Faster_Whisper-Speech_AI-6D28D9?style=flat-square)
![Status](https://img.shields.io/badge/Status-Active_Development-success?style=flat-square)

[Overview](#overview) ·
[Architecture](#system-architecture) ·
[AI Engineering](#ai-engineering) ·
[Reliability](#reliability-and-fault-tolerance) ·
[Observability](#observability) ·
[Getting Started](#getting-started)

</div>

---

## Overview

AI Classroom is a full-stack, AI-powered educational platform designed to make digital learning more interactive, accessible, and personalized.

The platform combines contextual AI tutoring, multilingual transcript processing, automated educational note generation, speech processing, and persistent learning-session management within a unified learning environment.

Beyond its educational capabilities, AI Classroom explores a fundamental engineering challenge:

> How can applications integrate computationally expensive, unreliable, and quota-constrained AI services without compromising responsiveness, data integrity, security, or operational visibility?

The system addresses this challenge through a polyglot backend architecture, durable asynchronous processing, transactional persistence, provider-aware recovery mechanisms, secure authentication, and a three-pillar observability stack.

### Engineering at a Glance

| Engineering Domain | Implementation |
|---|---|
| Application Architecture | Go application backend and Python AI service |
| Distributed Processing | Apache Kafka with asynchronous AI workers |
| Data Consistency | PostgreSQL transactions and row-level locking |
| Fault Tolerance | Checkpointing, dispatch leases, retries and provider cooldowns |
| AI Engineering | Multi-provider LLM integration and contextual prompt engineering |
| Authentication | Secure email links, hashed tokens and JWT session versioning |
| Metrics | Prometheus |
| Structured Logging | Go slog, Grafana Alloy and Loki |
| HTTP Tracing | OpenTelemetry and Grafana Tempo |
| Visualization | Grafana |
| Frontend | React, TypeScript and Vite |

**Project maturity:** Active development. Locally runnable architecture implementing production-oriented engineering patterns, with further deployment, load-testing, and operational-hardening work planned.

---

## Table of Contents

- [Problem Statement](#problem-statement)
- [Product Capabilities](#product-capabilities)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [AI Engineering](#ai-engineering)
- [Event-Driven Processing](#event-driven-processing)
- [Reliability and Fault Tolerance](#reliability-and-fault-tolerance)
- [Backend Engineering](#backend-engineering)
- [Database Architecture](#database-architecture)
- [Authentication and Security](#authentication-and-security)
- [Observability](#observability)
- [API Reference](#api-reference)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [Operational Runbook](#operational-runbook)
- [Engineering Decisions](#engineering-decisions)
- [Current Limitations](#current-limitations)
- [Roadmap](#roadmap)
- [Engineering Competencies](#engineering-competencies)

---

## Problem Statement

Traditional video-based learning platforms primarily focus on delivering educational content rather than enabling active interaction with it.

Students frequently encounter:

- Difficulty understanding complex concepts.
- Language barriers in educational content.
- Limited opportunities for immediate doubt clarification.
- Time-consuming preparation of study notes.
- Fragmented learning resources.
- Limited accessibility through voice interaction.

AI Classroom addresses these challenges by combining educational videos with context-aware AI assistance and automated learning workflows.

From a systems-engineering perspective, the application also addresses:

- Long-running AI inference requests.
- External provider failures and rate limits.
- Reliable execution of background workloads.
- Duplicate event processing.
- Concurrent database access.
- Authentication and session invalidation.
- Monitoring and debugging across application components.

---

## Product Capabilities

### Intelligent AI Tutor

- Context-aware question answering using video transcripts.
- Educational explanations with practical examples.
- Follow-up question support.
- Configurable AI tutor identity.
- Markdown-formatted responses.
- Mathematical expressions rendered using LaTeX and KaTeX.
- English, Telugu and Hindi support.

### Interactive Video Learning

- YouTube educational video integration.
- Automatic retrieval of available transcripts.
- Timestamp-aware transcript representation.
- Side-by-side video and AI tutor interface.
- Dedicated video-only and chat-only learning modes.

### Automated Study Notes

- AI-generated notes from educational transcripts.
- Chunk-based processing of long videos.
- Asynchronous Kafka-backed generation.
- Persistent job progress tracking.
- Resumable processing after failures.
- PostgreSQL-backed note storage.
- Markdown previews.
- Text export and printable PDF support.
- Token-based note sharing.
- Saved-note deletion.

### Multilingual Learning

- English, Telugu and Hindi learning support.
- AI-assisted transcript translation.
- Background translation jobs.
- Preservation of transcript timestamps.
- Language-aware tutoring.

### Voice-Enabled Learning

- Browser-based speech recognition.
- Voice input for student questions.
- Gemini-powered text-to-speech.
- Audio playback of tutor responses.
- Faster Whisper-based audio processing.
- CPU-oriented speech inference.

### Account and Learning Management

- User registration and authentication.
- Secure email-link verification.
- Password recovery through expiring links.
- JWT-protected application resources.
- Session invalidation after password reset.
- Persistent learning sessions.
- Saved educational documents.
- Learning history and profile management.

---

## Technology Stack

### Application Backend

| Technology | Responsibility |
|---|---|
| Go | Application services and business logic |
| Gin | HTTP routing and middleware |
| database/sql | Database abstraction |
| lib/pq | PostgreSQL connectivity |
| JWT | Authentication and authorization |
| bcrypt | Password hashing |
| crypto/rand | Secure random token generation |
| SHA-256 | Authentication token hashing |
| SMTP | Verification and recovery email delivery |

### AI Engineering

| Technology | Responsibility |
|---|---|
| Python | AI processing and worker execution |
| FastAPI | AI service APIs |
| Uvicorn | ASGI application server |
| Pydantic | Input schemas and validation |
| Google Gemini | LLM inference and educational generation |
| Groq | Alternative LLM inference |
| Faster Whisper | Speech processing |
| Gemini TTS | Speech generation |
| YouTube Transcript API | Transcript retrieval |
| Prompt Engineering | Contextual tutoring and educational content |

### Distributed Systems and Persistence

| Technology | Responsibility |
|---|---|
| Apache Kafka | Asynchronous event delivery |
| KRaft | Kafka metadata and controller management |
| Confluent Kafka | Python producers and consumers |
| PostgreSQL | Authoritative application and job state |
| JSONB | Transcript chunks and AI-generated results |
| Psycopg | Python database integration |
| SQL Migrations | Version-controlled database evolution |
| Docker Compose | Local Kafka infrastructure |

### Observability

| Technology | Responsibility |
|---|---|
| Prometheus | Metric collection and querying |
| Prometheus Go Client | HTTP instrumentation |
| Grafana | Telemetry visualization |
| Grafana Loki | Centralized log storage |
| Grafana Alloy | Log collection and forwarding |
| Grafana Tempo | Trace ingestion and storage |
| OpenTelemetry | HTTP tracing and context propagation |
| OTLP gRPC | Trace export protocol |
| Go slog | Structured JSON logging |
| PromQL | Metric queries |
| LogQL | Log queries |
| TraceQL | Trace queries |

### Frontend

| Technology | Responsibility |
|---|---|
| React | Component-based user interface |
| TypeScript | Type-safe frontend development |
| Vite | Development and build tooling |
| React Markdown | Structured AI response rendering |
| KaTeX | Mathematical notation |
| Remark Math | Markdown mathematical expressions |
| Rehype KaTeX | Mathematical HTML rendering |
| CSS | Responsive application styling |

---

## System Architecture

AI Classroom separates user-facing application logic from specialized AI workloads, messaging infrastructure, persistent storage, and operational telemetry.

```mermaid
flowchart TB

    User["Student / User"]

    subgraph Presentation["Presentation Layer"]
        React["React + TypeScript"]
        Video["Video Learning"]
        TutorUI["AI Tutor"]
        Notes["Learning Documents"]
    end

    subgraph Application["Application Layer"]
        Go["Go + Gin REST API"]
        Auth["Authentication Service"]
        Learning["Learning Service"]
        Jobs["AI Job Management"]
    end

    subgraph Intelligence["AI Service Layer"]
        Python["Python + FastAPI"]
        Transcript["Transcript Processing"]
        Tutor["Contextual Tutor"]
        Speech["Speech Processing"]
        Router["LLM Provider Router"]
    end

    subgraph Processing["Asynchronous Processing"]
        Scheduler["Persistent Job Scheduler"]
        Producer["Kafka Producer"]
        Kafka["Apache Kafka / KRaft"]
        Consumer["Kafka Consumer"]
        Worker["AI Job Worker"]
    end

    subgraph Persistence["Persistence Layer"]
        DB[("PostgreSQL")]
    end

    subgraph Providers["External Providers"]
        Gemini["Google Gemini"]
        Groq["Groq"]
        SMTP["SMTP Email"]
    end

    subgraph Observability["Observability Layer"]
        Prometheus["Prometheus"]
        Alloy["Grafana Alloy"]
        Loki["Loki"]
        OTel["OpenTelemetry"]
        Tempo["Tempo"]
        Grafana["Grafana"]
    end

    User --> React

    React --> Video
    React --> TutorUI
    React --> Notes

    React --> Go
    React --> Python

    Go --> Auth
    Go --> Learning
    Go --> Jobs

    Auth --> DB
    Auth --> SMTP
    Learning --> DB
    Jobs --> DB

    Python --> Tutor
    Python --> Transcript
    Python --> Speech

    Tutor --> Router
    Router --> Gemini
    Router --> Groq
    Speech --> Gemini

    Scheduler --> DB
    Scheduler --> Producer
    Producer --> Kafka
    Kafka --> Consumer
    Consumer --> Worker

    Worker --> Router
    Worker --> DB

    Prometheus -->|"Scrape metrics"| Go
    Go -->|"Structured logs"| Alloy
    Alloy --> Loki

    Go --> OTel
    OTel -->|"OTLP gRPC"| Tempo

    Grafana --> Prometheus
    Grafana --> Loki
    Grafana --> Tempo
```

### Architectural Responsibilities

| Component | Responsibility |
|---|---|
| React Frontend | Learning experience and user interaction |
| Go Backend | Authentication, application state and business logic |
| Python AI Engine | AI inference, transcription, translation and speech |
| PostgreSQL | Authoritative application and processing state |
| Kafka | Asynchronous work-event delivery |
| Scheduler | Dispatch eligible and retryable jobs |
| Worker | Execute AI workloads and persist checkpoints |
| Prometheus | Collect application metrics |
| Alloy and Loki | Collect and store structured backend logs |
| OpenTelemetry and Tempo | Instrument and store HTTP traces |
| Grafana | Query and visualize operational telemetry |

### Architectural Principles

- Separation of application logic from AI inference.
- Durable database-backed processing state.
- Asynchronous execution of expensive workloads.
- Explicit failure handling and recovery.
- Controlled external-provider dependencies.
- Observable application behavior.
- Security enforced at application boundaries.

---

## AI Engineering

### Multi-Provider LLM Architecture

The AI service provides a common generation interface for supported external inference providers.

Google Gemini and Groq are integrated into the primary provider-routing implementation.

The preferred provider is configurable through environment variables, allowing provider selection without modifying application business logic.

```mermaid
flowchart TD

    A["AI Request"] --> B["Prompt Construction"]
    B --> C["LLM Provider Router"]

    C --> D["Configured Primary Provider"]

    D --> E{"Successful Response?"}

    E -->|Yes| F["Return AI Response"]
    E -->|No| G["Alternative Provider"]

    G --> H{"Successful Response?"}

    H -->|Yes| F
    H -->|No| I["Error or Background Retry Handling"]
```

The repository also contains an Ollama HTTP client for local inference experimentation. It is not currently part of the primary Gemini/Groq provider-routing implementation.

### Contextual Prompt Engineering

The AI tutoring pipeline constructs prompts using:

- Student questions.
- Educational video transcripts.
- Transcript timestamps.
- Selected response language.
- Recent conversation context supplied by the frontend.
- Structured educational instructions.

The tutoring system encourages:

- Beginner-friendly explanations.
- Practical examples.
- Step-by-step conceptual clarification.
- Preservation of mathematical expressions.
- Distinction between transcript content and additional AI-generated knowledge.

### Contextual Learning Pipeline

```mermaid
flowchart LR

    A["YouTube Video"]
    B["Transcript Retrieval"]
    C["Timestamped Segments"]
    D["Student Question"]
    E["Context Construction"]
    F["LLM Inference"]
    G["Structured Response"]

    A --> B --> C --> E
    D --> E
    E --> F --> G
```

The current implementation uses prompt-based transcript context injection rather than embedding-based retrieval or a vector database.

### Speech Processing

The speech-processing architecture integrates:

- Faster Whisper for audio transcription and translation.
- CPU-based INT8 inference.
- Voice activity detection.
- Timestamped speech segments.
- Browser speech recognition.
- Gemini text-to-speech.

The current Faster Whisper workflow includes Hindi-to-English audio translation.

---

## Event-Driven Processing

Long-running AI operations are processed asynchronously instead of keeping an HTTP connection open throughout multiple external inference requests.

The backend persists the job, returns a job identifier, and allows background components to process the workload independently.

### AI Job Execution Pipeline

```mermaid
sequenceDiagram

    participant U as React Frontend
    participant G as Go Backend
    participant D as PostgreSQL
    participant S as Scheduler
    participant K as Kafka
    participant W as AI Worker
    participant L as LLM Provider

    U->>G: Submit AI job

    G->>G: Validate input and prepare chunks
    G->>D: Persist job state
    G-->>U: Return job identifier

    loop Until all chunks are processed

        S->>D: Find eligible jobs
        D-->>S: Job reference and checkpoint

        S->>K: Publish chunk event

        K->>W: Deliver event

        W->>D: Lock and validate job
        W->>L: Process current chunk

        L-->>W: AI-generated result

        W->>D: Persist result and checkpoint
        W->>K: Commit consumer offset

    end

    U->>G: Poll job status
    G->>D: Retrieve progress
    G-->>U: Return job state or result
```

### Job Lifecycle

```mermaid
stateDiagram-v2

    [*] --> Queued

    Queued --> Processing

    Processing --> Processing: Additional chunks

    Processing --> WaitingForQuota: Provider quota exceeded

    WaitingForQuota --> Processing: Cooldown expires

    Processing --> Queued: Retryable failure

    Processing --> Failed: Permanent failure or retry limit

    Processing --> Completed: Final checkpoint

    Completed --> [*]

    Failed --> [*]
```

### Kafka Configuration

| Configuration | Implementation |
|---|---|
| Kafka Version | 3.9.1 |
| Controller Mode | KRaft |
| Default Topic | ai.chunks.process |
| Default Consumer Group | ai-classroom-worker |
| Producer Idempotence | Enabled |
| Producer Acknowledgments | all |
| Producer Retries | 5 |
| Consumer Auto Commit | Disabled |
| Offset Management | Manual synchronous commit |
| Initial Offset Policy | earliest |
| Message Key | AI job identifier |
| Local Replication Factor | 1 |

### Event Contract

```json
{
  "id": 42,
  "chunk": 3
}
```

Kafka events contain lightweight job references rather than complete transcripts or generated documents.

PostgreSQL remains the authoritative source of processing state.

This design:

- Reduces message payload size.
- Separates event transport from business-state persistence.
- Supports checkpoint-based recovery.
- Allows stale events to be detected using persisted state.

The current single-broker Kafka topology is intended for local development and does not provide broker-level high availability.

---

## Reliability and Fault Tolerance

Reliability is addressed through explicit persistence, concurrency control, recovery mechanisms, and bounded retry policies.

### Persistent Job State

AI jobs store:

- Processing status.
- User and learning-session identifiers.
- Input hash.
- Transcript chunks.
- Generated results.
- Next chunk index.
- Retry attempt count.
- Next retry timestamp.
- Dispatch lease expiration.
- Error information.

Processing progress is not maintained exclusively in memory.

### Chunk-Level Checkpointing

Large transcripts are divided into smaller processing units.

After a successful chunk:

1. Persist the generated result.
2. Advance the chunk checkpoint.
3. Update persistent job progress.
4. Commit the database transaction.
5. Commit the Kafka consumer offset.

This allows processing to resume from the last successfully persisted checkpoint rather than restarting the entire workload.

### Duplicate Job Prevention

A composite uniqueness constraint uses:

- User identifier.
- Learning-session identifier.
- Job type.
- Target language.
- Input hash.

Workers validate incoming chunk references against persisted checkpoints, reducing repeated processing of stale events.

### Database Concurrency Control

The scheduler uses:

```sql
FOR UPDATE SKIP LOCKED
```

This allows eligible jobs to be claimed without waiting for rows already locked by other transactions.

The worker uses:

```sql
FOR UPDATE
```

to coordinate processing of an individual job and protect its state from conflicting updates.

### Dispatch Lease Management

A time-limited dispatch lease is assigned before eligible work is published to Kafka.

If publishing fails, the lease can be released. Expired leases allow eligible jobs to become dispatchable again.

| Scheduler Configuration | Value |
|---|---:|
| Polling interval | 3 seconds |
| Dispatch lease duration | 600 seconds |
| Maximum scheduling batch | 20 jobs |
| Maximum processing retries | 5 |

### Bounded Exponential Backoff

Temporary failures are handled through a bounded retry strategy.

```python
delay = min(900, 30 * (2 ** attempts))
```

Retry eligibility is persisted in PostgreSQL instead of depending exclusively on process-local timers.

### Provider Quota Management

External LLM providers may reject requests because of quota exhaustion or temporary availability constraints.

The background processing system records provider cooldowns in persistent storage.

Jobs can transition into a quota-waiting state and resume when they become eligible for processing again.

### Failure and Recovery Matrix

| Failure Scenario | Recovery Mechanism |
|---|---|
| Worker interruption | Persistent chunk checkpoint |
| Duplicate job submission | Database uniqueness constraint |
| Stale Kafka event | Checkpoint validation |
| Temporary AI provider failure | Retry and bounded backoff |
| Provider quota exhaustion | Persistent cooldown |
| Dispatch interruption | Lease expiration and redispatch |
| Concurrent job claims | PostgreSQL row-level locking |
| Consumer interruption | Uncommitted event redelivery |

### Processing Guarantees

The architecture combines Kafka redelivery, persistent state, transaction boundaries, and checkpoint validation to reduce duplicate work.

It does not claim end-to-end exactly-once AI inference execution.

An external inference request may succeed before its result is durably persisted, making repeated inference possible during recovery.

---

## Backend Engineering

The Go application backend follows a layered architecture with explicit separation of responsibilities.

```mermaid
flowchart TD

    A["HTTP Request"]

    B["Gin Router"]

    C["Middleware"]

    D["HTTP Handler"]

    E["Service Layer"]

    F["Repository Layer"]

    G[("PostgreSQL")]

    A --> B --> C --> D --> E --> F --> G
```

| Layer | Responsibility |
|---|---|
| Routes | Endpoint registration |
| Middleware | Authentication and HTTP telemetry |
| Handlers | HTTP request and response handling |
| Services | Application business logic |
| Repositories | Database operations |
| Models | Application data structures |
| Monitoring | Metrics, structured logging and tracing |
| Database | Connection management and migrations |
| Configuration | Runtime environment configuration |

### Application Middleware

The backend initializes:

- OpenTelemetry Gin instrumentation.
- Prometheus metrics middleware.
- Structured request-logging middleware.
- CORS configuration.
- Authentication middleware for protected routes.

The authentication middleware validates JWT claims and checks the associated session version against the database.

---

## Database Architecture

PostgreSQL is the authoritative persistence layer for application data and asynchronous processing state.

### Core Tables

| Table | Responsibility |
|---|---|
| users | User accounts and session versions |
| auth_tokens | Hashed verification and recovery tokens |
| learning_sessions | Video-based learning sessions |
| saved_notes | Educational documents and sharing metadata |
| saved_questions | Stored question schema |
| ai_jobs | Persistent AI processing state |
| ai_provider_cooldowns | Provider retry eligibility |
| schema_migrations | Applied database migrations |

### Entity Relationships

```mermaid
erDiagram

    USERS ||--o{ AUTH_TOKENS : has

    USERS ||--o{ LEARNING_SESSIONS : creates

    USERS ||--o{ SAVED_NOTES : owns

    USERS ||--o{ AI_JOBS : submits

    LEARNING_SESSIONS ||--o{ SAVED_NOTES : contains

    LEARNING_SESSIONS ||--o{ AI_JOBS : generates

    SAVED_NOTES o|--o{ AI_JOBS : result
```

### Database Engineering Practices

- Version-controlled SQL migrations.
- Transactional database operations.
- Foreign-key constraints.
- Composite uniqueness constraints.
- JSONB-based flexible data storage.
- Partial indexes for eligible background jobs.
- Row-level locking.
- Persistent scheduling and recovery metadata.
- Transactional authentication-token consumption.

### Authentication Schema Evolution

| Migration | Purpose |
|---|---|
| 008 | Introduce secure authentication tokens |
| 009 | Add user session versioning |
| 010 | Remove legacy email OTP storage |

Pending migrations are applied during backend startup.

---

## Authentication and Security

The authentication architecture uses secure, expiring email links instead of the previous OTP-based workflow.

The system separates account verification, password recovery, password storage, and authenticated session management.

### Security Controls

| Security Control | Implementation |
|---|---|
| Random token generation | crypto/rand |
| Token entropy | 32 random bytes |
| Token representation | 64-character hexadecimal string |
| Token storage | SHA-256 hash |
| Email verification expiry | 30 minutes |
| Password reset expiry | 15 minutes |
| Resend cooldown | 60 seconds |
| Replay protection | Single-use transactional token consumption |
| Password hashing | bcrypt |
| JWT signing | HS256 |
| JWT expiration | 24 hours |
| Session revocation | Database-backed session versioning |
| Email delivery | SMTP |
| Production frontend link policy | HTTPS required |

### Secure Email Verification

```mermaid
sequenceDiagram

    participant U as User
    participant A as Auth Service
    participant D as PostgreSQL
    participant E as SMTP Service

    U->>A: Register account

    A->>D: Persist user

    A->>A: Generate cryptographically random token

    A->>D: Store SHA-256 token hash

    A->>E: Send verification link

    E-->>U: Expiring email link

    U->>A: Submit verification token

    A->>A: Hash submitted token

    A->>D: Validate and atomically consume token

    D-->>A: Update verified status

    A-->>U: Verification successful
```

### Password Reset and Session Invalidation

```mermaid
sequenceDiagram

    participant U as User
    participant A as Authentication Service
    participant D as PostgreSQL

    U->>A: Request password reset

    A->>D: Persist hashed reset token

    A-->>U: Deliver reset link through email

    U->>A: Submit token and new password

    A->>A: Hash new password

    A->>D: Consume token and update password

    A->>D: Increment session version

    U->>A: Request using previously issued JWT

    A->>D: Compare current session version

    D-->>A: Session version mismatch

    A-->>U: Unauthorized - login required
```

### Security Design Decisions

Raw authentication tokens are not stored in PostgreSQL.

Instead, the database stores a cryptographic hash of each token. Submitted tokens are hashed before validation.

Token issuance uses user-row locking and a resend cooldown. Previous unused tokens of the same purpose are invalidated when a replacement is issued.

Token consumption and the associated account update occur transactionally.

Password resets increment the user's session version, allowing existing JWTs to be rejected without waiting for their expiration.

This provides stronger session invalidation at the cost of an additional database lookup on protected requests.

### Deployment Security Considerations

- Credentials must be supplied through environment variables.
- Database passwords and API keys must never be committed.
- Production frontend URLs must use HTTPS.
- Direct AI-engine endpoints require additional authentication and rate limiting before public exposure.
- Local telemetry endpoints require access controls before production exposure.

---

## Observability

AI Classroom implements the three pillars of observability:

1. Metrics — quantitative application behavior.
2. Logs — detailed operational events.
3. Traces — execution visibility for individual requests.

The observability architecture is designed to support performance analysis, troubleshooting, and operational understanding rather than relying exclusively on terminal output.

### Observability Architecture

```mermaid
flowchart TB

    Client["Client Request"]

    Backend["Go + Gin Backend"]

    Client --> Backend

    subgraph Metrics["Metrics Pipeline"]

        M["Prometheus Middleware"]
        Endpoint["/metrics"]
        P["Prometheus"]

        M --> Endpoint
        P -->|Scrape every 15 seconds| Endpoint

    end

    subgraph Logs["Logging Pipeline"]

        L["Go slog"]
        File["logs/app.log"]
        Alloy["Grafana Alloy"]
        Loki["Grafana Loki"]

        L --> File --> Alloy --> Loki

    end

    subgraph Traces["Tracing Pipeline"]

        OTel["OpenTelemetry"]
        OTLP["OTLP gRPC"]
        Tempo["Grafana Tempo"]

        OTel --> OTLP --> Tempo

    end

    Backend --> M
    Backend --> L
    Backend --> OTel

    Grafana["Grafana Visualization"]

    Grafana --> P
    Grafana --> Loki
    Grafana --> Tempo
```

### Metrics — Prometheus

Custom HTTP middleware instruments application requests.

| Metric | Type | Operational Purpose |
|---|---|---|
| http_requests_total | Counter | Request volume, throughput and errors |
| http_active_requests | Gauge | Concurrent in-flight requests |
| http_request_duration_seconds | Histogram | Request latency distribution |

Counters and histograms contain:

- HTTP method.
- Route template.
- HTTP status code.

Route templates are used instead of arbitrary request URLs to limit metric-label cardinality.

Unmatched requests use a fixed route label.

The `/metrics` endpoint is excluded from custom request instrumentation to prevent scrape traffic from affecting application-request metrics.

### Prometheus Configuration

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: "ai-classroom-backend"
    metrics_path: /metrics
    static_configs:
      - targets: ["localhost:8081"]
```

### PromQL Examples

#### Total Request Rate

```promql
sum(rate(http_requests_total[5m]))
```

#### Request Rate by Endpoint

```promql
sum by (route) (
  rate(http_requests_total[5m])
)
```

#### HTTP Error Rate

```promql
sum(rate(http_requests_total{status=~"5.."}[5m]))
/
sum(rate(http_requests_total[5m]))
```

#### Average Request Latency

```promql
sum(rate(http_request_duration_seconds_sum[5m]))
/
sum(rate(http_request_duration_seconds_count[5m]))
```

#### P95 Latency by Route

```promql
histogram_quantile(
  0.95,
  sum by (le, route) (
    rate(http_request_duration_seconds_bucket[5m])
  )
)
```

#### P99 Latency

```promql
histogram_quantile(
  0.99,
  sum by (le) (
    rate(http_request_duration_seconds_bucket[5m])
  )
)
```

#### Active Requests

```promql
http_active_requests
```

#### Latency Heatmap

```promql
sum by (le) (
  rate(http_request_duration_seconds_bucket[5m])
)
```

---

### Structured Logging — Go slog

The backend initializes the standard Go structured-logging package, `log/slog`.

Application logs are written to:

- Standard output.
- A persistent local log file.

When the backend runs from the `backend/` directory:

```text
backend/logs/app.log
```

HTTP request middleware records:

- Request method.
- Route.
- Response status.
- Processing duration in milliseconds.

Illustrative structured log:

```json
{
  "time": "2026-01-01T10:00:00Z",
  "level": "INFO",
  "msg": "HTTP request completed",
  "method": "GET",
  "route": "/api/health",
  "status": 200,
  "duration_ms": 4
}
```

The duration shown is illustrative, not a measured performance benchmark.

Structured JSON logging enables machine-readable filtering and operational analysis.

---

### Log Collection — Grafana Alloy

Grafana Alloy acts as the log-collection component.

Its responsibilities include:

- Discovering the backend log file.
- Reading newly written log records.
- Assigning application-identifying labels.
- Forwarding records to Loki.

Configuration:

```alloy
local.file_match "app_logs" {
  path_targets = [{
    __path__ = "/logs/app.log",
    job      = "ai-classroom-backend",
  }]
}

loki.source.file "backend" {
  targets    = local.file_match.app_logs.targets
  forward_to = [loki.write.local.receiver]
}

loki.write "local" {
  endpoint {
    url = "http://localhost:3100/loki/api/v1/push"
  }
}
```

The backend log directory must be accessible to Alloy through the configured `/logs` path.

---

### Centralized Logging — Grafana Loki

Loki receives and stores logs forwarded by Alloy.

The current local Loki configuration uses:

- TSDB indexing.
- Schema version v13.
- Filesystem-backed storage.
- Single-instance replication.

#### LogQL Examples

All application logs:

```logql
{job="ai-classroom-backend"}
```

Parse structured JSON logs:

```logql
{job="ai-classroom-backend"} | json
```

Error-level logs:

```logql
{job="ai-classroom-backend"}
| json
| level="ERROR"
```

HTTP server errors:

```logql
{job="ai-classroom-backend"}
| json
| status >= 500
```

Slow HTTP requests:

```logql
{job="ai-classroom-backend"}
| json
| duration_ms > 1000
```

The checked-in Alloy pipeline collects the Go backend log file. Python and Kafka worker logs are not yet integrated into this centralized pipeline.

---

### HTTP Tracing — OpenTelemetry

OpenTelemetry instruments Gin HTTP requests and exports spans through OTLP gRPC.

The backend tracing configuration includes:

| Configuration | Value |
|---|---|
| Service name | ai-classroom-backend |
| Instrumentation | otelgin |
| Trace exporter | OTLP gRPC |
| Export endpoint | localhost:4317 |
| Export strategy | Batch span processing |
| Context propagation | W3C TraceContext |
| Shutdown timeout | 5 seconds |

### Tracing Execution Flow

```mermaid
sequenceDiagram

    participant C as Client
    participant G as Gin Backend
    participant O as OpenTelemetry SDK
    participant T as Tempo
    participant F as Grafana

    C->>G: HTTP request

    G->>O: Begin HTTP span

    G->>G: Execute application processing

    G->>O: Complete HTTP span

    G-->>C: HTTP response

    O->>T: Export span batch through OTLP gRPC

    F->>T: Query trace

    T-->>F: Return trace information
```

The tracer provider registers a deferred shutdown procedure to flush pending telemetry during applicable shutdown paths.

### Trace Storage — Grafana Tempo

Tempo receives and stores exported trace information.

The local configuration uses:

- OTLP gRPC ingestion.
- Local write-ahead log storage.
- Local trace-block storage.
- Loopback-bound service endpoints.

#### TraceQL Examples

Find traces associated with the backend:

```traceql
{ resource.service.name = "ai-classroom-backend" }
```

Find slow spans:

```traceql
{ duration > 1s }
```

Find error spans:

```traceql
{ status = error }
```

Current tracing instrumentation covers the Go HTTP layer.

Full distributed tracing across Python, Kafka, PostgreSQL and external providers remains future work.

---

### Unified Visualization — Grafana

Grafana serves as the visualization and exploration layer for application telemetry.

| Data Source | Operational Use |
|---|---|
| Prometheus | Throughput, errors, latency and concurrency |
| Loki | Structured application-log investigation |
| Tempo | HTTP trace exploration |

Recommended dashboard panels:

| Panel | Visualization |
|---|---|
| Request throughput | Time series |
| Active requests | Stat or time series |
| HTTP error rate | Time series |
| Average latency | Time series |
| P95 latency | Time series |
| P99 latency | Time series |
| Latency distribution | Heatmap |
| HTTP status breakdown | Bar chart |
| Application logs | Logs panel |

Grafana is configured separately from the application Docker Compose stack. Dashboard definitions and automatic data-source provisioning are not currently version-controlled.

### Operational Investigation Workflow

```mermaid
flowchart TD

    A["Application Performance Issue"]

    B["Prometheus: Identify latency or error increase"]

    C["Loki: Inspect relevant application logs"]

    D["Tempo: Inspect slow or failed HTTP traces"]

    E["Identify suspected bottleneck"]

    F["Apply fix and verify telemetry"]

    A --> B --> C --> D --> E --> F
```

Metrics, logs and traces can be inspected together manually. Automatic trace-ID correlation between logs and traces remains a planned enhancement.

---

## API Reference

### Go Backend

Base URL:

```text
http://localhost:8081/api
```

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | /auth/register | Register account |
| POST | /auth/login | Authenticate verified user |
| POST | /auth/resend-verification | Resend verification link |
| POST | /auth/verify-email | Consume verification token |
| POST | /auth/forgot-password | Request password recovery |
| POST | /auth/reset-password | Reset password |
| GET | /auth/profile | Retrieve authenticated profile |

### Learning Management

| Method | Endpoint | Description |
|---|---|---|
| POST | /learning/sessions | Create learning session |
| POST | /learning/notes | Save educational notes |
| GET | /learning/notes | Retrieve saved notes |
| DELETE | /learning/notes/:id | Delete saved note |
| POST | /learning/notes/:id/share | Enable note sharing |
| DELETE | /learning/notes/:id/share | Disable note sharing |
| GET | /learning/shared-notes/:token | Retrieve shared note |

Learning endpoints require JWT authentication.

### AI Job Management

| Method | Endpoint | Description |
|---|---|---|
| POST | /learning/ai-jobs | Submit background job |
| GET | /learning/ai-jobs | List user's AI jobs |
| GET | /learning/ai-jobs/:id | Retrieve job progress |

### System Endpoints

These paths are relative to the backend server root.

| Method | Endpoint | Description |
|---|---|---|
| GET | /api/health | Application health check |
| GET | /metrics | Prometheus metric exposition |

### Python AI Engine

Base URL:

```text
http://localhost:8000/api
```

| Method | Endpoint | Description |
|---|---|---|
| POST | /youtube/transcript | Retrieve video transcript |
| POST | /youtube/process | Process video learning content |
| POST | /transcription | Audio transcription or translation |
| POST | /translate | Translate transcript |
| POST | /tutor | Generate contextual tutor response |
| POST | /tutor/speak | Generate tutor speech |
| POST | /speech | Generate speech audio |

### Interactive API Documentation

```text
http://localhost:8000/docs
```

FastAPI provides interactive OpenAPI documentation through Swagger UI.

### Example AI Tutor Request

```bash
curl -X POST http://localhost:8000/api/tutor \
  -H "Content-Type: application/json" \
  -d '{
    "question": "Explain how Kafka consumer groups work.",
    "segments": [],
    "target_language": "en"
  }'
```

### Example Background AI Job

```bash
curl -X POST http://localhost:8081/api/learning/ai-jobs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "session_id": 1,
    "kind": "notes",
    "source_language": "en",
    "target_language": "en",
    "segments": [
      {
        "start": 0,
        "end": 30,
        "text": "Introduction to event-driven architecture."
      }
    ]
  }'
```

Use an existing learning session owned by the authenticated user.

---

## Project Structure

```text
ai-classroom/
│
├── backend/
│   ├── config/
│   ├── database/
│   │   ├── migrate.go
│   │   └── postgres.go
│   │
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── learning_handler.go
│   │   ├── ai_job_handler.go
│   │   └── health_handler.go
│   │
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── logger.go
│   │   └── metrics.go
│   │
│   ├── monitoring/
│   │   ├── logger.go
│   │   ├── metrics.go
│   │   └── tracing.go
│   │
│   ├── models/
│   │   ├── auth.go
│   │   ├── auth_token.go
│   │   ├── learning.go
│   │   └── user.go
│   │
│   ├── repositories/
│   │   ├── auth_token_repository.go
│   │   ├── learning_repository.go
│   │   └── user_repository.go
│   │
│   ├── routes/
│   │   └── routes.go
│   │
│   ├── services/
│   │   ├── auth_token_service.go
│   │   ├── token_crypto.go
│   │   ├── email_service.go
│   │   ├── jwt_service.go
│   │   ├── learning_service.go
│   │   └── user_service.go
│   │
│   ├── main.go
│   └── go.mod
│
├── ai-engine/
│   ├── app/
│   │   ├── routes/
│   │   │   ├── tutor.py
│   │   │   ├── translation.py
│   │   │   └── speech.py
│   │   │
│   │   ├── services/
│   │   │   ├── llm.py
│   │   │   ├── job_llm.py
│   │   │   ├── ollama_client.py
│   │   │   ├── transcription.py
│   │   │   ├── translation.py
│   │   │   ├── tutor.py
│   │   │   ├── speech.py
│   │   │   └── tts.py
│   │   │
│   │   ├── config.py
│   │   └── main.py
│   │
│   ├── kafka/
│   │   ├── config.py
│   │   ├── producer.py
│   │   └── consumer.py
│   │
│   ├── workers/
│   │   ├── job_worker.py
│   │   └── scheduler.py
│   │
│   └── requirements.txt
│
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── App.tsx
│   │   ├── App.css
│   │   ├── index.css
│   │   └── main.tsx
│   ├── package.json
│   └── vite.config.ts
│
├── database/
│   └── migrations/
│
├── infrastructure/
│   ├── alloy/
│   │   └── config.alloy
│   ├── loki/
│   │   └── loki.yml
│   ├── prometheus/
│   │   └── prometheus.yml
│   └── tempo/
│       └── tempo.yml
│
├── docker-compose.yml
├── Makefile
└── README.md
```

The structure above highlights primary implementation files rather than every repository artifact.

---

## Getting Started

### Prerequisites

- Go version compatible with `backend/go.mod`.
- Python 3.11 or another compatible version.
- Node.js compatible with the project's Vite version.
- npm.
- PostgreSQL.
- Docker and Docker Compose.
- Git.
- Prometheus.
- Grafana.
- Grafana Alloy.
- Loki.
- Tempo.

External credentials:

- Gemini API key.
- Groq API key, when required.
- SMTP credentials.
- Authorized sender email address.

### 1. Clone Repository

```bash
git clone https://github.com/Devtejesh/ai-classroom.git

cd ai-classroom

git checkout feature/secure-email-auth
```

The feature branch contains the secure authentication and expanded observability implementation described in this README.

### 2. Configure PostgreSQL

```bash
sudo -u postgres createdb ai_classroom
```

Configure the database user and password for your local PostgreSQL installation.

### 3. Configure Backend Environment

```bash
cp backend/.env.example backend/.env
```

Configure the backend environment:

```env
SERVER_PORT=8081

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=YOUR_DATABASE_PASSWORD
DB_NAME=ai_classroom
DB_SSLMODE=disable

JWT_SECRET=YOUR_RANDOM_JWT_SECRET

SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=YOUR_SMTP_USER
SMTP_PASSWORD=YOUR_SMTP_PASSWORD

EMAIL_FROM=YOUR_AUTHORIZED_EMAIL

FRONTEND_URL=http://localhost:5174
```

Generate a cryptographically random JWT secret:

```bash
openssl rand -hex 32
```

The checked-in backend environment example may not contain every required authentication setting. Add the necessary values locally.

### 4. Start Kafka

From the repository root:

```bash
docker compose up -d kafka
```

Verify the container:

```bash
docker compose ps
```

Inspect Kafka logs:

```bash
docker compose logs -f kafka
```

### 5. Start Go Backend

```bash
cd backend

go mod download

go run .
```

Pending database migrations are applied during startup.

Backend URL:

```text
http://localhost:8081
```

### 6. Configure Python AI Engine

```bash
cd ai-engine

python3 -m venv .venv

source .venv/bin/activate

pip install -r requirements.txt
```

Configure `ai-engine/.env`:

```env
AI_PROVIDER=gemini

GEMINI_API_KEY=YOUR_GEMINI_API_KEY
GEMINI_MODEL=gemini-2.5-flash

GROQ_API_KEY=YOUR_GROQ_API_KEY
GROQ_MODEL=openai/gpt-oss-120b

AI_JOBS_DATABASE_URL=postgresql://postgres:YOUR_PASSWORD@localhost:5432/ai_classroom

KAFKA_BOOTSTRAP_SERVERS=localhost:9092
KAFKA_TOPIC=ai.chunks.process
KAFKA_CONSUMER_GROUP=ai-classroom-worker
```

Configure a supported TTS model when required.

External model availability and quotas depend on provider configuration.

### 7. Start Python AI Service

```bash
python -m uvicorn app.main:app \
  --host 127.0.0.1 \
  --port 8000 \
  --reload
```

### 8. Start Kafka Worker and Scheduler

In another terminal:

```bash
cd ai-engine

source .venv/bin/activate

python -m workers.job_worker
```

The worker initializes the Kafka topic, starts the background scheduler, and consumes AI job events.

### 9. Start React Frontend

```bash
cd frontend

npm ci

npm run dev
```

Open:

```text
http://localhost:5174
```

### 10. Start Prometheus

From the repository root, with Prometheus installed:

```bash
prometheus \
  --config.file=infrastructure/prometheus/prometheus.yml
```

Open:

```text
http://localhost:9090
```

### 11. Configure Remaining Observability Services

The current Docker Compose configuration manages Kafka only.

Loki, Tempo, Alloy and Grafana must be started separately using compatible installations or containers.

| Service | Configuration |
|---|---|
| Loki | infrastructure/loki/loki.yml |
| Tempo | infrastructure/tempo/tempo.yml |
| Alloy | infrastructure/alloy/config.alloy |
| Grafana | External installation and data-source configuration |

Requirements:

- Make the backend log directory available to Alloy at `/logs`.
- Provide writable storage for Tempo under `/data/tempo`.
- Ensure Loki is reachable from Alloy.
- Ensure Tempo's OTLP receiver is reachable from the backend.
- Configure Grafana with Prometheus, Loki and Tempo data sources.

The checked-in configuration uses localhost networking. When running services inside containers, configure suitable networking or use Linux host networking where appropriate.

### Grafana Data Sources

For services sharing the host network:

| Data Source | URL |
|---|---|
| Prometheus | http://localhost:9090 |
| Loki | http://localhost:3100 |
| Tempo | http://localhost:3200 |

For isolated containers, use the corresponding network-reachable service addresses.

### Local Service Ports

| Service | Port |
|---|---:|
| React Frontend | 5174 |
| Go Backend | 8081 |
| Python AI Engine | 8000 |
| PostgreSQL | 5432 |
| Kafka External Listener | 9092 |
| Prometheus | 9090 |
| Grafana Default | 3000 |
| Loki | 3100 |
| Tempo HTTP | 3200 |
| Tempo OTLP gRPC | 4317 |
| Tempo Internal gRPC | 9096 |

### Frontend Production Build

```bash
cd frontend

npm run build
```

Generated frontend assets are available in:

```text
frontend/dist/
```

---

## Operational Runbook

### Verify Application Services

```bash
curl http://localhost:8081/api/health

curl http://localhost:8000/health

docker compose ps
```

### Verify Prometheus

```bash
curl http://localhost:8081/metrics

curl http://localhost:9090/-/ready
```

Check Prometheus targets:

```text
http://localhost:9090/targets
```

Generate application traffic:

```bash
for i in $(seq 1 20); do
  curl -s http://localhost:8081/api/health
done
```

Query:

```promql
http_requests_total
```

### Verify Structured Logs

From the repository root:

```bash
tail -f backend/logs/app.log
```

Generate an HTTP request and confirm that a structured log record is written.

### Verify Loki

```bash
curl http://localhost:3100/ready
```

In Grafana Explore, select Loki and query:

```logql
{job="ai-classroom-backend"}
```

### Verify Tempo

```bash
curl http://localhost:3200/ready
```

Generate backend requests and search using the Tempo data source in Grafana:

```traceql
{ resource.service.name = "ai-classroom-backend" }
```

### Common Troubleshooting

| Symptom | Investigation |
|---|---|
| Prometheus target DOWN | Verify backend port and scrape configuration |
| Grafana shows no metrics | Verify data source, time range and generated traffic |
| Loki receives no logs | Check Alloy file path, permissions and Loki connectivity |
| Tempo shows no traces | Check OTLP endpoint, receiver configuration and exporter errors |
| Kafka jobs remain queued | Verify scheduler, broker, worker and retry eligibility |
| Email verification fails | Check SMTP configuration and token expiration |
| Previously issued JWT rejected | Check token expiry and database session version |

These checks provide a local operational verification workflow. They do not replace automated integration, security, concurrency, or performance testing.

---

## Engineering Decisions

### ADR-001: Separate Application and AI Services

**Decision:** Use Go for application services and Python for specialized AI workloads.

**Rationale:** Go provides efficient HTTP services and a straightforward concurrency model, while Python provides a mature ecosystem for AI inference and speech processing.

**Trade-off:** Independent services introduce additional deployment, networking, and observability requirements.

### ADR-002: Asynchronous AI Workloads

**Decision:** Use Kafka-backed processing for expensive note-generation and translation workloads.

**Rationale:** Long-running inference should not unnecessarily block user-facing HTTP requests.

**Trade-off:** Asynchronous processing introduces job-state management, eventual result availability, and additional infrastructure.

### ADR-003: PostgreSQL as Authoritative State

**Decision:** Store processing state in PostgreSQL while using Kafka for event delivery.

**Rationale:** Transactions, constraints, locks and checkpoints provide a durable foundation for application-level recovery.

**Trade-off:** Database coordination adds persistence overhead and requires careful transaction management.

### ADR-004: Chunk-Level Processing

**Decision:** Process lengthy transcripts incrementally.

**Rationale:** Smaller processing units improve checkpoint granularity and reduce the amount of successful work repeated after failures.

**Trade-off:** Chunking can introduce additional provider requests and requires careful assembly of generated results.

### ADR-005: Multi-Provider AI Integration

**Decision:** Support configurable Gemini and Groq inference providers.

**Rationale:** Reduce dependence on a single provider and support alternative inference paths during failures.

**Trade-off:** Providers differ in output behavior, rate limits, latency and model capabilities.

### ADR-006: Database-Backed JWT Session Versioning

**Decision:** Include a session version in JWT claims and validate it against persistent user state.

**Rationale:** Previously issued JWTs can be invalidated after password reset.

**Trade-off:** Protected requests require an additional database lookup, reducing the purely stateless nature of JWT authentication.

### ADR-007: Three-Pillar Observability

**Decision:** Combine Prometheus, structured logging, Alloy, Loki, OpenTelemetry, Tempo and Grafana.

**Rationale:** Metrics identify aggregate symptoms, logs provide operational details, and traces reveal individual request behavior.

**Trade-off:** Additional telemetry services consume resources and require configuration, retention management and access controls.

### ADR-008: Controlled Metric Cardinality

**Decision:** Label HTTP metrics using route templates instead of arbitrary request URLs.

**Rationale:** Prevent user identifiers and dynamic URLs from generating unnecessary metric time series.

**Trade-off:** Metrics provide aggregated route-level behavior rather than per-user request history.

---

## Current Limitations

AI Classroom is an actively developed application implementing production-oriented engineering patterns.

Remaining limitations include:

- The complete application stack is not yet publicly deployed.
- Docker Compose currently manages Kafka rather than every application and telemetry service.
- Kafka uses a single-broker local topology.
- Grafana dashboards and data-source provisioning are not version-controlled.
- The tutor uses transcript context injection rather than embedding-based RAG.
- Direct AI endpoints require additional authentication and rate limiting before public exposure.
- Provider quotas and availability remain external dependencies.
- Worker transactions may remain open during external AI inference calls.
- End-to-end exactly-once AI inference execution is not guaranteed.
- Full distributed tracing across application services, Kafka and databases is not yet implemented.
- Automatic log-to-trace correlation is not yet established.
- Production-scale load testing and published performance benchmarks remain pending.
- Local telemetry configurations require further security hardening before external exposure.

---

## Roadmap

### Application Engineering

- [x] Go and Gin application backend.
- [x] Python and FastAPI AI service.
- [x] Contextual AI tutoring.
- [x] Multilingual transcript processing.
- [x] Secure email verification.
- [x] Password recovery.
- [x] JWT session versioning.
- [x] Learning document management.
- [ ] API gateway or unified reverse proxy.
- [ ] Advanced request rate limiting.
- [ ] Redis-based caching.
- [ ] Automated integration testing.

### AI Engineering

- [x] Gemini integration.
- [x] Groq integration.
- [x] Contextual prompt construction.
- [x] AI-generated educational notes.
- [x] Speech processing.
- [x] Text-to-speech integration.
- [ ] Integrate local Ollama inference into provider routing.
- [ ] Embedding generation.
- [ ] Vector database integration.
- [ ] Retrieval-Augmented Generation.
- [ ] Automated quiz generation.
- [ ] Streaming AI responses.
- [ ] Model evaluation.
- [ ] Token usage and inference cost monitoring.

### Distributed Systems

- [x] Kafka-backed job processing.
- [x] Persistent scheduler.
- [x] Chunk checkpoints.
- [x] Duplicate job prevention.
- [x] Manual consumer offset commits.
- [x] Provider cooldown management.
- [x] Exponential retry backoff.
- [ ] Dead-letter topics.
- [ ] Improved worker transaction boundaries.
- [ ] Multi-worker concurrency validation.
- [ ] Multi-broker Kafka deployment.

### Observability

- [x] Prometheus HTTP metrics.
- [x] Request counters.
- [x] Active-request gauges.
- [x] Latency histograms.
- [x] Structured JSON logging.
- [x] Grafana Alloy configuration.
- [x] Loki configuration.
- [x] OpenTelemetry HTTP instrumentation.
- [x] Tempo configuration.
- [ ] Version-controlled Grafana dashboards.
- [ ] Automatic data-source provisioning.
- [ ] Database query instrumentation.
- [ ] Kafka consumer-lag monitoring.
- [ ] Python AI service metrics and tracing.
- [ ] Cross-service trace propagation.
- [ ] Log and trace correlation.
- [ ] Alerting and notification policies.
- [ ] Service-level indicators and objectives.

### Infrastructure and DevOps

- [x] Docker-based Kafka infrastructure.
- [x] Version-controlled database migrations.
- [x] Environment-based configuration.
- [ ] Complete application containerization.
- [ ] CI/CD using GitHub Actions.
- [ ] Automated deployment workflows.
- [ ] Cloud deployment.
- [ ] HTTPS and hardened production configuration.
- [ ] Backup and disaster-recovery procedures.
- [ ] Load testing and capacity planning.

---

## Engineering Competencies

AI Classroom demonstrates the practical integration of multiple software-engineering disciplines within a single AI application.

| Engineering Domain | Applied Concepts |
|---|---|
| Backend Engineering | REST APIs, middleware, layered architecture, business logic |
| AI Engineering | LLM integration, contextual prompts, provider fallback, speech processing |
| Distributed Systems | Event-driven execution, asynchronous workers, Kafka |
| Messaging Reliability | Idempotent producer configuration, manual offset commits |
| Database Engineering | Transactions, JSONB, indexing, constraints, row-level locking |
| Fault Tolerance | Dispatch leases, checkpoints, retries, quota-aware recovery |
| Security Engineering | Secure tokens, hashing, transactional consumption, JWT session invalidation |
| Observability | Metrics, logs, HTTP traces, telemetry pipelines |
| Infrastructure Engineering | Docker, environment configuration, infrastructure definitions |
| Frontend Engineering | Typed React components, interactive learning interfaces |
| System Design | Service boundaries, failure handling, consistency and architectural trade-offs |

---

## Project Status

**Active Development**

AI Classroom is an engineering-focused educational platform exploring reliable AI integration, distributed workload processing, secure application architecture, and observable backend systems.

The project emphasizes not only delivering AI-powered educational features, but also understanding the engineering required to make those features recoverable, maintainable, secure, and operationally visible.

---

<div align="center">

# AI Classroom

**Building intelligent learning experiences on reliable software foundations.**

AI Engineering · Backend Systems · Distributed Computing · Security · Observability

Go · Python · Kafka · PostgreSQL · React · Prometheus · Grafana · Alloy · Loki · Tempo · OpenTelemetry

</div>
