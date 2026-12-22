## Diagram

**Flag:** `rosocp.robne-enabled` (robne Unleash flag), per `org_id`. Same RDS instance; different tables per path.

### ROBNE Ingest

```mermaid
flowchart TB
  EVT[hccm.ros.events] --> P[processor]
  P -->|robne Unleash flag OFF legacy ingest| TLEG[(RDS legacy tables)]
  P -->|robne Unleash flag ON republish| TCSV[rosocp.robne.ingest]
  TCSV --> CP[robne-csv-processor]
  CP -->|1. Write digests| TDIG[(RDS robne digest tables)]
  CP -->|2. Notify post digest write| TNT[rosocp.robne.notify]
  TNT --> ENG[robne-engine]
  ENG -->|write recommendations| TREC[(RDS robne recommendation tables)]
```

### API Request Routing

```mermaid
flowchart TB
  GW[gateway / clients]
  GW -->|robne Unleash flag OFF| API[api]
  API --> TLEG[(RDS legacy tables)]
  GW -->|robne Unleash flag ON| RAPI[robne-api]
  RAPI --> TREC[(RDS robne recommendation tables)]
```
