# OTel tier 3: ASP.NET Core auth, GraphQL, feature flags

Tier 3 (unlikely): add only with a documented use (a doc stating what the entry is used for and who reads it). Source: support-order.md section 3. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No. Profiles (OTLP Profiles, alpha) are not in the catalog: accept and store raw, no schema until a documented use. For per-feature telemetry use a custom attribute instead of `feature_flag.*`.

## ASP.NET Core auth/identity/memory-pool metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `aspnetcore.authentication.authenticate.duration` | metric histogram `s` | Unlikely | The authentication duration for a request. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.authentication.challenges` | metric counter `{challenge}` | Unlikely | The total number of times a scheme is challenged. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.authentication.forbids` | metric counter `{forbid}` | Unlikely | The total number of times an authenticated user attempts to access a resource they are not permitted to… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.authentication.sign_ins` | metric counter `{sign_in}` | Unlikely | The total number of times a principal is signed in with a scheme. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.authentication.sign_outs` | metric counter `{sign_out}` | Unlikely | The total number of times a principal is signed out with a scheme. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.authorization.attempts` | metric counter `{attempt}` | Unlikely | The total number of authorization attempts. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.sign_in.authenticate.duration` | metric histogram `s` | Unlikely | The duration of authenticate attempts. The authenticate metrics is recorded by sign in methods such as… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.sign_in.check_password_attempts` | metric counter `{attempt}` | Unlikely | The total number of check password attempts. Checks that the account is in a state that can log in and that… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.sign_in.sign_ins` | metric counter `{sign_in}` | Unlikely | The total number of calls to sign in user principals. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.sign_in.sign_outs` | metric counter `{sign_out}` | Unlikely | The total number of calls to sign out user principals. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.sign_in.two_factor_clients_forgotten` | metric counter `{client}` | Unlikely | The total number of two factor clients forgotten. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.sign_in.two_factor_clients_remembered` | metric counter `{client}` | Unlikely | The total number of two factor clients remembered. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.user.check_password_attempts` | metric counter `{attempt}` | Unlikely | The number of check password attempts. Only checks whether the password is valid and not whether the user… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.user.create.duration` | metric histogram `s` | Unlikely | The duration of user creation operations. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.user.delete.duration` | metric histogram `s` | Unlikely | The duration of user deletion operations. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.user.generated_tokens` | metric counter `{count}` | Unlikely | The total number of token generations. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.user.update.duration` | metric histogram `s` | Unlikely | The duration of user update operations. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.identity.user.verify_token_attempts` | metric counter `{attempt}` | Unlikely | The total number of token verification attempts. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.memory_pool.allocated` | metric counter `By` | Unlikely | Total number of bytes allocated by the memory pool. Allocation occurs when a memory rental request exceeds… (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.memory_pool.evicted` | metric counter `By` | Unlikely | Total number of bytes evicted from the memory pool. Eviction occurs when idle pooled memory is reclaimed. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.memory_pool.pooled` | metric updowncounter `By` | Unlikely | Number of bytes currently pooled and available for reuse. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |
| `aspnetcore.memory_pool.rented` | metric counter `By` | Unlikely | Total number of bytes rented from the memory pool. (development) | - | support-order.md section 3 (unlikely); add only with a documented use for `aspnetcore` | ASP.NET Core web framework | Yes | No |

## GraphQL spans

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `graphql.server.operation` | span server | Unlikely | Span definition in area `graphql` (stability: development) | - | support-order.md section 3 (unlikely); add only with a documented use for `graphql` | GraphQL server operations | Yes | No |

## Feature flag events

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `feature_flag.evaluation` | event | Unlikely | Defines feature flag evaluation as an event. (release_candidate) | - | support-order.md section 3 (unlikely); add only with a documented use for `feature-flags` | Feature flag evaluation | Yes | No |
