# github.com/mishamsk/mina/internal/httpapi

## Purpose

- Adapts service use cases to the REST contract: generated OpenAPI routing and binding, transport validation, DTO mapping, and HTTP status/error mapping.
- Owns the generated OpenAPI server contract in `openapi`, derived from `api/openapi.yaml`.

## Implicit Contracts

- SQL preview and provider refresh skip both body captures and record outcome metadata on every status. Stored result reads take the path IDs and `input` values, never a body. The first route match disables caching before authentication and validation.
- Generated route registration owns REST path and method declarations. `/api/openapi.json` is the only hand-registered route and serves the embedded generated specification.
- Generated binding and OpenAPI validation own declared transport shape. A matched-route guard additionally rejects unknown query names because the validator intentionally ignores them.
- Transaction and recurring-definition responses expose the shared canonical `updated_at` ETag. Any operation with a required `If-Match` maps its absence to 428; the adapter otherwise forwards validators and maps service outcomes without parsing version semantics.
- Raw query parsing is limited to validation-error formatting, preserving submitted empty or duplicate values when OpenAPI defaults would otherwise obscure them.
- Page and shell PUT and SQL preview require one complete JSON document. Shell DELETE rejects request bodies. Page PUT and DELETE call the shell service, which guards page roles; page reads call the pages service. Schema failures name the field using the schema pointer for ordinary errors, and the pages decoder on the restored body for widget-union and variable-union errors; malformed JSON stays generic. Accepted page writes keep audit payloads, rejected ones only metadata.
- Transaction-list transport passes the raw DSL expression and separate standing class/search inputs to the transactions service; it owns no filter parsing or reference resolution.
- Generated binding, validation, and strict-handler errors all use the REST contract's stable JSON error envelope.
- Requests are bounded at 16 MiB with a specific invalid-request error. One matched-route middleware captures request JSON as downstream handlers read it, finishes unread rejected bodies asynchronously, audits every non-`GET` OpenAPI operation after its outcome is determined, defaults missing surface attribution to `rest`, rejects unsupported supplied values, applies the startup-compiled static payload-field denylist, and hands persistence off with a short deadline so the determined response is never delayed.
- External REST protection runs inside audit capture, derives public routes from OpenAPI security, accepts an API key or browser session, and requires a same-origin `Origin` for unsafe cookie-authenticated requests.
- `NewWithOptions` returns trusted, unprotected dispatch. Runtime constructs the separately protected external tree and applies MCP API-key protection around its trusted in-process handler; do not expose the trusted tree directly.
- The adapter receives only the state-read-only online authentication service; credential administration is not in its dependency graph.
- Account balances, and account-register records when running balances are requested, load current credit limits separately to derive `remaining_credit` from the reported balance. This balance presentation mapping must not change service balance semantics. Record-search mapping preserves service-supplied transaction display titles without deriving transaction semantics in transport.
- Household, selected and entity flow operations map the shared anchor/window configuration, presentation-ready period stacks, filtered totals, and selected trend without transport-side aggregation; the accounting-history range remains a separate read, and required response collections encode as arrays, including when empty.
- Account, Category, Tag, Member, Transaction Template, and Recurring Definition search operations map typed contexts, caller limits, exclusions, bounded entity-shaped rows, and `has_more` without transport-side eligibility, hierarchy derivation, or scoring. Account, Category, and Tag creation-availability reads map stable advisory reasons; only Account exposes `reserved_namespace`.
- Hierarchical entity and Member lists forward shared fuzzy membership and typed filters without transport-side matching; Account type is repeated so one or several values use the same contract.
- Transaction lists are non-mutating and future-positioned responses mark non-persisted recurring projections explicitly. Expected and early confirmation map the transaction returned by their atomic service mutation without a follow-up read; expected dismissal is also a transaction lifecycle operation. Direct recurring provenance includes definition identity, FQN, and active availability, including on opt-in tombstoned transaction reads.
- Accounting-schema inspection maps the embedded service artifact directly and never reads the opened database or its catalog.
- Household config replacement and shell writes audit request and response JSON only for a 2xx response; a rejected replacement keeps operation metadata without either body, and public API bodies are unchanged.
- Only `GET` responses carry `import_details.raw_payload`, also on the transactions inside match links, because answers to writes are kept in the audit log.
- The provider-id enum has one value, so request validation alone selects the bank-feed service's one provider.
- Health maps runtime-supplied development-build metadata into the version subtype alongside database status without deriving build information in transport.
- Background-operation discovery maps every closed-registry ID to concrete status, start, typed-run, and filtered-history links.
- Audit response mapping preserves stored JSON number text instead of converting it through binary floating-point values.
- Audit response presence flags distinguish a captured JSON `null` value from an absent or invalid body.

## Boundaries

- Owns: HTTP status mapping, transport DTO conversion, REST validation/mapping, audit capture and redaction, router middleware, and generated OpenAPI server code.
- Does not own: authentication administration, database lifecycle, CLI parsing, SQL, app configuration, or service-layer validation and decisions.
