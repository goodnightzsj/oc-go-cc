# routatic-proxy

[![Go Version](https://img.shields.io/github/go-mod/go-version/routatic/proxy)](https://go.dev/)
[![License](https://img.shields.io/github/license/routatic/proxy)](./LICENSE)

[Join us on Discord](https://discord.gg/pUrfwfTFxM)

**[English](./README.md)** | [中文](./README-zh.md)

## Supported Providers

<div align="center">

[![OpenCode Go](https://img.shields.io/badge/OpenCode_Go-00C853?style=for-the-badge&logo=codeforces&logoColor=white)](https://opencode.ai/docs/go/)
[![OpenCode Zen](https://img.shields.io/badge/OpenCode_Zen-7C4DFF?style=for-the-badge&logo=codeforces&logoColor=white)](https://opencode.ai/docs/zen/)
[![AWS Bedrock](https://img.shields.io/badge/AWS_Bedrock-FF9900?style=for-the-badge&logo=amazon-aws&logoColor=white)](https://aws.amazon.com/bedrock/)
[![OpenRouter](https://img.shields.io/badge/OpenRouter-10A37F?style=for-the-badge&logo=openai&logoColor=white)](https://openrouter.ai/)
[![CommandCode](https://img.shields.io/badge/CommandCode-555555?style=for-the-badge)](https://commandcode.ai/docs/provider)
[![Anthropic](https://img.shields.io/badge/Anthropic-D4A574?style=for-the-badge&logo=anthropic&logoColor=black)](https://www.anthropic.com/)

</div>

| Provider | Description | Best For |
|----------|-------------|----------|
| **OpenCode Go** | High-performance open-source coding models with flat-rate pricing | Daily coding, complex reasoning, cost-effective workloads |
| **OpenCode Zen** | Curated, tested models with pay-as-you-go pricing | Claude/GPT/Gemini access without multiple API keys |
| **AWS Bedrock** | Enterprise-grade models on your own AWS infrastructure | Enterprises needing data sovereignty and compliance |
| **OpenRouter** | Unified API for 100+ LLMs with automatic failover | Experimenting with models from multiple providers |
| **CommandCode** | Official Provider API with independent credentials | Native Claude Messages and a stateless Codex Responses adapter |
| **Anthropic** | Native Claude models with anthropic-first failover mode | Claude-first workflows with OpenCode fallback |

---

A Go CLI proxy that routes [Claude Code](https://code.claude.com/docs/en/llm-gateway-connect) Messages and [Codex](https://developers.openai.com/codex/config-advanced) Responses requests through configured upstream providers.

`routatic-proxy` uses native Anthropic forwarding where supported, and otherwise converts to the configured upstream format (OpenAI Chat Completions, Anthropic Messages, Responses, or Gemini). The Codex endpoint supports an explicitly bounded stateless Responses subset; see [CommandCode and client setup](docs/commandcode.md) for configuration and limitations.

Native Responses targets preserve strict tools, public summaries, extension fields and raw JSON/SSE while accounting for source failures. Opaque replay requires an exact model, one credential and no fallback; remote sessions and existing file/container references remain unsupported. Callers must keep replay on its original source and start a new conversation after source configuration changes.

`oc-go-cc` remains available as a compatibility alias, and existing `OC_GO_CC_*` environment variables and `~/.config/oc-go-cc/config.json` files are still recognized.

---

## Why?

OpenCode Go gives you access to powerful open coding models for **$5/month** (then $10/month). OpenCode Zen provides curated, tested models with pay-as-you-go pricing. AWS Bedrock lets you run models on your own AWS infrastructure. OpenRouter gives you unified access to 100+ models. This proxy makes all of them work seamlessly with Claude Code's interface — no patches, no forks, just set two environment variables and go.

## Features

- **Multi-Provider** — Route through OpenCode Go, OpenCode Zen, AWS Bedrock, OpenRouter, or CommandCode from a single config
- **Client Protocols** — Claude Code Messages and stateless Codex Responses, with shared routing, request logs, and usage accounting
- **Model Routing** — Automatically routes to different models based on context (default, thinking, long context, background)
- **Streaming Scenario Routing** — Configurable routing for streaming requests (see [CONFIGURATION.md](CONFIGURATION.md#streaming-scenario-routing))
- **Fallback Chains** — If a model fails, automatically tries the next one in your configured chain
- **Anthropic-First Failover** — Keep Claude on Anthropic and use OpenCode only during rate limits or outages
- **Circuit Breaker** — Tracks model health and skips failing models to avoid latency spikes
- **Real-time Streaming** — Full SSE streaming with live format transformation
- **Tool Calling** — Proper Anthropic tool_use/tool_result ↔ OpenAI/Gemini function calling translation
- **Hot Reload** — Watch config file for changes and reload automatically
- **Self-Update** — Check and install the latest release with one command

See [docs/architecture.md](docs/architecture.md) for system design and request flow details.

## GUI Version

`routatic-proxy start` runs the proxy and the browser dashboard at `http://127.0.0.1:3445`. The browser dashboard does not require CGO. Native tray integration is available only on macOS builds with CGO; it is distinct from the web dashboard.

**Dashboard tabs:** Overview, History, Performance, Fallback, Usage Analytics, Fingerprint, Usage & Billing, and Settings.

Overview, History, Performance, and Usage Analytics have independent platform filters. Totals, trends, comparisons, and model rows use the selected scope. History CSV exports retain their initial filters even if the selection changes between pages.

History shows the source's declared `response_model` (for example `vmc/...`) and reported channel (for example `private`) directly, with the configured platform such as ClinePass underneath. A canonical `deepseek/...` model does not replace that response declaration; it remains in details alongside the routing/billing identity. Search, model sorting and CSV retain these separate facts. Old rows without a recorded declaration fall back to their existing upstream/routing model and are not backfilled. This display change does not alter downstream response model selection or billing; source declarations are not independent proof of the underlying model.

History, analytics, and performance aggregation follows HTTP request cancellation, including waits for the shared query gate or database connection. Existing query timeouts and cache invalidation remain unchanged. Canceled local ledger queries do not populate the OpenCode Go or CommandCode account cache.

Concurrent opens of an older SQLite ledger reserve the history-revision migration's write transaction before reading its schema, avoiding read-to-write lock-upgrade failures. History revision counters and triggers remain atomic with their request rows; failed or canceled migrations roll back and discard the connection without changing recorded costs or backfilling history.

Slow dashboard polling reuses an in-flight request for the same filters; changing filters cancels stale work. Clearing a view also clears chart data so resizing cannot redraw old results. Request outcome and token observation are independent: missing usage is unknown, not free usage; explicitly reported zero remains zero.

Restoring a page from the browser's back/forward cache resumes global channel diagnostics even when Settings is not the active tab. Runtime settings reads are single-flight, have a 15-second deadline, and stop on navigation or backgrounding; saving a switch invalidates older reads so a late response cannot revert an acknowledged save. `/api/metrics` counts logical requests for the current process and resets on restart; it never backfills these counters from historical attempt rows. Persisted history and analytics remain available separately.

Usage Analytics manages statistics and prices independently, cancels stale requests on filter changes or navigation, and reuses identical in-flight queries. Valid price tables are cached for 60 seconds; manual refresh invalidates this cache even while statistics are loading. Usage & Billing has separate 15-second account and local-ledger requests, canceled on navigation or backgrounding; paid Bedrock queries still require a manual action and are never automatically retried. Layout and animations are unchanged.

SSE writes and flushes have a five-second per-operation deadline, including Responses finalization and Anthropic-first forwarding. Delivery failure cancels upstream reading and cannot be recorded as successful delivery. Key health is settled after response consumption, not HTTP 200 headers: source failures and idle timeouts affect scheduling, while client cancellation and downstream write failure do not. Reservations remain in flight until completion or close, and late successes cannot clear a newer rejection's quarantine. Protocol bytes, usage and model/channel identities are unchanged.

When an already observed source failure and downstream write/flush failure occur together, both errors remain in diagnostics and history; native Responses is included. A downstream-only failure still cancels source reads without blaming a healthy upstream.

A source read failure also remains in history if closing the response body triggers caller cancellation afterward, including failures before the first payload or usage report. Cancellation alone stays neutral; unreported usage and cost remain unknown.

Protocol conversion rejects malformed or unterminated source streams instead of inventing completion, and preserves reported partial usage on failure. Public reasoning and refusal text are retained. Tool-result images are supported through Responses targets but rejected where the target bridge cannot represent them. Gemini system instructions, roles, images, function calls and generation controls are preserved; opaque Gemini thought signatures and encrypted Responses replay still require a native, source-bound path. Local protocol tests do not establish model-quality parity with official APIs.

Native Anthropic observation and the Responses bridge share SSE framing for LF/CRLF/CR, BOM and multiline data. Legal usage metadata does not invalidate typed token counts; malformed token values still fail. Usage arriving after a source error remains recorded, and local error events are separated from partial source frames with the same bounded delivery checks.

Chat `message.refusal` and `delta.refusal` are visible output, not transport errors. Refusal text is preserved alongside ordinary content; streamed fragments, including Cline's non-streaming aggregation, retain arrival order. A valid refusal is not retried as an empty response. Native Messages/Responses forwarding completes after delivering a complete source terminal, without waiting for HTTP cleanup; observed errors, unfinished buffered events and failed writes still fail. Bedrock sends `project_id` as `anthropic-workspace-id` for Messages and `OpenAI-Project` for Chat/Responses.

Reported reasoning tokens are preserved from Chat Completions and native Responses upstreams through Messages/Responses JSON and streaming output and request history, including reported partial usage on failure. Responses uses `usage.output_tokens_details.reasoning_tokens`; Messages uses the nonstandard `usage.reasoning_tokens` extension. Reasoning is already included in output tokens, never added again; converted output omits unknown or zero breakdowns, while native Responses retains source fields unchanged. OpenCode Go records masked key hints across all three upstream formats with capture on or off. These fixes apply to new requests, not historical backfills.

The **Tok/s** column shows a single source-stream generation speed: final source output tokens divided by the interval from the first nonempty text, refusal, thinking or tool output to the successful source terminal. Sampling happens before provider pre-reading, capture and protocol conversion; initial waiting and HTTP cleanup are excluded. The detail dialog names this **Generation Tok/s** and shows the source sample alongside whole-request **Average throughput**. The average also remains in tooltips, never as a fallback for a missing generation sample.

History exposes optional `generation_sample: {first_output_ms, duration_ms, output_tokens}` and `generation_tokens_per_second`. Intervals below 100ms retain their raw sample but have no rate; zero output is a valid `0.0 tok/s`, while missing/failed/incomplete samples show `—`. CSV adds `generation_first_output_ms`, `generation_duration_ms`, `generation_output_tokens` and the rate. Model/platform aggregates use total source output / total generation time from the same qualifying samples and report `generation_samples`. Historical/non-streaming records are not backfilled. Gemini and Anthropic-first passthrough have no new generation samples. Reasoning is already part of output; buffering, network delays and hidden reasoning mean this is observed stream speed, not pure model decoding performance.

Compatibility: `first_event_ms`, `first_content_ms`, `message_end_ms`, `content_tokens_per_second`, `event_tokens_per_second` and `content_samples` retain their original application-output meaning in history/analytics/CSV where applicable. Existing `tokens_per_second` API/sort semantics and duration grading remain whole-request averages; the visible Tok/s column uses the new `generation_tokens_per_second` sort. No timing field is added to inference responses, and timing observation does not change billing, routing or failure classification. WorkBuddy's gateway-wide average is still a separate statistic.

**Overview** reports requests, tokens, success rate and cost, and pairs each headline figure with a readable rate (`avg 71.5K/req`, `12/min`) so the number carries its own scale. A live activity band shows the last 30 minutes of requests as a per-minute histogram (from the server, not the few-row recent feed) beside the newest requests, where a request still in flight shows its running time and one served by a later candidate carries a Fallback badge. A platform health table gives each platform its success rate, average latency, measured throughput and fallback share, with the circuit-breaker state as a dot. Daily cost is a column chart: a range containing a single day narrows to one column and states that day's amount in the caption, and date labels thin out automatically to the width available rather than overlapping.

**History** filters by platform, status, date range, model, scenario, request type and cost source, and sorts by any column. The Tokens column carries the total on its first line and the prompt/output split on its second, so a request's shape is readable without opening it. The **Tok/s** column carries each request's source generation speed and sorts by that rate; a request without a qualifying sample shows a dash and sorts after measured rows in both directions. When a request was routed to a different model, the detail dialog names the client's **requested model** beneath the served one. Rows charged at a platform's peak rate carry a `Peak ×N` badge — the badge shows the multiplier applied, so it reads `×2` on the DeepSeek-priced platforms and `×1.6` on OpenRouter's `tencent/hy3` — and the recorded cost uses that multiplier. On a metered platform the recorded cost estimates the charge for that usage; on ClinePass, a flat subscription, there is no per-token charge at all — the figure is the reference-rate estimate the plan's quota is measured against. Peak pricing applies to the models each platform publishes at two rates: the DeepSeek rows OpenCode Go, CommandCode and ClinePass price, on the weekday 01-04 and 06-10 UTC windows all three state, and the three OpenRouter models whose `pricing.overrides` carry a window. Chinese public holidays are excluded for the platforms whose rule says so — OpenCode Go and ClinePass inherit DeepSeek's wording, CommandCode states its own rule without the exemption and keeps billing peak — using a calendar fetched daily from the State Council notices and seeded into the binary, so a holiday is priced off-peak rather than at peak. The search box matches the requested model, the served model, provider, scenario, upstream channel, error text and the masked key label. An **Advanced filters** panel adds a minimum token total (32K to 1M), and a row served by a later candidate carries a **Fallback** badge.

**Usage Analytics** provides KPIs, per-period and per-model detail tables, token trends and platform distribution. The model table carries one **Tok/s** column for weighted source generation speed; sample count and average throughput are in its tooltip. Date ranges are selectable up to 92 days with optional hourly granularity. The model distribution lists the top 5 and marks the heading `top 5 of 19`; the platform distribution lists every platform, because platforms are a short fixed set and hiding one would misstate where traffic went.

The **Price sources** panel lists embedded tables even before any refresh, distinguishes live fetches from build-time snapshots, and shows when each was last refreshed. WorkBuddy is explicitly labelled **Static reference**: its model list prices are for estimates, not actual account charges, and do not refresh automatically.

The **Usage & Billing** tab separates each provider's local request/token/cost ledger from account data. OpenCode Go retains its 5-hour, weekly, and monthly windows. OpenRouter shows each inference key's cap and UTC usage, with BYOK usage separate; account Credits require the independent `openrouter.management_api_key`. CommandCode uses its own key to query official Alpha credits, subscriptions and usage summary, without browser cookies. ClinePass reads its plan windows with its own key and reports them as percentages of each window against reference rates, not as an amount owed. Only masked key hints reach the browser; these account results are cached per provider for 30 seconds.

WorkBuddy reads its gateway's read-only panel API with the configured instance key. It shows pool health, anonymous account credit snapshots, and attempts/tokens/observed credits by model and hour for the latest 24 hourly buckets, including the current hour. This covers the whole gateway, not just this proxy; attempts include retries. Credits without observed samples remain unknown, unlimited accounts are labelled explicitly, and partial endpoint failures remain visible. No OAuth credentials or account identities reach the dashboard. Credit observations are not converted to USD; the local ledger's dollar amounts remain **reference estimates**. Hourly labels retain the gateway's local time, and missing buckets are not filled with zeros.

The optional [WorkBuddy managed updater patch](ops/workbuddy/README.md) adds read-only deployment and check status to the gateway's own authenticated panel. Installed source/patch/binary records are separate from the latest candidate and official Release checks; missing or stale records remain unknown. Installation still belongs to the external updater.

AWS Bedrock has a separate [Cost Explorer billing integration](docs/aws-bedrock-billing.md), disabled by default. It requires an explicit account ID and the service's AWS SDK identity. Only the manual billing button initiates paid queries; ordinary refresh reads the same-account, same-UTC-day snapshot. Reported costs cover the listed services over 30 complete UTC days, with currency and estimate flags, not remaining credit.

Go per-model allowances come from the [Go docs](https://opencode.ai/docs/go). Per-model spend is this instance's local estimate, not an official account bill; it is shown only when one configured Go key has a known monthly window. Multiple keys cannot be attributed to accounts from the local ledger. Go's undocumented endpoint and CommandCode's Alpha endpoints may change. No public account-query contract has been verified for Zen. CommandCode credits are not cash, and its absent monthly grant is never inferred from the remaining amount. See the [capability matrix](docs/platform-integration-review.md#五平台页面与账户能力).

Unknown costs are displayed as `—`; partial subtotals keep a plain dollar value with separate coverage and unknown-record counts. Coverage is calculated independently for the current window, today and retained history. Analytics date buckets and the overview's today boundary use UTC; history date filters and individual timestamps use browser-local time. Settings are grouped by platform; sorting and fallback reordering support keyboard controls, with light/dark and mobile layouts.

ClinePass uses automatic routing by default. Enabling `channel_pin_enabled` requires a guaranteed channel; because Cline has no verified enforcement contract, the original primary route returns HTTP `422 channel_pin_unsupported` before capacity/health filtering or streaming headers, without silently falling back. Legacy target/capability settings remain stored; neither suggestions nor a matching probe prove enforcement. An empty target still defaults to `deepseek`. Suggestions use the embedded metadata-only JSON when `debug_capture` is off; when enabled, the GUI checks existing captures hourly without adding traffic capture. See [channel candidates and privacy](docs/cline-pass.md#渠道候选-json-与已有捕获). Settings errors retain drafts and distinguish rejected saves, unconfirmed network outcomes, and successful saves whose page refresh failed.

Quota-consuming channel diagnostics have a separate `cline_pass.channel_probe_enabled` switch, off by default. Enabling the required-channel policy does not enable diagnostics. Opted-in probes run at startup and every six hours, with at most 12 requests per round; endpoint/credential changes invalidate remembered model scope. Results are scoped samples, never routing guarantees.

Settings shows recent diagnostic samples with model, pipeline, sanitized endpoint, masked key hint and check/expiry times. Refresh only reads existing in-memory results from `/api/cline-pass/channels`; it does not run a paid probe. Changed endpoint/key scopes and late old-scope results cannot appear as current evidence. Samples are not persisted and a match never enables the required-channel policy.

Conflicting `finalProvider` and `resolvedProvider` in the same routing block leave the channel unverified rather than guessing. Equivalent `z-ai`/`zai` names remain compatible; valid late routing metadata can still replace earlier values. Accepted nonexistent channels and unavailable-channel fallbacks are not evidence of enforcement.

```bash
routatic-proxy start
# Or start in the background:
routatic-proxy start -b
```

Open `http://127.0.0.1:3445` in your browser. Use `serve` for proxy-only operation.

### Dashboard Preview

The screenshots below use fixed synthetic demonstration data. They do not contain production requests, account data, or credentials. Regenerate the same dataset with `python3 scripts/make-mock-data.py`.

#### Overview

![Dashboard overview with request trends, token trends and a platform health table](assets/dashboard-overview.png)

#### Request History

![Paginated request history with filters, breakdowns and peak-billing badges](assets/dashboard-history.png)

#### Request Detail

![Request detail dialog naming the client's requested model alongside the served one](assets/dashboard-request-detail.png)

#### Usage Analytics

![Usage analytics with a throughput column, period details and platform distribution](assets/dashboard-analytics.png)

#### Price Sources

![Panel stating whether each platform's price table is live or the build-time snapshot](assets/dashboard-price-sources.png)

<details>
<summary>Usage &amp; billing, performance, fallback, and settings</summary>

![Usage and billing view](assets/dashboard-quota.png)

![Model performance view](assets/dashboard-performance.png)

![Fallback policy editor](assets/dashboard-fallback.png)

![Proxy settings](assets/dashboard-settings.png)

</details>

## Quick Start

```bash
# 1. Install
brew tap routatic/tap && brew install routatic-proxy

# 2. Initialize configuration
routatic-proxy init

# 3. Set your API key
export ROUTATIC_PROXY_API_KEY=sk-opencode-your-key-here

# 4. Start the proxy
routatic-proxy serve

# 5. Configure Claude Code
export ANTHROPIC_BASE_URL=http://127.0.0.1:3456
export ANTHROPIC_AUTH_TOKEN=unused

# 6. Run Claude Code
claude
```

See [INSTALLATION.md](INSTALLATION.md) for Homebrew, Scoop, Docker, and build-from-source options.

Prefer a GUI for switching providers? routatic-proxy works with [CC-Switch](https://github.com/farion1231/cc-switch) — see [Using with CC-Switch](CONFIGURATION.md#using-with-cc-switch).

For CommandCode, use `routatic-proxy init --provider commandcode` with a new config path, or add the independent platform settings to your existing configuration. See [the client setup guide](docs/commandcode.md) before configuring Codex or Claude Code; existing files are not overwritten by `init`.

## CLI Commands

```
routatic-proxy serve              Start the proxy server
routatic-proxy start              Start proxy and dashboard (http://127.0.0.1:3445)
routatic-proxy start -b           Start proxy and dashboard in the background
routatic-proxy serve -b           Start in background (detached from terminal)
routatic-proxy stop               Stop the running proxy server
routatic-proxy status             Check if the proxy is running
routatic-proxy init               Create default configuration file
routatic-proxy validate           Validate configuration file
routatic-proxy models             List all available models
routatic-proxy autostart enable   Enable auto-start on login
routatic-proxy update              Update to the latest release
routatic-proxy --version          Show version
```

## Documentation

| Document | Description |
|----------|-------------|
| [docs/openrouter.md](docs/openrouter.md) | OpenRouter provider setup and configuration |
| [docs/commandcode.md](docs/commandcode.md) | CommandCode independent config, Claude Code/Codex setup, and compatibility boundaries |
| [docs/platform-integration-review.md](docs/platform-integration-review.md) | Correctness fixes, selected upstream commits, and validation scope |
| [CONFIGURATION.md](CONFIGURATION.md) | Config file reference, env vars, model routing, fallback chains |
| [MODELS.md](MODELS.md) | Complete model capabilities, costs, and routing recommendations |
| [INSTALLATION.md](INSTALLATION.md) | Homebrew, Scoop, build from source, Docker |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Development setup, architecture |
| [TROUBLESHOOTING.md](TROUBLESHOOTING.md) | Common issues and debug mode |
| [docs/architecture.md](docs/architecture.md) | System design and request flow |
| [docs/fedora-setup.md](docs/fedora-setup.md) | Fedora 44 setup (systemd, SELinux) |
| [docs/reference-api.md](docs/reference-api.md) | HTTP API reference |
| [docs/howto-add-model.md](docs/howto-add-model.md) | Adding new models (zero code changes) |
| [docs/howto-custom-routing.md](docs/howto-custom-routing.md) | Customizing scenario detection and routing |
| [docs/howto-debug-routing.md](docs/howto-debug-routing.md) | Debugging routing issues |

## Release Channels

This project uses a dual release channel system. See [RELEASE_PROCESS.md](RELEASE_PROCESS.md) for full details.

### Beta Channel (Automatic)
- **Trigger:** Every push to `main` branch
- **Version format:** `v{UPCOMING}-beta.{N}` (e.g., `v0.5.3-beta.1`), where `{N}` is a sequential counter
- **GitHub release:** Marked as prerelease
- **Use case:** Get the latest features and bug fixes immediately; ideal for testing

### Production Channel (Manual)
- **Trigger:** Manual `workflow_dispatch` on `releases` branch
- **Version format:** `vX.Y.Z` (semantic versioning)
- **GitHub release:** Marked as stable
- **Docker tags:** `vX.Y.Z`, `vX.Y`, `vX`, `latest`
- **Use case:** Stable, tested releases for production use

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, architecture overview, and how to submit pull requests.

Handler and server tests prime the real tokenizer from a checksum-pinned, complete [test vocabulary](internal/testutil/tokenfixture/README.md) in an isolated temporary cache. These tests need no tokenizer download and do not modify the production tokenizer or the user's cache.

## Acknowledgements

- The Quota tab's plan-window parsing is ported from [ocusage](https://github.com/muzimu217/ocusage) (MIT), which documented the undocumented OpenCode Go usage endpoint and the response shapes it returns in the wild.

## License

[AGPL-3.0](LICENSE)
