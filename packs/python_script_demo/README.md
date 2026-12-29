# Python Script — Customer Loyalty Scoring Demo

## The DuckArrow Sweet Spot: DuckDB + Python

1) DuckDB aggregates 10,000 orders down to customer summaries in milliseconds.
2) PYTHON_SCRIPT reads the aggregated rows via da.read_rows(), reads workflow params via da.params, computes loyalty scores + SHA-256 promo codes using Python's stdlib hashlib, streams live logs via da.log(), and emits the Arrow table via da.write_output().
3) Zero third-party Python packages required (automatically upgrades to zero-copy Arrow IPC when pyarrow is installed).

## Setup

**Offline Ready** — no external connections required. Install and click **Run Pipeline**!
