# Same-Day Delivery Hub Dispatch (Spatial + Excel)

## Dispatch & Pricing Business Rules

1. Eligibility: Cold-chain orders only match refrigerated hubs (has_cold_chain = true).
2. Channel: Inside express_radius_km & requested EXPRESS -> SAME_DAY_EXPRESS (+${{ .params.express_surcharge_cad }}). Inside max_radius_km -> STANDARD_FLEET. Beyond all eligible hubs -> THIRD_PARTY_CARRIER.
3. Geofence Surcharge: Orders inside Downtown Montreal or Old Quebec zones incur zone surcharge.
4. Free Shipping: Orders >= ${{ .params.free_shipping_threshold }} get $0 Standard delivery (or 50% off Express fee).

## Setup

**Offline Ready** — no external connections required. Install and click **Run Pipeline**!
