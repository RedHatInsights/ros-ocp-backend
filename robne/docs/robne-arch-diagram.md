## Diagram

**Flag:** `rosocp.robne-enabled` per `org_id`. Same RDS; different tables.

### ROBNE Ingest

```mermaid
flowchart TB
  EVT[hccm.ros.events]
  EVT --> P[processor]
  P --> TLEG[(RDS legacy tables)]
  EVT --> CP[robne-csv-processor]
  CP --> TDIG[(RDS robne digest tables)]
  CP --> TNT[rosocp.robne.notify]
  TNT --> ENG[robne-engine]
  ENG --> TREC[(RDS robne recommendation tables)]
```

*Same topic, two consumer groups (`ros-ocp`, `robne`). Each handler uses the flag for that `org_id` (legacy when off, robne when on).*

### API Request Routing

```mermaid
flowchart TB
  GW[gateway / clients]
  GW -->|robne Unleash flag OFF| API[api]
  API --> TLEG[(RDS legacy tables)]
  GW -->|robne Unleash flag ON| RAPI[robne-api]
  RAPI --> TREC[(RDS robne recommendation tables)]
```
