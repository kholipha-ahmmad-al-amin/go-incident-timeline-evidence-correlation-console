# Go Incident Timeline and Evidence Correlation Console

## The Problem

Incident response slows down when alerts, operational evidence, and severity decisions are stored in different places without one chronological and deduplicated timeline.

## The Solution

This Go service registers incidents, appends timestamped evidence, prevents duplicate evidence identifiers, sorts event timelines, and provides a foundation for service and time based alert correlation.

## Live Demo & Tech Stack

| Layer | Technologies |
|---|---|
| Runtime | Go 1.22 |
| API | Standard library net/http and JSON |
| Evidence | Timestamped evidence records and duplicate protection |
| Timeline | Deterministic chronological ordering |
| Quality | Go tests and GitHub Actions |

## Local Setup & Run Instructions

```bash
go test ./...
./start-lan.sh
```

The service binds to `0.0.0.0:8730`. Production deployment should add durable incident storage, alert correlation windows, authentication, notification routing, and immutable evidence retention.

## System Documentation (Mermaid.js)

### System Architecture Diagram
```mermaid
flowchart LR
 Alert[Alert source] --> API[Incident API]
 API --> Incidents[(Incident registry)]
 API --> Evidence[(Evidence store)]
 Evidence --> Correlator[Correlation engine]
 Correlator --> Timeline[Chronological timeline]
 Timeline --> Operator[Incident operator]
```

### Entity-Relationship Diagram (ERD)
```mermaid
erDiagram
 INCIDENT ||--o{ EVIDENCE : contains
 INCIDENT ||--o{ ALERT : correlates
 INCIDENT { string id string service string status }
 EVIDENCE { string id string incident_id string kind datetime at int severity }
 ALERT { int id string incident_id string fingerprint datetime at }
```

### Data Flow Diagram
```mermaid
flowchart TB
 Alert[Incoming alert] --> Register[Register incident]
 Register --> Evidence[Append evidence]
 Evidence --> Dedup[Check evidence id]
 Dedup --> Correlate[Correlate service and time]
 Correlate --> Timeline[Build timeline]
 Timeline --> Severity[Calculate severity]
```

### Use Case Diagram
```mermaid
flowchart LR
 Monitor((Monitoring system)) --> Alert[Send alert]
 Engineer((Incident engineer)) --> Evidence[Add evidence]
 Engineer --> Timeline[Review timeline]
 Manager((Operations manager)) --> Severity[Review severity]
 Alert --> Console[Incident console]
 Evidence --> Console
 Timeline --> Console
 Severity --> Console
```

### Sequence Diagram for the Core User Interaction Loop
```mermaid
sequenceDiagram
 participant M as Monitoring system
 participant A as Incident API
 participant E as Evidence store
 participant C as Correlator
 participant O as Incident operator
 M->>A: Send alert
 A->>E: Create or update incident
 O->>A: Add operational evidence
 A->>E: Deduplicate and store evidence
 A->>C: Correlate incident signals
 C-->>O: Return ordered timeline and severity
```

## Owner

Created and maintained by Kholipha Ahmmad Al-Amin.

Software Engineer and AI Specialist.

Founder and CEO of EquiSaaS BD.

Principal Consultant at AR IT Consultancy.

Full Stack Developer and SaaS Product Builder.

### Official links

- Portfolio: https://kholipha-ahmmad-al-amin.equisaas-bd.com/
- GitHub: https://github.com/kholipha-ahmmad-al-amin
- LinkedIn: https://www.linkedin.com/in/kholipha-ahmmad-al-amin
- X: https://x.com/al_amin5519
- Facebook: https://www.facebook.com/kholipha.ahmmad.al.amin
- Instagram: https://www.instagram.com/kholipha-ahmmad-al-amin

## Ownership

This project was created and is maintained by Kholipha Ahmmad Al-Amin.
