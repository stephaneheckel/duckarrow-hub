# SPLIT + COLLECT: Parallel Payment Fraud Scoring (50K Tx)

## Why SPLIT + COLLECT (vs. plain SQL_TRANSFORM)?

1. SPLIT slices 50,000 rows into 10 x 5,000-row Arrow packets so PYTHON_SCRIPT runs custom non-SQL logic (Shannon device-hash entropy + multi-factor fraud scoring) across 4 parallel workers with bounded RAM.
2. COLLECT is a synchronization barrier (GatherCollectAll): it waits for all 10 parallel chunks to finish and reassembles all 50,000 rows before Global KPIs & Top Alerts run ONCE.
Without COLLECT, downstream SQL_TRANSFORM would run 10 separate times on partial chunks!

## Setup

**Offline Ready** — no external connections required. Install and click **Run Pipeline**!
