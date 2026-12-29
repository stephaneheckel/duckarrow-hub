# FOR_EACH Batch Chunking (Batch-Size Invariant)

## Batch-Size Invariant Design

enrich_chunk reads every row in the batch directly from "in" (no scalar {{ .params.<row_col> }}). Try changing batch_size on loop_chunks from 1000 (10 chunks) to 2500 (4 chunks) or 500 (20 chunks): the final 10,000 rows on 'done' and the regional KPI CSV remain 100% identical!

## Setup

**Offline Ready** — no external connections required. Install and click **Run Pipeline**!
