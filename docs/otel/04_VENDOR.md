# OTel tier 3: cloud vendor (Azure, AWS)

Tier 3 (unlikely): add only with a documented use (a doc stating what the entry is used for and who reads it). Source: support-order.md section 3. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No. Vendor-specific; Azure Event Hubs/Service Bus spans are catalogued under area `messaging` and live in `03_SERVERLESS_MESSAGING.md`.

## Azure metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `azure.cosmosdb.client.active_instance.count` | metric updowncounter `{instance}` | Unlikely | Number of active client instances. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `azure` | Azure vendor services | Yes | No |
| `azure.cosmosdb.client.operation.request_charge` | metric histogram `{request_unit}` | Unlikely | Request units consumed by the operation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `azure` | Azure vendor services | Yes | No |

## Azure events

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `azure.resource.log` | event | Unlikely | Describes Azure Resource Log event, see Azure Resource Log Top-level… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `azure` | Azure vendor services | Yes | No |

## AWS spans

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `aws.client.call` | span client | Unlikely | Span definition in area `aws` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aws` | AWS SDK calls | Yes | No |
