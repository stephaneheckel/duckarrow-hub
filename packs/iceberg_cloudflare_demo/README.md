# Apache Iceberg Live Certification (Cloudflare R2)

## Use Case — Apache Iceberg 5-Mode Certification (Cloudflare R2 Data Catalog)

Live end-to-end verification of all 5 ICEBERG_WRITE lakehouse modes + ICEBERG_QUERY against Cloudflare R2 Data Catalog (zero JVM/Spark, DuckDB 2.0.1 core iceberg extension):

1. replace: creates duckarrow_demo.orders_eval with 3 seed rows (2026-12-23).
2. append: commits +2 new rows (2026-12-24) -> 5 rows.
3. insert_new (key=id): skips duplicate id=5 and inserts only id=6 -> 6 rows.
4. upsert (MERGE INTO, key=id): updates id=1 (100 -> 150) and inserts id=7 -> 7 rows.
5. overwrite_partitions (sale_date='2026-12-24'): replaces only the Dec 24 slice (id=4,5 -> id=40) -> 6 rows.
6. Read-Back: ICEBERG_QUERY verifies all 6 final rows directly from R2.

Prereq: Configure an 'iceberg_cloudflare' Connection (Admin Read & Write token) — see doc/APACHE_ICEBERG_GUIDE.md.

## Required Connections

- **`iceberg_cloudflare`** (`iceberg`): Configure your Iceberg REST catalog (Cloudflare R2 Data Catalog, Polaris, Lakekeeper) with an env:// bearer token. See doc/APACHE_ICEBERG_GUIDE.md.
