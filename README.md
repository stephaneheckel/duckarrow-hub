# DuckArrow Workflow Marketplace (`duckarrow-hub`)

Official static workflow registry and public gallery for **DuckArrow Data Studio** (by DATANOSCO).

- **Live Gallery:** https://stephaneheckel.github.io/duckarrow-hub/
- **Machine-Readable Catalog:** https://stephaneheckel.github.io/duckarrow-hub/index.json
- **Ed25519 Signature:** https://stephaneheckel.github.io/duckarrow-hub/index.json.sig
- **Public Verification Key:** [`public_key.txt`](./public_key.txt)

---

## How It Works

Every workflow pack in `packs/<pack_id>/` is a self-contained, plug-and-play DuckArrow use case containing:

```text
packs/<pack_id>/
├── duckpack.yaml          # Metadata, required connections & optional bootstrapper
├── README.md              # Use-case documentation & setup instructions
├── preview.png            # Auto-captured 1200x675 canvas thumbnail (<= 500 KB)
├── workflows/             # One or more *.etl.json workflows (with on-canvas Sticky Note)
├── data/                  # Optional sample datasets (Parquet / CSV / JSON)
├── contracts/             # Optional ODCS data quality contracts
└── scripts/               # Optional Python / shell helpers
```

On merge to `main`, GitHub Actions automatically:
1. Packages each folder into `<pack_id>.duckpack.tar.gz`
2. Computes `sha256` checksums and publishes `preview.png`
3. Generates `index.json` and signs `index.json.sig` with Ed25519
4. Publishes everything to GitHub Pages

---

## Submitting a Workflow Pack

1. Open your workflow in **DuckArrow Data Studio** and click **Export / Share Package…** (or **Hub → + Submit Package**).
2. DuckArrow automatically captures `preview.png`, strips secrets, and exports a clean `packs/<pack_id>/` folder.
3. Fork this repository, add your folder under `packs/<pack_id>/`, and open a Pull Request.
4. `validate-pack.yml` verifies schema, `preview.png`, author status (`authors.yaml`), and zero leaked secrets.
5. Once approved and merged, your pack goes live automatically.

---

## Open, Backend-Agnostic Registry Protocol

DuckArrow Studio reads a simple open JSON contract (`index.json`). Any organization can host its own private Marketplace on **Cloudflare R2, AWS S3, GitLab Pages, Coolify, Nginx, or a local folder** and point DuckArrow Studio to it via `DUCKARROW_HUB_URLS`.
