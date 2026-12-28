# Data Quality — ODCS v3 Data Contract & Quarantine Demo

## ODCS v3 Data Contract Validation + 3-Port Routing

Validates 10,000 orders against workspace/contracts/orders.odcs.yaml (Open Data Contract Standard v3.2.0) PLUS an inline rule:
1) Schema Contract checks all 5 columns & logicalTypes.
2) Row-level rules (primaryKey, enum, minLength, range 0..2400) split rows into:
   - valid -> clean orders written to Parquet
   - quarantine -> out-of-range orders tagged with _dq_failed_rules written to CSV
   - report -> 16-column DQ Scorecard table written to CSV (click the wire to inspect every rule!).

## Setup

**Offline Ready** — no external connections required. Install and click **Run Pipeline**!
