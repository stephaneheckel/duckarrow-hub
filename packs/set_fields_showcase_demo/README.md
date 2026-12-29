# SET_FIELDS Complete Feature Showcase

## SET_FIELDS_GUIDE.md Showcase

Click any wire after running to inspect the transformation step by step:
1) Clean & Normalize: Text literals, {{ .params.campaign_tag }}, trim/lower/upper/split/replace, and float() arithmetic.
2) Classify, Fallback & Greet: Chained SET_FIELDS using newly created columns (firstname, email, line_total) for {row.*} interpolation, endsWith(), contains(), 3-tier ternary, and empty fallback.
3) Project Executive View: keep_existing=false keeps only the 7 renamed columns — zero SQL required.

## Setup

**Offline Ready** — no external connections required. Install and click **Run Pipeline**!
