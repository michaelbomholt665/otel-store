# OTel tier 2: CI/CD

Tier 2 (deferred): not implemented yet. Names are stored as-is today; this list is the ready-to-promote catalog subset. Order: support-order.md section 2. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No until implemented. Maps onto `lake tc` check runs and build gates; `release_candidate` stability; useful once pipeline runs exist.

## CI/CD metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `cicd.pipeline.run.active` | metric updowncounter `{run}` | Deferred | The number of pipeline runs currently active in the system by state. (release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |
| `cicd.pipeline.run.duration` | metric histogram `s` | Deferred | Duration of a pipeline run grouped by pipeline, state and result. (release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |
| `cicd.pipeline.run.errors` | metric counter `{error}` | Deferred | The number of errors encountered in pipeline runs (eg. compile, test failures). (release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |
| `cicd.system.errors` | metric counter `{error}` | Deferred | The number of errors in a component of the CI/CD system (eg. controller, scheduler, agent). (release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |
| `cicd.worker.count` | metric updowncounter `{worker}` | Deferred | The number of workers on the CI/CD system by state. (release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |

## CI/CD spans

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `cicd.pipeline.task` | span internal | Deferred | Span definition in area `cicd` (stability: release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |
| `cicd.server.pipeline.run` | span server | Deferred | Span definition in area `cicd` (stability: release_candidate) | - | support-order.md section 2 (deferred); build when `cicd` apps are sent to the store | CI/CD pipeline runs and workers | Yes | No |
