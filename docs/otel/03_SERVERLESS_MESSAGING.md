# OTel tier 3: serverless and messaging

Tier 3 (unlikely): add only with a documented use (a doc stating what the entry is used for and who reads it). Source: support-order.md section 3. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No. Message brokers/queues, not chat. No broker in the stack.

## FaaS metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `faas.coldstarts` | metric counter `{coldstart}` | Unlikely | Number of invocation cold starts. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.cpu_usage` | metric histogram `s` | Unlikely | Distribution of CPU usage per invocation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.errors` | metric counter `{error}` | Unlikely | Number of invocation errors. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.init_duration` | metric histogram `s` | Unlikely | Measures the duration of the function's initialization, such as a cold start. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.invocations` | metric counter `{invocation}` | Unlikely | Number of successful invocations. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.invoke_duration` | metric histogram `s` | Unlikely | Measures the duration of the function's logic execution. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.mem_usage` | metric histogram `By` | Unlikely | Distribution of max memory usage per invocation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.net_io` | metric histogram `By` | Unlikely | Distribution of net I/O usage per invocation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.timeouts` | metric counter `{timeout}` | Unlikely | Number of invocation timeouts. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |

## FaaS spans

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `faas.client.invocation` | span client | Unlikely | Span definition in area `faas` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.server.datasource` | span server | Unlikely | Span definition in area `faas` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.server.invocation` | span server | Unlikely | Span definition in area `faas` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |
| `faas.server.timer` | span server | Unlikely | Span definition in area `faas` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |

## FaaS events

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `faas.invocation.exception` | event | Unlikely | This event represents an exception that occurred during FaaS function invocation, such as application errors, internal failures, or other… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `faas` | Serverless function invocations | Yes | No |

## Messaging metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `messaging.client.consumed.messages` | metric counter `{message}` | Unlikely | Number of messages that were delivered to the application. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.client.operation.duration` | metric histogram `s` | Unlikely | Duration of messaging operation initiated by a producer or consumer client. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.client.sent.messages` | metric counter `{message}` | Unlikely | Number of messages producer attempted to send to the broker. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.process.duration` | metric histogram `s` | Unlikely | Duration of processing operation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |

## Messaging spans

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `azure.eventhubs.client.operation` | span client | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `azure.servicebus.client.operation` | span client | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.client.receive` | span client | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.client.send` | span client | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.client.settle` | span client | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.consumer.process` | span consumer | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.producer.create` | span producer | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.producer.send` | span producer | Unlikely | Span definition in area `messaging` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |

## Messaging events

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `messaging.create.exception` | event | Unlikely | This event represents an exception that occurred during a messaging create operation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.process.exception` | event | Unlikely | This event represents an exception that occurred during messaging process operations. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.receive.exception` | event | Unlikely | This event represents an exception that occurred during a messaging receive operation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.send.exception` | event | Unlikely | This event represents an exception that occurred during a messaging send operation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
| `messaging.settle.exception` | event | Unlikely | This event represents an exception that occurred during a messaging settle operation. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `messaging` | Message brokers and queues | Yes | No |
