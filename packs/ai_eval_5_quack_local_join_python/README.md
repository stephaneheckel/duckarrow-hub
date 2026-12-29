# AI Eval 5 — Remote Quack × Local DuckDB Join → Multi-Port Python → DuckDB + Parquet

## Pipeline Overview

GOAL: federate remote Quack store revenue with local DuckDB targets, split rows by attainment in Python, then deliver two sinks.
1) quack_store_revenue (connection_mode=quack_query, output_format=parquet) runs server-side on quack_vps: demo_quackvps.sales JOIN demo_quackvps.stores, GROUP BY store_id, city, region -> order_count, actual_revenue_usd, avg_ticket_usd (one row per store crosses the wire).
2) join_quack_local_targets ATTACHes eval_local_targets_db AS local_db (READ_ONLY) in init_sql, then INNER JOINs local_db.store_targets on store_id and adds manager_name, tier, annual_target_usd, bonus_rate_pct, variance_usd, bonus_usd.
3) route_attainment reads port 'in', computes attainment_pct = 100 * actual / target (NULL-safe when target is 0) plus target_gap_usd, and routes to the custom ports over_target / under_target.
4) over_target -> local_targets.{eval_over_target_schema}.{eval_over_target_table} (write_mode=replace); under_target -> eval_under_target_parquet.
PARAMS (workflow-specific, no collision with envs/dev.yaml keys input_csv / min_order_usd / output_parquet / target_schema): eval_local_targets_db, eval_over_target_schema, eval_over_target_table, eval_under_target_parquet.

## Required Connections

- **`local_targets`** (`duckdb_file`): Configure this connection in your active environment using env:// variables for any secrets.
- **`quack_vps`** (`quack`): Point to your Quack server URL and set auth_token via env://QUACK_API_TOKEN.
