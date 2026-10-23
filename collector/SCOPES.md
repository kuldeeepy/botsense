# Scopes and API contract used by the collector

For the owner of `botsense/shopify.app.toml`. The `scopes =` line must contain:

    read_orders,write_orders,read_customers,write_customers,
    read_validations,write_validations,
    read_merchant_managed_fulfillment_orders,write_merchant_managed_fulfillment_orders

| Call | Scope |
|---|---|
| `tagsAdd` on orders/customers (free labels) | `write_orders`, `write_customers` |
| `currentAppInstallation.activeSubscriptions` (plan) | none |
| `order.fulfillmentOrders` (find what to hold) | `read_merchant_managed_fulfillment_orders` |
| `fulfillmentOrderHold` (reason HIGH_RISK_OF_FRAUD, handle `botsense`) | `write_merchant_managed_fulfillment_orders` |
| `validations`, `validationCreate`, `validationDelete` | `read_validations`, `write_validations` |
| `metafieldsSet` on the shop, namespace `$app:botsense` (app-owned) | none |

Notes
- Fulfillment orders assigned to a third-party fulfillment service need `write_third_party_fulfillment_orders`
  (or `write_assigned_fulfillment_orders`); those are not requested, so such orders are simply not held (fail open).
- The merchant needs the `fulfill_and_ship_orders` permission only for manual holds; app tokens are not affected.

## Contract with the checkout Function (bs-validate)

Shop metafields, owner = shop, namespace `$app:botsense`:
- `mode`, type `single_line_text_field`: `"off"` | `"shadow"` | `"block"`. `"block"` only when plan is Pro AND saved mode is
  `block` AND shadow is off. Rewritten on settings change, plan change (`app_subscriptions/update`), uninstall, and hourly
  for live-block shops.
- `blocked_sids`, type `json`: array of `{"sid": "<hex>", "at": <unix seconds>}`, at most 200 newest, entries older than 6h dropped,
  written at most once per shop per 10s, only while live block is on. The Function matches the part of cart attribute `_bs`
  before the first dot.

Checkout validation: created via `validationCreate` with `functionHandle` = `BS_VALIDATION_HANDLE` (default `bs-validate`),
title `BotSense checkout protection`, `enable: true`, `blockOnFailure: false` (fail open). Deleted (`validationDelete`) whenever
mode is not `block`.
