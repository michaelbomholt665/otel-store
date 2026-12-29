# OTel tier 2: browser events

Tier 2 (deferred): not implemented yet. Names are stored as-is today; this list is the ready-to-promote catalog subset. Order: support-order.md section 2. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No until implemented. Trigger: a website / web UI is sent to the store. `browser.*` attributes are promoted to columns regardless.

## Browser events

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `browser.console` | event | Deferred | This event represents a message written to the browser console. (development) | - | support-order.md section 2 (deferred); build when `browser` apps are sent to the store | Browser / web UI client telemetry | Yes | No |
| `browser.navigation` | event | Deferred | This event represents a navigation to a page, either a full document load or a same-document navigation performed by the application. (development) | - | support-order.md section 2 (deferred); build when `browser` apps are sent to the store | Browser / web UI client telemetry | Yes | No |
| `browser.navigation_timing` | event | Deferred | This event represents the timing milestones the browser recorded while loading the current document, as reported by the… (development) | - | support-order.md section 2 (deferred); build when `browser` apps are sent to the store | Browser / web UI client telemetry | Yes | No |
| `browser.resource_timing` | event | Deferred | This event represents the loading of a single resource by the page, as reported by the… (development) | - | support-order.md section 2 (deferred); build when `browser` apps are sent to the store | Browser / web UI client telemetry | Yes | No |
| `browser.web_vital` | event | Deferred | This event describes the website performance metrics introduced by Google, See web vitals. (development) | - | support-order.md section 2 (deferred); build when `browser` apps are sent to the store | Browser / web UI client telemetry | Yes | No |
