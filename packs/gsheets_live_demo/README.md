# Google Sheets 3,000-Row Stress Certification (Overwrite + Resize + Gzip + Append + Range Patch)

## Use Case — Google Sheets API v4 Live 3,000-Row Certification

Demonstrates production Google Sheets automation using pure-Go GSHEETS_WRITE & GSHEETS_QUERY (zero DuckDB extension, zero Google Drive API):

1. Overwrite (2,500 rows): auto-creates 'DuckArrow_Stress_3k' tab, auto-resizes grid beyond Google's 1,000-row default, streams native Arrow types with gzip compression, and preserves UTF-8 accents (Café / €) & NULLs.
2. Append (+500 rows): appends cleanly below row 2,501 with header=auto (no duplicate header, skips extra metadata call).
3. Overwrite Range (A2:H11): surgically patches 10 rows in place without touching rows 12–3,001.
4. Read-Back & Parity Gate: reads all 3,000 rows back with automatic Arrow type inference and verifies verdict = PASS (~4.8s, ~8 API calls).

Prereq: Configure a 'gsheet' Connection (Service Account Editor) — see doc/GSHEETS_GUIDE.md. Original Sheet1 is untouched.

## Required Connections

- **`gsheet`** (`gsheets`): Enable Google Sheets API in GCP -> Create Service Account JSON -> Share target spreadsheet as Editor. See doc/GSHEETS_GUIDE.md.
