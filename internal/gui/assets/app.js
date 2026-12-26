/* ── i18n ────────────────────────────────────────────────────────── */
const TRANSLATIONS = {
  en: {
    'lang.toggle': '中文',
    'lang.switchLabel': 'Switch language',
    'shell.console': 'Console',
    'shell.workspace': 'Workspace',
    'shell.management': 'Management',
    'shell.navigation': 'Primary navigation',
    'shell.platforms': 'Multiple platforms. One workspace.',
    'shell.skip': 'Skip to content',
    'theme.light': 'Switch to light theme',
    'theme.dark': 'Switch to dark theme',
    'theme.system': 'Follow the system',
    'theme.modeSystem': 'following the system',
    'theme.modeLight': 'pinned light',
    'theme.modeDark': 'pinned dark',
    'theme.described': 'Theme: {mode}. {next}.',
    'overview.description': 'Traffic, recorded cost and service health at a glance.',
    'analytics.description': 'Explore token composition, recorded costs and activity over time.',
    'quota.description': 'Account limits and subscriptions, with the local ledger kept separate.',
    'data.retained': 'Retained',
    'data.localEmpty': 'No retained requests in this view',
    'data.localEmptyHint': 'Check the platform, filters and retention policy. An empty local ledger does not mean no platform usage.',
    'history.advanced': 'Advanced filters',
    'history.columns': 'Columns',
    'history.previous': 'Previous',
    'history.pageLabel': 'Page {page} of {total}',
    'history.next': 'Next',
    'history.noMatches': 'No requests match these filters',
    'history.emptyFiltersHint': 'Adjust the platform or date range, or reset the filters. Only records still kept by this instance can be searched.',
    'perf.description': 'Compare measured latency and known outcomes across models.',
    'perf.p50Hint': 'Typical request latency',
    'perf.p90Hint': '90% of samples finish within this time',
    'perf.p99Hint': 'Tail latency of the slowest requests',
    'perf.emptyHint': 'No measured samples in this view. Imported bills can have usage without latency or outcome details.',
    'perf.modelsCount': 'Models',
    'perf.samples': 'Samples',
    'perf.weightedAvg': 'Weighted avg',
    'fallback.description': 'Set the model order for each routing scenario.',
    'fallback.guideTitle': 'Routing order',
    'fallback.orderHint': 'The primary model comes from the scenario configuration. Drag or use the arrow buttons to arrange the fallback models below it.',
    'fallback.saveTitle': 'Applied immediately',
    'fallback.saveHint': 'Changes on this page are saved as you make them. Platform credentials stay unchanged.',
    'setting.platformsHint': 'Configure each platform independently. Only changed fields are saved; masked credentials stay untouched.',
    'setting.bedrockHint': 'Inference & billing identity',
    'setting.openrouterHint': 'Inference & account credits',
    'setting.commandcodeHint': 'Native Messages & Alpha account',
    'setting.server': 'Server',
    'setting.logging': 'Logging',
    'status.checking': 'Checking…',
    'export.csv': 'Export CSV',
    'export.working': 'Exporting…',
    'export.ok': 'Exported {n} rows',
    'export.empty': 'No history to export',
    'export.fail': 'Export failed',
    'status.stale': 'No response',
    'status.staleFor': 'No response {secs}s',
    'status.running': 'Running',
    'status.stopped': 'Stopped',
    'status.connected': 'Connected',
    'tab.overview': 'Overview',
    'tab.history': 'History',
    'tab.performance': 'Performance',
    'tab.fallback': 'Fallback',
    'tab.analytics': 'Analytics',
    'tab.quota': 'Usage & Billing',
    'tab.settings': 'Settings',
    'tab.fingerprint': 'Fingerprint',
    'fp.title': 'Model fingerprint',
    'fp.description': 'Ask a model for about 300 first-instinct integers and compare the reply against a reference bank. Tells apart which model actually answers, independent of what the id claims.',
    'fp.bank.title': 'Reference bank',
    'fp.bank.refresh': 'Check for updates',
    'fp.bank.missing': 'No reference bank yet. It downloads automatically from the upstream package; use Check for updates to retry now.',
    'fp.bank.loading': 'Loading bank…',
    'fp.bank.rolling': 'Checking upstream…',
    'fp.bank.updated': 'Updated',
    'fp.bank.version': 'v{version} · {models} models',
    'fp.bank.built': 'built {date}',
    'fp.bank.checked': 'last checked {date}',
    'fp.bank.error': 'Bank update failed: {err} (keeping the current files)',
    'fp.model': 'Model',
    'fp.model.none': 'No models available',
    'fp.rounds': 'Rounds',
    'fp.detect': 'Detect',
    'fp.detecting': 'Detecting… {done}/{total} rounds',
    'fp.detectFailed': 'Detection failed: {err}',
    'fp.runStarted': 'Started. Each round sends three prompts; this takes a minute or two.',
    'fp.note': 'Each round sends three prompts that ask the model to write 292–332 integers from 1 to 355 and costs one request per prompt (plus retries for invalid replies). Results are a closed-set ranking within the reference bank; a high confidence means "closest to this bank model", not proof of identity.',
    'fp.empty.title': 'No detection yet',
    'fp.empty.hint': 'Pick a model and press Detect. Three rounds give a calibrated confidence; one or two rounds only rank.',
    'fp.headline.candidate': 'Closest model',
    'fp.headline.confidence': 'Confidence (in bank)',
    'fp.candidates.title': 'Candidates',
    'fp.rounds.title': 'Rounds',
    'fp.chip.consistent': 'Consistent across rounds',
    'fp.chip.inconsistent': 'Rounds disagree',
    'fp.chip.calibrated': 'Calibrated ranking',
    'fp.chip.uncalibrated': 'Uncalibrated (rank only)',
    'fp.chip.used': '{used} valid answers',
    'fp.chip.requests': '{n} prompts sent',
    'fp.chip.family': '{family} family',
    'fp.chip.rounds': '{done}/{total} rounds',
    'fp.conf.none': 'One or two valid answers only rank; confidence needs three valid answers in a round.',
    'fp.conf.closed': 'Closed-set probability within the reference bank.',
    'fp.round': 'Round {n}',
    'fp.round.invalid': '{n}/{total} valid answers',
    'fp.round.notScored': 'not scored',
    'fp.round.partial': 'partial',
    'fp.round.duration': '{s}s',
    'fp.sample.complete': 'complete · {n} values',
    'fp.sample.truncated': 'truncated · {n} values',
    'fp.sample.error': 'failed: {err}',
    'fp.round.noSamples': 'No valid samples in this round',
    'fp.prediction': 'top candidate',
    'fp.score': 'score',
    'quota.title': 'Usage & Billing',
    'quota.openSettings': 'Platform settings',
    'quota.sourceDetails': 'Source details',
    'quota.refresh': 'Refresh',
    'quota.bottleneck': 'Tightest window',
    'quota.remaining': 'Remaining',
    'quota.nextReset': 'Next reset',
    'quota.plan': 'Plan',
    'quota.rolling5h': '5-hour rolling',
    'quota.weekly': 'Weekly',
    'quota.monthly': 'Monthly',
    'quota.used': 'Used',
    'quota.limit': 'Limit',
    'quota.left': 'Left',
    'quota.leftShort': 'left',
    'quota.resetsIn': 'Resets in {d}',
    'quota.resetsAtTime': 'at {time}',
    'quota.resetUnknown': 'Reset time unknown',
    'quota.derived': 'Dollars derived from plan limits',
    'quota.exhausted': 'Exhausted',
    'quota.keyLabel': 'Key',
    'quota.keyCount': '{n} keys',
    'quota.keyCountOne': '1 key',
    'quota.noKey': 'No OpenCode Go API key configured',
    'quota.noKeyHint': 'Add a key under Settings → OpenCode Go to see the plan quota here.',
    'quota.loadFail': 'Could not load quota',
    'quota.updated': 'Updated {time}',
    'quota.cached': 'cached',
    'quota.endpoint': 'Endpoint {url}',
    'quota.unofficial': 'Undocumented upstream endpoint; the response shape may change.',
    'quota.modelLimits': 'Local model costs in this plan window',
    'quota.modelLimitsNote': 'Go records in this instance, including estimates; not an account bill · allowances from Go docs · updated {time}',
    'quota.model': 'Model',
    'quota.modelUsed': 'Local recorded cost',
    'quota.modelAllowance': 'Monthly quota',
    'quota.percent': '%',
    'quota.total': 'Total',
    'quota.poolShare': 'Local costs as a share of the documented allowances; not the official account percentage',
    'quota.indexLagNotice': 'Account gauges come from the upstream quota endpoint. Model costs below come from this instance and may cover fewer requests.',
    'quota.multiKeyUsage': 'Local records do not identify the account used. Per-model account usage is unavailable when multiple keys are configured.',
    'quota.localUsageFail': 'Local model costs could not be loaded.',
    'quota.notRetrieved': '{provider}: quota not retrieved',
    'quota.providerUnavailable': 'This dashboard does not query plan limits for this platform. Its local request records remain available in History and Analytics.',
    'quota.viewLocal': 'View local requests',
    'quota.localTitle': 'Local ledger',
    'quota.localNote': '{provider} · Last {days} days (UTC), as recorded by this instance. Includes estimates; not an account bill or balance.',
    'quota.localLoadFail': 'Could not load the local ledger. Refresh to retry. ',
    'quota.unknownCosts': 'Attempts with unknown cost',
    'quota.status.available': 'Account data retrieved',
    'quota.status.partial': 'Some account data could not be retrieved',
    'quota.status.not_configured': 'Account credentials not configured',
    'quota.status.unavailable': 'Account data unavailable',
    'quota.status.error': 'Account data lookup failed',
    'quota.source.upstream_api': 'Source: upstream quota API',
    'quota.source.official_api': 'Source: official account API',
    'quota.source.official_alpha_api': 'Source: CommandCode Alpha account API',
    'quota.source.none': 'Official account data not retrieved',
    'quota.reason.no_public_account_api': 'No public account quota API is documented for this platform. Use its official console for billing; the local ledger is shown below.',
    'quota.reason.aws_billing_disabled': 'AWS billing queries are disabled. Enable them in Settings with an explicit account ID and a separate AWS SDK identity.',
    'quota.reason.aws_billing_refresh_required': 'Ready for a manual billing query. Platform changes and automatic refresh never call the paid AWS API.',
    'quota.reason.aws_billing_no_data': 'No matching Bedrock billing data was returned for this account and period. This is not a zero balance; check the account, service coverage and AWS data delay.',
    'aws.billingTitle': 'AWS official service costs',
    'aws.billingQuery': 'Query AWS billing (paid)',
    'aws.billingHint': 'Cost Explorer charges per API request, including pagination. Queries use a separate IAM identity and are never automatic. Ordinary refresh reads the cached snapshot only.',
    'aws.billingScope': 'Last 30 complete UTC days · UnblendedCost for the services listed below. Not an account balance or this proxy’s ledger; AWS data can be delayed or revised.',
    'aws.billingTotal': 'Reported service cost',
    'aws.billingAccount': 'Billing account ID',
    'aws.billingPeriod': 'UTC period (end exclusive)',
    'aws.billingServices': 'Included AWS service names',
    'aws.billingEstimated': 'AWS estimate; subject to revision',
    'aws.billingReported': 'Reported by AWS',
    'aws.billingEnable': 'Enable manual AWS billing queries (paid)',
    'aws.billingProfile': 'AWS SDK profile (optional)',
    'aws.billingConfigHint': 'Account ID is required when enabled. The service uses standard AWS SDK credentials or the selected profile, never a Bedrock inference key. IAM must allow ce:GetDimensionValues and ce:GetCostAndUsage.',
    'quota.noProviderKey': 'No {provider} inference API key configured',
    'quota.noProviderKeyHint': 'Add a provider key in Settings to query its key usage.',
    'quota.yes': 'Yes',
    'quota.no': 'No',
    'openrouter.managementKey': 'Management API key (optional)',
    'openrouter.managementHint': 'Optional management key used only to query account balance, never for inference.',
    'openrouter.keyScope': 'Key limits are spending caps, not account balances. Key usage and BYOK usage are shown separately; key balances are never added together.',
    'openrouter.accountCredits': 'Account credits',
    'openrouter.totalCredits': 'Total credits',
    'openrouter.totalUsage': 'Account credit usage',
    'openrouter.balance': 'Account balance',
    'openrouter.noManagementKey': 'Account balance not queried. Add an optional OpenRouter management API key in Settings; inference keys are not used for this lookup.',
    'openrouter.creditsFail': 'Account balance could not be retrieved',
    'openrouter.limit': 'Key spending cap',
    'openrouter.limitRemaining': 'Key cap remaining',
    'openrouter.runway': 'Key cap lasts',
    'openrouter.runwayBasis': 'at this month’s spend',
    'runway.days': '~{n} days',
    'runway.lessThanDay': 'less than a day',
    'runway.over999': '999+ days',
    'runway.depleted': 'exhausted',
    'openrouter.limitReset': 'Key cap reset interval',
    'openrouter.noLimit': 'This key has no spending cap',
    'openrouter.usage': 'OpenRouter usage',
    'openrouter.byokUsage': 'BYOK usage',
    'openrouter.includeByok': 'BYOK counts toward the key cap',
    'openrouter.freeTier': 'Free-tier key',
    'openrouter.expires': 'Key expiry',
    'cmd.gotoQuota': 'Go to Usage & Billing',
    'overview.title': 'Dashboard',
    'analytics.title': 'Usage Analytics',
    'analytics.refresh': 'Refresh',
    'analytics.autoRefresh': 'auto-refresh {n}s',
    'analytics.autoRefreshOff': 'Auto-refresh: Off',
    'analytics.autoRefresh5s': 'Auto-refresh: 5s',
    'analytics.autoRefresh30s': 'Auto-refresh: 30s',
    'analytics.autoRefresh60s': 'Auto-refresh: 60s',
    'analytics.totalRequests': 'Upstream attempts',
    'analytics.requestsUnit': 'attempts',
    'analytics.totalTokens': 'Total Tokens',
    'analytics.inout': 'in / out',
    'analytics.cost': 'Cost',
    'analytics.currencyUSD': 'USD',
    'analytics.unknownCosts': '{n} attempts with unknown cost; totals include known costs only',
    'analytics.otherSeries': 'Other',
    'analytics.seriesTotal': 'Total',
    'analytics.utc': 'Analytics dates and time buckets use UTC',
    'label.apiKeys': 'API keys (comma-separated)',
    'label.apiKeysHint': 'Both fields are one key pool: the single key above is used on its own when this list is empty, and leads the list when it is not. A key written in both appears once. Replace the entire list to edit masked keys.',
    'label.apiKeysPoolHint': 'Keys are tried in this order: the first resting-free key wins, and in-flight load spreads a burst to later keys while an unhealthy key rests.',
    'keys.add': 'Add key',
    'keys.remove': 'Remove',
    'keys.none': 'No keys in this pool.',
    'keys.storedRow': 'Stored key — remove it to stop using it',
    'keys.envRow': 'Provided by an environment variable; not stored in the config file',
    'keys.envBadge': 'env',
    'keys.newRow': 'Paste a new key',
    'keys.primary': 'Primary',
    'keys.moveUp': 'Move up',
    'keys.moveDown': 'Move down',
    'keys.removeTitle': 'Remove key',
    'keys.removeConfirm': 'Remove this key from the pool?',
    'keys.removePending': 'The key is not deleted until you save the settings.',
    'commandcode.keyHint': 'Uses its own API key; global keys are never sent to CommandCode.',
    'commandcode.quotaHint': 'Queries the official Alpha account endpoints with this platform’s API key. No browser session is required. Alpha response fields may change.',
    'commandcode.accountScope': 'Official Alpha account data · USD-denominated usage credits, not cash or this instance’s ledger. Each key is shown separately; balances are not added together.',
    'commandcode.credits': 'Usage credits remaining',
    'commandcode.freeCredits': 'Free credits',
    'commandcode.monthlyCredits': 'Monthly credits remaining',
    'commandcode.purchasedCredits': 'Purchased credits',
    'commandcode.monthlyLimitUnknown': 'The Alpha API does not report the monthly grant. No monthly utilization percentage is inferred.',
    'commandcode.windowLimits': 'Rolling usage limits',
    'commandcode.noWindowLimits': 'No rolling limits reported for this account',
    'commandcode.noSubscription': 'No subscription returned by the account API',
    'commandcode.billingPeriod': 'Official billing period (UTC)',
    'commandcode.cancelAtEnd': 'Cancels at period end',
    'commandcode.usageSummary': 'Official usage summary',
    'commandcode.usageCredits': 'Usage credits consumed',
    'commandcode.officialCost': 'Official cost',
    'commandcode.ledger': 'Recorded by this instance',
    'commandcode.requests': 'Requests',
    'commandcode.ledgerRequests': 'Upstream attempts recorded here',
    'commandcode.ledgerCost': 'Cost recorded here',
    'commandcode.ledgerGap': 'Not seen by this proxy',
    'commandcode.ledgerHint': 'The official figures cover every request on the account, including other clients and modes. This instance only records what passed through it, so a gap is traffic that did not.',
    'commandcode.usagePeriod': 'Usage scope',
    'commandcode.billingPeriodScope': 'Current billing period',
    'commandcode.usage': 'Official usage',
    'commandcode.billing': 'Official billing',
    'commandcode.keys': 'Manage API keys',
    'commandcode.docs': 'Provider API docs',
    'clinepass.windows': 'Plan usage',
    'clinepass.window.five_hour': '5-hour window',
    'clinepass.window.weekly': 'Weekly',
    'clinepass.window.monthly': 'Monthly',
    'clinepass.percentNote': 'ClinePass is a flat monthly subscription billed against reference rates, so the platform reports how much of each window is used rather than an amount owed. These percentages are the platform’s own figures.',
    'clinepass.remaining': '{left} left of {limit}',
    'commandcode.zdr': 'Zero Data Retention (ZDR)',
    'label.chatURL': 'Chat Completions URL',
    'label.messagesURL': 'Anthropic Messages URL',
    'label.requestTimeout': 'Request timeout (ms)',
    'label.streamIdleTimeout': 'Stream idle timeout (ms)',
    'label.streamingTimeout': 'Streaming attempt timeout (ms)',
    'label.timeoutHint': '0 uses the provider default. Idle timeout limits gaps between streamed data; attempt timeout limits the entire streaming request.',
    'history.localScope': 'Statistics use records kept by this instance, including synced bills and local estimates. Direct-to-platform traffic may not be recorded here.',
    'history.costSource': 'Cost source',
    'history.allCostSources': 'All cost sources',
    'history.costEstimated': 'Local estimate',
    'history.costProvider': 'Synced platform bill',
    'history.loadFail': 'History could not be refreshed; displayed data may be outdated. ',
    'analytics.p95Latency': 'p95 Latency',
    'analytics.latencyUnit': 'attempt-weighted',
    'analytics.cacheHitShort': 'Cache hit',
    'analytics.cacheHitTitle': 'Cache read as a share of all prompt tokens (input + cache read + cache write)',
    'analytics.byModel': 'Model distribution',
    'analytics.byProvider': 'Platform distribution',
    'analytics.noData': 'No data',
    'analytics.noTrend': 'No trend data',
    'data.loading': 'Loading selected data…',
    'data.loadFail': 'Could not load the selected data. Refresh to retry. ',
    'data.invalid': 'Invalid data response',
    'data.timeout': 'The server took too long to answer. Retrying automatically.',
    'analytics.singleDay': '(single-day data)',
    'analytics.dailyTrend': 'Daily Token Trend',
    'analytics.requestTrend': 'Upstream attempt trend',
    'analytics.tokenTrend': 'Token trend',
    'analytics.lastMinuteRate': 'Last-minute throughput',
    'analytics.granularity': 'Granularity',
    'analytics.hour': 'Hour',
    'analytics.day': 'Day',
    'analytics.hours': 'Hours',
    'analytics.days': 'Days',
    'analytics.partialHour': 'latest {time} is in progress',
    'analytics.freshInput': 'Fresh input',
    'analytics.generatedOutput': 'Generated output',
    'analytics.reusedInput': 'Reused input',
    'analytics.newCacheInput': 'New cached input',
    'analytics.periodDetails': 'Period details',
    'analytics.period': 'Period',
    'analytics.knownErrors': 'Known errors',
    'analytics.modelDetails': 'Model details',
    'analytics.knownRecords': '{n} attempts with known outcomes',
    'analytics.retainedRange': 'Query range {from} - {to} (UTC) · limited to retained records',
    'analytics.last7d': 'Last 7 days',
    'analytics.last30d': 'Last 30 days',
    'analytics.last90d': 'Last 90 days',
    'analytics.inputTokens': 'Input tokens',
    'analytics.outputTokens': 'Output tokens',
    'analytics.cacheTokens': 'Cache tokens',
    'analytics.reasoningTokens': 'Reasoning Tokens',
    'analytics.reasoningNote': 'included in output',
    'analytics.requests': 'Upstream attempts',
    'analytics.avgLatency': 'Average latency',
    'analytics.priceTables': 'Price sources',
    'analytics.priceTablesNote': 'Estimates use the rate tables below. Snapshots may be out of date. WorkBuddy uses static model reference prices, not actual account charges.',
    'analytics.priceTablesMeta': '{live} of {total} live',
    'analytics.priceRules': 'Rules',
    'analytics.priceSourceCol': 'Source',
    'analytics.priceLive': 'Live',
    'analytics.priceSeed': 'Snapshot',
    'analytics.priceSeedHint': 'Priced from the rates embedded at build time; the published table has not been fetched on this run yet.',
    'analytics.priceReference': 'Static reference',
    'analytics.priceReferenceHint': 'Model list prices for estimation only; not WorkBuddy account charges. No automatic price refresh.',
    'analytics.priceUpdated': 'Updated',

    'analytics.throughput': 'Average throughput',
    'analytics.throughputHint': 'Output tokens divided by the whole request duration, so it includes the wait for the first token. Blank when no successful request was measured.',
    'analytics.generationThroughput': 'Generation Tok/s',
    'analytics.generationThroughputHint': 'Final source-stream output tokens / time from its first text, thinking or tool output to successful terminal. Excludes initial wait and HTTP cleanup. Under 100 ms or without a complete sample: —. Never falls back to average throughput.',
    'analytics.generationSamples': '{n} valid streaming samples',
    'analytics.timingNote': 'Generation speed uses the same source-stream samples: total output tokens / total generation time. Missing samples and intervals under 100 ms show —. Average throughput is in the tooltip; buffering and hidden reasoning can affect the observed speed.',
    'analytics.showingTop': 'top {n} of {total}',
    'analytics.platformHealth': 'Platform health',
    'analytics.dailySpend': 'Daily cost',
    'analytics.dailySpendSingle': 'One day in this range: {date} cost {amount}.',
    'analytics.dailySpendNote': '{n} day(s) in this range have no recorded cost; those columns are drawn empty rather than as zero.',
    'analytics.dailySpendComplete': 'Every day in this range has a recorded cost.',
    'analytics.dailySpendToday': 'today, still accumulating',
    'analytics.platformHealthNote': 'Each model execution is counted separately: one failed attempt followed by a successful fallback is 2 attempts with 50% success. Success rate uses known outcomes. Breaker state is live.',
    'health.breakerClosed': 'Circuit closed',
    'health.breakerHalf': 'Circuit half-open',
    'health.breakerOpen': 'Circuit open',
    'health.breakerUnknown': 'Circuit state unknown',
    'health.noKnownOutcome': 'no known outcome',
    'health.fallbackShare': '{v}% fallback',
    'analytics.successRate': 'Success rate',
    'analytics.fallbackRate': 'Fallback rate',
    'history.filteredRequests': 'Filtered attempts',
    'history.successRate': 'Attempt success rate',
    'history.filteredTokens': 'Tokens',
    'history.filteredCost': 'Recorded cost',
    'history.modelDistribution': 'Models',
    'history.providerDistribution': 'Platforms',
    'history.scenarioDistribution': 'Scenarios',
    'history.distribution': 'Distribution details',
    'history.perPage': 'Rows per page',
    'history.streaming': 'Streaming',
    'history.nonStreaming': 'Non-streaming',
    'history.peakWindow': 'Billed at this platform\'s peak rate for the hour of the request; the badge shows the multiplier',
    'history.upstreamChannelHint': 'The upstream channel the gateway actually served this request on, as the gateway reported it. It is chosen by the gateway, not by us.',
    'history.upstreamModelHint': 'Source response model; falls back to the recorded upstream or routing model when unavailable. A virtual model prefix is not an upstream channel.',
    'history.requestedModelHint': 'The model id this request asked for. It is what routing and billing key on, so it stays visible when the gateway ran something else.',
    'filter.dateRange': 'Date range',
    'filter.today': 'Today',
    'filter.throughToday': 'Always end today',
    'filter.localDates': "Dates use your browser's local time zone.",
    'filter.analyticsLimit': 'UTC dates · up to 92 days, including today.',
    'filter.invalidDates': 'Enter valid dates (YYYY-MM-DD), with the start on or before the end.',
    'filter.rangeTooLong': 'The range exceeds 92 days. Choose a later start date.',
    'filter.clear': 'Clear',
    'filter.apply': 'Apply',
    'action.cancel': 'Cancel',
    'detail.title': 'Request details',
    'detail.subtitle': 'Routing, billing, and token details',
    'detail.close': 'Close request details',
    'detail.requestId': 'Request ID',
    'detail.recordId': 'Record ID',
    'detail.time': 'Time',
    'detail.model': 'Model',
    'detail.requestedModel': 'Requested',
    'detail.reroutedHint': 'The client asked for this model; routing served the one shown above.',
    'detail.provider': 'Provider',
    'detail.upstreamChannel': 'Upstream channel',
    'detail.upstreamModel': 'Upstream model',
    'detail.canonicalModel': 'Canonical model',
    'detail.responseModel': 'Response model',
    'detail.routingModel': 'Routing / billing model',
    'detail.effort': 'Reasoning effort',
    'detail.firstByte': 'Time to first byte',
    'detail.generationFirstOutput': 'Wait for source output',
    'detail.generationDuration': 'Source generation time',
    'detail.generationOutput': 'Source output tokens',
    'detail.streamTimingNote': 'Measured on the upstream source stream, before conversion or provider pre-reading. Wait starts at request execution, including retries; generation ends at the source successful terminal, not HTTP cleanup. Intervals under 100 ms and missing samples show —. Not pure model decoding speed; reasoning tokens are already included in output.',
    'detail.scenario': 'Scenario',
    'detail.requestType': 'Request type',
    'detail.streaming': 'Streaming',
    'detail.nonStreaming': 'Non-streaming',
    'detail.attempt': 'Execution number',
    'detail.attemptHint': 'Execution order within this downstream request. Health and circuit skips do not count; key selection failures do. This is not the HTTP send count.',
    'history.fallbackBadge': 'Fallback',
    'history.fallbackBadgeHint': 'Served after the first candidate ({a}). Health or circuit skips do not count as an attempt.',
    'detail.filterModel': 'Filter History to this model',
    'detail.copy': 'Copy',
    'detail.copied': 'Copied',
    'detail.copyFailed': 'Copy failed',
    'detail.candidatePosition': 'Candidate position',
    'detail.candidatePositionHint': 'Position after routing and capacity filtering, before health or circuit skips. Missing for older records.',
    'detail.inputTokens': 'Input (raw)',
    'detail.promptTokens': 'Prompt (raw + cache)',
    'detail.cacheRead': 'Cache read',
    'detail.cacheCreation': 'Cache write',
    'detail.outputTokens': 'Output',
    'detail.duration': 'Duration',
    'timing.gradedByRate': 'Duration graded by whole-request average throughput ({tps} tok/s), including the initial wait; independent of generation speed',
    'timing.gradedByTime': 'Graded by elapsed time; too few output tokens for a rate to be meaningful',
    'detail.billingWindow': 'Billing window',
    'detail.peak': 'Peak',
    'detail.offPeak': 'Off-peak',
    'setting.activeSite': 'Active platform',
    'setting.activeSiteUnrestricted': 'Not restricted',
    'setting.activeSiteHint': 'Routes every request through the selected platform.',
    'setting.trustForwardedFor': 'Trust X-Forwarded-For',
    'setting.trustForwardedForHint': 'Only enable behind a reverse proxy that overwrites X-Forwarded-For; otherwise clients can choose their own rate-limit bucket.',
    'setting.rateLimit': 'Rate limit (requests/minute; a negative value disables)',
    'setting.activeSiteUnavailable': 'Add an API key in Settings first.',
    'setting.activeSiteNotShown': 'Active platform "{site}" is not offered here, so these views show all platforms.',
    'detail.status': 'Status',
    'detail.success': 'Success',
    'detail.failed': 'Failed',
    'detail.unknown': 'Unknown',
    'detail.unavailable': 'Not available',
    'detail.error': 'Error',
    'search.short': 'Search',
    'overview.vsPrevious': 'vs previous',
    'overview.recent': 'Recent requests',
    'overview.viewAll': 'View all',
    'overview.recentEmpty': 'No requests yet',
    'overview.drillHint': 'View matching requests in History',
    'overview.recentNow': 'just now',
    'overview.pointsUnit': 'pt',
    'glance.pulse': 'Live activity',
    'glance.pulseLabel': 'Requests per minute, last 30 minutes',
    'glance.ago30': '30 min ago',
    'glance.now': 'now',
    'glance.pulseNow': 'Last minute',
    'glance.pulseSum': 'In 30 min',
    'glance.pulsePeak': 'peak {n}/min',
    'glance.pulseEmpty': 'No requests in the last 30 minutes',
    'glance.pulseTime': '{t} · {n} req',
    'glance.elapsed': 'elapsed {v}',
    'cmd.paletteLabel': 'Command palette',
    'cmd.placeholder': 'Type a command or search...',
    'cmd.searchLabel': 'Command search',
    'cmd.startProxy': 'Start Proxy',
    'cmd.stopProxy': 'Stop Proxy',
    'cmd.gotoOverview': 'Go to Overview',
    'cmd.gotoHistory': 'Go to History',
    'cmd.gotoPerformance': 'Go to Performance',
    'cmd.gotoFallback': 'Go to Fallback',
    'cmd.gotoAnalytics': 'Go to Analytics',
    'cmd.gotoFingerprint': 'Go to Fingerprint',
    'cmd.shortcuts': 'Keyboard Shortcuts',
    'cmd.toggleTheme': 'Switch Color Theme',
    'cmd.toggleLang': 'Switch Language',
    'cmd.dataLabel': 'Matching data',
    'cmd.dataModels': 'Models',
    'cmd.dataRequests': 'Recent requests',
    'shortcuts.title': 'Keyboard shortcuts',
    'shortcuts.subtitle': 'Navigate and act without leaving the keyboard',
    'shortcuts.palette': 'Command palette',
    'shortcuts.search': 'Focus history search',
    'shortcuts.tabs': 'Switch tabs (Overview → Fingerprint)',
    'shortcuts.help': 'Show this sheet',
    'shortcuts.escape': 'Close the open dialog or palette',
    'shortcuts.row': 'Open the focused history row',
    'cmd.gotoSettings': 'Go to Settings',
    'cmd.refreshData': 'Refresh Data',
    'metric.total': 'Upstream attempts',
    'metric.avgPerRequest': 'avg {v}/attempt',
    'metric.perMinute': '{v} attempts/min',
    'metric.success': 'Success',
    'metric.failed': 'Failed',
    'metric.streamed': 'Streamed',
    'section.modelDist': 'Model Distribution',
    'empty.noData': 'No data yet',
    'filter.allModels': 'All Models',
    'filter.allProviders': 'All platforms',
    'filter.channel': 'Upstream channel',
    'filter.allChannels': 'All channels',
    'filter.model': 'Model',
    'filter.provider': 'Provider',
    'filter.timeRange': 'Time range',
    'filter.dashboardRange': 'Dashboard range',
    'filter.status': 'Filter by status',
    'clinepass.accountScope': 'Official plan usage. ClinePass is a flat monthly subscription measured against reference rates, so these are percentages of each window, not an amount owed. Each key is shown separately.',
    'setting.clinePassHint': 'Chat Completions only · plan usage',
    'clinepass.keyHint': 'Uses its own Cline API key; global keys are never sent to Cline.',
    'workbuddy.keyHint': 'Uses the API key of a local workbuddy2api-panel instance; global keys are never sent to it.',
    'workbuddy.gatewayHint': 'The gateway holds the WorkBuddy sign-in and refreshes it; this proxy only needs a static key for it.',
    'quota.source.gateway_api': 'WorkBuddy gateway observations',
    'workbuddy.accountScope': 'Gateway-wide observations, including traffic outside this proxy. Keys may describe the same pool; do not add them together. Credits are not USD or a vendor bill.',
    'workbuddy.pool': 'Account pool',
    'workbuddy.total': 'Accounts',
    'workbuddy.healthy': 'Healthy',
    'workbuddy.cooling': 'Cooling',
    'workbuddy.disabled': 'Disabled',
    'workbuddy.paused': 'Paused',
    'workbuddy.full': 'At concurrency limit',
    'workbuddy.reserve': 'Credit reserve',
    'workbuddy.ready': 'No pool restriction',
    'workbuddy.account': 'Account {n}',
    'workbuddy.realm': 'Realm',
    'workbuddy.balance': 'Remaining credits',
    'workbuddy.ceiling': 'Credit ceiling',
    'workbuddy.balanceBar': 'Remaining',
    'workbuddy.overviewMetrics': 'Pool status',
    'workbuddy.usageMetrics': 'Usage summary',
    'workbuddy.unlimited': 'Unlimited',
    'workbuddy.snapshotNote': 'Gateway balance snapshot, not a live balance query. Last background refresh: {time} · interval: {seconds}s. Missing or zero ceiling means unknown, not unlimited.',
    'workbuddy.noAccounts': 'No accounts in this gateway pool. Manage accounts in the upstream panel.',
    'workbuddy.usage': 'Gateway usage · {hours} hourly buckets',
    'workbuddy.usageNote': 'Includes the current incomplete hour. Counts are upstream attempts, including retries and failures. Tokens keep the gateway convention; cache is already part of prompt tokens.',
    'workbuddy.attempts': 'Attempts',
    'workbuddy.errors': 'Failed attempts',
    'workbuddy.credits': 'Observed credits',
    'workbuddy.localCost': 'Reference estimate (USD)',
    'workbuddy.creditSamples': 'Credit samples',
    'workbuddy.creditNote': 'Credits sum only observed usage.credit samples. No samples means unknown; an observed zero remains zero. This subtotal is not a complete account bill.',
    'workbuddy.prompt': 'Prompt (incl. cache)',
    'workbuddy.output': 'Output',
    'workbuddy.cache': 'Cache hit / miss',
    'workbuddy.latency': 'Observed avg. latency (ms)',
    'workbuddy.tps': 'Upstream gateway avg. tok/s',
    'workbuddy.trend': 'Tokens by recorded hour',
    'workbuddy.hourDetails': 'Hourly values · gateway local time',
    'workbuddy.trendNote': 'Only returned buckets are shown; gaps are not filled with zeros. Hour labels use the gateway time zone.',
    'workbuddy.noUsage': 'No recorded attempts in this window. This does not mean the account has no balance or usage elsewhere.',
    'setting.workBuddyHint': 'Local gateway · Chat Completions only',
    'clinepass.noAnthropic': 'The Cline API publishes no Messages endpoint, so this platform always uses Chat Completions.',
    'clinepass.quotaHint': 'Reads the plan usage windows with this platform API key. No browser session is required. The endpoint is undocumented, so its fields may change.',
    'clinepass.subscription': 'Subscription dashboard',
    'clinepass.docs': 'ClinePass docs',
    'clinepass.channelPin': 'Require the specified upstream channel',
    'clinepass.diagnostics': 'Recent diagnostics (read-only)',
    'clinepass.diagnosticsRefresh': 'Refresh results (no quota used)',
    'clinepass.diagnosticsLoading': 'Loading diagnostic results…',
    'clinepass.diagnosticsUnavailable': 'Diagnostic state is unavailable from this instance.',
    'clinepass.diagnosticsOff': 'Diagnostics are off; refreshing does not run probes.',
    'clinepass.diagnosticsWaiting': 'No diagnostic sample for the current endpoint and key pool.',
    'clinepass.diagnosticsFailed': 'Unable to load diagnostic results.',
    'clinepass.diagnosticsMatched': 'Sample matched; enforcement unverified',
    'clinepass.diagnosticsIgnored': 'Routing condition ignored',
    'clinepass.diagnosticsUnsupported': 'Upstream rejected routing conditions',
    'clinepass.diagnosticsUnknown': 'Inconclusive',
    'clinepass.diagnosticsExpired': 'Expired; historical sample only',
    'clinepass.diagnosticsChecked': 'Checked: {time}',
    'clinepass.diagnosticsExpires': 'Expires: {time}',
    'clinepass.diagnosticsRoute': 'Baseline: {baseline} · Target: {target} · Actual: {actual}',
    'clinepass.diagnosticsCanonical': 'Canonical model: {model}',
    'clinepass.diagnosticReason.timeout': 'Probe timed out',
    'clinepass.diagnosticReason.cancelled': 'Probe cancelled',
    'clinepass.diagnosticReason.transport_error': 'Transport failed',
    'clinepass.diagnosticReason.account_refused': 'Credential, plan or quota refused',
    'clinepass.diagnosticReason.upstream_refused': 'Upstream request failed',
    'clinepass.diagnosticReason.stream_failed': 'Stream failed or was incomplete',
    'clinepass.diagnosticReason.response_too_large': 'Probe response exceeded 64 KiB',
    'clinepass.diagnosticReason.invalid_metadata': 'Routing metadata was invalid',
    'clinepass.diagnosticReason.missing_channel': 'Serving channel was not reported',
    'clinepass.diagnosticReason.no_alternative': 'No alternative channel was reported',
    'clinepass.diagnosticReason.unknown': 'Cause was not reported',
    'clinepass.channelTarget': 'Required channel (not an observation)',
    'clinepass.channelHint': 'Off: automatic routing. On: requires a guaranteed channel for all ClinePass models. Cline currently has no verified enforcement contract, so requests fail locally with 422 channel_pin_unsupported; no silent downgrade. History shows observed routing, not this target.',
    'clinepass.channelProbe': 'Allow quota-consuming channel diagnostics',
    'clinepass.channelProbeHint': 'Off by default, independent of the required-channel setting. When enabled, probes run at startup and every 6 hours, up to 12 calls per round. Samples are scoped to endpoint, credential, model and pipeline; a match is not an enforcement guarantee.',
    'clinepass.channelInput': 'Type to filter or use the arrow to browse channels. Custom values are allowed; empty uses deepseek. Suggestions do not guarantee support for every model.',
    'clinepass.channelChoose': 'Show channels',
    'clinepass.channelEmpty': 'No matching channels. You can use your typed value.',
    'clinepass.channelBuiltin': 'Using the built-in template (debug_capture is off).',
    'clinepass.channelWaiting': 'Using the template while waiting for the first capture check.',
    'clinepass.channelChecked': 'Existing captures are checked hourly. Last checked: {time}.',
    'clinepass.channelFailed': 'Could not update suggestions. Keeping existing values; you can still type a channel.',

    'filter.scenario': 'Scenario',
    'filter.startDate': 'Start date',
    'filter.endDate': 'End date',
    'filter.allStatuses': 'All statuses',
    'filter.success': 'Success only',
    'filter.failed': 'Failed only',
    'filter.allStreams': 'All request types',
    'filter.streaming': 'Streaming only',
    'filter.nonStreaming': 'Non-streaming only',
    'filter.minTokens': 'Min tokens',
    'filter.anyTokens': 'Any size',
    'filter.reset': 'Reset',
    'history.filterBand': 'History filters',
    'history.summaryBand': 'Filtered history summary',
    'history.title': 'Request History',
    'history.searchPlaceholder': 'Search ID, model, provider, scenario, key, or error…',
    'analytics.viewRequests': 'View requests',
    'th.time': 'Time',
    'th.model': 'Model',
    'th.modelPlatform': 'Model / Platform',
    'th.tokens': 'Tokens',
    'th.scenario': 'Scenario',
    'th.inputTokens': 'Input Tokens',
    'th.promptTokens': 'Prompt Tokens',
    'th.outputTokens': 'Output Tokens',
    'th.cost': 'Cost',
    'th.effort': 'Effort',
    'th.effortHint': 'The reasoning level the client asked for. It records intent, not effect: an upstream that ignores the field answers the same way at every level.',
    'th.keyHint': 'Key',
    'th.keyHintTooltip': 'Which credential in the pool carried this request, masked to its last four characters. Two keys sharing those four characters show the same label.',
    'detail.keyHint': 'API key',
    'th.firstByte': 'TTFT',
    'th.firstByteHint': 'Time from the request starting to the upstream sending its first byte. What the upstream controls, as opposed to the model thinking time included in Duration.',
    'th.duration': 'Duration',
    'th.tokensPerSecond': 'Tok/s',
    'unit.tokensPerSecond': 'tok/s',
    'th.status': 'Status',
    'empty.noHistory': 'No history yet',
    'setting.proxy': 'Proxy Service',
    'setting.proxyDesc': 'Start or stop the proxy HTTP service',
    'setting.autostart': 'Start on Boot',
    'setting.autostartDesc': 'Auto-start routatic-proxy at login (launchd)',
    'setting.notify': 'Desktop Notifications',
    'setting.notifyDesc': 'Notify on failures or model switches',
    'setting.language': 'Language',
    'setting.languageDesc': 'Switch interface language',
    'setting.catalog': 'Catalog',
    'setting.catalogNotSynced': 'Catalog not synced',
    'setting.catalogAge': 'Last synced: {age}',
    'catalog.title': 'Available models',
    'catalog.count': '{n} models',
    'catalog.ofTotal': 'of {n} total',
    'catalog.scoped': 'active site: {site}',
    'catalog.syncing': 'Syncing…',
    'catalog.ctx': 'ctx',
    'catalog.out': 'out',
    'catalog.tools': 'tools',
    'catalog.filterPlatform': 'Filter by platform',
    'catalog.searchPlaceholder': 'Filter models...',
    'catalog.empty': 'No models match this filter',
    'catalog.vision': 'vision',
    'catalog.reasoning': 'reasoning',
    'catalog.loadFailed': 'Could not load the model list',
    'a11y.closeModal': 'Close dialog',
    'a11y.searchHistory': 'Search history',
    'a11y.filterModels': 'Filter models',
    'a11y.testPrompt': 'Test prompt',
    'a11y.searchModels': 'Search models',
    'a11y.searchModelsPlaceholder': 'Search models or platforms…',
    'a11y.availableModels': 'Available models',
    'a11y.fallbackChain': 'Fallback chain models',
    'a11y.quotaSummary': 'OpenCode Go quota summary',
    'a11y.visibleColumns': 'Visible columns',
    'section.proxyConfig': 'Proxy Configuration',
    'setting.platformJump': 'Jump to platform',
    'setting.runtime': 'Runtime & tools',
    'setting.changeCount': '{n} unsaved fields',
    'setting.noChanges': 'All changes saved',
    'setting.invalidChanges': 'Some fields need attention before saving',
    'placeholder.envOrEmpty': 'Use env var or leave empty',
    'placeholder.notSet': 'Not configured',
    'label.globalKey': 'Global API Key (optional)',
    'label.host': 'Listen Address (Host)',
    'label.port': 'Listen Port (Port)',
    'label.hotReload': 'Hot Reload',
    'label.logLevel': 'Log Level',
    'btn.save': 'Save & Apply Config',
    'btn.refreshCatalog': 'Refresh catalog',
    'btn.viewCatalog': 'View models',
    'status.saving': 'Saving…',
    'status.saveOk': 'Config saved successfully!',
    'status.saveFail': 'Save failed: ',
    'status.networkError': 'Network error, save failed',
    'status.count': ' entries',
    'status.countOne': ' entry',
    'status.filtered': ' (filtered)',
    'badge.success': 'Success',
    'badge.fail': 'Fail',
    'port.info': 'Listening port: —',
    'save.unloaded': 'Config not loaded, cannot save',
    'save.rejected': 'Not saved. Check the settings and try again.',
    'save.unknown': 'Save result is unconfirmed. Reload the configuration to check before trying again.',
    'save.refreshFailed': 'Saved, but the page could not refresh. Reload the page to check.',
    'save.permission': 'You cannot save from this page. Check your login and access permissions.',
    'save.loadFailed': 'Could not load the configuration. Check the connection and reload.',
    'save.integer': 'Enter a whole number greater than or equal to zero.',
    'save.invalidJSON': 'Invalid JSON. Check commas, quotes and brackets.',
    'save.restart': 'Saved. Restart the service to apply the new listen address or port.',
    'fallback.scenario': 'Scenario',
    'fallback.default': 'Default',
    'fallback.streaming': 'Streaming',
    'fallback.longContext': 'Long Context',
    'fallback.chainOrder': 'Fallback Chain Order',
    'fallback.addModel': '+ Add Model',
    'fallback.empty': 'No models configured',
    'fallback.crossPlatform': 'Allow fallbacks on other platforms',
    'fallback.crossPlatformHint': 'Off by default. Entries on another platform are skipped and counted in the log, so you can see how often it would fire before spending another account\'s quota.',
    'fallback.addHint': '{m} models from {n} platforms, grouped by platform.',
    'fallback.listingUnavailable': 'Could not read the reachable-model list, so only models already in the config are offered. Reload to retry.',
    'fallback.noOptions': 'No models available',
    'fallback.noMatches': 'No model matches that search',
    'fallback.currentSite': 'current',
    'fallback.priceHint': 'Input / output per million tokens. Green is near the cheapest visible model, amber is far above it.',
    'fallback.priceUnknown': 'No published rate for this model on this platform.',
    'fallback.platformFilter': 'Platform',
    'fallback.unreachable': 'Inactive',
    'fallback.unreachableHint': 'This platform is outside the active site, so this entry is skipped and never serves a request.',
    'fallback.noReachableModels': 'No platform currently has a usable credential, so there is nothing to fall back to.',
    'fallback.saved': 'Fallback chain saved successfully!',
    'fallback.noChanges': 'No changes to save',
    'fallback.moveUp': 'Move {model} up',
    'fallback.moveDown': 'Move {model} down',
    'fallback.remove': 'Remove {model}',
    'perf.lastHour': 'Last Hour',
    'perf.last24h': 'Last 24 Hours',
    'perf.last7d': 'Last 7 Days',
    'perf.last30d': 'Last 30 Days',
    'perf.last90d': 'Last 90 Days',
    'perf.allTime': 'All Time',
    'perf.th.model': 'Model',
    'perf.th.count': 'Samples',
    'perf.sampleHint': 'Samples count upstream attempts with measured latency. Success % uses known attempt outcomes, not final downstream results. P50 / P90 / P99 show latency percentiles; small samples can be misleading.',
    'perf.knownSamples': '{n} requests with known outcomes',
    'perf.th.successRate': 'Attempt success %',
    'perf.th.avg': 'Avg',
    'perf.th.p50': 'P50',
    'perf.th.p90': 'P90',
    'perf.th.p99': 'P99',
    'perf.th.health': 'Health',
    'perf.healthLabel': 'Success-rate health',
    'perf.gradeGood': 'Good',
    'perf.gradeFair': 'Fair',
    'perf.gradePoor': 'Poor',
    'perf.gradeNone': 'No data',
    'perf.empty': 'No performance data',
    'setting.backup': 'Backup Configuration',
    'setting.backupDesc': 'Export current config as JSON file',
    'setting.restore': 'Restore Configuration',
    'setting.restoreDesc': 'Import config from JSON file',
    'btn.export': 'Export',
    'btn.import': 'Import',
    'label.anonymize': 'Anonymize',
    'status.exporting': 'Exporting...',
    'status.exportOk': 'Config exported successfully!',
    'status.exportFail': 'Export failed: ',
    'status.importing': 'Importing...',
    'status.importOk': 'Config imported successfully!',
    'status.importFail': 'Import failed: ',
    'status.importInvalid': 'Invalid config file',
    'modal.importPreview': 'Import Preview',
    'modal.importConfirm': 'Apply this configuration?',
    'btn.apply': 'Apply',
    'btn.cancel': 'Cancel',
    'setting.testModel': 'Test Model',
    'setting.testModelDesc': 'Send a quick test request to verify model connectivity',
    'btn.testModel': 'Test Model',
    'test.title': 'Quick Model Test',
    'test.selectModel': 'Select a model...',
    'test.platform': 'Platform',
    'test.noModels': 'No models available for this platform',
    'test.modelsUnavailable': 'Model list unavailable - check the proxy connection',
    'test.timeout': 'Test request timed out',
    'test.send': 'Send',
    'test.promptPlaceholder': 'Enter your prompt...',
    'test.latency': 'Latency:',
    'test.tokens': 'Tokens:',
    'test.copy': 'Copy',
    'test.copied': 'Copied!',
    'test.sending': 'Sending...',
    'test.noModel': 'Please select a model',
    'test.noPrompt': 'Please enter a prompt',
    'test.error': 'Error: ',
    'test.networkError': 'Network error',
    'toast.catalogSynced': 'Catalog synced',
    'toast.catalogSyncFailed': 'Catalog sync failed: ',
    'toast.catalogNetworkError': 'Catalog sync network error',
    'toast.proxyStarted': 'Proxy started',
    'toast.proxyStopped': 'Proxy stopped',
    'toast.proxyActionFailed': 'Action failed',
    'toast.networkError': 'Network error',
  },
  zh: {
    'lang.toggle': 'English',
    'lang.switchLabel': '切换语言',
    'shell.console': '控制台',
    'shell.workspace': '工作空间',
    'shell.management': '平台管理',
    'shell.navigation': '主要导航',
    'shell.platforms': '多平台，一个工作空间。',
    'shell.skip': '跳转到主要内容',
    'theme.light': '切换为浅色主题',
    'theme.dark': '切换为深色主题',
    'theme.system': '切换为跟随系统',
    'theme.modeSystem': '跟随系统',
    'theme.modeLight': '已锁定浅色',
    'theme.modeDark': '已锁定深色',
    'theme.described': '当前：{mode}。{next}。',
    'overview.description': '快速了解请求流量、已记录费用与服务状态。',
    'analytics.description': '按时段查看 Token 组成、已记录费用与调用趋势。',
    'quota.description': '账户额度与订阅集中展示，本实例账本独立核对。',
    'data.retained': '保留累计',
    'data.localEmpty': '当前视图没有保留的请求记录',
    'data.localEmptyHint': '请核对平台、筛选条件与保留策略。本地记录为空，不代表平台账户没有用量。',
    'history.advanced': '高级筛选',
    'history.columns': '列显示',
    'history.previous': '上一页',
    'history.pageLabel': '第 {page} 页，共 {total} 页',
    'history.next': '下一页',
    'history.noMatches': '没有符合筛选条件的请求',
    'history.emptyFiltersHint': '可调整平台、日期范围或重置筛选；这里只能检索本实例仍保留的记录。',
    'perf.description': '按模型比较实测耗时与已知请求结果。',
    'perf.p50Hint': '典型请求耗时',
    'perf.p90Hint': '90% 的样本在此耗时内完成',
    'perf.p99Hint': '观察长尾慢请求',
    'perf.emptyHint': '当前视图没有实测样本。同步账单可能有用量，但没有耗时与执行结果。',
    'perf.modelsCount': '模型数',
    'perf.samples': '样本数',
    'perf.weightedAvg': '加权平均',
    'fallback.description': '为不同路由场景设置清晰的模型优先顺序。',
    'fallback.guideTitle': '路由顺序',
    'fallback.orderHint': '主模型来自场景配置。可拖拽或使用上下箭头，调整后续降级模型的优先顺序。',
    'fallback.saveTitle': '改动即时生效',
    'fallback.saveHint': '本页的改动会立即保存，不需要点保存按钮。平台凭证不受影响。',
    'setting.platformsHint': '每个平台独立配置，仅保存修改过的字段，未修改的脱敏凭证保持不变。',
    'setting.bedrockHint': '推理接口与账单身份',
    'setting.openrouterHint': '推理接口与账户点数',
    'setting.commandcodeHint': '原生 Messages 与 Alpha 账户',
    'setting.server': '服务端',
    'setting.logging': '日志',
    'status.checking': '检查中…',
    'export.csv': '导出 CSV',
    'export.working': '导出中…',
    'export.ok': '已导出 {n} 条',
    'export.empty': '暂无历史可导出',
    'export.fail': '导出失败',
    'status.stale': '无响应',
    'status.staleFor': '已 {secs} 秒无响应',
    'status.running': '运行中',
    'status.stopped': '已停止',
    'status.connected': '已连接',
    'tab.overview': '概览',
    'tab.history': '请求记录',
    'tab.fallback': '降级策略',
    'tab.settings': '设置',
    'tab.fingerprint': '模型指纹',
    'fp.title': '模型指纹',
    'fp.description': '让模型凭第一反应写出约 300 个 1–355 的整数，把回答与参考库比对，判断实际应答的是哪个模型，而不是只看模型 id。',
    'fp.bank.title': '参考库',
    'fp.bank.refresh': '检查更新',
    'fp.bank.missing': '参考库尚未下载。它会自动从上游包下载；也可点“检查更新”立即重试。',
    'fp.bank.loading': '正在加载参考库…',
    'fp.bank.rolling': '正在检查上游…',
    'fp.bank.updated': '更新于',
    'fp.bank.version': 'v{version} · {models} 个模型',
    'fp.bank.built': '构建于 {date}',
    'fp.bank.checked': '上次检查 {date}',
    'fp.bank.error': '参考库更新失败：{err}（保留现有文件）',
    'fp.model': '模型',
    'fp.model.none': '没有可用模型',
    'fp.rounds': '轮数',
    'fp.detect': '开始检测',
    'fp.detecting': '检测中… {done}/{total} 轮',
    'fp.detectFailed': '检测失败：{err}',
    'fp.runStarted': '已开始。每轮发送三条提示，大约需要一两分钟。',
    'fp.note': '每轮发送三条提示，要求模型写出 292–332 个 1–355 的整数，每条消耗一次请求（无效回答会重试）。结果是在参考库内的闭集排名；置信度高只表示“最接近该库内模型”，不是身份证明。',
    'fp.empty.title': '还没有检测结果',
    'fp.empty.hint': '选择一个模型并点击“开始检测”。三轮可给出校准置信度；一两轮只排名。',
    'fp.headline.candidate': '最接近的模型',
    'fp.headline.confidence': '置信度（库内）',
    'fp.candidates.title': '候选模型',
    'fp.rounds.title': '各轮结果',
    'fp.chip.consistent': '多轮一致',
    'fp.chip.inconsistent': '各轮不一致',
    'fp.chip.calibrated': '校准排名',
    'fp.chip.uncalibrated': '未校准（仅排名）',
    'fp.chip.used': '{used} 条有效回答',
    'fp.chip.requests': '{n} 次请求',
    'fp.chip.family': '{family} 家族',
    'fp.chip.rounds': '{done}/{total} 轮',
    'fp.conf.none': '只有一两条有效回答时只能排名；置信度需要一轮内三条有效回答。',
    'fp.conf.closed': '参考库内闭集概率。',
    'fp.round': '第 {n} 轮',
    'fp.round.invalid': '{n}/{total} 条有效',
    'fp.round.notScored': '未评分',
    'fp.round.partial': '部分',
    'fp.round.duration': '{s}s',
    'fp.sample.complete': '完整 · {n} 个值',
    'fp.sample.truncated': '已截断 · {n} 个值',
    'fp.sample.error': '失败：{err}',
    'fp.round.noSamples': '本轮没有有效样本',
    'fp.prediction': '第一候选',
    'fp.score': '分数',
    'tab.analytics': '用量分析',
    'tab.quota': '用量与账单',
    'quota.title': '用量与账单',
    'quota.openSettings': '平台设置',
    'quota.sourceDetails': '数据源详情',
    'quota.refresh': '刷新',
    'quota.bottleneck': '最紧窗口',
    'quota.remaining': '剩余额度',
    'quota.nextReset': '下次重置',
    'quota.plan': '套餐',
    'quota.rolling5h': '5 小时滚动',
    'quota.weekly': '本周',
    'quota.monthly': '本月',
    'quota.used': '已用',
    'quota.limit': '限额',
    'quota.left': '剩余',
    'quota.leftShort': '剩余',
    'quota.resetsIn': '{d} 后重置',
    'quota.resetsAtTime': '{time}',
    'quota.resetUnknown': '重置时间未知',
    'quota.derived': '美元数按套餐限额推算',
    'quota.exhausted': '已用满',
    'quota.keyLabel': '密钥',
    'quota.keyCount': '{n} 个密钥',
    'quota.keyCountOne': '1 个密钥',
    'quota.noKey': '未配置 OpenCode Go 密钥',
    'quota.noKeyHint': '在「设置 → OpenCode Go」填入密钥后，即可在此查看套餐额度。',
    'quota.loadFail': '额度加载失败',
    'quota.updated': '更新于 {time}',
    'quota.cached': '缓存',
    'quota.endpoint': '数据源 {url}',
    'quota.unofficial': '上游端点未公开，响应结构可能变化。',
    'quota.modelLimits': '当前套餐窗口的本地模型费用',
    'quota.modelLimitsNote': '此实例的 Go 记录（含估算），不等同于账户账单 · 额度来自 Go 文档 · 更新于 {time}',
    'quota.model': '模型',
    'quota.modelUsed': '本地记录费用',
    'quota.modelAllowance': '每月配额',
    'quota.percent': '%',
    'quota.total': '总计',
    'quota.poolShare': '本地费用按公开模型额度计算的占比，不代表官方账户占比',
    'quota.indexLagNotice': '账户仪表来自上游额度接口；下方模型费用来自此实例记录，可能不包含账户的全部请求。',
    'quota.multiKeyUsage': '本地记录没有账户归属。配置多个密钥时，不提供按账户计算的模型用量。',
    'quota.localUsageFail': '本地模型费用加载失败。',
    'quota.notRetrieved': '{provider}：额度未获取',
    'quota.providerUnavailable': '面板暂不查询此平台的套餐额度，仍可在历史请求和用量分析中查看本地记录。',
    'quota.viewLocal': '查看本地请求',
    'quota.localTitle': '本实例账本',
    'quota.localNote': '{provider} · 最近 {days} 天（UTC）的本实例记录，包含估算；不等同于账户账单或余额。',
    'quota.localLoadFail': '本实例账本加载失败，请刷新重试。',
    'quota.unknownCosts': '费用未知的尝试数',
    'quota.status.available': '账户数据已获取',
    'quota.status.partial': '部分账户数据获取失败',
    'quota.status.not_configured': '尚未配置账户凭证',
    'quota.status.unavailable': '账户数据不可获取',
    'quota.status.error': '账户数据查询失败',
    'quota.source.upstream_api': '来源：上游额度接口',
    'quota.source.official_api': '来源：官方账户接口',
    'quota.source.official_alpha_api': '来源：CommandCode Alpha 账户接口',
    'quota.source.none': '尚未获取官方账户数据',
    'quota.reason.no_public_account_api': '此平台尚未公开账户额度 API。请在官方控制台查看账单；下方仍提供本实例账本。',
    'quota.reason.aws_billing_disabled': 'AWS 账单查询默认关闭。请在设置中启用，并指定账单账户 ID 和独立 AWS SDK 身份。',
    'quota.reason.aws_billing_refresh_required': '可手动查询账单。切换平台和自动刷新均不会调用收费 AWS 接口。',
    'quota.reason.aws_billing_no_data': '该账户和时段未返回匹配的 Bedrock 账单数据；不代表余额为零。请核对账户、服务范围及 AWS 数据延迟。',
    'aws.billingTitle': 'AWS 官方服务费用',
    'aws.billingQuery': '查询 AWS 账单（收费）',
    'aws.billingHint': 'Cost Explorer 按 API 请求收费，分页也会产生请求。查询使用独立 IAM 身份，绝不自动调用；普通刷新只读取缓存快照。',
    'aws.billingScope': '最近 30 个完整 UTC 日 · 下列服务的 UnblendedCost，不是账户余额或本实例账本；AWS 数据可能延迟或修订。',
    'aws.billingTotal': '已报告服务费用',
    'aws.billingAccount': '账单账户 ID',
    'aws.billingPeriod': 'UTC 时段（不含结束日）',
    'aws.billingServices': '纳入合计的 AWS 服务名',
    'aws.billingEstimated': 'AWS 预估，可能修订',
    'aws.billingReported': 'AWS 已报告',
    'aws.billingEnable': '启用手动 AWS 账单查询（收费）',
    'aws.billingProfile': 'AWS SDK 配置档案（可选）',
    'aws.billingConfigHint': '启用时必须填写账户 ID。服务使用标准 AWS SDK 凭证链或所选配置档案，不使用 Bedrock 推理密钥；IAM 需允许 ce:GetDimensionValues 和 ce:GetCostAndUsage。',
    'quota.noProviderKey': '未配置 {provider} 推理 API 密钥',
    'quota.noProviderKeyHint': '在设置中添加该平台密钥后，可查询密钥用量。',
    'quota.yes': '是',
    'quota.no': '否',
    'openrouter.managementKey': '管理 API 密钥（可选）',
    'openrouter.managementHint': '可选的管理密钥，仅用于查询账户余额，不用于推理。',
    'openrouter.keyScope': '密钥限额是消费上限，不是账户余额。平台用量与 BYOK 用量分别展示，不合计多个密钥的剩余额度。',
    'openrouter.accountCredits': '账户点数',
    'openrouter.totalCredits': '点数总额',
    'openrouter.totalUsage': '账户点数已用',
    'openrouter.balance': '账户余额',
    'openrouter.noManagementKey': '尚未查询账户余额。可在设置中添加 OpenRouter 管理 API 密钥；此查询不会使用推理密钥。',
    'openrouter.creditsFail': '账户余额获取失败',
    'openrouter.limit': '密钥消费上限',
    'openrouter.limitRemaining': '密钥剩余额度',
    'openrouter.runway': '密钥额度可用',
    'openrouter.runwayBasis': '按本月消耗速度',
    'runway.days': '约 {n} 天',
    'runway.lessThanDay': '不足一天',
    'runway.over999': '999+ 天',
    'runway.depleted': '已耗尽',
    'openrouter.limitReset': '密钥额度重置周期',
    'openrouter.noLimit': '此密钥未设置消费上限',
    'openrouter.usage': 'OpenRouter 用量',
    'openrouter.byokUsage': 'BYOK 用量',
    'openrouter.includeByok': 'BYOK 计入密钥限额',
    'openrouter.freeTier': '免费层级密钥',
    'openrouter.expires': '密钥到期时间',
    'cmd.gotoQuota': '前往用量与账单',
    'overview.title': '仪表盘',
    'analytics.title': '用量分析',
    'analytics.refresh': '刷新',
    'analytics.autoRefresh': '自动刷新 {n}s',
    'analytics.autoRefreshOff': '自动刷新：关闭',
    'analytics.autoRefresh5s': '自动刷新：5 秒',
    'analytics.autoRefresh30s': '自动刷新：30 秒',
    'analytics.autoRefresh60s': '自动刷新：60 秒',
    'analytics.totalRequests': '上游尝试数',
    'analytics.requestsUnit': '次尝试',
    'analytics.totalTokens': '总 Token',
    'analytics.inout': '输入 / 输出',
    'analytics.cost': '费用',
    'analytics.currencyUSD': '美元（USD）',
    'analytics.unknownCosts': '{n} 次尝试费用未知；合计只包含已知费用',
    'analytics.otherSeries': '其他',
    'analytics.seriesTotal': '合计',
    'analytics.utc': '用量分析的日期与时间桶统一使用 UTC',
    'label.apiKeys': 'API Keys（逗号分隔）',
    'label.apiKeysHint': '两个字段同属一个密钥池：此列表为空时只用上方单个密钥，非空时单个密钥排在最前。两处都填写的密钥只计一次。修改已脱敏的密钥时请替换完整列表。',
    'label.apiKeysPoolHint': '密钥池按此顺序尝试：冷却中的密钥跳过、由下一把接替；并发繁忙时请求会分散到后面的密钥。',
    'keys.add': '添加密钥',
    'keys.remove': '删除',
    'keys.none': '此密钥池为空。',
    'keys.storedRow': '已保存的密钥——删除即停止使用',
    'keys.envRow': '由环境变量提供，不保存在配置文件里',
    'keys.envBadge': '环境变量',
    'keys.newRow': '粘贴新密钥',
    'keys.primary': '主用',
    'keys.moveUp': '上移',
    'keys.moveDown': '下移',
    'keys.removeTitle': '移除密钥',
    'keys.removeConfirm': '要从密钥池移除这个密钥吗？',
    'keys.removePending': '保存设置后才会真正移除；取消不会改动任何内容。',
    'commandcode.keyHint': '使用独立 API 密钥；不会向 CommandCode 发送全局密钥。',
    'commandcode.quotaHint': '使用本平台 API 密钥查询官方 Alpha 账户接口，无需浏览器登录态；Alpha 响应字段可能变化。',
    'commandcode.accountScope': '官方 Alpha 账户数据 · 美元计价用量点数，不是现金余额或本实例账本。每个密钥分别展示，不合计余额。',
    'commandcode.credits': '剩余用量点数',
    'commandcode.freeCredits': '免费点数',
    'commandcode.monthlyCredits': '月度剩余点数',
    'commandcode.purchasedCredits': '购买点数',
    'commandcode.monthlyLimitUnknown': 'Alpha 接口未返回月度发放总额，因此不推算月度使用百分比。',
    'commandcode.windowLimits': '滚动用量限制',
    'commandcode.noWindowLimits': '此账户未报告滚动窗口限制',
    'commandcode.noSubscription': '账户接口未返回订阅',
    'commandcode.billingPeriod': '官方账单周期（UTC）',
    'commandcode.cancelAtEnd': '周期结束时取消',
    'commandcode.usageSummary': '官方用量汇总',
    'commandcode.usageCredits': '已消耗用量点数',
    'commandcode.officialCost': '官方费用',
    'commandcode.ledger': '本实例记录',
    'commandcode.requests': '请求数',
    'commandcode.ledgerRequests': '本实例记录的上游尝试数',
    'commandcode.ledgerCost': '本实例记录的费用',
    'commandcode.ledgerGap': '未经本代理',
    'commandcode.ledgerHint': '官方口径覆盖该账户的全部请求，含其他客户端与其他 mode；本实例只记录经过它的流量，差额即未经过本代理的部分。',
    'commandcode.usagePeriod': '用量范围',
    'commandcode.billingPeriodScope': '当前账单周期',
    'commandcode.usage': '官方用量',
    'commandcode.billing': '官方账单',
    'commandcode.keys': '管理 API 密钥',
    'commandcode.docs': 'Provider API 文档',
    'clinepass.windows': '套餐用量',
    'clinepass.window.five_hour': '5 小时窗口',
    'clinepass.window.weekly': '本周',
    'clinepass.window.monthly': '本月',
    'clinepass.percentNote': 'ClinePass 是按参考价折算的包月订阅，因此平台返回的是各窗口的使用比例而非应付金额；此处显示的就是平台自己的数字。',
    'clinepass.remaining': '剩余 {left} / {limit}',
    'commandcode.zdr': '零数据保留（ZDR）',
    'label.chatURL': 'Chat Completions 完整地址',
    'label.messagesURL': 'Anthropic Messages 完整地址',
    'label.requestTimeout': '请求超时（毫秒）',
    'label.streamIdleTimeout': '流式空闲超时（毫秒）',
    'label.streamingTimeout': '流式单次请求超时（毫秒）',
    'label.timeoutHint': '0 使用平台默认值。空闲超时限制流式数据间隔，单次请求超时限制整个流式请求。',
    'history.localScope': '统计来自此实例保留的记录，包含同步账单与本地估算。客户端直连平台的流量可能不在这里。',
    'history.costSource': '费用来源',
    'history.allCostSources': '全部费用来源',
    'history.costEstimated': '本地估算',
    'history.costProvider': '已同步平台账单',
    'history.loadFail': '历史请求刷新失败，已显示的数据可能过期。',
    'analytics.p95Latency': 'p95 延迟',
    'analytics.latencyUnit': '按尝试数加权',
    'analytics.cacheHitShort': '缓存命中',
    'analytics.cacheHitTitle': '缓存读取占全部输入 Token 的比例（输入 + 缓存读 + 缓存写）',
    'analytics.byModel': '模型分布',
    'analytics.byProvider': '平台分布',
    'analytics.noData': '暂无数据',
    'analytics.noTrend': '暂无趋势数据',
    'data.loading': '正在加载所选数据…',
    'data.loadFail': '所选数据加载失败，请刷新重试。',
    'data.invalid': '数据响应格式无效',
    'data.timeout': '服务器响应时间过长，将自动重试。',
    'analytics.singleDay': '（仅单日数据）',
    'analytics.dailyTrend': '每日 Token 趋势',
    'analytics.requestTrend': '上游尝试趋势',
    'analytics.tokenTrend': 'Token 趋势',
    'analytics.lastMinuteRate': '近一分钟吞吐',
    'analytics.granularity': '粒度',
    'analytics.hour': '小时',
    'analytics.day': '天',
    'analytics.hours': '小时',
    'analytics.days': '天',
    'analytics.partialHour': '最新 {time} 尚未结束',
    'analytics.freshInput': '未命中缓存的输入',
    'analytics.generatedOutput': '模型生成输出',
    'analytics.reusedInput': '已复用输入',
    'analytics.newCacheInput': '新增缓存输入',
    'analytics.periodDetails': '时段明细',
    'analytics.period': '时段',
    'analytics.knownErrors': '已知错误',
    'analytics.modelDetails': '模型明细',
    'analytics.knownRecords': '{n} 次尝试结果已知',
    'analytics.retainedRange': '查询范围 {from} - {to}（UTC）· 仅含仍保留的记录',
    'analytics.last7d': '最近 7 天',
    'analytics.last30d': '最近 30 天',
    'analytics.last90d': '最近 90 天',
    'analytics.inputTokens': '输入 Token',
    'analytics.outputTokens': '输出 Token',
    'analytics.cacheTokens': '缓存 Token',
    'analytics.reasoningTokens': '推理 Token',
    'analytics.reasoningNote': '已包含在输出 Token 中',
    'analytics.requests': '上游尝试',
    'analytics.avgLatency': '平均延迟',
    'analytics.priceTables': '价格来源',
    'analytics.priceTablesNote': '估算费用采用下表价格，快照可能已经过时。WorkBuddy 使用静态模型参考价，不代表账户实际扣款。',
    'analytics.priceTablesMeta': '{live} / {total} 已刷新',
    'analytics.priceRules': '规则数',
    'analytics.priceSourceCol': '来源',
    'analytics.priceLive': '实时',
    'analytics.priceSeed': '快照',
    'analytics.priceSeedHint': '按构建时内置的价格计算；本次运行尚未抓取平台公布的价格表。',
    'analytics.priceReference': '静态参考价',
    'analytics.priceReferenceHint': '模型公开标价，仅供估算，不代表 WorkBuddy 账户实际扣款；不自动刷新价格。',
    'analytics.priceUpdated': '更新时间',

    'analytics.throughput': '平均吞吐',
    'analytics.throughputHint': '输出 token 除以整个请求耗时，因此包含等待首 token 的时间。没有可测量的成功请求时留空。',
    'analytics.generationThroughput': '生成 Tok/s',
    'analytics.generationThroughputHint': '同一上游源流的最终输出 token / 首个文本、思考或工具输出至成功终态的耗时。不含首响应等待和 HTTP 收尾。不足 100ms 或缺少完整样本显示 —，不回退为平均吞吐。',
    'analytics.generationSamples': '{n} 个有效流式样本',
    'analytics.timingNote': '生成速度按同一批源流样本的总输出 token / 总生成时间计算。缺少样本或不足 100ms 显示 —；平均吞吐见提示。缓冲和隐藏推理会影响观测速率，不代表纯解码速度。',
    'analytics.showingTop': '前 {n} / {total}',
    'analytics.platformHealth': '平台健康',
    'analytics.dailySpend': '每日费用',
    'analytics.dailySpendSingle': '区间内只有一天：{date} 花费 {amount}。',
    'analytics.dailySpendNote': '区间内有 {n} 天没有记录到费用，这些列画成空列而不是零。',
    'analytics.dailySpendComplete': '区间内每一天都有费用记录。',
    'analytics.dailySpendToday': '今天，仍在累计',
    'analytics.platformHealthNote': '同一下游请求的各次模型执行分别计数：一次失败后回退成功是 2 次尝试，成功率 50%。成功率按已知结果计算，断路器状态实时读取。',
    'health.breakerClosed': '电路正常',
    'health.breakerHalf': '电路半开',
    'health.breakerOpen': '电路断开',
    'health.breakerUnknown': '电路状态未知',
    'health.noKnownOutcome': '无已知结果',
    'health.fallbackShare': '{v}% 降级',
    'analytics.successRate': '成功率',
    'analytics.fallbackRate': '降级率',
    'history.filteredRequests': '筛选尝试数',
    'history.successRate': '尝试成功率',
    'history.filteredTokens': 'Token 总量',
    'history.filteredCost': '已记录费用',
    'history.modelDistribution': '模型分布',
    'history.providerDistribution': '平台分布',
    'history.scenarioDistribution': '场景分布',
    'history.distribution': '分布明细',
    'history.perPage': '每页',
    'history.streaming': '流式',
    'history.nonStreaming': '非流式',
    'history.peakWindow': '按请求时刻所在平台的峰时费率计费，倍率见徽标',
    'history.upstreamChannelHint': '网关实际服务本次请求的上游渠道，取自网关自己的回报；渠道由网关选择，不由我们决定。',
    'history.upstreamModelHint': '上游响应声明的模型；缺失时显示已记录的上游模型或路由模型。虚拟模型前缀不是上游渠道。',
    'history.requestedModelHint': '本次请求请求的模型 id。路由和计费都以它为准，所以当网关实际跑了别的模型时，仍然把它显示出来。',
    'filter.dateRange': '日期范围',
    'filter.today': '今天',
    'filter.throughToday': '结束日期始终为今天',
    'filter.localDates': '日期按浏览器本地时区计算。',
    'filter.analyticsLimit': '按 UTC 日期计算，含今天最多 92 天。',
    'filter.invalidDates': '请输入有效日期（YYYY-MM-DD），开始日期不能晚于结束日期。',
    'filter.rangeTooLong': '范围超过 92 天，请选择更晚的开始日期。',
    'filter.clear': '清除',
    'filter.apply': '应用',
    'action.cancel': '取消',
    'detail.title': '请求详情',
    'detail.subtitle': '路由、费用与 Token 明细',
    'detail.close': '关闭请求详情',
    'detail.requestId': '请求 ID',
    'detail.recordId': '记录 ID',
    'detail.time': '请求时间',
    'detail.model': '模型',
    'detail.requestedModel': '请求的模型',
    'detail.reroutedHint': '客户端请求的是该模型，实际由上方显示的模型提供服务。',
    'detail.provider': '供应商',
    'detail.upstreamChannel': '上游渠道',
    'detail.upstreamModel': '上游模型',
    'detail.canonicalModel': '规范模型',
    'detail.responseModel': '响应模型',
    'detail.routingModel': '路由 / 计费模型',
    'detail.effort': '思考强度',
    'detail.firstByte': '首字节时间',
    'detail.generationFirstOutput': '源流首输出等待',
    'detail.generationDuration': '源流生成时长',
    'detail.generationOutput': '源流输出 token',
    'detail.streamTimingNote': '在上游源流读取处采样，早于协议转换和 provider 预读。等待从请求执行开始，包含重试；生成计时截止源流成功终态，不包含 HTTP 收尾。不足 100ms 或缺少完整样本显示 —。这不是纯模型解码速度；推理 token 已包含在输出中。',
    'detail.scenario': '使用场景',
    'detail.requestType': '请求类型',
    'detail.streaming': '流式请求',
    'detail.nonStreaming': '非流式请求',
    'detail.attempt': '执行序号',
    'detail.attemptHint': '本次下游请求内的实际执行顺序。健康检查或熔断跳过不计，key 选择失败计入；不等于 HTTP 发送次数。',
    'history.fallbackBadge': '降级',
    'history.fallbackBadgeHint': '由首个候选之外的模型应答（{a}）。健康检查或熔断跳过不计入执行次数。',
    'detail.filterModel': '在 History 中筛选该模型',
    'detail.copy': '复制',
    'detail.copied': '已复制',
    'detail.copyFailed': '复制失败',
    'detail.candidatePosition': '候选位置',
    'detail.candidatePositionHint': '路由和容量筛选后、健康检查或熔断跳过前的链中位置。旧记录可能未记录。',
    'detail.inputTokens': '输入（原始）',
    'detail.promptTokens': 'Prompt（原始+缓存）',
    'detail.cacheRead': '缓存读取',
    'detail.cacheCreation': '缓存写入',
    'detail.outputTokens': '输出',
    'detail.duration': '耗时',
    'timing.gradedByRate': '耗时评分按包含首响应等待的请求平均吞吐（{tps} tok/s）判断，与生成速度分开',
    'timing.gradedByTime': '按耗时判断；输出 token 过少，速率无意义',
    'detail.billingWindow': '计费时段',
    'detail.peak': '高峰',
    'detail.offPeak': '非高峰',
    'setting.activeSite': '当前平台',
    'setting.activeSiteUnrestricted': '不限制',
    'setting.activeSiteHint': '所有请求都走选中的平台。',
    'setting.trustForwardedFor': '信任 X-Forwarded-For',
    'setting.trustForwardedForHint': '仅在会覆盖 X-Forwarded-For 的反向代理之后启用；否则客户端可以自行选择限流分桶。',
    'setting.rateLimit': '限流（次/分钟，负值即关闭）',
    'setting.activeSiteUnavailable': '请先在设置里填写 API 密钥。',
    'setting.activeSiteNotShown': '当前平台「{site}」未在此列出，各视图按全部平台展示。',
    'detail.status': '状态',
    'detail.success': '成功',
    'detail.failed': '失败',
    'detail.unknown': '未知',
    'detail.unavailable': '暂无记录',
    'detail.error': '错误信息',
    'search.short': '搜索',
    'overview.vsPrevious': '较上期',
    'overview.recent': '最近请求',
    'overview.viewAll': '查看全部',
    'overview.recentEmpty': '暂无请求',
    'overview.drillHint': '在历史请求中查看匹配请求',
    'overview.recentNow': '刚刚',
    'overview.pointsUnit': '个百分点',
    'glance.pulse': '实时动态',
    'glance.pulseLabel': '最近 30 分钟每分钟请求数',
    'glance.ago30': '30 分钟前',
    'glance.now': '现在',
    'glance.pulseNow': '最近 1 分钟',
    'glance.pulseSum': '30 分钟合计',
    'glance.pulsePeak': '峰值 {n}/分',
    'glance.pulseEmpty': '最近 30 分钟没有请求',
    'glance.pulseTime': '{t} · {n} 次',
    'glance.elapsed': '耗时 {v}',
    'cmd.paletteLabel': '命令面板',
    'cmd.placeholder': '输入命令或搜索...',
    'cmd.searchLabel': '命令搜索',
    'cmd.startProxy': '启动代理',
    'cmd.stopProxy': '停止代理',
    'cmd.gotoOverview': '前往概览',
    'cmd.gotoHistory': '前往历史',
    'cmd.gotoPerformance': '前往性能',
    'cmd.gotoFallback': '前往降级策略',
    'cmd.gotoAnalytics': '前往用量分析',
    'cmd.gotoFingerprint': '前往模型指纹',
    'cmd.shortcuts': '键盘快捷键',
    'cmd.toggleTheme': '切换配色主题',
    'cmd.toggleLang': '切换语言',
    'cmd.dataLabel': '匹配数据',
    'cmd.dataModels': '模型',
    'cmd.dataRequests': '最近请求',
    'shortcuts.title': '键盘快捷键',
    'shortcuts.subtitle': '不离开键盘即可导航与操作',
    'shortcuts.palette': '打开命令面板',
    'shortcuts.search': '聚焦历史搜索',
    'shortcuts.tabs': '切换标签页（概览 → 指纹）',
    'shortcuts.help': '显示此面板',
    'shortcuts.escape': '关闭当前弹窗或命令面板',
    'shortcuts.row': '打开聚焦的历史记录',
    'cmd.gotoSettings': '前往设置',
    'cmd.refreshData': '刷新数据',
    'metric.total': '上游尝试数',
    'metric.avgPerRequest': '均 {v}/次尝试',
    'metric.perMinute': '{v} 次尝试/分',
    'metric.success': '成功',
    'metric.failed': '失败',
    'metric.streamed': '流式请求',
    'section.modelDist': '模型调用分布',
    'empty.noData': '暂无数据',
    'filter.allModels': '全部模型',
    'filter.allProviders': '全部平台',
    'filter.channel': '上游渠道',
    'filter.allChannels': '全部渠道',
    'filter.model': '模型',
    'filter.provider': '供应商',
    'filter.timeRange': '时间范围',
    'filter.dashboardRange': '仪表盘时间范围',
    'filter.status': '按状态筛选',
    'clinepass.accountScope': '官方套餐用量。ClinePass 是按月固定订阅、以参考价折算，因此这里是各窗口的百分比，而不是应付金额。每个密钥分别显示。',
    'setting.clinePassHint': '仅 Chat Completions · 套餐用量',
    'clinepass.keyHint': '使用本平台自己的 Cline API 密钥；全局密钥不会发送给 Cline。',
    'workbuddy.keyHint': '使用本地 workbuddy2api-panel 实例的 API 密钥；全局密钥不会发送给它。',
    'workbuddy.gatewayHint': '登录状态由该网关持有并自动刷新，本项目只需要一个静态密钥。',
    'quota.source.gateway_api': 'WorkBuddy 网关观测数据',
    'workbuddy.accountScope': '网关全实例观测，含未经过本代理的流量。不同密钥可能对应同一账户池，请勿相加。积分不是美元，也不是官方账单。',
    'workbuddy.pool': '账户池',
    'workbuddy.total': '账户数',
    'workbuddy.healthy': '健康',
    'workbuddy.cooling': '冷却中',
    'workbuddy.disabled': '已禁用',
    'workbuddy.paused': '已暂停',
    'workbuddy.full': '并发已满',
    'workbuddy.reserve': '积分保留限制',
    'workbuddy.ready': '未标记池限制',
    'workbuddy.account': '账户 {n}',
    'workbuddy.realm': '区域',
    'workbuddy.balance': '剩余积分',
    'workbuddy.ceiling': '积分总额度',
    'workbuddy.balanceBar': '剩余比例',
    'workbuddy.overviewMetrics': '账户池状态',
    'workbuddy.usageMetrics': '用量概览',
    'workbuddy.unlimited': '不限量',
    'workbuddy.snapshotNote': '网关余额快照，非实时余额查询。最近后台刷新：{time} · 周期：{seconds} 秒。总额度缺失或为 0 表示未知，不表示不限量。',
    'workbuddy.noAccounts': '该网关账户池为空，请在上游面板管理账户。',
    'workbuddy.usage': '网关用量 · 最近 {hours} 个小时桶',
    'workbuddy.usageNote': '包含当前未结束小时。次数为上游尝试数，含重试及失败。Token 保留网关口径，缓存已包含在 prompt 中，不另加到总量。',
    'workbuddy.attempts': '调用尝试',
    'workbuddy.errors': '失败尝试',
    'workbuddy.credits': '实测积分小计',
    'workbuddy.localCost': '参考价估算（USD）',
    'workbuddy.creditSamples': '积分样本数',
    'workbuddy.creditNote': '仅累加观测到 usage.credit 的样本。无样本为未知，已观测的 0 保留为 0；该小计不代表完整账户账单。',
    'workbuddy.prompt': 'Prompt（含缓存）',
    'workbuddy.output': '输出',
    'workbuddy.cache': '缓存命中 / 未命中',
    'workbuddy.latency': '观测平均延迟（ms）',
    'workbuddy.tps': '上游网关平均 tok/s',
    'workbuddy.trend': '已记录小时的 Token 分布',
    'workbuddy.hourDetails': '小时明细 · 网关当地时间',
    'workbuddy.trendNote': '仅展示上游返回的小时桶，缺口不补零；时间标签使用网关时区。',
    'workbuddy.noUsage': '该窗口未记录调用尝试，不代表账户余额为零或其他渠道没有用量。',
    'setting.workBuddyHint': '本地网关 · 仅 Chat Completions',
    'clinepass.noAnthropic': 'Cline API 未提供 Messages 端点，因此该平台始终使用 Chat Completions。',
    'clinepass.quotaHint': '使用本平台 API 密钥读取套餐用量窗口，无需浏览器会话。该端点未公开，字段可能变化。',
    'clinepass.subscription': '订阅面板',
    'clinepass.docs': 'ClinePass 文档',
    'clinepass.channelPin': '必须使用指定上游渠道',
    'clinepass.diagnostics': '最近诊断（只读）',
    'clinepass.diagnosticsRefresh': '刷新结果（不消耗额度）',
    'clinepass.diagnosticsLoading': '正在加载诊断结果…',
    'clinepass.diagnosticsUnavailable': '当前实例未提供诊断状态。',
    'clinepass.diagnosticsOff': '诊断已关闭；刷新结果不会运行探测。',
    'clinepass.diagnosticsWaiting': '当前 endpoint 和 key 池尚无诊断样本。',
    'clinepass.diagnosticsFailed': '无法加载诊断结果。',
    'clinepass.diagnosticsMatched': '样本命中，强制能力未验证',
    'clinepass.diagnosticsIgnored': '路由条件被忽略',
    'clinepass.diagnosticsUnsupported': '上游拒绝路由条件',
    'clinepass.diagnosticsUnknown': '无法判定',
    'clinepass.diagnosticsExpired': '已过期，仅供历史参考',
    'clinepass.diagnosticsChecked': '检查时间：{time}',
    'clinepass.diagnosticsExpires': '过期时间：{time}',
    'clinepass.diagnosticsRoute': '基线：{baseline} · 目标：{target} · 实际：{actual}',
    'clinepass.diagnosticsCanonical': '规范模型：{model}',
    'clinepass.diagnosticReason.timeout': '探测超时',
    'clinepass.diagnosticReason.cancelled': '探测已取消',
    'clinepass.diagnosticReason.transport_error': '传输失败',
    'clinepass.diagnosticReason.account_refused': '凭据、套餐或额度被拒绝',
    'clinepass.diagnosticReason.upstream_refused': '上游请求失败',
    'clinepass.diagnosticReason.stream_failed': '流失败或未完整结束',
    'clinepass.diagnosticReason.response_too_large': '探测响应超过 64 KiB',
    'clinepass.diagnosticReason.invalid_metadata': '路由元数据无效',
    'clinepass.diagnosticReason.missing_channel': '未报告实际渠道',
    'clinepass.diagnosticReason.no_alternative': '未报告替代渠道',
    'clinepass.diagnosticReason.unknown': '未报告原因',
    'clinepass.channelTarget': '要求的渠道（非观测结果）',
    'clinepass.channelHint': '关闭时自动路由；开启时要求所有 ClinePass 模型严格使用指定渠道。当前 Cline 没有已核实的强制保证，请求将在本地返回 422 channel_pin_unsupported，不静默降级。历史展示源观测值，不是这里的目标值。',
    'clinepass.channelProbe': '允许消耗配额进行渠道诊断',
    'clinepass.channelProbeHint': '默认关闭，与严格渠道要求独立。开启后启动时及每6小时探测，每轮最多12次请求。样本仅适用于对应端点、凭证、模型和管线，匹配不代表强制保证。',
    'clinepass.channelInput': '输入可模糊匹配，点击箭头查看全部渠道；也可直接填写，留空使用 deepseek。候选不代表所有模型都支持。',
    'clinepass.channelChoose': '展开渠道候选',
    'clinepass.channelEmpty': '没有匹配渠道，可使用当前输入值。',
    'clinepass.channelBuiltin': '正在使用内置模板（未开启 debug_capture）。',
    'clinepass.channelWaiting': '暂用内置模板，等待首次检查已有捕获。',
    'clinepass.channelChecked': '每小时检查已有捕获，上次检查：{time}。',
    'clinepass.channelFailed': '候选更新失败，保留已有值；仍可直接填写渠道。',

    'filter.scenario': '场景',
    'filter.startDate': '开始日期',
    'filter.endDate': '结束日期',
    'filter.allStatuses': '全部状态',
    'filter.success': '仅成功',
    'filter.failed': '仅失败',
    'filter.allStreams': '全部请求类型',
    'filter.streaming': '仅流式',
    'filter.nonStreaming': '仅非流式',
    'filter.minTokens': '最小 Token 数',
    'filter.anyTokens': '不限大小',
    'filter.reset': '重置',
    'history.filterBand': '历史筛选',
    'history.summaryBand': '筛选结果汇总',
    'history.title': '请求记录',
    'history.searchPlaceholder': '搜索请求 ID、模型、供应商、场景、密钥或错误…',
    'analytics.viewRequests': '查看请求',
    'th.time': '时间',
    'th.model': '模型',
    'th.modelPlatform': '模型 / 平台',
    'th.tokens': 'Token',
    'th.scenario': '场景',
    'th.inputTokens': '输入 Token',
    'th.promptTokens': 'Prompt Token',
    'th.outputTokens': '输出 Token',
    'th.cost': '费用',
    'th.effort': '思考强度',
    'th.effortHint': '客户端请求的思考强度。记录的是意图而非效果：上游若忽略该字段，各档位回答完全一样。',
    'th.keyHint': '密钥',
    'th.keyHintTooltip': '本次请求实际使用的密钥（脱敏，仅保留末四位）。末四位相同的两把密钥会显示相同标签。',
    'detail.keyHint': 'API 密钥',
    'th.firstByte': '首字节',
    'th.firstByteHint': '从请求开始到上游返回第一个字节的时间。这是上游可控的部分；Duration 里还包含模型思考时间。',
    'th.duration': '耗时',
    'th.tokensPerSecond': 'Tok/s',
    'unit.tokensPerSecond': 'tok/s',
    'th.status': '状态',
    'empty.noHistory': '暂无历史请求',
    'setting.proxy': '代理服务',
    'setting.proxyDesc': '启动或停止代理 HTTP 服务',
    'setting.autostart': '开机自启',
    'setting.autostartDesc': '登录时自动启动 routatic-proxy（launchd）',
    'setting.notify': '桌面通知',
    'setting.notifyDesc': '请求失败或切换模型时发送系统通知',
    'setting.language': '语言',
    'setting.languageDesc': '切换界面语言',
    'setting.catalog': '模型目录',
    'setting.catalogNotSynced': '模型目录未同步',
    'setting.catalogAge': '上次同步：{age}',
    'catalog.title': '可用模型',
    'catalog.count': '{n} 个模型',
    'catalog.ofTotal': '共 {n} 个',
    'catalog.scoped': '当前站点：{site}',
    'catalog.syncing': '同步中…',
    'catalog.ctx': '上下文',
    'catalog.out': '输出',
    'catalog.tools': '工具',
    'catalog.filterPlatform': '按平台筛选',
    'catalog.searchPlaceholder': '筛选模型...',
    'catalog.empty': '没有匹配的模型',
    'catalog.vision': '视觉',
    'catalog.reasoning': '推理',
    'catalog.loadFailed': '无法加载模型列表',
    'a11y.closeModal': '关闭对话框',
    'a11y.searchHistory': '搜索历史记录',
    'a11y.filterModels': '筛选模型',
    'a11y.testPrompt': '测试提示词',
    'a11y.searchModels': '搜索模型',
    'a11y.searchModelsPlaceholder': '搜索模型或平台…',
    'a11y.availableModels': '可用模型',
    'a11y.fallbackChain': '降级链模型',
    'a11y.quotaSummary': 'OpenCode Go 额度汇总',
    'a11y.visibleColumns': '可见列',
    'section.proxyConfig': '服务代理配置',
    'setting.platformJump': '定位平台',
    'setting.runtime': '运行状态与其他操作',
    'setting.changeCount': '{n} 个字段尚未保存',
    'setting.noChanges': '所有修改已保存',
    'setting.invalidChanges': '部分字段需修正后才能保存',
    'placeholder.envOrEmpty': '使用环境变量或留空',
    'placeholder.notSet': '未配置',
    'label.globalKey': 'Global API Key (可选)',
    'label.host': '监听地址 (Host)',
    'label.port': '监听端口 (Port)',
    'label.hotReload': '热重载',
    'label.logLevel': '日志级别',
    'btn.save': '保存并应用配置',
    'btn.refreshCatalog': '刷新模型目录',
    'btn.viewCatalog': '查看模型',
    'status.saving': '保存中…',
    'status.saveOk': '配置保存并应用成功！',
    'status.saveFail': '保存失败: ',
    'status.networkError': '网络错误，保存失败',
    'status.count': ' 条',
    'status.countOne': ' 条',
    'status.filtered': '（已筛选）',
    'badge.success': '成功',
    'badge.fail': '失败',
    'port.info': '监听端口：—',
    'save.unloaded': '未加载当前配置，无法保存',
    'save.rejected': '未保存，请检查设置项后重试。',
    'save.unknown': '保存结果尚未确认，请重新加载配置核对后再操作。',
    'save.refreshFailed': '已保存，但页面刷新失败，请重新加载页面核对。',
    'save.permission': '当前页面无权保存，请检查登录状态和访问权限。',
    'save.loadFailed': '配置加载失败，请检查连接后重新加载页面。',
    'save.integer': '请输入 0 或正整数。',
    'save.invalidJSON': 'JSON 格式不正确，请检查逗号、引号和括号。',
    'save.restart': '已保存；监听地址或端口需重启服务后生效。',
    'setting.testModel': '测试模型',
    'setting.testModelDesc': '发送快速测试请求以验证模型连接',
    'btn.testModel': '测试模型',
    'test.title': '快速模型测试',
    'test.selectModel': '选择模型...',
    'test.platform': '平台',
    'test.noModels': '该平台没有可用模型',
    'test.modelsUnavailable': '模型列表获取失败，请检查代理连接',
    'test.timeout': '测试请求超时',
    'test.send': '发送',
    'test.promptPlaceholder': '输入测试提示词...',
    'test.latency': '延迟：',
    'test.tokens': 'Token：',
    'test.copy': '复制',
    'test.copied': '已复制！',
    'test.sending': '发送中...',
    'test.noModel': '请选择模型',
    'test.noPrompt': '请输入提示词',
    'test.error': '错误：',
    'test.networkError': '网络错误',
    'toast.catalogSynced': '模型目录已同步',
    'toast.catalogSyncFailed': '目录同步失败：',
    'toast.catalogNetworkError': '目录同步网络错误',
    'toast.proxyStarted': '代理已启动',
    'toast.proxyStopped': '代理已停止',
    'toast.proxyActionFailed': '操作失败',
    'toast.networkError': '网络错误',
    'fallback.scenario': '使用场景',
    'fallback.default': '默认',
    'fallback.streaming': '流式请求',
    'fallback.longContext': '长上下文',
    'fallback.chainOrder': '降级链顺序',
    'fallback.addModel': '+ 添加模型',
    'fallback.empty': '未配置模型',
    'fallback.crossPlatform': '允许跨平台降级',
    'fallback.crossPlatformHint': '默认关闭。其他平台的条目会被跳过并在日志中计数，这样可以在消耗另一个账号额度之前先看清它有多频繁。',
    'fallback.addHint': '共 {m} 个模型，来自 {n} 个平台，按平台分组。',
    'fallback.listingUnavailable': '无法读取可用模型列表，目前只能选择配置里已有的模型。刷新可重试。',
    'fallback.noOptions': '没有可用模型',
    'fallback.noMatches': '没有匹配的模型',
    'fallback.currentSite': '当前',
    'fallback.priceHint': '每百万 token 的输入 / 输出价格。绿色表示接近可见模型中最便宜的，橙色表示远高于它。',
    'fallback.priceUnknown': '该平台上此模型没有公开价格。',
    'fallback.platformFilter': '平台',
    'fallback.unreachable': '不生效',
    'fallback.unreachableHint': '该平台不在当前 active site 内，此条目会被跳过，永远不会承接请求。',
    'fallback.noReachableModels': '当前没有平台持有可用凭据，无法配置降级模型。',
    'fallback.saved': '降级链保存成功！',
    'fallback.noChanges': '无更改',
    'fallback.moveUp': '上移 {model}',
    'fallback.moveDown': '下移 {model}',
    'fallback.remove': '移除 {model}',
    'perf.lastHour': '最近 1 小时',
    'perf.last24h': '最近 24 小时',
    'perf.last7d': '最近 7 天',
    'perf.last30d': '最近 30 天',
    'perf.last90d': '最近 90 天',
    'perf.allTime': '全部时间',
    'perf.th.model': '模型',
    'perf.th.count': '耗时样本',
    'perf.sampleHint': '样本数仅计入有耗时记录的上游尝试；成功率按尝试的已知结果计算，不代表下游请求的最终成功率。P50 / P90 / P99 表示相应分位的耗时，样本较少时不宜据此判断稳定性能。',
    'perf.knownSamples': '{n} 条已知结果的请求',
    'perf.th.successRate': '尝试成功率',
    'perf.th.avg': '平均耗时',
    'perf.th.p50': 'P50',
    'perf.th.p90': 'P90',
    'perf.th.p99': 'P99',
    'perf.th.health': '健康度',
    'perf.healthLabel': '成功率健康度',
    'perf.gradeGood': '良好',
    'perf.gradeFair': '一般',
    'perf.gradePoor': '较差',
    'perf.gradeNone': '无数据',
    'perf.empty': '暂无性能数据',
    'setting.backup': '备份配置',
    'setting.backupDesc': '导出当前配置为 JSON 文件',
    'setting.restore': '恢复配置',
    'setting.restoreDesc': '从 JSON 文件导入配置',
    'btn.export': '导出',
    'btn.import': '导入',
    'label.anonymize': '脱敏',
    'status.exporting': '导出中...',
    'status.exportOk': '配置导出成功！',
    'status.exportFail': '导出失败：',
    'status.importing': '导入中...',
    'status.importOk': '配置导入成功！',
    'status.importFail': '导入失败：',
    'status.importInvalid': '无效的配置文件',
    'modal.importPreview': '导入预览',
    'modal.importConfirm': '应用此配置？',
    'btn.apply': '应用',
    'btn.cancel': '取消',
    'tab.performance': '性能',
  }
};

// A blocked or unavailable store must not stop the panel from loading. These
// first reads run before any module initializes, so an uncaught SecurityError
// here leaves a blank page rather than a degraded one. Every later storage use
// follows the same best-effort rule.
function readStorage(key) {
  try { return localStorage.getItem(key); } catch (_) { return null; }
}

function writeStorage(key, value) {
  try { localStorage.setItem(key, value); } catch (_) {}
}

function removeStorage(key) {
  try { localStorage.removeItem(key); } catch (_) {}
}

let currentLang = readStorage('routatic-proxy-lang') || 'en';
// Bumped by toggleLanguage, not a language name, so the history poll's
// render signature changes even if a switch is reverted within one tick.
let langEpoch = 0;

// localeTag is the formatting locale: the language this app is showing, not the
// one the browser happens to prefer. Two sources on one page produced an English
// interface with Chinese dates.
function localeTag() {
  return currentLang === 'zh' ? 'zh-CN' : 'en-US';
}

function t(key) {
  return (TRANSLATIONS[currentLang] && TRANSLATIONS[currentLang][key]) || key;
}

function applyTranslations() {
  // Update all data-i18n elements
  document.querySelectorAll('[data-i18n]').forEach(el => {
    const key = el.getAttribute('data-i18n');
    el.textContent = t(key);
  });
  // Update placeholder attributes for inputs
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
    const key = el.getAttribute('data-i18n-placeholder');
    el.placeholder = t(key);
  });
  document.querySelectorAll('[data-i18n-aria-label]').forEach(el => {
    el.setAttribute('aria-label', t(el.getAttribute('data-i18n-aria-label')));
  });
  // Tooltips written in markup (e.g. the Performance Health header) follow the
  // language too; title="..." with data-i18n-title is rewritten here.
  document.querySelectorAll('[data-i18n-title]').forEach(el => {
    el.title = t(el.getAttribute('data-i18n-title'));
  });
  // Update <option> labels (data-i18n-option)
  document.querySelectorAll('[data-i18n-option]').forEach(el => {
    const key = el.getAttribute('data-i18n-option');
    el.textContent = t(key);
  });
  // The language toggle's own name and label are translated through its
  // attributes; the visible text (which names the language you would switch
  // to) stays t('lang.toggle').
  const langBtn = document.getElementById('btn-lang-toggle');
  if (langBtn) {
    const label = t('lang.toggle');
    if (langBtn.textContent !== label) langBtn.textContent = label;
    langBtn.setAttribute('aria-label', t('lang.switchLabel'));
  }
  window.CustomSelect?.syncAll();
  window.HistoryDateRange?.syncLabel();
  AnalyticsModule?.syncDateRange?.();
  // A visible stale badge is not a data-i18n node; rewrite it here so a
  // language switch does not leave the old language on screen until the next
  // poll transition.
  const staleBadge = document.getElementById('conn-stale');
  if (staleBadge && !staleBadge.hidden) {
    const secs = CONN.lastOk ? Math.round((Date.now() - CONN.lastOk) / 1000) : null;
    staleBadge.textContent = t('status.stale');
    staleBadge.title = secs != null ? t('status.staleFor').replace('{secs}', secs) : '';
  }
  // The test dialog's option text is built on open; re-render it so an open
  // dialog follows a language switch too.
  // Only re-render a list that has been populated: an untouched module would
  // replace its placeholder with "no models available".
  if (typeof TestModule !== 'undefined'
      && (TestModule.catalogModels?.length || TestModule.catalogError)) {
    TestModule.renderPlatforms();
    TestModule.renderModels();
  }
  // The palette filters on label text, so a language switch changes which
  // commands match the query that is already typed.
  if (commandPaletteOpen) updateCommandList(commandInput?.value || '');
  // The active-site note is composed here, not in markup, so it has to be
  // rewritten rather than left in the previous language until the next poll.
  if (lastActiveSiteNote !== null) renderActiveSiteNote(lastActiveSiteNote);
}

function toggleLanguage() {
  langEpoch++;
  currentLang = currentLang === 'en' ? 'zh' : 'en';
  writeStorage('routatic-proxy-lang', currentLang);
  document.documentElement.lang = currentLang;
  applyTranslations();
  // Re-render dynamic content
  renderModelList(lastModelCounts);
  renderHistory();
  renderHistoryPager();
  // The summary notes and breakdown rows carry translated text rendered by
  // script (the token split, the unknown-cost coverage, the "unknown" label);
  // data-i18n does not reach them, so a language switch redraws them here
  // rather than waiting for the next poll to notice the language change.
  if (lastHistorySummary) renderHistorySummary(lastHistorySummary);
  PerfModule.render();
  // Analytics charts and distributions carry inline strings; reload them
  // so they pick up the new language instead of keeping stale ones.
  if (activeTab === 'analytics') AnalyticsModule.load(true);
  QuotaModule.render();
  QuotaModule.renderLocalUsage();
  FallbackModule.renderChain();
  FingerprintModule.renderBank();
  FingerprintModule.render();
  updateConfigChangeCount();
  loadChannelCatalog();
  // The channel filter's own labels are translated text, so a language switch
  // has to rebuild them rather than leave the previous language in place.
  syncChannelFilter();
  if (lastOverviewView) renderOverviewUsage(lastOverviewView.data, lastOverviewView.trend, lastOverviewView.latency);
  if (lastOverviewGlance) renderOverviewGlance();
}

// The shortcut hints are written for macOS (⌘K, ⌘F, ⌘1…⌘8) because that is
// the platform the palette's labels were authored on, but the handler accepts
// Ctrl as well. On Windows/Linux the glyph is meaningless, so the same hints
// read Ctrl+K / Ctrl+F / Ctrl+1 instead.
function localizeShortcutHints() {
  const nav = typeof navigator === 'undefined' ? {} : navigator;
  const platform = (nav.userAgentData && nav.userAgentData.platform) || nav.platform || '';
  if (/mac|iphone|ipad|ipod/i.test(platform)) return;
  const swap = value => String(value).replace(/⌘/g, 'Ctrl+');
  document.querySelectorAll('kbd, .history-shortcut, #btn-command-palette').forEach(el => {
    el.textContent = swap(el.textContent);
  });
  ['btn-header-search', 'btn-command-palette'].forEach(id => {
    const el = document.getElementById(id);
    if (el && el.title) el.title = swap(el.title);
  });
  document.querySelectorAll('[aria-keyshortcuts]').forEach(el => {
    el.setAttribute('aria-keyshortcuts', el.getAttribute('aria-keyshortcuts').replace(/Meta\+/g, 'Control+'));
  });
}

// Apply translations on load
document.addEventListener('DOMContentLoaded', () => {
  document.documentElement.lang = currentLang;
  applyTranslations();
  localizeShortcutHints();
  const exportBtn = document.getElementById('history-export');
  if (exportBtn) exportBtn.addEventListener('click', exportHistoryCSV);
});

// Theme has three states, not two: following the system, or pinned light/dark.
//
// Two states was a dead end - the first toggle wrote a value, and from then on
// the page ignored the system for good, with no way back short of clearing site
// data. "Follow the system" is the default and has to stay reachable, so the
// absent key *is* that state and the cycle returns to it.
//
// What the button points at next is spelled out in the title, because an
// icon-only control cannot show which of three states it is in.
const THEME_KEY = 'routatic-proxy-theme';
const THEME_SYSTEM = 'system';

// The last choice made in this page. With storage blocked the write below is
// a no-op, and without this the button would recompute the same "next" mode
// on every click and appear inert.
let themeChoice = null;

function themeMode() {
  const saved = readStorage(THEME_KEY);
  if (saved === 'light' || saved === 'dark') return saved;
  return themeChoice || THEME_SYSTEM;
}

// What the page is actually showing. In system mode there is deliberately no
// data-theme attribute, so the CSS media query decides and a system change
// repaints without JavaScript running at all.
function applyThemeMode() {
  const mode = themeMode();
  if (mode === THEME_SYSTEM) delete document.documentElement.dataset.theme;
  else document.documentElement.dataset.theme = mode;
  syncThemeControl();
}

function cycleTheme() {
  const mode = themeMode();
  const next = mode === THEME_SYSTEM ? 'light' : (mode === 'light' ? 'dark' : THEME_SYSTEM);
  themeChoice = next === THEME_SYSTEM ? null : next;
  if (next === THEME_SYSTEM) removeStorage(THEME_KEY);
  else writeStorage(THEME_KEY, next);
  applyThemeMode();
}

function syncThemeControl() {
  const mode = themeMode();
  const showing = getComputedStyle(document.documentElement).colorScheme === 'light' ? 'light' : 'dark';
  const next = mode === THEME_SYSTEM ? 'light' : (mode === 'light' ? 'dark' : THEME_SYSTEM);
  const modeLabel = mode === THEME_SYSTEM ? t('theme.modeSystem') : (mode === 'light' ? t('theme.modeLight') : t('theme.modeDark'));
  const nextLabel = next === THEME_SYSTEM ? t('theme.system')
    : (next === 'light' ? t('theme.light') : t('theme.dark'));
  const button = document.getElementById('btn-theme-toggle');
  // Stated as "now / next" because three states cannot be shown by an icon that
  // has two drawings.
  const described = t('theme.described').replace('{mode}', modeLabel).replace('{next}', nextLabel);
  button.setAttribute('data-theme-mode', mode);
  button.setAttribute('title', described);
  button.setAttribute('aria-label', described);
  // The label span keeps the plain action, so the visible text stays short.
  const label = document.getElementById('theme-action');
  label.dataset.i18n = next === THEME_SYSTEM ? 'theme.system' : (next === 'light' ? 'theme.light' : 'theme.dark');
  label.textContent = nextLabel;
  // A hairline marker shows the pinned state at a glance; the icon alone cannot.
  document.documentElement.dataset.themeMode = mode;
}

document.addEventListener('DOMContentLoaded', () => {
  applyThemeMode();
  document.getElementById('btn-theme-toggle').addEventListener('click', cycleTheme);
  // In system mode the CSS query already repaints; this only refreshes the
  // button's own wording so it does not describe the state the user just left.
  window.matchMedia('(prefers-color-scheme: light)').addEventListener('change', syncThemeControl);
});

/* ── Themed form controls ─────────────────────────────────────── */
window.CustomSelect = {
  instances: new Map(),

  init() {
    document.querySelectorAll('select').forEach(select => this.enhance(select));
    document.addEventListener('pointerdown', event => {
      if (!event.target.closest('.theme-select')) this.closeAll();
    });
  },

  enhance(select) {
    if (this.instances.has(select)) return;
    const wrapper = document.createElement('div');
    wrapper.className = 'theme-select';
    if (select.classList.contains('flex-1')) wrapper.classList.add('theme-select-flex');
    if (select.classList.contains('w-full')) wrapper.classList.add('theme-select-full');
    // A select that ships hidden gets a hidden wrapper. The enhancement replaces
    // the native control with a button, so hiding only the select would leave the
    // button standing where the select was meant to be absent - and the code that
    // reveals such a control later runs before this enhancement exists, so it has
    // no wrapper to reveal. Carrying the state across at enhance time is what
    // makes "hidden until revealed" work for any control, not just one.
    wrapper.hidden = select.hidden;
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'theme-select-trigger';
    button.setAttribute('aria-haspopup', 'listbox');
    button.setAttribute('aria-expanded', 'false');
    const label = document.createElement('span');
    label.className = 'theme-select-label';
    const chevron = document.createElement('span');
    chevron.className = 'theme-select-chevron';
    chevron.setAttribute('aria-hidden', 'true');
    chevron.textContent = '⌄';
    button.append(label, chevron);
    const list = document.createElement('div');
    list.className = 'theme-select-list';
    list.setAttribute('role', 'listbox');
    list.hidden = true;
    select.parentNode.insertBefore(wrapper, select);
    wrapper.append(button, list, select);
    select.classList.add('native-select-source');
    select.tabIndex = -1;
    select.setAttribute('aria-hidden', 'true');
    const state = { select, wrapper, button, label, list };
    this.instances.set(select, state);
    select.addEventListener('change', () => this.sync(select));
    button.addEventListener('click', () => this.toggle(state));
    button.addEventListener('keydown', event => {
      if (['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) {
        event.preventDefault();
        this.open(state, event.key === 'ArrowUp' || event.key === 'End');
      } else if (event.key === 'Escape') {
        this.close(state);
      }
    });
    list.addEventListener('keydown', event => this.onListKeydown(event, state));
    new MutationObserver(() => this.render(state)).observe(select, {
      childList: true, subtree: true, characterData: true, attributes: true,
    });
    this.render(state);
  },

  render(state) {
    const { select, list } = state;
    list.replaceChildren();
    Array.from(select.options).forEach((option, index) => {
      const item = document.createElement('button');
      item.type = 'button';
      item.className = 'theme-select-option';
      item.setAttribute('role', 'option');
      item.dataset.index = String(index);
      item.textContent = option.textContent;
      item.disabled = option.disabled;
      // A disabled choice has to say why. The native title is where that reason
      // lives, but a title on a disabled button never renders a tooltip, so the
      // option would read as inert for no visible cause. Copy the title for the
      // pointer case and append the text so the reason is readable in the list.
      if (option.title) {
        item.title = option.title;
        item.setAttribute('aria-description', option.title);
        if (option.disabled) {
          const why = document.createElement('span');
          why.className = 'theme-select-option-why';
          why.textContent = option.title;
          item.append(why);
        }
      }
      item.addEventListener('click', () => {
        select.selectedIndex = index;
        select.dispatchEvent(new Event('change', { bubbles: true }));
        this.close(state);
        state.button.focus();
      });
      list.append(item);
    });
    this.sync(select);
  },

  sync(select) {
    const state = this.instances.get(select);
    if (!state) return;
    const option = select.options[select.selectedIndex];
    state.label.textContent = option?.textContent || '';
    state.button.disabled = select.disabled;
    // Announce the field and its current value. Naming the button only after
    // the field hid the selection from assistive technology.
    const fieldName = select.getAttribute('aria-label')
      || (select.labels && select.labels[0] ? select.labels[0].textContent.trim() : '');
    const value = state.label.textContent;
    state.button.setAttribute('aria-label', fieldName && value ? fieldName + ': ' + value : (fieldName || value));
    state.list.querySelectorAll('[role="option"]').forEach((item, index) => {
      const selected = index === select.selectedIndex;
      item.setAttribute('aria-selected', String(selected));
      item.classList.toggle('selected', selected);
    });
  },

  syncAll() {
    this.instances.forEach((_, select) => this.sync(select));
  },

  toggle(state) {
    if (state.list.hidden) this.open(state); else this.close(state);
  },

  open(state, focusLast = false) {
    this.closeAll(state);
    state.list.hidden = false;
    // Panels near the viewport bottom (e.g. the history pager) would overflow
    // below the fold; flip them above the trigger when there is room.
    const trigger = state.button.getBoundingClientRect();
    const panelH = state.list.getBoundingClientRect().height;
    if (trigger.bottom + panelH + 5 > window.innerHeight && trigger.top - panelH - 5 > 0) {
      state.list.style.top = 'auto';
      state.list.style.bottom = 'calc(100% + 5px)';
    } else {
      state.list.style.top = 'calc(100% + 5px)';
      state.list.style.bottom = 'auto';
    }
    state.wrapper.classList.add('open');
    state.button.setAttribute('aria-expanded', 'true');
    const options = [...state.list.querySelectorAll(':scope > button:not(:disabled)')];
    const selected = state.list.querySelector('[aria-selected="true"]:not(:disabled)');
    (focusLast ? options.at(-1) : selected || options[0])?.focus();
  },

  close(state) {
    state.list.hidden = true;
    state.wrapper.classList.remove('open');
    state.button.setAttribute('aria-expanded', 'false');
  },

  closeAll(except) {
    this.instances.forEach(state => { if (state !== except) this.close(state); });
  },

  onListKeydown(event, state) {
    const options = [...state.list.querySelectorAll(':scope > button:not(:disabled)')];
    const index = options.indexOf(document.activeElement);
    if (event.key === 'Escape') {
      event.preventDefault();
      this.close(state);
      state.button.focus();
      return;
    }
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      document.activeElement?.click();
      return;
    }
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? options.length - 1 :
      event.key === 'ArrowDown' ? Math.min(options.length - 1, index + 1) :
      event.key === 'ArrowUp' ? Math.max(0, index - 1) : -1;
    if (next >= 0) {
      event.preventDefault();
      options[next]?.focus();
    }
  },
};

window.HistoryDateRange = {
  init() {
    this.root = document.getElementById('history-date-range');
    this.trigger = document.getElementById('history-date-trigger');
    this.popover = document.getElementById('history-date-popover');
    this.start = document.getElementById('history-start');
    this.end = document.getElementById('history-end');
    this.startDisplay = document.getElementById('history-start-display');
    this.endDisplay = document.getElementById('history-end-display');
    if (!this.root) return;
    this.trigger.addEventListener('click', () => this.toggle());
    document.getElementById('history-date-apply')?.addEventListener('click', () => this.apply());
    document.getElementById('history-date-clear')?.addEventListener('click', () => this.clear(true));
    document.getElementById('history-date-cancel')?.addEventListener('click', () => this.close());
    document.getElementById('history-through-today')?.addEventListener('change', () => syncDateRangeEnd('history'));
    this.root.querySelectorAll('[data-days]').forEach(button => {
      button.addEventListener('click', () => this.preset(Number(button.dataset.days)));
    });
    document.addEventListener('pointerdown', event => {
      if (!event.target.closest('#history-date-range')) this.close();
    });
    this.popover.addEventListener('keydown', event => {
      if (event.key === 'Escape') {
        event.preventDefault();
        this.close();
        this.trigger.focus();
      }
    });
    this.syncFromHidden();
  },

  toggle() {
    if (this.popover.hidden) this.open(); else this.close();
  },

  open() {
    this.syncFromHidden();
    this.popover.hidden = false;
    this.trigger.setAttribute('aria-expanded', 'true');
    this.startDisplay.focus();
  },

  close() {
    if (!this.popover) return;
    this.popover.hidden = true;
    this.trigger.setAttribute('aria-expanded', 'false');
  },

  apply() {
    const start = this.startDisplay.value.trim();
    const live = document.getElementById('history-through-today').checked;
    const end = resolvedEndDate(live ? 'today' : this.endDisplay.value.trim());
    const invalidStart = (live || !!start) && !validDateInput(start);
    const invalidEnd = (!!end && !validDateInput(end)) || (!!start && !!end && start > end);
    this.startDisplay.classList.toggle('invalid', invalidStart);
    this.endDisplay.classList.toggle('invalid', invalidEnd);
    this.startDisplay.setAttribute('aria-invalid', String(invalidStart));
    this.endDisplay.setAttribute('aria-invalid', String(invalidEnd));
    const error = document.getElementById('history-date-error');
    error.hidden = !invalidStart && !invalidEnd;
    error.textContent = error.hidden ? '' : t('filter.invalidDates');
    if (!error.hidden) return;
    this.start.value = start;
    this.end.value = live ? 'today' : end;
    this.start.dispatchEvent(new Event('change', { bubbles: true }));
    this.end.dispatchEvent(new Event('change', { bubbles: true }));
    this.syncLabel();
    this.close();
  },

  clear(notify) {
    this.start.value = '';
    this.end.value = '';
    this.syncFromHidden();
    this.close();
    if (notify) this.start.dispatchEvent(new Event('change', { bubbles: true }));
  },

  preset(days) {
    document.getElementById('history-through-today').checked = false;
    syncDateRangeEnd('history');
    const end = new Date();
    const start = new Date(end);
    start.setDate(start.getDate() - Math.max(0, days - 1));
    this.startDisplay.value = dateInputValue(start);
    this.endDisplay.value = dateInputValue(end);
    this.apply();
  },

  syncFromHidden() {
    if (!this.root) return;
    this.startDisplay.value = this.start.value;
    this.endDisplay.value = resolvedEndDate(this.end.value);
    document.getElementById('history-through-today').checked = this.end.value === 'today';
    syncDateRangeEnd('history');
    document.getElementById('history-date-error').hidden = true;
    for (const input of [this.startDisplay, this.endDisplay]) {
      input.classList.remove('invalid');
      input.setAttribute('aria-invalid', 'false');
    }
    this.syncLabel();
  },

  syncLabel() {
    const label = document.getElementById('history-date-label');
    if (!label) return;
    if (this.root) syncDateRangeEnd('history');
    const end = resolvedEndDate(this.end?.value);
    label.textContent = this.start?.value || end
      ? `${this.start.value || '…'} – ${this.end.value === 'today' ? `${t('filter.today')} (${end})` : end || '…'}`
      : t('filter.dateRange');
  },
};

document.addEventListener('DOMContentLoaded', () => {
  window.CustomSelect.init();
  window.HistoryDateRange.init();
});

/* global state */
let allHistory = [];
let lastModelCounts = {};
// Live circuit-breaker state per model, from /api/metrics. Null until the first
// poll answers, so the health row can tell "not fetched yet" from "no breakers".
let lastCircuitBreakers = null;

/* ── Performance Module ───────────────────────────────────────────── */

// The one place a known-sample success rate becomes a level. The Perf table and
// the Overview platform health strip banded the same quantity with their own
// copies of the thresholds, and the table contradicted itself within one row:
// its cell text called 92% an error while its health dot called it "ok". The
// thresholds now live here once.
//
// The two surfaces then map onto different vocabularies on purpose, and that is
// a design choice rather than a leftover: the table's dot resolves four levels
// (good/ok/warn/bad) because it sits next to the exact percentage, while the
// strip resolves three colours (ok/warn/crit) as a glanceable health signal.
// Each mapping below reproduces what its own surface already drew, so this
// change removes the duplicated literals without repainting anything.
function successLevel(pct) {
  if (pct == null || !Number.isFinite(Number(pct))) return { text: '', dot: 'unknown', level: 'unknown', grade: 'perf.gradeNone' };
  const p = Number(pct);
  if (p >= 99) return { text: 'success-rate', dot: 'good', level: 'ok', grade: 'perf.gradeGood' };
  // 95–99% is a blip, not a failure: painting it red made a 97% row read like
  // an outage, and 90–95% had its dot "ok" while the cell was already red.
  // Amber covers the whole warning band now; red starts where the dot does.
  if (p >= 95) return { text: 'warn-rate', dot: 'ok', level: 'warn', grade: 'perf.gradeFair' };
  if (p >= 90) return { text: 'warn-rate', dot: 'warn', level: 'warn', grade: 'perf.gradeFair' };
  if (p >= 70) return { text: 'error-rate', dot: 'warn', level: 'crit', grade: 'perf.gradePoor' };
  return { text: 'error-rate', dot: 'bad', level: 'crit', grade: 'perf.gradePoor' };
}

const PerfModule = {
  data: null,
  loadSeq: 0,
  request: null,
  query: '',
  error: '',
  sortField: 'count',
  sortDir: 'desc',
  timeRange: 'all',

  init() {
    const timeRangeSelect = document.getElementById('perf-time-range');
    if (timeRangeSelect) {
      timeRangeSelect.addEventListener('change', (e) => {
        this.timeRange = e.target.value;
        this.refresh();
      });
    }
    document.getElementById('perf-provider')?.addEventListener('change', () => this.refresh());
    document.getElementById('btn-refresh-perf')?.addEventListener('click', () => this.refresh());

    // The default sort (count, descending) is applied in render() from the
    // start; mark it on the header too so the arrow shows which column is
    // ordered before the first click.
    const markPerfSort = () => {
      document.querySelectorAll('.perf-table .sortable').forEach(th => {
        const selected = th.dataset.sort === this.sortField;
        th.classList.toggle('asc', selected && this.sortDir === 'asc');
        th.classList.toggle('desc', selected && this.sortDir === 'desc');
        th.setAttribute('aria-sort', selected ? (this.sortDir === 'asc' ? 'ascending' : 'descending') : 'none');
      });
    };
    this.markSort = markPerfSort;
    markPerfSort();
    document.querySelectorAll('.perf-table .sortable').forEach(th => {
      th.addEventListener('click', () => {
        const field = th.dataset.sort;
        if (this.sortField === field) {
          this.sortDir = this.sortDir === 'asc' ? 'desc' : 'asc';
        } else {
          this.sortField = field;
          this.sortDir = 'desc';
        }
        markPerfSort();
        this.render();
      });
    });
  },

  async refresh() {
    if (document.hidden || activeTab !== 'performance') return;
    const params = new URLSearchParams({range: this.timeRange});
    const provider = document.getElementById('perf-provider')?.value;
    if (provider) params.set('provider', provider);
    if (this.request && this.query === params.toString()) return;
    const seq = ++this.loadSeq;
    this.request?.abort();
    const controller = this.request = new AbortController();
    let timedOut = false;
    const timeout = setTimeout(() => { timedOut = true; controller.abort(); }, HEAVY_REQUEST_TIMEOUT_MS);
    if (this.query !== params.toString() || !this.data) {
      this.query = params.toString();
      this.data = null;
      this.error = '';
      this.render();
    }
    const errorEl = document.getElementById('perf-error');
    if (errorEl) errorEl.hidden = true;
    try {
      const data = await fetchJSON(`/api/perf/models?${params}`, {signal: controller.signal});
      if (seq !== this.loadSeq) return;
      if (data !== null && !Array.isArray(data)) throw new Error(t('data.invalid'));
      this.data = data || [];
      this.error = '';
      this.render();
    } catch (e) {
      if (seq !== this.loadSeq) return;
      // A timeout is not an error the reader can act on: the next poll (6s)
      // asks again and the server's own answer or timeout arrives with the
      // deadline above. Keep the table in its loading state rather than
      // replacing it with an error row, and say what happened in the banner.
      const message = timedOut ? t('data.timeout') : e.message;
      this.data = null;
      this.error = timedOut ? '' : message;
      this.render();
      if (errorEl) {
        errorEl.textContent = timedOut ? message : t('data.loadFail') + message;
        errorEl.hidden = false;
      }
      if (!timedOut) console.error('PerfModule refresh failed:', e);
    } finally {
      clearTimeout(timeout);
      controller.abort();
      if (seq === this.loadSeq) this.request = null;
    }
  },

  // breakerMark reads the live circuit state for this row's provider/model
  // (the same map the platform health band shows). Only a breaker that is open
  // or half-open is worth a mark here; a closed breaker is the silent norm and
  // the Health grade already speaks for the measured outcomes.
  breakerMark(row) {
    const state = (lastCircuitBreakers || {})[configModelKey({provider: row.provider, model_id: row.model})];
    if (state === 'open') return ` <span class="perf-breaker is-open" title="${escapeHtml(t('health.breakerOpen'))}">${escapeHtml(t('health.breakerOpen'))}</span>`;
    if (state === 'half_open') return ` <span class="perf-breaker is-half" title="${escapeHtml(t('health.breakerHalf'))}">${escapeHtml(t('health.breakerHalf'))}</span>`;
    return '';
  },

  render() {
    const tbody = document.getElementById('perf-tbody');
    if (!tbody) return;

    if (!this.data || this.data.length === 0) {
      const key = this.data ? 'empty.noData' : this.error ? 'detail.unavailable' : 'data.loading';
      tbody.innerHTML = '<tr><td colspan="8" class="empty-state">' + (this.data ? emptyStateContent(key, 'perf.emptyHint') : t(key)) + '</td></tr>';
      this.renderSummary(null);
      return;
    }

    const sorted = [...this.data].sort((a, b) => {
      const value = row => this.sortField === 'success_rate'
        ? (row.success != null && row.failed != null && row.success + row.failed > 0 ? row.success / (row.success + row.failed) : -1)
        : row[this.sortField];
      let aVal = value(a);
      let bVal = value(b);
      if (aVal == null) aVal = 0;
      if (bVal == null) bVal = 0;
      if (typeof aVal === 'string') aVal = aVal.toLowerCase();
      if (typeof bVal === 'string') bVal = bVal.toLowerCase();
      if (aVal < bVal) return this.sortDir === 'asc' ? -1 : 1;
      if (aVal > bVal) return this.sortDir === 'asc' ? 1 : -1;
      return 0;
    });

    const rowsHtml = sorted.map(row => {
      const known = row.success != null && row.failed != null ? Number(row.success) + Number(row.failed) : 0;
      const successRate = known > 0 ? (row.success / known * 100).toFixed(1) : null;
      // Latency columns are labelled without a unit because they hold a
      // duration (fmtDuration: "45 ms" / "37.2 s"), which keeps the table and
      // the P50/P90/P99 figure strip above it in the same vocabulary.
      const latency = value => row.count > 0 ? escapeHtml(fmtDuration(value)) : '—';
      const level = successLevel(successRate);
      return `
        <tr data-provider="${escapeHtml(row.provider || '')}" data-model="${escapeHtml(row.model || '')}" class="drill-row" tabindex="0" title="${escapeHtml(t('overview.drillHint'))}">
          <td class="perf-model">${escapeHtml(row.model)}<br><small>${escapeHtml(providerLabel(row.provider))}</small></td>
          <td>${fmt(row.count)}</td>
          <td class="${successLevel(successRate).text}">${successRate == null ? '—' : successRate + '%'}</td>
          <td class="${this.getLatencyClass(row.avg_ms)}">${latency(row.avg_ms)}</td>
          <td class="${this.getLatencyClass(row.p50_ms)}">${latency(row.p50_ms)}</td>
          <td class="${this.getLatencyClass(row.p90_ms)}">${latency(row.p90_ms)}</td>
          <td class="${this.getLatencyClass(row.p99_ms)}">${latency(row.p99_ms)}</td>
          <td><span class="perf-health" title="${escapeHtml(t('perf.healthLabel'))}"><span class="success-dot success-${level.dot}" aria-hidden="true"></span>${escapeHtml(t(level.grade))}</span>${this.breakerMark(row)}</td>
        </tr>
      `;
    }).join('');
    // Polled every 6s; the rows are drill-down buttons, so an identical answer
    // must not replace them and drop keyboard focus.
    if (tbody.innerHTML !== rowsHtml) tbody.innerHTML = rowsHtml;
    this.renderSummary(sorted);
  },

  // renderSummary rolls the per-model rows up into one line of figures. It is
  // computed from the same response rather than a second endpoint: the
  // Performance page's request count is pinned (one /api/perf/models call), and
  // the aggregate is just a sum of the rows already in hand. Weighted by sample
  // count for latency, summed for success/failed.
  //
  // The percentile strip (P50/P90/P99) used to be a static glossary with no
  // figures. It now shows the sample-weighted percentile of the per-model
  // percentiles (nearest rank over the rows, weighted by sample count): an
  // estimate rolled up from the rows on screen, not a pooled percentile of
  // every raw sample - the per-sample durations are not kept.
  renderSummary(rows) {
    const root = document.getElementById('perf-summary');
    const guide = document.getElementById('perf-guide');
    if (!root) return;
    if (!rows || !rows.length) {
      root.hidden = true;
      if (root.innerHTML !== '') root.innerHTML = '';
      if (guide) { guide.hidden = true; if (guide.innerHTML !== '') guide.innerHTML = ''; }
      return;
    }
    let samples = 0, success = 0, failed = 0, latencyWeighted = 0;
    for (const r of rows) {
      const count = Number(r.count || 0);
      samples += count;
      success += Number(r.success || 0);
      failed += Number(r.failed || 0);
      latencyWeighted += count * Number(r.avg_ms || 0);
    }
    const known = success + failed;
    const rate = known > 0 ? success / known * 100 : null;
    const avg = samples > 0 ? Math.round(latencyWeighted / samples) : null;
    const level = successLevel(rate);
    root.hidden = false;
    const summaryHtml = `
      <div class="perf-summary-cell"><span class="metric-label">${escapeHtml(t('perf.modelsCount'))}</span><strong>${fmt(rows.length)}</strong></div>
      <div class="perf-summary-cell"><span class="metric-label">${escapeHtml(t('perf.samples'))}</span><strong>${fmt(samples)}</strong></div>
      <div class="perf-summary-cell"><span class="metric-label">${escapeHtml(t('history.successRate'))}</span><strong class="${level.text}">${rate == null ? '—' : rate.toFixed(1) + '%'}</strong></div>
      <div class="perf-summary-cell"><span class="metric-label">${escapeHtml(t('perf.weightedAvg'))}</span><strong class="${this.getLatencyClass(avg)}">${avg == null ? '—' : escapeHtml(fmtDuration(avg))}</strong></div>
    `;
    if (root.innerHTML !== summaryHtml) root.innerHTML = summaryHtml;
    if (guide) {
      const p50 = this.weightedPercentile(rows, 'p50_ms');
      const p90 = this.weightedPercentile(rows, 'p90_ms');
      const p99 = this.weightedPercentile(rows, 'p99_ms');
      guide.hidden = false;
      const guideHtml = [
        ['P50', p50, 'perf.p50Hint'],
        ['P90', p90, 'perf.p90Hint'],
        ['P99', p99, 'perf.p99Hint'],
      ].map(([label, value, hint]) => `
        <div><strong>${label}</strong><b class="perf-guide-value">${value == null ? '—' : escapeHtml(fmtDuration(value))}</b><span>${escapeHtml(t(hint))}</span></div>
      `).join('');
      if (guide.innerHTML !== guideHtml) guide.innerHTML = guideHtml;
    }
  },

  // weightedPercentile picks the nearest-rank model figure: sort the rows by the
  // percentile column and walk until accumulated samples reach the rank. Rows
  // without a measured value are skipped, so one model with no samples cannot
  // drag the aggregate down.
  weightedPercentile(rows, key, q = null) {
    const frac = q ?? Number(String(key).replace(/\D/g, '')) / 100;
    const measured = (rows || []).filter(r => Number(r.count || 0) > 0 && r[key] != null && Number.isFinite(Number(r[key])));
    const total = measured.reduce((sum, r) => sum + Number(r.count || 0), 0);
    if (!total) return null;
    const sorted = [...measured].sort((a, b) => Number(a[key]) - Number(b[key]));
    const target = frac * total;
    let seen = 0;
    for (const r of sorted) {
      seen += Number(r.count || 0);
      if (seen >= target) return Number(r[key]);
    }
    return Number(sorted[sorted.length - 1][key]);
  },

  // Latency figures are informational: a 35-55 s average is normal for these
  // upstreams and the old 1s/2s "slow" band painted almost every cell red.
  // The health dot already carries outcome state, so figures stay neutral.
  getLatencyClass(ms) {
    if (ms == null) return '';
    return 'latency-cell';
  }
};

/* ── Tab switching (hash-routed) ───────────────────────────────── */
// activateTab shows the named tab and keeps the URL hash in sync so each
// panel is deep-linkable / resumable (#overview, #analytics, #history, ...).
function activateTab(name) {
  const tabs = [...document.querySelectorAll('.tab')];
  const tabEl = tabs.find(tab => tab.dataset.tab === name);
  const panel = document.getElementById('tab-' + name);
  if (!tabEl || !panel) return;
  if (name !== activeTab) cancelTabRequests(activeTab);
  document.querySelectorAll('.chart-tip').forEach(tip => { tip.style.display = 'none'; });
  tabs.forEach(tab => {
    tab.classList.toggle('active', tab === tabEl);
    tab.setAttribute('aria-current', tab === tabEl ? 'page' : 'false');
  });
  document.querySelectorAll('.tab-content').forEach(c => {
    c.classList.remove('active');
    // display:none already hides the panel visually; aria-hidden keeps a
    // screen reader from walking into the inactive tabs' controls, and it
    // must be false (not absent) on the shown panel so a switch restores it.
    c.setAttribute('aria-hidden', c === panel ? 'false' : 'true');
  });
  tabEl.scrollIntoView?.({block: 'nearest', inline: 'nearest'});
  panel.classList.add('active');
  const heading = document.getElementById('active-page-title');
  heading.dataset.i18n = 'tab.' + name;
  heading.textContent = t('tab.' + name);
  activeTab = name;
  // The address bar follows the page. This lives here rather than at the click
  // handler because the tab is also switched programmatically - opening a
  // provider's settings section, jumping to history - and those paths have to
  // keep the URL truthful too. syncViewHash is a no-op when the hash already
  // names this tab, so the hashchange handler cannot loop through it.
  syncViewHash();
  refreshVisibleTab();
}

document.querySelectorAll('.tab').forEach(tab => {
  tab.addEventListener('click', () => {
    activateTab(tab.dataset.tab);
    syncViewState();
  });
  tab.addEventListener('keydown', event => {
    const tabs = [...document.querySelectorAll('.tab')];
    const index = tabs.indexOf(tab);
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? tabs.length - 1
      : ['ArrowRight', 'ArrowDown'].includes(event.key) ? (index + 1) % tabs.length
      : ['ArrowLeft', 'ArrowUp'].includes(event.key) ? (index + tabs.length - 1) % tabs.length : -1;
    if (next < 0) return;
    event.preventDefault();
    tabs[next].focus();
    tabs[next].click();
  });
});

/* ── View state in the URL ─────────────────────────────────────── */
// A view is the active tab *and* the filters that decide what it shows, so the
// whole of it goes in the hash: a view can be linked, survive a reload, and be
// reached with the browser's back button. Only the tab name used to be
// routable, so paging into history and then pressing back left the tab instead
// of stepping back one page.
//
// Several controls drive one concept - the platform filter appears on five tabs
// - so a key binds a list of element ids and a selection updates them together.
const VIEW_CONTROLS = {
  platform: ['provider-filter', 'overview-provider', 'perf-provider', 'analytics-provider', 'quota-provider'],
  // The history and analytics date ranges are separate keys because they are
  // separate controls with different defaults - history starts unbounded, the
  // analytics view opens on the last seven days. Sharing one key made the
  // analytics default the history view's range on every link.
  from: ['history-start'],
  to: ['history-end'],
  afrom: ['analytics-start'],
  ato: ['analytics-end'],
  q: ['history-search'],
  model: ['model-filter'],
  status: ['status-filter'],
  streaming: ['streaming-filter'],
  cost: ['cost-source-filter'],
  mintok: ['min-tokens-filter'],
  scenario: ['scenario-filter'],
  size: ['history-page-size'],
  days: ['quota-local-days'],
  range: ['perf-time-range'],
};

// Set while a hash is being applied. Assigning a control's value is silent, but
// the change event dispatched to trigger its handler is not, and without this
// the hash would be rewritten while it is being read.
let suppressViewStateSync = false;

// null follows the active site; an empty string explicitly selects all
// platforms. A named platform is a deliberate filter, not a routing change.
let viewPlatformPinned = null;

// Capture before restoring the URL. Hidden inputs reflect .value back into
// .defaultValue, so their live defaultValue cannot serve as a stable baseline.
const viewDefaults = new Map();

function captureViewDefaults() {
  for (const ids of Object.values(VIEW_CONTROLS)) {
    for (const id of ids) {
      const el = document.getElementById(id);
      if (el) viewDefaults.set(id, el.value ?? '');
    }
  }
}

function controlIsDefault(id, el) {
  return el.value === defaultControlValue(id, el);
}

// A default is only usable when it is actually known. A <select> always has
// one - its first option, or the one marked selected. An input has one only if
// boot captured it; resetting an input to an invented empty value would wipe a
// range the panel computed for itself.
function controlHasDefault(id, el) {
  return el.tagName === 'SELECT' || viewDefaults.has(id);
}

function defaultControlValue(id, el) {
  if (lastActiveSite && VIEW_CONTROLS.platform.includes(id)
      && [...el.options].some(option => option.value === lastActiveSite && !option.disabled)) {
    return lastActiveSite;
  }
  return viewDefaults.get(id) ?? el.defaultValue ?? '';
}

function setViewPlatform(value) {
  const selects = VIEW_CONTROLS.platform.map(id => document.getElementById(id)).filter(Boolean);
  if (value && !selects.some(select => [...select.options].some(option => option.value === value && !option.disabled))) {
    value = null;
  }
  viewPlatformPinned = value;
  const changed = [];
  const suppressed = suppressViewStateSync;
  suppressViewStateSync = true;
  try {
    for (const select of selects) {
      const fallback = defaultControlValue(select.id, select);
      const choice = value ?? fallback;
      // Statistics offer "all"; account billing still needs a concrete site.
      const next = [...select.options].some(option => option.value === choice && !option.disabled) ? choice : fallback;
      if (select.value === next) continue;
      select.value = next;
      changed.push(select);
    }
    for (const select of changed) select.dispatchEvent(new Event('change', {bubbles: true}));
  } finally {
    suppressViewStateSync = suppressed;
  }
  window.CustomSelect?.syncAll();
}

// VIEW_STATE_KEY names the localStorage entry holding the reader's view choices.
//
// These are preferences, not navigation: the panel is a tool the same person
// reopens, and a filter that resets on every reload is one they have to re-apply
// every time. They used to live in the URL hash, which made a shared link drag
// someone else's filters along with it and grew the address bar with state
// nobody reads. The tab name stays in the hash - that one is navigation, and
// deep links into a page are worth keeping.
const VIEW_STATE_KEY = 'routatic-proxy-view-state';

// readSavedView returns the stored view, or an empty object. A corrupt or
// unavailable store must not stop the panel from loading: the defaults are a
// perfectly good view.
function readSavedView() {
  try {
    const raw = localStorage.getItem(VIEW_STATE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw);
    return parsed && typeof parsed === 'object' ? parsed : {};
  } catch (_) {
    return {};
  }
}

function writeSavedView(view) {
  try {
    localStorage.setItem(VIEW_STATE_KEY, JSON.stringify(view));
  } catch (_) {
    // Private mode, a full quota, or a blocked origin. Losing the preference is
    // recoverable; throwing here would break the interaction that triggered it.
  }
}

// viewStateParams adapts the stored object to the same read interface the URL
// used to provide, so the restore code did not have to be rewritten twice.
function viewStateParams(saved) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(saved || {})) {
    if (value !== undefined && value !== null && value !== '') params.set(key, String(value));
  }
  return params;
}

// buildViewState serialises the current view. A value is written only when its
// control differs from its default, so the store holds the reader's choices
// rather than the panel's own opening state.
function buildViewState() {
  const state = {};
  for (const [key, ids] of Object.entries(VIEW_CONTROLS)) {
    if (key === 'platform' && viewPlatformPinned !== null) {
      // An empty pinned value is a real choice ("all platforms"), not an
      // absent one. Persist it as a sentinel: the empty string is dropped by
      // viewStateParams and would read back as "follow the active site".
      state[key] = viewPlatformPinned === '' ? 'all' : viewPlatformPinned;
      continue;
    }
    for (const id of ids) {
      const el = document.getElementById(id);
      if (el && el.value && !controlIsDefault(id, el)) {
        state[key] = el.value;
        break;
      }
    }
  }
  // A dynamic end must not turn a chosen start into a moving boot default.
  for (const [from, to] of [['from', 'to'], ['afrom', 'ato']]) {
    if (state[to] === 'today') {
      state[from] = document.getElementById(VIEW_CONTROLS[from][0]).value;
    }
  }
  if (historyPage > 1) state.page = String(historyPage);
  if (currentSort.field !== 'start_time') state.sort = currentSort.field;
  if (currentSort.dir !== 'desc') state.dir = currentSort.dir;
  // The Fallback tab's platform filter is its own key: it narrows a model list,
  // not the history or analytics views, and sharing the global `platform` key
  // would apply one choice to both.
  if (FallbackModule.platformFilter) state.fplatform = FallbackModule.platformFilter;
  if (FallbackModule.pickerSearch) state.fsearch = FallbackModule.pickerSearch;
  if (historyHiddenColumns.size) state.hcols = [...historyHiddenColumns].join(',');
  // The overview's 7/30/90-day range is a reader preference like the filters;
  // it is not a VIEW_CONTROLS entry because it is not a <select> value.
  if (overviewDays !== 7) state.odays = String(overviewDays);
  return state;
}

// syncViewState persists the current view. Called on every change; the store is
// small and a read-modify-write of one key is cheaper than tracking dirty flags.
// The history poll calls it every 3s via renderHistoryPager, so an unchanged
// serialized view skips the write; the signature is compared against what is
// actually in the store, so an external write or a failed one is never masked.
function syncViewState() {
  if (suppressViewStateSync) return;
  const state = buildViewState();
  const json = JSON.stringify(state);
  try {
    if (localStorage.getItem(VIEW_STATE_KEY) === json) return;
  } catch (_) {}
  writeSavedView(state);
}

// The tab name is the only thing in the URL. Keeping it there costs nothing and
// preserves deep links and the back button for page-level navigation.
function buildViewHash() {
  return '#' + (activeTab || 'overview');
}

function syncViewHash({replace = false} = {}) {
  const next = buildViewHash();
  if (next === (location.hash || '')) return;
  if (replace) history.replaceState(null, '', next);
  else location.hash = next;
}

function parseViewHash(hash) {
  const [name, query = ''] = (hash || '').replace(/^#/, '').split('?');
  return {name: name || 'overview', params: new URLSearchParams(query)};
}

// applyViewState restores the whole view and reports whether history needs
// reloading, including pagination/sort state that has no control of its own.
function applyViewState(saved) {
  const params = saved instanceof URLSearchParams ? saved : viewStateParams(saved);
  const before = historyQueryParams().toString();
  suppressViewStateSync = true;
  try {
    // 'all' is the persisted sentinel for the explicit "all platforms" choice;
    // absent means "follow the active site".
    setViewPlatform(params.has('platform')
      ? (params.get('platform') === 'all' ? '' : params.get('platform'))
      : null);
    // Restored here rather than in FallbackModule.loadConfig: the hash is read
    // once at boot, and the listing may not have arrived yet, so the module
    // decides when it can act on the value.
    // The search must be in place before applyPendingPlatform consumes it.
    FallbackModule.pendingSearch = params.get('fsearch') || '';
    FallbackModule.applyPendingPlatform(params.get('fplatform') || '');
    const changed = [];
    for (const [key, ids] of Object.entries(VIEW_CONTROLS)) {
      if (key === 'platform') continue;
      for (const id of ids) {
        const el = document.getElementById(id);
        if (!el) continue;
        // An absent parameter means the default, not "leave whatever is there":
        // stepping back from a link that named a filter to one that omits it has
        // to undo the choice, or the URL and the panel disagree about the view.
        const value = params.has(key) ? (params.get(key) || '')
          : controlHasDefault(id, el) ? defaultControlValue(id, el) : el.value;
        if (el.value === value) continue;
        el.value = value;
        changed.push(el);
      }
    }
    // Apply the whole range before notifying loaders, so neither request sees
    // a mixture of old and restored bounds.
    for (const el of changed) {
      const type = ['history-search', 'model-filter', 'scenario-filter'].includes(el.id) ? 'input' : 'change';
      el.dispatchEvent(new Event(type, {bubbles: true}));
    }
    historyPage = Math.max(1, Number(params.get('page')) || 1);
    setHistoryHiddenColumns(params.get('hcols') || '');
    // Overview range: only 7/30/90 exist; anything else falls back to 7.
    const savedDays = Number(params.get('odays'));
    overviewDays = [7, 30, 90].includes(savedDays) ? savedDays : 7;
    document.querySelectorAll('#overview-range button').forEach(button => {
      const on = Number(button.dataset.days) === overviewDays;
      button.classList.toggle('active', on);
      button.setAttribute('aria-pressed', String(on));
    });
    // A saved Tok/s column choice follows the new visible metric, not the legacy API average.
    const sort = params.get('sort');
    currentSort = {field: sort === 'tokens_per_second' ? 'generation_tokens_per_second' : (sort || 'start_time'), dir: params.get('dir') || 'desc'};
  } finally {
    suppressViewStateSync = false;
  }
  window.CustomSelect?.syncAll();
  window.HistoryDateRange?.syncFromHidden();
  syncHistorySort();
  return historyQueryParams().toString() !== before;
}

// Respond to back/forward and manual hash edits. The hash now carries only the
// tab name, so this moves between pages; the filters it used to restore live in
// localStorage and are applied once at boot.
window.addEventListener('hashchange', () => {
  const {name} = parseViewHash(location.hash);
  if (name !== activeTab) activateTab(name);
});

/* ── Polling ───────────────────────────────────────────────────── */
let activeTab = 'overview';
let overviewDays = 7;
let overviewBreakdownMetric = 'requests';
let lastOverviewView = null;
let overviewLoadSeq = 0;
let overviewRequest = null;
let overviewQuery = '';
// The live glance band (pulse chart + recent feed) has its own request and
// sequence. It is fed by the same compare=1 summary call as the KPIs - the
// server answers the small recent query before the wide windowed scan - so
// splitting the reads lets the feed and pulse land while the KPIs are still
// computing, without adding a request to the page.
let overviewGlanceSeq = 0;
let overviewGlanceQuery = '';
let lastOverviewGlance = null;
const PULSE_MINUTES = 30;
// Upper bound on how many history rows are rendered into the DOM at once.
// Keeps long-session history tables fast while the count reflects all rows.
const HISTORY_RENDER_LIMIT = 200;
// How many model rows a distribution panel ranks before truncating. Matches the
// history tab's breakdown depth so the same figure is ranked identically in both
// places, and bounds the panel's height on a many-model instance.
const MODEL_DISTRIBUTION_LIMIT = 5;
const DISPLAY_REQUEST_TIMEOUT_MS = 15000;
// Latency percentiles over a long window (30-day, 90-day, all-time) are the
// only dashboard answers that can take longer than the 15s display deadline:
// the server allows its own recompute 30s, so a client abort at 15s would
// discard an answer that is about to arrive and make the next poll start
// over. This deadline sits above the server's budget, so what the reader sees
// is the server's answer or its own timeout, never a bare abort.
const HEAVY_REQUEST_TIMEOUT_MS = 35000;

function cancelTabRequests(name) {
  if (name === 'settings') {
    runtimeConfigRequest?.abort();
    runtimeConfigRequest = null;
  }
  // A fingerprint run keeps going on the server while the reader is elsewhere;
  // its 1.5s result poll must not either. ensureLoaded() on the way back
  // resumes the poll for a still-running job.
  if (name === 'fingerprint') FingerprintModule.stopPolling();
  if (name === 'analytics') AnalyticsModule.cancel();
  if (name === 'quota') QuotaModule.cancel();
  if (name === 'performance') {
    PerfModule.loadSeq++;
    PerfModule.request?.abort();
    PerfModule.request = null;
  }
  if (name === 'overview') {
    overviewLoadSeq++;
    overviewRequest?.abort();
    overviewRequest = null;
    overviewGlanceSeq++;
  }
  if (name === 'history') {
    clearTimeout(historyRefreshTimer);
    historyRefreshTimer = null;
    historyLoadSeq++;
    historyRequest?.abort();
    historyRequest = null;
    channelSyncSeq++;
    channelRequest?.abort();
    channelRequest = null;
  }
}

function handleVisibilityChange() {
  if (document.hidden) {
    for (const tab of ['overview', 'performance', 'analytics', 'quota', 'history', 'settings', 'fingerprint']) cancelTabRequests(tab);
    cancelActiveSiteRequest();
    return;
  }
  applyActiveSite();
  refreshVisibleTab();
}
document.addEventListener('visibilitychange', handleVisibilityChange);

window.addEventListener('pagehide', () => {
  for (const tab of ['overview', 'performance', 'analytics', 'quota', 'history', 'settings', 'fingerprint']) cancelTabRequests(tab);
  serviceStatusRequest?.abort();
  serviceStatusRequest = null;
  catalogAgeRequest?.abort();
  catalogAgeRequest = null;
  channelCatalogRequest?.abort();
  channelCatalogRequest = null;
  cancelActiveSiteRequest();
});
window.addEventListener('pageshow', event => {
  // BFCache restores this JS heap without boot or a hashchange event.
  if (!event.persisted) return;
  activateTab(parseViewHash(location.hash).name);
  refreshCore();
  applyActiveSite();
  loadChannelCatalog();
});

// Automatic entry/resume is not a manual refresh that bypasses account caches.
function refreshVisibleTab() {
  if (document.hidden) return;
  if (activeTab === 'overview') return refreshOverviewUsage();
  if (activeTab === 'performance') return PerfModule.refresh();
  if (activeTab === 'analytics') return AnalyticsModule.load();
  if (activeTab === 'fingerprint') return FingerprintModule.ensureLoaded();
  if (activeTab === 'fallback') {
    FallbackModule.ensureLoaded();
    return refreshCurrentTab();
  }
  if (activeTab === 'settings' && !channelCatalogLoaded) {
    // Settings-only data (channel suggestions + diagnostics): read once when
    // the tab is first opened instead of on every boot for every page.
    loadChannelCatalog();
  }
  if (activeTab === 'quota') {
    // The account cache throttles itself, so opening the tab loads now instead
    // of showing placeholders until the next 3s poll.
    QuotaModule.tickCountdowns();
    return QuotaModule.load();
  }
  return refreshCurrentTab();
}

function startPolling() {
  // No refreshAll() here: the boot microtask (below, once modules exist) owns
  // the first refresh. Firing it synchronously ran history/analytics/overview
  // requests with the pre-boot tab and view state, which the view state then
  // aborted a moment later - the DevTools red 0 B rows on every load.
  PerfModule.init();
  // The active site is not a metric: it changes when an operator changes it,
  // which is rare, so it is polled slowly rather than with the 3s core loop.
  startActiveSitePolling();
  // Core metrics stay warm globally; tab-specific work only runs when visible.
  setInterval(refreshCore, 3000);
  setInterval(refreshCurrentTab, 3000);
  setInterval(() => {
    if (!document.hidden && activeTab === 'performance') PerfModule.refresh();
  }, 6000);
  // Running-time ticker for live feed rows on the overview.
  setInterval(() => {
    if (!document.hidden && activeTab === 'overview') updateLiveElapsed();
  }, 1000);
}

// Lightweight poll: metrics + catalog age only. Paused while the tab is
// hidden; the next tick after the tab becomes visible resumes it (the
// visibility handler refreshes the visible tab's own data immediately).
async function refreshCore() {
  if (document.hidden) return;
  await Promise.all([refreshMetrics(), refreshCatalogAge()]);
}

// Full refresh (used by manual triggers / token change). Kept for backward
// compatibility with debouncedRefresh.
// ponytail: the history read and the channel lookup are for the history tab
// only; analytics loads itself, so only the overview's own metrics, the
// runtime switches and the catalog age are global here.
async function refreshAll() {
  await Promise.all([
    refreshMetrics(),
    !document.hidden && activeTab === 'history' ? refreshHistory() : null,
    refreshConfig(),
    refreshCatalogAge(),
  ]);
}

// Refresh only tab-specific data; refreshCore already handles shared metrics.
async function refreshCurrentTab() {
  if (document.hidden) return;
  switch (activeTab) {
    case 'history':
      await refreshHistory();
      break;
    case 'analytics':
      if (document.getElementById('analytics-end')?.value === 'today') await AnalyticsModule.load();
      break;
    case 'quota':
      await QuotaModule.load();
      break;
    case 'settings':
      await refreshConfig();
      break;
  }
}

// Debounced refresh for manual triggers (keyboard shortcuts)
let refreshDebounceTimer = null;
function debouncedRefresh() {
  if (refreshDebounceTimer) clearTimeout(refreshDebounceTimer);
  refreshDebounceTimer = setTimeout(() => {
    refreshAll();
    // The visible tab's own data is not in refreshAll's global set (history is
    // loaded by refreshCurrentTab when it is the visible tab, analytics and the
    // rest load through refreshVisibleTab); a manual refresh has to cover it.
    refreshVisibleTab();
    refreshDebounceTimer = null;
  }, 300);
}

/* ── /api/metrics ──────────────────────────────────────────────── */
async function refreshMetrics() {
  await Promise.all([refreshServiceStatus(), !document.hidden && activeTab === 'overview' ? refreshOverviewUsage() : null]);
}

let serviceStatusRequest = null;

async function refreshServiceStatus() {
  if (serviceStatusRequest) return;
  const controller = serviceStatusRequest = new AbortController();
  const deadline = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
  try {
    // Process health remains global; usage failures must not mark the proxy down.
    const d = await fetchJSON('/api/metrics', {signal: controller.signal});
    if (serviceStatusRequest !== controller) return;
    if (controller.signal.aborted) throw new Error('metrics request timed out');
    markPollOk();

    // status badge
    const running = d.proxy_running;
    const connected = d.connected_to_existing;
    const dot  = document.getElementById('status-dot');
    const text = document.getElementById('status-text');
    const dotClass = 'status-dot ' + (running ? 'running' : 'stopped');
    if (dot.className !== dotClass) dot.className = dotClass;
    // Keep the i18n key in step with the value. Without it applyTranslations
    // rewrites this node from "Checking..." on every language switch, showing
    // the wrong state - not just the wrong language - until the next poll.
    // Both the key and the sentence only change on a state change; assigning
    // them every 3s re-inserts the node inside the status role=status region.
    const statusKey = running && connected ? 'status.connected'
      : running ? 'status.running' : 'status.stopped';
    if (text.dataset.i18n !== statusKey) text.dataset.i18n = statusKey;
    const statusLabel = t(statusKey);
    if (text.textContent !== statusLabel) text.textContent = statusLabel;

    // port info
    const portEl = document.getElementById('port-info');
    if (d.port) {
      const portLabel = t('port.info').replace('—', d.port);
      if (portEl.textContent !== portLabel) portEl.textContent = portLabel;
    }

    // model list
    lastModelCounts = d.model_counts || {};
    renderModelList(lastModelCounts);

    // Breaker state rides on the same poll as the model counts. An older proxy
    // build omits the field, which stays distinct from an empty map.
    const previousBreakers = JSON.stringify(lastCircuitBreakers);
    lastCircuitBreakers = d.circuit_breakers || null;
    // The Performance table shows an open/half-open breaker beside the grade;
    // repaint only when the map actually changed and the tab is showing.
    if (activeTab === 'performance' && JSON.stringify(lastCircuitBreakers) !== previousBreakers) PerfModule.render();

    // proxy toggle sync: the 3s poll carries the same running state most of the
    // time; assigning the same value fires no change event, but skip it anyway
    // so a controlled checkbox is not touched on every tick.
    const proxyToggle = document.getElementById('toggle-proxy');
    if (proxyToggle && !proxyToggle._changing && proxyToggle.checked !== running) proxyToggle.checked = running;
  } catch (e) {
    // Startup races are expected, so the first failures stay quiet; markPollFail
    // only surfaces the stale badge once several polls in a row have failed.
    if (serviceStatusRequest === controller) markPollFail();
  } finally {
    clearTimeout(deadline);
    if (serviceStatusRequest === controller) serviceStatusRequest = null;
  }
}

async function refreshOverviewUsage() {
  // suppressViewStateSync is true while the boot/view-state restore is setting
  // the selects: the synthetic change events it dispatches would otherwise
  // start a request with the pre-boot tab and be aborted the moment boot
  // activates the real tab. activateTab loads the tab's own data right after.
  if (document.hidden || activeTab !== 'overview' || suppressViewStateSync) return;
  const params = new URLSearchParams({days: String(overviewDays)});
  const latencyParams = new URLSearchParams({range: `${overviewDays}d`});
  const provider = document.getElementById('overview-provider')?.value;
  if (provider) {
    params.set('provider', provider);
    latencyParams.set('provider', provider);
  }
  if (overviewRequest && overviewQuery === params.toString()) return;
  const seq = ++overviewLoadSeq;
  overviewRequest?.abort();
  const controller = overviewRequest = new AbortController();
  // The 30/90-day ranges carry a latency aggregate the server may spend up to
  // its 30s budget on; aborting at the standard 15s deadline would discard the
  // answer and restart the work on the next poll (see HEAVY_REQUEST_TIMEOUT_MS).
  let timedOut = false;
  const overviewTimeoutMs = overviewDays >= 30 ? HEAVY_REQUEST_TIMEOUT_MS : DISPLAY_REQUEST_TIMEOUT_MS;
  const timeout = setTimeout(() => { timedOut = true; controller.abort(); }, overviewTimeoutMs);
  const query = params.toString();
  const changed = overviewQuery !== query;
  if (changed || !lastOverviewView) {
    overviewQuery = query;
    clearOverviewUsage(true);
  }
  const errorEl = document.getElementById('overview-error');
  if (errorEl) errorEl.hidden = true;
  const url = `/api/analytics/summary?${params}&compare=1`;
  if (changed || !lastOverviewGlance) {
    // A new query supersedes the glance read too. The new read starts after
    // the full request is cancelled above; both share this controller's
    // signal, so hiding the tab cancels them together.
    overviewGlanceQuery = query;
    const glanceSeq = ++overviewGlanceSeq;
    fetchJSON(url, {signal: controller.signal}).then(usage => {
      if (glanceSeq !== overviewGlanceSeq || !usage) return;
      lastOverviewGlance = {data: usage, trend: lastOverviewView?.trend || []};
      renderOverviewGlance();
    }).catch(() => {});
  }
  try {
    const [usage, trend, latency] = await Promise.all([
      fetchJSON(url, {signal: controller.signal}),
      fetchJSON(`/api/analytics/tokens/trend?${params}`, {signal: controller.signal}),
      fetchJSON(`/api/perf/aggregate?${latencyParams}`, {signal: controller.signal}),
    ]);
    if (seq !== overviewLoadSeq) return;
    if (!usage?.summary || !trend || (trend.trend !== null && !Array.isArray(trend.trend)) || !latency) {
      throw new Error(t('data.invalid'));
    }
    renderOverviewUsage(usage, trend.trend || [], latency);
  } catch (e) {
    if (seq !== overviewLoadSeq) return;
    if (timedOut) {
      // Keep what is on screen (possibly the loading placeholders) and let
      // the next poll ask again; the server's own timeout or answer arrives
      // inside the longer deadline.
      if (errorEl) {
        errorEl.textContent = t('data.timeout');
        errorEl.hidden = false;
      }
      return;
    }
    clearOverviewUsage();
    if (errorEl) {
      errorEl.textContent = t('data.loadFail') + e.message;
      errorEl.hidden = false;
    }
  } finally {
    clearTimeout(timeout);
    controller.abort();
    if (seq === overviewLoadSeq) overviewRequest = null;
  }
}

function clearOverviewUsage(loading = false) {
  lastOverviewView = null;
  document.getElementById('overview-empty').hidden = true;
  ['m-total', 'm-tokens', 'm-cache-hit', 'm-throughput', 'm-success', 'm-cost'].forEach(id => {
    document.getElementById(id).textContent = loading ? '…' : '—';
    document.getElementById(id + '-note').textContent = '';
  });
  const successEl = document.getElementById('m-success');
  if (successEl) successEl.className = 'metric-value';
  ['overview-generated', 'overview-latency'].forEach(id => { document.getElementById(id).textContent = ''; });
  ['m-total-avg', 'm-tokens-avg', 'm-cost-avg', 'm-success-avg', 'overview-provider-distribution-count', 'overview-model-distribution-count',
   'm-total-delta', 'm-tokens-delta', 'm-success-delta', 'm-cost-delta'].forEach(id => {
    const el = document.getElementById(id);
    if (el) el.textContent = '';
  });
  ['overview-request-trend', 'overview-token-trend', 'overview-provider-distribution', 'overview-model-distribution'].forEach(id => {
    delete AnalyticsModule.chartData[id];
    document.getElementById(id).innerHTML = `<div class="empty-state">${t(loading ? 'data.loading' : 'detail.unavailable')}</div>`;
  });
  AnalyticsModule.renderPlatformHealth([], null);
  AnalyticsModule.renderDailySpend([]);
  if (loading) {
    const list = document.getElementById('recent-requests-list');
    if (list) list.innerHTML = `<li class="recent-empty">${escapeHtml(t('data.loading'))}</li>`;
    const plot = document.getElementById('glance-pulse-plot');
    if (plot) plot.innerHTML = `<div class="empty-state pulse-empty">${escapeHtml(t('data.loading'))}</div>`;
    const counts = document.getElementById('glance-pulse-counts');
    if (counts) counts.innerHTML = '';
  }
}

function renderOverviewUsage(data, trend, latency) {
  const summary = data.summary || {};
  trend = (trend || []).map(point => ({...point, provider: data.provider}));
  document.getElementById('overview-empty').hidden = summary.total_requests !== 0;
  const input = Number(summary.input_tokens || 0);
  const output = Number(summary.output_tokens || 0);
  const cacheRead = Number(summary.cache_read_tokens || 0);
  const cacheWrite = Number(summary.cache_creation_tokens || 0);
  const total = input + output + cacheRead + cacheWrite;
  const prompt = input + cacheRead + cacheWrite;
  const today = data.today || {};
  const retained = data.retained || {};
  const lastMinute = data.last_minute || {};
  const compactTotal = item => hasUsageTokens(item) ? fmtTok(totalUsageTokens(item)) : '—';
  const set = (id, value) => {
    const el = document.getElementById(id);
    if (!el) return;
    // The overview re-renders on every 3s poll and the answer usually has not
    // moved. Re-assigning identical text (and re-triggering the flash class)
    // would churn the DOM and restart the highlight for numbers that did not
    // change; only a real move flashes and writes.
    if (el.textContent === value) return;
    // A value that moved since the last poll flashes once so a live counter
    // reads as alive without a spinner. Classes are removed on animation end.
    if (el.textContent !== '--' && el.textContent !== '…') {
      el.classList.remove('value-flash');
      void el.offsetWidth;
      el.classList.add('value-flash');
    }
    el.textContent = value;
  };
  set('m-total', fmt(summary.total_requests));
  set('m-cost', fmtAggregateCost(summary));
  set('m-tokens', hasUsageTokens(summary) ? fmtTok(total) : '—');
  set('m-cache-hit', hasUsageTokens(summary) && prompt > 0 ? `${(cacheRead / prompt * 100).toFixed(1)}%` : '—');
  // A total alone says how much, not whether that is a lot. These subtitles
  // divide the headline by the request count so the same figure carries its own
  // scale. Each is omitted when the divisor is zero or the total is unknown -
  // an average of nothing is not zero, it is unknown.
  const requests = Number(summary.total_requests || 0);
  const perRequest = value => requests > 0 ? value / requests : null;
  const avgToken = perRequest(total);
  const setAvg = (id, text) => set(id, text || '');
  if (hasUsageTokens(summary) && avgToken != null) {
    setAvg('m-tokens-avg', t('metric.avgPerRequest').replace('{v}', fmtTok(avgToken)));
  } else setAvg('m-tokens-avg', '');
  const costKnown = Number(summary.unknown_cost_requests || 0) === 0 && Number(summary.est_cost_usd) > 0;
  const avgCost = costKnown ? perRequest(Number(summary.est_cost_usd)) : null;
  setAvg('m-cost-avg', avgCost == null ? '' : t('metric.avgPerRequest').replace('{v}', fmtAvgCost(avgCost)));
  // The request total carries the current rate instead of a per-request figure,
  // which would always be 1.
  const rate = Number(lastMinute.total_requests || 0);
  setAvg('m-total-avg', rate > 0 ? t('metric.perMinute').replace('{v}', fmt(rate)) : '');
  setAvg('m-success-avg', '');
  set('m-total-note', today.total_requests != null
    ? `${currentLang === 'zh' ? '今日' : 'Today'} (UTC) ${fmt(today.total_requests)} · ${t('data.retained')} ${fmt(retained.total_requests)}`
    : `${overviewDays} ${currentLang === 'zh' ? '天' : 'days'}`);
  set('m-tokens-note', today.input_tokens != null
    ? `${currentLang === 'zh' ? '今日' : 'Today'} (UTC) ${compactTotal(today)} · ${t('data.retained')} ${compactTotal(retained)}`
    : '');
  set('m-cache-hit-note', summary.cache_read_tokens != null ? `${fmtTok(cacheRead)} ${currentLang === 'zh' ? '读取' : 'read'}` : '');
  // The caption states the selected window's coverage once, then the two
  // sub-windows' amounts; each sub-window carries its own coverage only when it
  // differs from the summary's (usually all three are the same count, and
  // repeating the full sentence three times in one caption is noise).
  const coverageKey = item => Number(item.unknown_cost_requests || 0) > 0 ? costCoverageNote(item) : '';
  const summaryCoverage = coverageKey(summary);
  const windowCost = item => fmtAggregateCost(item) + (coverageKey(item) && coverageKey(item) !== summaryCoverage ? ` (${coverageKey(item)})` : '');
  const costNotes = summaryCoverage ? [summaryCoverage] : [];
  if (today.est_cost_usd != null) {
    costNotes.push(`${currentLang === 'zh' ? '今日' : 'Today'} (UTC) ${windowCost(today)} · ${t('data.retained')} ${windowCost(retained)}`);
  }
  // The caption is a coverage sentence plus two sub-window amounts. Joined on
  // one line it ran to four lines in the narrow KPI cell while its peers
  // stay on one; a newline between the two (rendered by white-space:
  // pre-line) breaks it into two short blocks. The joined text is unchanged
  // for readers of textContent, and the tooltip carries it flat.
  const costNoteText = costNotes.join('\n') || t('analytics.currencyUSD');
  set('m-cost-note', costNoteText);
  const costNoteEl = document.getElementById('m-cost-note');
  if (costNoteEl) costNoteEl.title = costNoteText.replace(/\n/g, ' · ');
  set('m-throughput', lastMinute.total_requests != null ? t('metric.perMinute').replace('{v}', fmt(lastMinute.total_requests)) : '—');
  set('m-throughput-note', hasUsageTokens(lastMinute) ? `${compactTotal(lastMinute)} TPM` : '');
  const known = Number(summary.known_requests || 0);
  set('m-success', known > 0 && summary.success_rate != null ? `${(Number(summary.success_rate) * 100).toFixed(1)}%` : '—');
  // Same grade as the Performance table and Platform health: the same figure
  // must not be amber on one tab and neutral on another. Unknown rates keep
  // the neutral colour (no class) so a dash never reads as good news.
  const successEl = document.getElementById('m-success');
  if (successEl) {
    const grade = successLevel(known > 0 && summary.success_rate != null ? Number(summary.success_rate) * 100 : null).text;
    successEl.className = grade ? `metric-value ${grade}` : 'metric-value';
  }
  set('m-success-note', t('analytics.knownRecords').replace('{n}', known.toLocaleString('en-US')));
  // Says when the figures were taken and how often they refresh, so a reader
  // can tell a stale panel from a quiet system. The interval is the same 3s the
  // overview poll actually runs at, not a rounded-down claim.
  set('overview-generated', `${new Date().toLocaleString(localeTag(), {month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit'})} · ${t('analytics.autoRefresh').replace('{n}', '3')}`);
  set('overview-latency', Number(latency?.avg_latency_ms || 0) > 0
    ? `${t('analytics.avgLatency')} ${fmtDuration(latency.avg_latency_ms)}`
    : '');

  // Period over period: compare the current window with the previous one of the
  // same length when the server supplied it (compare=1). Shown as a quiet
  // caption under the figure; hidden when the baseline is missing or empty so
  // a first-time window does not read as a 100% collapse.
  const previous = data.previous && Number(data.previous.total_requests || 0) > 0 ? data.previous : null;
  const renderDelta = (id, current, prior, opts = {}) => {
    const el = document.getElementById(id);
    if (!el) return;
    const blank = () => {
      if (el.textContent !== '') el.textContent = '';
      if (el.className !== 'metric-delta') el.className = 'metric-delta';
    };
    const paint = (className, text) => {
      if (el.className !== className) el.className = className;
      if (el.textContent !== text) el.textContent = text;
    };
    if (!previous || prior == null || !Number.isFinite(Number(prior)) || !Number.isFinite(Number(current))) {
      blank();
      return;
    }
    const cur = Number(current), prev = Number(prior);
    const prefix = t('overview.vsPrevious');
    if (opts.points) {
      const diff = (cur - prev) * 100;
      const dir = diff > 0.05 ? 'up' : diff < -0.05 ? 'down' : 'flat';
      paint('metric-delta ' + (diff >= 0 ? 'is-good' : 'is-bad'),
        `${prefix} ${diff > 0 ? '+' : ''}${diff.toFixed(1)} ${t('overview.pointsUnit')}`);
      return;
    }
    if (prev === 0) { blank(); return; }
    const pct = (cur - prev) / prev * 100;
    const dir = pct > 0.5 ? 'up' : pct < -0.5 ? 'down' : 'flat';
    paint('metric-delta ' + (opts.good === false ? (pct > 0 ? 'is-bad' : 'is-good') : (opts.good ? (pct >= 0 ? 'is-good' : 'is-bad') : dir)),
      `${prefix} ${pct > 0 ? '+' : ''}${pct.toFixed(1)}%`);
  };
  renderDelta('m-total-delta', summary.total_requests, previous && previous.total_requests);
  renderDelta('m-tokens-delta', total, previous && (Number(previous.input_tokens || 0) + Number(previous.output_tokens || 0) + Number(previous.cache_read_tokens || 0) + Number(previous.cache_creation_tokens || 0)));
  renderDelta('m-success-delta', summary.success_rate, previous && previous.success_rate, {points: true});
  renderDelta('m-cost-delta', summary.est_cost_usd, previous && previous.est_cost_usd);

  const withTotal = items => (items || []).map(item => ({
    ...item,
    total_tokens: Number(item.input_tokens || 0) + Number(item.output_tokens || 0)
      + Number(item.cache_read_tokens || 0) + Number(item.cache_creation_tokens || 0),
  }));
  const filledTrend = fillRecentDailyTrend(trend || [], overviewDays);
  lastOverviewView = {data, trend: trend || [], latency};
  document.getElementById('overview-insights').hidden = summary.total_requests === 0;
  AnalyticsModule.renderRequestTrend(filledTrend, 'overview-request-trend');
  AnalyticsModule.renderTokenLines(filledTrend, 'overview-token-trend');
  const valueKey = overviewBreakdownMetric === 'cost' ? 'cost_usd'
    : overviewBreakdownMetric === 'tokens' ? 'total_tokens' : 'requests';
  AnalyticsModule.renderDistribution('overview-provider-distribution', withTotal(data.providers), valueKey, 'provider');
  AnalyticsModule.renderDistribution('overview-model-distribution', withTotal(data.models), valueKey, 'model');
  AnalyticsModule.renderPlatformHealth(data.providers, lastCircuitBreakers);
  AnalyticsModule.renderDailySpend(trend);
  lastOverviewGlance = {data, trend: trend || []};
  renderOverviewGlance();
}

// renderOverviewGlance draws the band that is always live, whatever the
// window: the last-30-minutes pulse (derived from the recent feed, the only
// per-request times the compare=1 summary carries) and the recent-request feed
// itself. It is called from both the glance read and the full render, so a
// language switch or a slow aggregate finishing first never leaves it stale.
function renderOverviewGlance() {
  const data = lastOverviewGlance ? lastOverviewGlance.data : null;
  renderRecentRequests(data ? data.recent : null, false);
  renderOverviewPulse(data ? data.recent : null, data ? data.activity : null);
}

// renderOverviewPulse draws one bar per minute of the last PULSE_MINUTES.
// `activity` (the server's per-minute histogram) is authoritative when the
// response carries it: the recent feed is only the 8 newest requests, so
// counting it into buckets under-reports any busy minute and cannot tell a
// quiet half hour from an empty one. Without `activity` (older response
// shapes, or a second glance read that predates the field) the feed is
// bucketed as before, which still answers "are requests landing right now".
function renderOverviewPulse(items, activity) {
  const plot = document.getElementById('glance-pulse-plot');
  const counts = document.getElementById('glance-pulse-counts');
  if (!plot) return;
  const now = Date.now();
  const minute = 60000;
  const nowMinute = Math.floor(now / minute) * minute;
  const buckets = new Array(PULSE_MINUTES).fill(0);
  let sum = 0, peak = 0, latest = null;
  // latestSlot names the most recent minute that had arrivals; the label is
  // formatted from the slot itself, so both inputs (a histogram minute and a
  // feed timestamp) land on the same minute-resolution format.
  let latestSlot = -1;
  if (Array.isArray(activity)) {
    for (const entry of activity) {
      const t = Date.parse(entry && entry.minute);
      const n = Number(entry && entry.count) || 0;
      if (!Number.isFinite(t) || n <= 0) continue;
      const slot = PULSE_MINUTES - 1 - Math.floor((nowMinute - t) / minute);
      if (slot < 0 || slot >= PULSE_MINUTES) continue;
      buckets[slot] += n;
      sum += n;
      if (buckets[slot] > peak) peak = buckets[slot];
      if (slot > latestSlot) latestSlot = slot;
    }
  } else {
    for (const item of items || []) {
      const t = Number(item.start_unix_ms) || (item.start_time ? Date.parse(item.start_time) : NaN);
      if (!Number.isFinite(t)) continue;
      const slot = PULSE_MINUTES - 1 - Math.floor((nowMinute - t) / minute);
      if (slot < 0 || slot >= PULSE_MINUTES) continue;
      buckets[slot]++;
      sum++;
      if (buckets[slot] > peak) peak = buckets[slot];
      if (latest == null || t > latest) latest = t;
      if (slot > latestSlot) latestSlot = slot;
    }
  }
  const lastMinute = buckets[PULSE_MINUTES - 1];
  if (counts) {
    // The counts row is the pulse's one live region. Write only when the
    // markup actually changes: the overview polls every 3 seconds and a
    // screen reader would otherwise re-announce the same two numbers on
    // every tick.
    const countsHtml = `<span>${escapeHtml(t('glance.pulseNow'))} <strong>${fmt(lastMinute)}</strong></span>`
      + `<span>${escapeHtml(t('glance.pulseSum'))} <strong>${fmt(sum)}</strong></span>`
      + (peak > 1 ? `<span>${escapeHtml(t('glance.pulsePeak').replace('{n}', fmt(peak)))}</span>` : '');
    if (counts.innerHTML !== countsHtml) counts.innerHTML = countsHtml;
  }
  // The histogram is the authority when present; the feed only matters on
  // the fallback path. Checking `items` on the histogram path would blank a
  // drawn pulse whenever the response carried activity without a recent list.
  if (!sum || (!Array.isArray(activity) && (!items || !items.length))) {
    const emptyHtml = `<div class="empty-state pulse-empty">${escapeHtml(t('glance.pulseEmpty'))}</div>`;
    if (plot.innerHTML !== emptyHtml) plot.innerHTML = emptyHtml;
    if (plot.getAttribute('aria-label') !== t('glance.pulseEmpty')) plot.setAttribute('aria-label', t('glance.pulseEmpty'));
    return;
  }
  const width = 520, height = 64, gap = 2;
  const barW = (width - gap * (PULSE_MINUTES - 1)) / PULSE_MINUTES;
  const top = Math.max(1, peak);
  const bars = buckets.map((n, i) => {
    const h = n ? Math.max(3, Math.round(n / top * (height - 2))) : 1;
    const cls = n ? (i === PULSE_MINUTES - 1 ? 'pulse-bar is-now' : 'pulse-bar') : 'pulse-bar is-zero';
    const x = (i * (barW + gap)).toFixed(2);
    const y = height - h;
    // Native SVG title: hovering a bar names the minute and its count without
    // a JS tooltip layer for a 64px sparkline.
    const minuteLabel = `${String(new Date(nowMinute - (PULSE_MINUTES - 1 - i) * minute).getHours()).padStart(2, '0')}:${String(new Date(nowMinute - (PULSE_MINUTES - 1 - i) * minute).getMinutes()).padStart(2, '0')}`;
    const barTitle = `${minuteLabel} · ${n} ${t('analytics.requests')}`;
    return `<rect class="${cls}" x="${x}" y="${y}" width="${barW.toFixed(2)}" height="${h}" rx="1.5"><title>${escapeHtml(barTitle)}</title></rect>`;
  }).join('');
  const plotHtml = `<svg viewBox="0 0 ${width} ${height}" preserveAspectRatio="none" aria-hidden="true">${bars}</svg>`;
  if (plot.innerHTML !== plotHtml) plot.innerHTML = plotHtml;
  const latestMinute = latestSlot >= 0 ? nowMinute - (PULSE_MINUTES - 1 - latestSlot) * minute : null;
  const label = latestMinute != null
    ? t('glance.pulseTime').replace('{t}', fmtTime(new Date(latestMinute).toISOString())).replace('{n}', fmt(lastMinute))
    : t('glance.pulseNow');
  const ariaLabel = `${t('glance.pulseLabel')} — ${label}`;
  if (plot.getAttribute('aria-label') !== ariaLabel) plot.setAttribute('aria-label', ariaLabel);
}

// Compact feed of the newest requests, fed by the compare=1 summary response.
// Rows are a glanceable list rather than a table: status dot, model, time,
// tokens, cost. Clicking a row opens the full history detail when we have the
// record, otherwise jumps to the History tab for the full row.
function renderRecentRequests(items, loading = false) {
  const list = document.getElementById('recent-requests-list');
  if (!list) return;
  const section = document.getElementById('recent-requests');
  if (!items) {
    if (section) section.hidden = !loading;
    list.innerHTML = `<li class="recent-empty">${escapeHtml(t(loading ? 'data.loading' : 'detail.unavailable'))}</li>`;
    return;
  }
  if (section) section.hidden = false;
  if (!items.length) {
    list.innerHTML = `<li class="recent-empty">${escapeHtml(t('overview.recentEmpty'))}</li>`;
    return;
  }
  const rowsHtml = items.map(item => {
    const provider = item.provider || '';
    const model = historyDisplayModel({ model: item.model, response_model: item.response_model, upstream_model: item.upstream_model }) || '—';
    const ok = item.outcome_known === false ? 'unknown' : (item.success ? 'ok' : 'fail');
    const statusLabel = ok === 'ok' ? t('badge.success') : ok === 'fail' ? t('badge.fail') : t('detail.unknown');
    const tokens = Number(item.total_tokens || 0);
    const cost = item.cost_usd != null ? fmtCost(item.cost_usd) : '—';
    // A row that is still running (no known outcome yet, started within the
    // last ten minutes) shows how long it has been running instead of the
    // static relative stamp; the ticker in updateLiveElapsed advances it.
    // Every row with a start time carries data-started so the ticker can also
    // age settled rows' relative stamps ("1 minute ago" -> "2 minutes ago")
    // without rewriting the list.
    const started = Number(item.start_unix_ms) || (item.start_time ? Date.parse(item.start_time) : NaN);
    const live = ok === 'unknown' && Number.isFinite(started) && Date.now() - started < 10 * 60000;
    const elapsed = live ? Math.max(0, Date.now() - started) : 0;
    const stamp = Number.isFinite(started) ? ` data-started="${started}"` : '';
    // Same rule as the History row: a later candidate served this request.
    const fellBack = ok !== 'unknown' && ((Number(item.attempt) || 1) > 1 || (Number(item.candidate_position) || 1) > 1);
    const fallbackMark = fellBack
      ? `<span class="recent-fallback" title="${escapeHtml(t('history.fallbackBadgeHint').replace('{a}', fallbackFacts(item)))}">${escapeHtml(t('history.fallbackBadge'))}</span>`
      : '';
    return `<li class="recent-row${live ? ' is-live' : ''}" role="button" tabindex="0" data-id="${escapeHtml(item.id || '')}"${stamp}>
      <span class="recent-dot is-${ok}" title="${escapeHtml(statusLabel)}" role="img" aria-label="${escapeHtml(statusLabel)}"></span>
      <span class="recent-main"><span class="recent-model" title="${escapeHtml(model)}">${escapeHtml(model)}</span><span class="recent-provider">${escapeHtml(providerLabel(provider))}${fallbackMark}</span></span>
      <span class="recent-time${live ? ' is-live' : ''}" title="${escapeHtml(item.start_time || '')}">${live ? escapeHtml(t('glance.elapsed').replace('{v}', fmtDuration(elapsed))) : escapeHtml(fmtRelativeTime(item.start_time))}</span>
      <span class="recent-tokens">${tokens > 0 ? escapeHtml(fmtTok(tokens)) : '—'}</span>
      <span class="recent-cost">${escapeHtml(cost)}</span>
    </li>`;
  }).join('');
  // The overview polls every 3 seconds. Replacing the list on an identical
  // answer threw away keyboard focus on a row (the rows are role=button
  // tabbable) and restarted the hover state; write only when something in
  // the feed actually changed.
  if (list.innerHTML !== rowsHtml) list.innerHTML = rowsHtml;
}

// updateLiveElapsed advances the running-time text of live feed rows once a
// second. It does not re-fetch: the rows already in the DOM carry their start
// time, so the clock keeps moving even between the three-second polls.
function updateLiveElapsed() {
  const list = document.getElementById('recent-requests-list');
  if (!list) return;
  const now = Date.now();
  list.querySelectorAll('.recent-row[data-started]').forEach(row => {
    const started = Number(row.dataset.started);
    if (!Number.isFinite(started)) return;
    const time = row.querySelector?.('.recent-time');
    if (!time) return;
    // A live row counts up; a settled row's relative stamp ages ("just now"
    // becomes "1 minute ago") and used to stay frozen at its first value until
    // the poll's next real change. A row that ran past the live window falls
    // back to the relative stamp; the row itself is re-rendered on next poll.
    const text = row.classList.contains('is-live')
      ? t('glance.elapsed').replace('{v}', fmtDuration(Math.max(0, now - started)))
      : fmtRelativeTime(new Date(started).toISOString());
    if (time.textContent !== text) time.textContent = text;
  });
}

// openRecentRequest opens a row from the overview's recent feed. When the
// full record is already loaded (the History tab was visited this session) its
// detail dialog opens directly; otherwise the History tab opens filtered to
// that record id, so the one row the reader clicked is the one they land on.
function openRecentRequest(id) {
  if (!id) return;
  const loaded = allHistory.find(h => (h.id || `${h.start_time}_${h.model || 'unknown'}_${h.duration_ms || 0}`) === id);
  if (loaded) {
    showHistoryDetail(loaded);
    return;
  }
  const search = document.getElementById('history-search');
  if (search) search.value = id;
  historyPage = 1;
  activateTab('history');
  syncViewState();
}

function renderModelList(counts) {
  lastModelCounts = counts;
  const list = document.getElementById('model-list');
  const entries = Object.entries(counts).sort((a, b) => b[1] - a[1]);
  if (entries.length === 0) {
    const emptyHtml = '<div class="empty-state">' + t('empty.noData') + '</div>';
    if (list.innerHTML !== emptyHtml) list.innerHTML = emptyHtml;
    return;
  }
  const max = entries[0][1];
  const rowsHtml = entries.slice(0, 10).map(([model, count]) => `
    <div class="model-row">
      <div class="model-name" title="${escapeHtml(model)}">${escapeHtml(model)}</div>
      <div class="model-bar-wrap">
        <div class="model-bar" style="width:${Math.round(count/max*100)}%"></div>
      </div>
      <div class="model-count">${count}</div>
    </div>
  `).join('');
  // Polled every 3s with the same counts; only write when the markup changed.
  if (list.innerHTML !== rowsHtml) list.innerHTML = rowsHtml;
}

/* ── /api/history ──────────────────────────────────────────────── */
// Pagination state for the request history table.
let historyPage = 1;
let historySize = 50;
let historyTotal = 0;
let historyLoadSeq = 0;
let historyRequest = null;
let historyQuery = '';

function dateInputValue(date) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

function utcDateInputValue(date) {
  return date.toISOString().slice(0, 10);
}

// "today" is URL/UI intent only; APIs still receive concrete date boundaries.
function resolvedEndDate(value, utc = false) {
  return value === 'today' ? (utc ? utcDateInputValue(new Date()) : dateInputValue(new Date())) : value;
}

function validDateInput(value, utc = false) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const date = new Date(`${value}T00:00:00${utc ? 'Z' : ''}`);
  return !Number.isNaN(date.getTime()) && (utc ? utcDateInputValue(date) : dateInputValue(date)) === value;
}

function syncDateRangeEnd(prefix, utc = false) {
  const end = document.getElementById(`${prefix}-end-display`);
  end.disabled = document.getElementById(`${prefix}-through-today`).checked;
  if (end.disabled) end.value = resolvedEndDate('today', utc);
}

function historyDateBoundary(value, endOfDay) {
  if (!value) return '';
  const date = new Date(`${value}T00:00:00`);
  if (Number.isNaN(date.getTime())) return '';
  if (endOfDay) date.setDate(date.getDate() + 1);
  return date.toISOString();
}

function historyQueryParams(page = historyPage, size = historySize) {
  const params = new URLSearchParams({ page: String(page), size: String(size) });
  const values = {
    search: document.getElementById('history-search')?.value.trim(),
    model: document.getElementById('model-filter')?.value.trim(),
    provider: document.getElementById('provider-filter')?.value.trim(),
    scenario: document.getElementById('scenario-filter')?.value.trim(),
    success: document.getElementById('status-filter')?.value,
    streaming: document.getElementById('streaming-filter')?.value,
    cost_source: document.getElementById('cost-source-filter')?.value,
    min_tokens: document.getElementById('min-tokens-filter')?.value,
    // Only sent while the control is offered. A channel survives in the URL
    // when the platform changes, and sending it then would filter another
    // platform's rows by a channel it never records - a silent empty page.
    channel: channelFilterActive() ? document.getElementById('channel-filter')?.value.trim() : '',
  };
  Object.entries(values).forEach(([key, value]) => {
    if (value) params.set(key, value);
  });
  const start = historyDateBoundary(document.getElementById('history-start')?.value, false);
  const end = historyDateBoundary(resolvedEndDate(document.getElementById('history-end')?.value), true);
  if (start) params.set('start', start);
  if (end) params.set('end', end);
  params.set('sort', currentSort.field);
  params.set('order', currentSort.dir);
  return params;
}

/* ── Upstream channel filter ─────────────────────────────────────
   Only ClinePass publishes an upstream channel, so this control appears only
   while a platform that actually recorded one is selected. Its options are the
   channels this instance observed, not the gateway's advertised candidate list:
   filtering by a channel that never served a request returns an empty page,
   which reads as a broken filter rather than an unused channel.

   It deliberately has no URL parameter. Its options arrive asynchronously while
   the rest of the view state is restored synchronously from the hash, and a
   value restored into a select with no matching option is silently dropped to
   the empty default. The platform it belongs to is in the URL, so a link still
   reproduces the platform; the channel choice is per session. */
function channelFilterActive() {
  const select = document.getElementById('channel-filter');
  return !!select && !select.hidden;
}

// The control is wrapped by CustomSelect, so hiding the native select alone
// would leave the visible button in place.
function setChannelFilterVisible(visible) {
  const select = document.getElementById('channel-filter');
  if (!select) return;
  const wrapper = window.CustomSelect?.instances.get(select)?.wrapper;
  select.hidden = !visible;
  if (wrapper) wrapper.hidden = !visible;
}

// The options last rendered, and the platform they belong to. The history tab
// polls every three seconds while a channel only appears when the gateway first
// routes to it, so the poll has to re-read this list - but rebuilding the same
// options every time would reset the CustomSelect label and churn the DOM for an
// answer that did not change.
let channelFilterProvider = '';
let renderedChannelOptions = '';
// The platform can change while a lookup is in flight, and its answer then
// describes the platform that was just left. Only the newest lookup may render.
let channelSyncSeq = 0;
let channelRequest = null;

async function syncChannelFilter() {
  const select = document.getElementById('channel-filter');
  if (!select) return;
  const provider = document.getElementById('provider-filter')?.value.trim() || '';
  if (channelRequest && provider === channelFilterProvider) return;
  const seq = ++channelSyncSeq;
  channelRequest?.abort();
  channelRequest = null;
  if (provider !== channelFilterProvider) {
    // Withdrawn before the request: the platform has already changed, so a
    // channel left in place would be sent with the query that follows.
    channelFilterProvider = provider;
    renderedChannelOptions = '';
    select.value = '';
    setChannelFilterVisible(false);
  }
  const chosen = select.value;
  // A concrete platform is required. The question the filter answers is "which
  // upstream channel served this platform's traffic", and with no platform
  // chosen there is no such platform - the rows behind "all platforms" mostly
  // belong to platforms that record no channel at all. The endpoint's own
  // answer decides the rest, so nothing here names a platform.
  if (!provider) return;
  const controller = channelRequest = new AbortController();
  const deadline = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
  try {
    const r = await fetch(`/api/history/channels?provider=${encodeURIComponent(provider)}`, {signal: controller.signal});
    if (seq !== channelSyncSeq) return;
    if (!r.ok) return;
    const data = await r.json();
    if (seq !== channelSyncSeq) return;
    const channels = Array.isArray(data.channels) ? data.channels : [];
    // A platform whose rows were deleted offers nothing. Withdrawn rather than
    // left showing options that would each return an empty page.
    if (!channels.length) {
      renderedChannelOptions = '';
      select.value = '';
      setChannelFilterVisible(false);
      return;
    }
    // The translated "all channels" label is part of the key so a language
    // switch still rebuilds, as it must: the labels are translated text.
    const key = [provider, t('filter.allChannels'), ...channels].join('\x1f');
    if (key === renderedChannelOptions) return;
    renderedChannelOptions = key;
    // Built from createElement rather than the Option constructor, matching how
    // CustomSelect renders its own list, and rebuilt whenever the set changes
    // so neither a newly observed channel nor a language switch leaves stale
    // options behind.
    const option = (label, value) => {
      const item = document.createElement('option');
      item.value = value;
      item.textContent = label;
      return item;
    };
    select.replaceChildren(option(t('filter.allChannels'), ''), ...channels.map(name => option(name, name)));
    // Restored only if this platform still offers it. A platform change drops a
    // channel that does not belong to it; a language switch keeps the reader's
    // choice, since the options are the same ones under a different label.
    select.value = channels.includes(chosen) ? chosen : '';
    setChannelFilterVisible(true);
    window.CustomSelect?.sync(select);
  } catch (_) {
    // Nothing to offer; the control stays hidden and no channel is sent.
  } finally {
    clearTimeout(deadline);
    controller.abort();
    if (seq === channelSyncSeq) channelRequest = null;
  }
}

function historyHasFilters() {
  return ['history-search', 'history-start', 'history-end', 'model-filter', 'provider-filter',
    'scenario-filter', 'status-filter', 'streaming-filter', 'cost-source-filter', 'min-tokens-filter', 'channel-filter']
    .some(id => document.getElementById(id)?.value);
}

function resetHistoryFilters(refresh = true) {
  ['history-search', 'history-start', 'history-end', 'model-filter', 'provider-filter',
    'scenario-filter', 'status-filter', 'streaming-filter', 'cost-source-filter', 'min-tokens-filter', 'channel-filter'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.value = '';
  });
  window.CustomSelect?.syncAll();
  window.HistoryDateRange?.syncFromHidden();
  syncAdvancedFilters(false);
  historyPage = 1;
  if (refresh) {
    setViewPlatform('');
    syncViewState();
    refreshHistory();
  }
}

function syncAdvancedFilters(reveal = true) {
  const count = ['model-filter', 'scenario-filter', 'streaming-filter', 'cost-source-filter', 'min-tokens-filter']
    .filter(id => document.getElementById(id)?.value.trim()).length;
  const countEl = document.getElementById('history-advanced-count');
  const next = count ? String(count) : '';
  if (countEl && countEl.textContent !== next) countEl.textContent = next;
  if (reveal && count) document.getElementById('history-advanced-filters').open = true;
}

async function refreshHistory() {
  window.HistoryDateRange?.syncLabel();
  syncAdvancedFilters(false);
  // The filter's options are the channels this history recorded, so they gain a
  // value the moment the gateway routes to a new one - which the table's own
  // poll is the first place to notice. Left out of the poll, a newly observed
  // channel stayed invisible until the page was reloaded.
  syncChannelFilter();
  const params = historyQueryParams();
  if (historyRequest && historyQuery === params.toString()) return;
  // A refresh queued while this one is in flight is served by its own response:
  // the debounce fires 250ms after a search keystroke and would otherwise abort
  // a slow page read that had only just started, and a click away and back can
  // leave the old timer running.
  if (historyRefreshTimer) {
    clearTimeout(historyRefreshTimer);
    historyRefreshTimer = null;
  }
  const seq = ++historyLoadSeq;
  historyRequest?.abort();
  const controller = historyRequest = new AbortController();
  const deadline = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
  const errorEl = document.getElementById('history-error');
  try {
    if (historyQuery !== params.toString()) {
      historyQuery = params.toString();
      clearHistoryView(true);
    }
    const [r, summaryResponse] = await Promise.all([
      fetch(`/api/history?${params}`, {signal: controller.signal}),
      fetch(`/api/history/summary?${params}`, {signal: controller.signal}),
    ]);
    if (!r.ok) throw new Error(`HTTP ${r.status}: ${(await r.text()).trim()}`);
    if (!summaryResponse.ok) throw new Error(`Summary HTTP ${summaryResponse.status}: ${(await summaryResponse.text()).trim()}`);
    const [data, summary] = await Promise.all([r.json(), summaryResponse.json()]);
    if (seq !== historyLoadSeq) return;
    // New paginated shape: { items, total, page, size }. Tolerate the old
    // bare-array shape too.
    if (Array.isArray(data)) {
      allHistory = data;
      historyTotal = data.length;
      historyPage = 1;
    } else {
      allHistory = data.items || [];
      historyTotal = data.total || 0;
      // Clamp page if the dataset shrank after a delete.
      const maxPage = Math.max(1, Math.ceil(historyTotal / historySize));
      if (historyPage > maxPage) historyPage = maxPage;
    }
    // The tab polls every 3s and most polls return the page already shown.
    // Rebuilding the table then resets the reader's scroll position and drops
    // the row/column hover state, so an identical answer only acknowledges the
    // poll. Any other path that writes the DOM (clearHistoryView, a summary
    // metric switch) resets the signature so the next poll always renders.
    const summaryView = {...summary, provider: params.get('provider') || ''};
    const signature = JSON.stringify([params.toString(), langEpoch, data, summaryView]);
    if (signature !== lastHistoryRenderSig) {
      lastHistoryRenderSig = signature;
      renderHistory();
      renderHistoryPager();
      renderHistorySummary(summaryView);
    }
    if (errorEl) errorEl.hidden = true;
  } catch(e) {
    if (seq !== historyLoadSeq) return;
    lastHistoryRenderSig = '';
    if (!lastHistorySummary) clearHistoryView();
    if (errorEl) {
      errorEl.textContent = t('history.loadFail') + e.message;
      errorEl.hidden = false;
    }
  } finally {
    clearTimeout(deadline);
    controller.abort();
    if (seq === historyLoadSeq) historyRequest = null;
  }
}

let lastHistorySummary = null;
let historyBreakdownMetric = 'tokens';

// Signature of the last DOM write refreshHistory made, so an unchanged poll
// response does not rebuild the table. Only an optimisation: any direct
// re-render (renderHistorySummary from the metric switch) clears it so the
// next poll rewrites the DOM.
let lastHistoryRenderSig = '';

function clearHistoryView(loading = false) {
  lastHistoryRenderSig = '';
  allHistory = [];
  historyTotal = 0;
  lastHistorySummary = null;
  const tip = document.getElementById('history-token-tip');
  if (tip) tip.style.display = 'none';
  if (loading) document.getElementById('history-error').hidden = true;
  const message = t(loading ? 'data.loading' : 'detail.unavailable');
  document.getElementById('history-tbody').innerHTML = `<tr><td colspan="10" class="empty-state">${message}</td></tr>`;
  ['history-summary-requests', 'history-summary-success', 'history-summary-tokens', 'history-summary-cost'].forEach(id => {
    document.getElementById(id).textContent = loading ? '…' : '—';
  });
  ['history-count', 'history-pageinfo', 'history-pagetotal', 'history-summary-token-note', 'history-summary-cost-note'].forEach(id => {
    document.getElementById(id).textContent = '';
  });
  ['history-model-breakdown', 'history-provider-breakdown', 'history-scenario-breakdown'].forEach(id => {
    document.getElementById(id).innerHTML = `<span class="compact-breakdown-value">${message}</span>`;
  });
  ['btn-history-prev', 'btn-history-next'].forEach(id => { document.getElementById(id).disabled = true; });
}

function renderHistorySummary(summary) {
  lastHistorySummary = summary;
  const set = (id, value) => {
    const el = document.getElementById(id);
    if (el && el.textContent !== value) el.textContent = value;
  };
  set('history-summary-requests', Number(summary.total_requests || 0).toLocaleString('en-US'));
  set('history-summary-success', Number(summary.success_rows || 0) > 0
    ? `${(Number(summary.success_rate || 0) * 100).toFixed(1)}%`
    : '—');
  set('history-summary-tokens', fmtTok(Number(summary.total_tokens || 0)));
  set('history-summary-token-note', [
    `${t('analytics.inputTokens')} ${fmtTok(summary.input_tokens || 0)}`,
    `${t('analytics.outputTokens')} ${fmtTok(summary.output_tokens || 0)}`,
    `${t('detail.cacheRead')} ${fmtTok(summary.cache_read_tokens || 0)}`,
    `${t('detail.cacheCreation')} ${fmtTok(summary.cache_creation_tokens || 0)}`,
  ].join(' · '));
  set('history-summary-cost', fmtAggregateCost(summary));
  set('history-summary-cost-note', costCoverageNote(summary));
  renderCompactBreakdown('history-model-breakdown', summary.models || [], 'model');
  renderCompactBreakdown('history-provider-breakdown', summary.providers || [], 'provider');
  renderCompactBreakdown('history-scenario-breakdown', summary.scenarios || [], 'scenario');
}

function renderCompactBreakdown(id, items, dimension) {
  const root = document.getElementById(id);
  if (!root) return;
  const metricKey = historyBreakdownMetric === 'cost' ? 'cost_usd' : historyBreakdownMetric;
  const sorted = [...items].sort((a, b) => dimension === 'provider'
    ? compareProviderDisplay(a.name, b.name)
    : Number(b[metricKey] || 0) - Number(a[metricKey] || 0));
  const top = dimension === 'provider' ? sorted : sorted.slice(0, 5);
  if (!top.length) {
    const emptyHtml = `<span class="compact-breakdown-value">${t('analytics.noData')}</span>`;
    if (root.innerHTML !== emptyHtml) root.innerHTML = emptyHtml;
    return;
  }
  const total = items.reduce((sum, item) => sum + Number(item[metricKey] || 0), 0) || 1;
  const rowsHtml = top.map(item => {
    const name = !item.name || item.name === 'unknown' ? t('detail.unknown') : item.name;
    const label = item.provider ? `${name} (${item.provider})` : name;
    const value = Number(item[metricKey] || 0);
    return `
    <div class="compact-breakdown-row" role="button" tabindex="0" data-dimension="${escapeHtml(dimension)}" data-name="${escapeHtml(item.name || '')}" title="${escapeHtml(t('overview.drillHint'))}">
      <i class="compact-breakdown-fill" style="width:${Math.max(value > 0 ? 2 : 0, value / total * 100).toFixed(1)}%"></i>
      <span class="compact-breakdown-name">${escapeHtml(label)}</span>
      <span class="compact-breakdown-stat"><strong>${Number(item.requests || 0).toLocaleString('en-US')}</strong><small>${t('analytics.requests')}</small></span>
      <span class="compact-breakdown-stat"><strong>${fmtTok(Number(item.tokens || 0))}</strong><small>${t('th.tokens')}</small></span>
      <span class="compact-breakdown-stat" title="${escapeHtml(costCoverageNote(item))}"><strong>${fmtAggregateCost(item)}</strong><small>${t('analytics.cost')}</small></span>
    </div>`;
  }).join('');
  // Rows are drill-down buttons (role=button, tabindex=0). A metric switch or a
  // language change rewrites them; an unchanged answer leaves focus in place.
  if (root.innerHTML !== rowsHtml) root.innerHTML = rowsHtml;
}

// filterHistoryByBreakdown narrows the History view to the dimension the
// clicked summary breakdown row belongs to (model, provider, scenario).
function filterHistoryByBreakdown(dimension, name) {
  if (!name) return;
  const control = { model: 'model-filter', provider: 'provider-filter', scenario: 'scenario-filter' }[dimension];
  if (!control) return;
  if (dimension === 'provider') setViewPlatform(name);
  else document.getElementById(control).value = name;
  syncAdvancedFilters(false);
  scheduleHistoryRefresh({type: 'change'});
  syncViewState();
}

// setSegmentedSelection marks one button of a segmented control as selected,
// for sighted and assistive readers alike. The class alone is invisible to a
// screen reader, so the current time range or metric could not be determined.
function setSegmentedSelection(button) {
  button.parentElement.querySelectorAll('button').forEach(item => {
    const on = item === button;
    item.classList.toggle('active', on);
    item.setAttribute('aria-pressed', String(on));
  });
}

// Publish the initial selection too: before the first click the state exists
// only as a class in the markup.
function syncSegmentedState() {
  // Segmented controls only. Matching every active button also caught the
  // navigation tab, whose parent is the nav - so all seven tabs were announced
  // as pressed and the state went stale on the next tab switch. Navigation is
  // expressed by aria-current, which activateTab already maintains.
  document.querySelectorAll('.metric-segment button.active').forEach(button => {
    const group = button.parentElement;
    if (!group) return;
    group.querySelectorAll('button').forEach(item => {
      item.setAttribute('aria-pressed', String(item === button));
    });
  });
}
syncSegmentedState();

// Listeners are attached to the container's buttons, and the harness stub
// reports none, so the handler is named: a test can also dispatch at the
// container (detail: {prev} = button) and the switch runs the same code.
function applyHistoryBreakdownMetric(button) {
  historyBreakdownMetric = button.dataset.metric;
  setSegmentedSelection(button);
  lastHistoryRenderSig = '';
  if (lastHistorySummary) renderHistorySummary(lastHistorySummary);
}
document.querySelectorAll('#history-breakdown-metric button').forEach(button => {
  button.addEventListener('click', () => applyHistoryBreakdownMetric(button));
});
function historyGoToPage(p) {
  if (p < 1) p = 1;
  const max = Math.max(1, Math.ceil(historyTotal / historySize));
  if (p > max) p = max;
  historyPage = p;
  syncViewState();
  refreshHistory();
}

function renderHistoryPager() {
  const max = Math.max(1, Math.ceil(historyTotal / historySize));
  const pageInfo = document.getElementById('history-pageinfo');
  const pageTotal = document.getElementById('history-pagetotal');
  const prev = document.getElementById('btn-history-prev');
  const next = document.getElementById('btn-history-next');
  // The page counter sits between Previous and Next in one line; a bare
  // "Page 2 / 9" carries no role of its own, so assistive tech reads it as
  // "2 / 9". role=status announces the new page after a click, and the
  // aria-label names what the numbers count.
  if (pageInfo) {
    const label = t('history.pageLabel').replace('{page}', String(historyPage)).replace('{total}', String(max));
    if (pageInfo.getAttribute?.('role') !== 'status') pageInfo.setAttribute('role', 'status');
    if (pageInfo.getAttribute?.('aria-label') !== label) pageInfo.setAttribute('aria-label', label);
    const text = currentLang === 'zh' ? `第 ${historyPage} / ${max} 页` : `Page ${historyPage} / ${max}`;
    if (pageInfo.textContent !== text) pageInfo.textContent = text;
  }
  // The total is stated once, in the page heading's #history-count. Repeating
  // it here read as two different numbers ("1,670 entries" / "1,670 records").
  if (pageTotal && pageTotal.textContent !== '') pageTotal.textContent = '';
  if (prev) prev.disabled = historyPage <= 1;
  if (next) next.disabled = historyPage >= max;
  // The loaded page can differ from the one asked for (a shrinking result set
  // clamps it), so persist what is actually shown.
  syncViewState();
}

// The peak multiplier as billed, read from the record the backend wrote.
//
// This used to re-derive the multiplier from provider + model + start_time,
// mirroring history.peakSchedules, so a row the backfill had not reached would
// still show its badge. That mirror cannot exist any more: the schedule carries
// a Chinese public holiday calendar that the browser has no copy of, so on a
// holiday weekday the derivation says peak while the billed multiplier is
// off-peak - a badge on a row that was not charged for it. The stored column is
// the authority; both the live insert path and the startup backfill fill it for
// every row, so there is nothing left for a fallback to cover.
function effectivePeakMultiplier(h) {
  const stored = Number(h.peak_multiplier);
  return stored > 1 ? stored : 1;
}

// Peak or off-peak as billed, for the request detail view.
function billingWindowLabel(record) {
  const pm = effectivePeakMultiplier(record);
  return pm > 1 ? t('detail.peak') + ' \u00d7' + pm : t('detail.offPeak');
}

// fallbackFacts names what sent the request past its first candidate:
// the execution number (key-selection failures included) and, when it was
// recorded, the chain slot the request landed on.
function fallbackFacts(record) {
  const parts = [`${t('detail.attempt')} ${Number(record.attempt) || 1}`];
  if (Number(record.candidate_position) > 1) parts.push(`${t('detail.candidatePosition')} ${Number(record.candidate_position)}`);
  return parts.join(' · ');
}

function historyDisplayModel(record) {
  return record.response_model || record.upstream_model || record.model;
}

function renderHistory() {
  // The token tooltip lives on <body>, so replacing the table would leave it
  // showing numbers from a row that no longer exists.
  const staleTip = document.getElementById('history-token-tip');
  if (staleTip) staleTip.style.display = 'none';
  const tbody = document.getElementById('history-tbody');
  const countText = historyTotal + t(historyTotal === 1 ? 'status.countOne' : 'status.count') + (historyHasFilters() ? t('status.filtered') : '');
  const countEl = document.getElementById('history-count');
  if (countEl && countEl.textContent !== countText) countEl.textContent = countText;

  if (allHistory.length === 0) {
    tbody.innerHTML = '<tr><td colspan="10" class="empty-state">' + (historyHasFilters()
      ? emptyStateContent('history.noMatches', 'history.emptyFiltersHint')
      : emptyStateContent('empty.noHistory', 'data.localEmptyHint')) + '</td></tr>';
    return;
  }

  // Cap the DOM to the most recent rows to avoid rebuilding a huge <tbody>
  // after long sessions. The count above still reflects the full (filtered)
  // set, so the user only loses DOM rendering cost, not information.
  const limited = allHistory.length > HISTORY_RENDER_LIMIT
    ? allHistory.slice(0, HISTORY_RENDER_LIMIT)
    : allHistory;

  tbody.innerHTML = limited.map(h => {
    const rowId = h.id || `${h.start_time}_${h.model || 'unknown'}_${h.duration_ms || 0}`;
    const cost = h.cost_usd != null ? fmtCost(h.cost_usd) : '—';
    const detailsKnown = historyHasDetails(h);
    const outcomeKnown = historyHasOutcome(h);
    const streamLabel = outcomeKnown
      ? (h.streaming ? t('history.streaming') : t('history.nonStreaming'))
      : t('detail.unknown');
    const totalTokens = Number(h.input_tokens || 0) + Number(h.output_tokens || 0)
      + Number(h.cache_read_tokens || 0) + Number(h.cache_creation_tokens || 0);
    // The split the row used to carry as two columns. It rides on the second
    // line instead, where the cost cell already puts its own qualifier: two
    // more columns would have squeezed the table back into a horizontal
    // scrollbar on the narrower layouts for information that is secondary to
    // the total. The labels are the removed columns' own, because the figures
    // are the removed columns' values - prompt_tokens is raw input plus cache,
    // so calling it "input" here would name it after a different number.
    const tokenSplit = detailsKnown
      ? `${Number(h.prompt_tokens || 0).toLocaleString('en-US')} ${t('th.promptTokens')} / ${Number(h.output_tokens || 0).toLocaleString('en-US')} ${t('th.outputTokens')}`
      : t('detail.unknown');
    const pm = effectivePeakMultiplier(h);
    const peakMark = pm > 1
      ? ' <span class="badge badge-peak" title="' + escapeHtml(t('history.peakWindow')) + '">' + escapeHtml(t('detail.peak')) + ' ×' + pm + '</span>'
      : '';
    // The upstream channel is shown only where the platform publishes one.
    // Rendering the badge on every row with an empty value would suggest the
    // other platforms have a channel they are hiding; they simply do not
    // report one.
    //
    // The tooltip leads with the value, because the badge is clamped to keep a
    // long channel from reflowing the model cell and the clipped text would
    // otherwise be unrecoverable. The explanation follows it.
    const channelMark = h.upstream_channel
      ? ' <span class="badge badge-channel" title="' + escapeHtml(h.upstream_channel + ' — ' + t('history.upstreamChannelHint')) + '">' + escapeHtml(h.upstream_channel) + '</span>'
      : '';
    // A request served by a later candidate is the one thing a row that looks
    // identical to a primary-served request hides: attempt counts key-selection
    // failures and later candidates, candidate position is the chain slot after
    // capacity filtering. Either above 1 means a fallback fired. Only known
    // outcomes carry these numbers, so an unknown row cannot claim to be one.
    const fellBack = outcomeKnown && ((Number(h.attempt) || 1) > 1 || (Number(h.candidate_position) || 1) > 1);
    const fallbackMark = fellBack
      ? `<span class="badge badge-fallback" title="${escapeHtml(t('history.fallbackBadgeHint').replace('{a}', fallbackFacts(h)))}">${escapeHtml(t('history.fallbackBadge'))}</span>`
      : '';
    // Keep routing and canonical identities in details without adding row height.
    const servedModel = historyDisplayModel(h);
    return `
    <tr data-id="${escapeHtml(rowId)}" tabindex="0" aria-haspopup="dialog" data-provider="${escapeHtml(h.provider || '')}" style="cursor: pointer;">
      <td><time class="history-timestamp" datetime="${escapeHtml(h.start_time || '')}" title="${escapeHtml(h.start_time || '')}">${fmtRelativeTime(h.start_time)}<small>${fmtDate(h.start_time)}</small></time>${peakMark}</td>
      <td><div class="history-status-stack">${outcomeKnown ? `<span class="badge ${h.success ? 'badge-success' : 'badge-error'}" title="${h.success ? t('badge.success') : t('badge.fail')}">${h.success ? t('badge.success') : t('badge.fail')}</span>` : `<span class="badge badge-unknown" title="${t('detail.unknown')}">${t('detail.unknown')}</span>`}<small class="history-stream-state">${streamLabel}</small>${fallbackMark}</div></td>
      <td><div class="history-model-cell"><strong title="${escapeHtml(servedModel)}">${escapeHtml(servedModel) || '—'}</strong><small>${escapeHtml(providerLabel(h.provider))}${channelMark}</small></div></td>
      <td>${h.reasoning_effort ? `<span class="badge badge-effort" title="${escapeHtml(t('th.effortHint'))}">${escapeHtml(h.reasoning_effort)}</span>` : '—'}</td>
      <td>${h.key_hint ? `<code class="history-key-hint" title="${escapeHtml(t('th.keyHintTooltip'))}">${escapeHtml(h.key_hint)}</code>` : '—'}</td>
      <td><button type="button" class="history-token-trigger" data-token-id="${escapeHtml(rowId)}" aria-label="${t('detail.title')}">${totalTokens.toLocaleString('en-US')}</button><br><small>${tokenSplit}</small></td>
      <td>${cost}<br><small>${costSourceLabel(h.cost_source)}</small></td>
      <td>${h.first_byte_ms ? fmtDuration(h.first_byte_ms) : '—'}</td>
      <td>${outcomeKnown ? gradeDuration(h, fmtDuration(h.duration_ms)) : '—'}</td>
      <td title="${escapeHtml(generationThroughputHint(h, detailsKnown && h.success ? requestThroughput(h) : null))}">${fmtGenerationThroughput(h.generation_tokens_per_second)}</td>
    </tr>
  `}).join('');

  bindHistoryTokenTooltips(tbody);

  // Add pointer and keyboard handlers for detail modal.
  tbody.querySelectorAll('tr[data-id]').forEach(row => {
    const open = function() {
      const rowId = this.dataset.id;
      const record = allHistory.find(h => {
        const expectedId = h.id || `${h.start_time}_${h.model || 'unknown'}_${h.duration_ms || 0}`;
        return expectedId === rowId;
      });
      if (record) showHistoryDetail(record);
    };
    row.addEventListener('click', open);
    row.addEventListener('keydown', function(e) {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        open.call(this);
      }
    });
  });
}

function bindHistoryTokenTooltips(root) {
  let tip = document.getElementById('history-token-tip');
  if (!tip) {
    tip = document.createElement('div');
    tip.id = 'history-token-tip';
    tip.className = 'chart-tip history-token-tip';
    document.body.appendChild(tip);
  }
  const hide = () => { tip.style.display = 'none'; };
  root.querySelectorAll('.history-token-trigger').forEach(trigger => {
    const show = () => {
      const record = allHistory.find(item => {
        const id = item.id || `${item.start_time}_${item.model || 'unknown'}_${item.duration_ms || 0}`;
        return id === trigger.dataset.tokenId;
      });
      if (!record) return;
      const prompt = Number(record.input_tokens || 0) + Number(record.cache_read_tokens || 0) + Number(record.cache_creation_tokens || 0);
      const total = prompt + Number(record.output_tokens || 0);
      const rate = prompt > 0 ? Number(record.cache_read_tokens || 0) / prompt * 100 : 0;
      tip.innerHTML = chartTooltipMarkup(currentLang === 'zh' ? 'Token 明细' : 'Token details', [
        {label:t('detail.inputTokens'),value:Number(record.input_tokens||0).toLocaleString('en-US'),color:'#818cf8'},
        {label:t('detail.cacheRead'),value:Number(record.cache_read_tokens||0).toLocaleString('en-US'),color:'#fbbf24'},
        {label:t('detail.cacheCreation'),value:Number(record.cache_creation_tokens||0).toLocaleString('en-US'),color:'#fb7185'},
        {label:t('detail.outputTokens'),value:Number(record.output_tokens||0).toLocaleString('en-US'),color:'#34d399'},
      ], [
        {label:t('analytics.cacheHitShort'),value:prompt>0?`${rate.toFixed(1)}%`:'—'},
        {label:t('analytics.totalTokens'),value:total.toLocaleString('en-US')},
      ]);
      tip.style.display = 'block';
      const rect = trigger.getBoundingClientRect();
      const bounds = tip.getBoundingClientRect();
      const left = Math.max(12, Math.min(innerWidth - bounds.width - 12, rect.right - bounds.width));
      const top = rect.bottom + bounds.height + 10 <= innerHeight ? rect.bottom + 8 : Math.max(12, rect.top - bounds.height - 8);
      tip.style.left = `${left}px`;
      tip.style.top = `${top}px`;
    };
    trigger.addEventListener('pointerenter', show);
    trigger.addEventListener('pointerleave', hide);
    trigger.addEventListener('focus', show);
    trigger.addEventListener('blur', hide);
    trigger.addEventListener('click', hide);
  });
}

/* ── /api/config ───────────────────────────────────────────────── */
let runtimeConfigRequest = null;

async function refreshConfig() {
  const autostartToggle = document.getElementById('toggle-autostart');
  const notifyToggle = document.getElementById('toggle-notify');
  if (document.hidden || runtimeConfigRequest || autostartToggle?._changing || notifyToggle?._changing) return;
  const controller = runtimeConfigRequest = new AbortController();
  const deadline = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
  try {
    const r = await fetch('/api/config', {signal: controller.signal});
    if (!r.ok) return;
    const d = await r.json();
    if (runtimeConfigRequest !== controller || controller.signal.aborted) return;
    if (autostartToggle && !autostartToggle._changing && autostartToggle.checked !== !!d.autostart) autostartToggle.checked = !!d.autostart;
    if (notifyToggle    && !notifyToggle._changing    && notifyToggle.checked !== !!d.notify)       notifyToggle.checked    = !!d.notify;
  } catch (_) {
    // Keep the last confirmed switches; saves report their own errors.
  } finally {
    clearTimeout(deadline);
    if (runtimeConfigRequest === controller) runtimeConfigRequest = null;
  }
}

/* ── /api/catalog/lock & /api/catalog/sync ─────────────────────── */
let catalogAgeRequest = null;

async function refreshCatalogAge(force = false) {
  if (catalogAgeRequest && !force) return;
  catalogAgeRequest?.abort();
  const controller = catalogAgeRequest = new AbortController();
  const deadline = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
  try {
    const r = await fetch('/api/catalog/lock', {signal: controller.signal});
    if (!r.ok) return;
    const d = await r.json();
    if (catalogAgeRequest !== controller || controller.signal.aborted) return;
    const el = document.getElementById('catalog-age');
    if (!el) return;
    const text = d.synced
      ? t('setting.catalogAge').replace('{age}', fmtAge(d.age_seconds))
      : t('setting.catalogNotSynced');
    if (el.textContent !== text) el.textContent = text;
  } catch(e) {
    // Keep the last successful catalog age; the metrics poll reports connection health.
  } finally {
    clearTimeout(deadline);
    if (catalogAgeRequest === controller) catalogAgeRequest = null;
  }
}

async function refreshCatalog() {
  const buttons = ['btn-refresh-catalog', 'btn-catalog-resync']
    .map(id => document.getElementById(id))
    .filter(Boolean);
  const labels = buttons.map(b => b.textContent);
  buttons.forEach(b => { b.disabled = true; });
  buttons.forEach(b => { b.textContent = t('catalog.syncing'); });
  try {
    const r = await fetch('/api/catalog/sync', { method: 'POST' });
    if (r.ok) {
      await refreshCatalogAge(true);
      // The model browser is showing the previous catalog, so a successful
      // sync has to refresh what is on screen - otherwise the one place an
      // operator looks to confirm the sync still shows the old set.
      CatalogModule.load(true);
      toast(t('toast.catalogSynced'), 'success');
    } else {
      const txt = await r.text();
      console.error('Catalog refresh failed:', txt);
      toast(t('toast.catalogSyncFailed') + txt, 'error');
    }
  } catch(e) {
    console.error('Catalog refresh network error:', e);
    toast(t('toast.catalogNetworkError'), 'error');
  } finally {
    buttons.forEach((b, i) => { b.disabled = false; b.textContent = labels[i]; });
  }
}

/* ── Model catalog browser ───────────────────────────────────── */
// Shows what this instance can actually send to, grouped by platform. It reads
// /api/catalog/models, which answers from the proxy's own /v1/models listing:
// that applies the active-site scope and each platform's live roster, so the
// browser never advertises a model that would fail on use.
// trapModalFocus keeps Tab inside a visible aria-modal dialog. The listener is
// on document, not on the modal: when focus sits outside the dialog (a click on
// the backdrop blurs to <body>), a modal-bound listener never sees the event
// and Tab walks the page behind the overlay. Idempotent, so every open path can
// call it without binding twice.
function trapModalFocus(modal) {
  if (!modal || modal.dataset.focusTrap) return;
  modal.dataset.focusTrap = '1';
  // A native <dialog> opens through showModal() and carries `open`, not the
  // `.visible` class the custom overlays use; both count as shown.
  const shown = el => el.classList.contains('visible') || (el.tagName === 'DIALOG' && el.open);
  document.addEventListener('keydown', e => {
    if (e.key !== 'Tab' || !shown(modal)) return;
    // Only the topmost visible overlay owns the keyboard.
    const traps = [...document.querySelectorAll('[data-focus-trap]')].filter(shown);
    if (traps.length > 0 && traps[traps.length - 1] !== modal) return;
    const focusables = [...modal.querySelectorAll('button, input, select, textarea, [tabindex]:not([tabindex="-1"])')]
      .filter(el => !el.disabled && el.offsetParent !== null);
    if (focusables.length === 0) return;
    const first = focusables[0];
    const last = focusables[focusables.length - 1];
    if (!modal.contains(document.activeElement)) {
      e.preventDefault();
      (e.shiftKey ? last : first).focus();
      return;
    }
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  });
}

const CatalogModule = {
  models: [],
  scope: '',
  previousFocus: null,

  init() {
    document.getElementById('btn-view-catalog')?.addEventListener('click', () => this.open());
    document.getElementById('catalog-modal-close')?.addEventListener('click', () => this.close());
    const modal = document.getElementById('catalog-modal');
    modal?.addEventListener('click', e => {
      if (e.target === modal) this.close();
    });
    // The dialog is aria-modal, so keyboard focus must stay inside it and the
    // Escape key must close it like every other overlay on this page.
    trapModalFocus(modal);
    document.getElementById('catalog-platform-filter')?.addEventListener('change', () => this.render());
    document.getElementById('catalog-search')?.addEventListener('input', () => this.render());
    document.getElementById('btn-catalog-resync')?.addEventListener('click', () => {
      // The handler disables the button, which drops focus to <body> and lets
      // Tab escape the aria-modal dialog. Move focus to the search box first.
      document.getElementById('catalog-search')?.focus();
      refreshCatalog();
    });
  },

  async open() {
    this.previousFocus = document.activeElement;
    document.getElementById('catalog-modal')?.classList.add('visible');
    document.getElementById('catalog-search')?.focus();
    await refreshCatalogAge();
    await this.load();
  },

  close() {
    document.getElementById('catalog-modal')?.classList.remove('visible');
    if (this.previousFocus && typeof this.previousFocus.focus === 'function') {
      this.previousFocus.focus();
    }
    this.previousFocus = null;
  },

  async load(force = false) {
    if (this.models.length && !force) this.render();
    try {
      const r = await fetch('/api/catalog/models');
      // A failed lookup is not an empty one. Without this check the error body
      // has no `models`, the list renders as "no models match", and the reader
      // is told this instance serves nothing rather than that the lookup broke.
      if (!r.ok) throw new Error('HTTP ' + r.status);
      const data = await r.json();
      this.models = Array.isArray(data.models) ? data.models : [];
      this.scope = data.scope || '';
      this.renderPlatforms();
      this.render();
    } catch (e) {
      const list = document.getElementById('catalog-model-list');
      if (list) list.innerHTML = `<div class="catalog-empty">${escapeHtml(t('catalog.loadFailed'))}</div>`;
    }
  },

  renderPlatforms() {
    const select = document.getElementById('catalog-platform-filter');
    if (!select) return;
    const providers = [...new Set(this.models.map(m => m.provider).filter(Boolean))]
      .sort(compareProviderDisplay);
    const previous = select.value;
    const option = (label, value) => {
      const item = document.createElement('option');
      item.value = value;
      item.textContent = label;
      return item;
    };
    select.replaceChildren(option(t('filter.allProviders'), ''),
      ...providers.map(p => option(`${platformLabel(p)} (${this.models.filter(m => m.provider === p).length})`, p)));
    select.value = providers.includes(previous) ? previous : '';
    window.CustomSelect?.sync(select);
  },

  render() {
    const list = document.getElementById('catalog-model-list');
    if (!list) return;
    const platform = document.getElementById('catalog-platform-filter')?.value || '';
    const term = (document.getElementById('catalog-search')?.value || '').trim().toLowerCase();
    const shown = this.models.filter(m =>
      (!platform || m.provider === platform) &&
      (!term || m.id.toLowerCase().includes(term) || (m.name || '').toLowerCase().includes(term)));

    const subtitle = document.getElementById('catalog-modal-subtitle');
    if (subtitle) {
      const parts = [t('catalog.count').replace('{n}', shown.length)];
      if (this.scope) parts.push(t('catalog.scoped').replace('{site}', platformLabel(this.scope)));
      if (shown.length !== this.models.length) parts.push(t('catalog.ofTotal').replace('{n}', this.models.length));
      subtitle.textContent = parts.join(' · ');
    }

    if (!shown.length) {
      list.innerHTML = `<div class="catalog-empty">${escapeHtml(t('catalog.empty'))}</div>`;
      return;
    }

    // Grouped by platform so the answer to "what can this platform serve" is
    // one block rather than a filtered flat list the reader has to reassemble.
    const groups = new Map();
    shown.forEach(m => {
      if (!groups.has(m.provider)) groups.set(m.provider, []);
      groups.get(m.provider).push(m);
    });
    const ordered = [...groups.keys()].sort(compareProviderDisplay);

    list.innerHTML = ordered.map(provider => {
      const rows = groups.get(provider)
        .sort((a, b) => a.id.localeCompare(b.id))
        .map(m => {
          const badges = [];
          if (m.context_window) badges.push(`${fmtCompactTokens(m.context_window)} ${t('catalog.ctx')}`);
          if (m.max_output) badges.push(`${fmtCompactTokens(m.max_output)} ${t('catalog.out')}`);
          if (m.input_per_m || m.output_per_m) badges.push(`$${fmtDecimal(m.input_per_m)} / $${fmtDecimal(m.output_per_m)}`);
          if (m.tool_call) badges.push(t('catalog.tools'));
          if (m.vision) badges.push(t('catalog.vision'));
          if (m.reasoning) badges.push(t('catalog.reasoning'));
          if (m.routes_to) badges.push(`\u2192 ${m.routes_to}`);
          const name = m.name && m.name !== m.id ? `<div class="catalog-model-name">${escapeHtml(m.name)}</div>` : '';
          return `<div class="catalog-model-row">
            <div class="catalog-model-main">
              <code class="catalog-model-id" title="${escapeHtml(m.id)}">${escapeHtml(m.id)}</code>
              ${name}
            </div>
            <div class="catalog-model-badges">${badges.map(b => `<span class="catalog-badge">${escapeHtml(b)}</span>`).join('')}</div>
          </div>`;
        }).join('');
      const info = providerInfo(provider);
      return `<section class="catalog-group">
        <header class="catalog-group-head">
          <span class="catalog-dot" style="background:${info?.color || 'var(--ui-cyan)'}"></span>
          <span class="catalog-group-name">${escapeHtml(platformLabel(provider))}</span>
          <span class="catalog-group-count">${groups.get(provider).length}</span>
        </header>
        ${rows}
      </section>`;
    }).join('');
  },
};

/* ── Toggle actions ────────────────────────────────────────────── */
async function toggleProxy(el) {
  el._changing = true;
  try {
    const action = el.checked ? 'start' : 'stop';
    const r = await fetch('/api/proxy/' + action, { method: 'POST' });
    if (r.ok) {
      toast(el.checked ? t('toast.proxyStarted') : t('toast.proxyStopped'), 'success');
    } else {
      el.checked = !el.checked;
      toast(t('toast.proxyActionFailed'), 'error');
    }
  } catch(e) {
    el.checked = !el.checked;
    toast(t('toast.networkError'), 'error');
  }
  setTimeout(() => { el._changing = false; }, 1000);
}

async function toggleAutostart(el) {
  await saveRuntimeSetting(el, 'autostart');
}

async function toggleNotify(el) {
  await saveRuntimeSetting(el, 'notify');
}

async function saveRuntimeSetting(el, field) {
  if (el.disabled) return;
  cancelTabRequests('settings');
  const requested = el.checked;
  clearSettingsFieldError();
  el.disabled = true;
  el._changing = true;
  try {
    await settingsRequest('/api/config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ [field]: requested })
    }, true);
    showSaveStatus(t('status.saveOk'), 'success');
  } catch (e) {
    if (!e.unknown && !e.saved) el.checked = !requested;
    el.disabled = false;
    showSettingsError(e, field);
  } finally {
    el.disabled = false;
    el._changing = false;
  }
}

/* ── CSV export ────────────────────────────────────────────────── */
// Model names and error messages reach this file from upstream responses, so a
// value starting with = + - @ would run as a formula when the CSV is opened in
// Excel or Sheets. Prefixing those with a quote neutralises them.
function escapeCSV(value) {
  if (value == null) return '';
  const str = String(value);
  const escaped = str.replace(/"/g, '""');
  if (/^[=+\-@\t\r]/.test(str)) return `"'${escaped}"`;
  if (/[,"\n\r]/.test(str)) return `"${escaped}"`;
  return str;
}

const HISTORY_CSV_COLUMNS = [
  ['id', r => r.id],
  ['start_time', r => r.start_time],
  ['model', r => r.model],
  ['provider', r => r.provider],
  ['scenario', r => r.scenario],
  ['input_tokens', r => r.input_tokens],
  ['prompt_tokens', r => r.prompt_tokens],
  ['cache_read_tokens', r => r.cache_read_tokens],
  ['cache_creation_tokens', r => r.cache_creation_tokens],
  ['output_tokens', r => r.output_tokens],
  ['cost_usd', r => r.cost_usd],
  ['cost_source', r => r.cost_source],
  ['details_known', r => historyHasDetails(r)],
  ['reasoning_effort', r => r.reasoning_effort || ''],
  ['key_hint', r => r.key_hint || ''],
  ['first_byte_ms', r => r.first_byte_ms || null],
  ['duration_ms', r => historyHasOutcome(r) ? r.duration_ms : null],
  ['streaming', r => historyHasOutcome(r) ? r.streaming : null],
  ['attempt', r => historyHasOutcome(r) ? r.attempt : null],
  ['success', r => historyHasOutcome(r) ? r.success : null],
  ['error_msg', r => r.error_msg || ''],
  ['first_event_ms', r => r.first_event_ms ?? null],
  ['first_content_ms', r => r.first_content_ms ?? null],
  ['message_end_ms', r => r.message_end_ms ?? null],
  ['content_tokens_per_second', r => r.content_tokens_per_second ?? null],
  ['event_tokens_per_second', r => r.event_tokens_per_second ?? null],
  ['generation_first_output_ms', r => r.generation_sample?.first_output_ms ?? null],
  ['generation_duration_ms', r => r.generation_sample?.duration_ms ?? null],
  ['generation_output_tokens', r => r.generation_sample?.output_tokens ?? null],
  ['generation_tokens_per_second', r => r.generation_tokens_per_second ?? null],
  ['outcome_known', r => historyHasOutcome(r)],
  ['requested_model', r => r.requested_model || ''],
  ['response_model', r => r.response_model || ''],
  ['upstream_model', r => r.upstream_model || ''],
  ['upstream_channel', r => r.upstream_channel || ''],
  ['candidate_position', r => r.candidate_position ?? null],
];

// Export downloads the CSV from the server in one streamed response. Letting
// the browser's download manager fetch the attachment directly left the page
// unable to tell whether the file arrived whole: a transfer cut short (a proxy
// read timeout, a dropped connection) still ended as a saved file with its
// last row cut mid-line. Reading the stream lets the export count complete
// rows as they arrive, show progress, and refuse to save a body that does not
// end in a newline. Chunks are CSV lines, never parsed JSON objects.
let historyExporting = false;
async function exportHistoryCSV() {
  // One export at a time: the palette's export command is reachable while an
  // export is in flight, and a second download would race the first.
  if (historyExporting) return;
  historyExporting = true;
  const btn = document.getElementById('history-export');
  if (btn) { btn.disabled = true; btn.textContent = t('export.working'); }
  try {
    // Snapshot the filters once: the user may change them while the request
    // is in flight, and the export must keep the scope they asked for.
    const params = historyQueryParams(1, 1);
    params.delete('page');
    params.delete('size');
    const r = await fetch(`/api/history/export?${params}`);
    if (!r.ok) throw new Error(`history export: ${r.status}`);
    const type = r.headers.get('Content-Type') || '';
    if (!type.startsWith('text/csv')) throw new Error(`unexpected content type: ${type}`);
    // The body is read chunk by chunk when the response supports it (every
    // browser does; the test shim may not) so the count grows while the file
    // downloads. The check for a complete file runs once at the end.
    const streaming = r.body && typeof r.body.getReader === 'function';
    let body = '';
    if (streaming) {
      const reader = r.body.getReader();
      const decoder = new TextDecoder('utf-8');
      const setProgress = n => {
        btn.textContent = n > 0 ? `${t('export.working')} ${n.toLocaleString('en-US')}` : t('export.working');
      };
      for (;;) {
        const {done, value} = await reader.read();
        if (done) break;
        body += decoder.decode(value, {stream: true});
        // Complete newlines so far: a row can hold a newline inside a quoted
        // field, so this counts lines for progress, not CSV records.
        setProgress((body.match(/\n/g) || []).length - 1);
      }
      body += decoder.decode();
    } else {
      body = await r.text();
    }
    // The server writes a BOM first and ends every row with a newline. A body
    // that does not end in one reached its last row only partially: saving it
    // would hand the user a quietly truncated file. (A stream that closed
    // cleanly is how truncation shows up; an aborted connection rejects
    // read() and lands in the catch below.)
    if (!body.endsWith('\n')) throw new Error('history export ended mid-row');
    const total = (body.match(/\n/g) || []).length - 1; // every line but the header
    if (total <= 0) { toast(t('export.empty')); return; }
    const url = URL.createObjectURL(new Blob([body], {type: 'text/csv;charset=utf-8;'}));
    const link = document.createElement('a');
    link.href = url;
    link.download = `routatic-proxy-history-${new Date().toISOString().slice(0, 10)}.csv`;
    link.click();
    URL.revokeObjectURL(url);
    toast(t('export.ok').replace('{n}', total.toLocaleString('en-US')));
  } catch (e) {
    toast(t('export.fail'));
    console.error('CSV export failed:', e);
  } finally {
    historyExporting = false;
    if (btn) { btn.disabled = false; btn.textContent = t('export.csv'); }
  }
}

/* ── Connection health ─────────────────────────────────────────── */
// The dashboard polls every few seconds and used to swallow every fetch error,
// so a dead backend looked identical to an idle one: stale numbers, green dot,
// no hint anything was wrong. Track consecutive failures instead and surface a
// stale badge once a couple of polls in a row have failed, which keeps a single
// dropped request from flapping the UI.
const CONN = { fails: 0, threshold: 2, lastOk: null };

function markPollOk() {
  CONN.fails = 0;
  CONN.lastOk = Date.now();
  const el = document.getElementById('conn-stale');
  if (el) {
    el.hidden = true;
    el.title = '';
  }
  document.getElementById('status-badge')?.classList.remove('is-stale');
}

function markPollFail() {
  CONN.fails++;
  if (CONN.fails < CONN.threshold) return;
  const el = document.getElementById('conn-stale');
  if (!el) return;
  el.hidden = false;
  const secs = CONN.lastOk ? Math.round((Date.now() - CONN.lastOk) / 1000) : null;
  // The element is a live region; rewriting it every poll with a changing
  // second count interrupts a screen reader every three seconds. Keep the
  // announced text constant and put the elapsed detail in the tooltip.
  const text = t('status.stale');
  if (el.textContent !== text) el.textContent = text;
  el.title = secs != null ? t('status.staleFor').replace('{secs}', secs) : '';
  // A stale panel must not keep claiming the proxy is up.
  const dot = document.getElementById('status-dot');
  if (dot) dot.className = 'status-dot stale';
  const badge = document.getElementById('status-badge');
  if (badge) badge.classList.add('is-stale');
}

/* ── Helpers ───────────────────────────────────────────────────── */
// Platform identity lives in Go (internal/site): which platforms exist, what
// they are called, their order and their visibility. This map holds only what
// the dashboard adds on top - a colour, and the labels the selectors offer.
// site_parity_test.go fails if the two lists drift, so hiding a platform is a
// registry change plus this map, not two independently editable lists.
//
// HIDDEN_PLATFORMS keeps the labels for platforms the dashboard no longer
// offers: history and analytics rows recorded under them must still render a
// name instead of a raw id.
const HIDDEN_PLATFORMS = {
  'opencode-zen': {name: 'OpenCode Zen', color: '#34d399'},
  'aws-bedrock': {name: 'AWS Bedrock', color: '#fbbf24'},
  'openrouter': {name: 'OpenRouter', color: '#fb7185'},
};

const PROVIDERS = {
  'opencode-go': {name: 'OpenCode Go', color: '#818cf8'},
  'commandcode': {name: 'CommandCode', color: '#22d3ee'},
  'cline-pass': {name: 'ClinePass', color: '#f472b6'},
  'workbuddy': {name: 'WorkBuddy', color: '#facc15'},
};

function providerInfo(provider) {
  const id = String(provider || '').replace(/_/g, '-');
  return PROVIDERS[id] || HIDDEN_PLATFORMS[id] || null;
}

// Every platform in presentation order, hidden ones included, mirroring
// site.Order. A row recorded under a platform the dashboard no longer offers
// must still sort where the registry puts it rather than after every unknown
// name.
const PROVIDER_ORDER = [...Object.keys(PROVIDERS), ...Object.keys(HIDDEN_PLATFORMS)];

// Display only: configured routing and fallback chains keep their own order.
function compareProviderDisplay(a, b) {
  const rank = provider => {
    const index = PROVIDER_ORDER.indexOf(String(provider || '').replace(/_/g, '-'));
    return index < 0 ? PROVIDER_ORDER.length : index;
  };
  return rank(a) - rank(b) || String(a || '').localeCompare(String(b || ''));
}

async function fetchJSON(url, options) {
  const response = await fetch(url, options);
  if (!response.ok) throw new Error(`HTTP ${response.status}: ${(await response.text()).trim()}`);
  return response.json();
}

function providerColor(provider) {
  return providerInfo(provider)?.color || '#98989d';
}

// A breaker is keyed by provider/model, so the provider is the prefix before
// the first slash. A key with no slash has no platform to attribute it to and
// is reported as unknown rather than guessed at.
function providerOfModelKey(key) {
  const at = String(key || '').indexOf('/');
  return at < 0 ? '' : String(key).slice(0, at);
}

// Threshold colours for a success rate: green only when nothing failed, amber
// for a small tail of failures, red once the tail is large enough to matter.
// 'unknown' has no colour of its own so a missing measurement never renders as
// a good one.
function successColor(level) {
  if (level === 'ok') return 'var(--ui-green)';
  if (level === 'warn') return 'var(--ui-amber)';
  if (level === 'crit') return 'var(--ui-red)';
  return 'var(--ui-muted)';
}

// "How many days is this balance good for?" - the one figure a raw balance
// cannot answer, because the same number is comfortable or alarming depending
// on the burn rate.
//
// Both inputs must come from the same source, or the ratio mixes two accounts:
// a platform-published balance divided by this instance's ledger would report a
// runway for traffic the platform never saw. Callers pass the platform's own
// remainder and its own periodic usage, and the function reports null rather
// than guessing when either is missing or the platform is not spending.
//
// Days are computed against the period the usage covers, so a daily figure and
// a weekly figure yield the same rate.
function runwayDays(remaining, periodUsage, periodDays) {
  // Absent is checked before numeric coercion, because Number(null) is 0 and
  // would otherwise report an unknown balance as an exhausted one - the
  // difference between "no data" and "no money".
  if (remaining == null || periodUsage == null) return null;
  const left = Number(remaining);
  const spent = Number(periodUsage);
  if (!Number.isFinite(left) || !Number.isFinite(spent)) return null;
  if (left <= 0) return 0;
  if (spent <= 0 || periodDays <= 0) return null;
  const perDay = spent / periodDays;
  if (!(perDay > 0)) return null;
  return left / perDay;
}

// Renders a runway as "~12 days" / "<1 day" and nothing at all when unknown.
function fmtRunway(days) {
  if (days == null) return '';
  if (days <= 0) return t('runway.depleted');
  if (days < 1) return t('runway.lessThanDay');
  if (days > 999) return t('runway.over999');
  return t('runway.days').replace('{n}', String(Math.floor(days)));
}

function providerLabel(provider) {
  // A hidden platform still has a name, so rows recorded under it keep
  // rendering one instead of falling back to the raw id. The registry is the
  // list of platforms this proxy routes to, so a value it does not own - the
  // direct passthrough stores "anthropic" - is only capitalised, which reads as
  // a name without claiming the id is routable.
  const known = providerInfo(provider)?.name;
  if (known) return known;
  const id = String(provider || '');
  return id ? id.charAt(0).toUpperCase() + id.slice(1) : t('detail.unknown');
}

function emptyStateContent(titleKey, hintKey) {
  return `<strong>${escapeHtml(t(titleKey))}</strong><p class="empty-state-note">${escapeHtml(t(hintKey))}</p>`;
}

function historyHasDetails(record) {
  return record.details_known !== false && typeof record.success === 'boolean';
}

function historyHasOutcome(record) {
  return record.outcome_known ?? historyHasDetails(record);
}

function costSourceLabel(source) {
  return source === 'provider' ? t('history.costProvider')
    : source === 'estimated' ? t('history.costEstimated') : t('detail.unknown');
}

function viewProviderHistory(provider) {
  resetHistoryFilters(false);
  setViewPlatform(provider);
  activateTab('history');
  syncViewState();
}

// viewDistributionHistory opens the History tab narrowed to one breakdown row -
// a platform, and the model on a model row. The model filter is exact equality
// server-side, which is what the analytics breakdown groups by.
function viewDistributionHistory(provider, model) {
  resetHistoryFilters(false);
  if (provider) setViewPlatform(provider);
  const modelInput = document.getElementById('model-filter');
  if (model && modelInput) modelInput.value = model;
  activateTab('history');
  syncViewState();
}

function fmt(n) { return n != null ? Number(n).toLocaleString('en-US') : '—'; }
// Credits and unit prices can be much smaller than the generic number's three decimals.
function fmtDecimal(n) {
  return Number.isFinite(n) ? n.toLocaleString('en-US', {maximumSignificantDigits: 10}) : '—';
}
function fmtTok(n) {
  const value = Number(n || 0);
  if (value >= 1_000_000_000_000) return (value / 1_000_000_000_000).toFixed(1) + 'T';
  if (value >= 1_000_000_000) return (value / 1_000_000_000).toFixed(1) + 'B';
  if (value >= 1_000_000) return (value / 1_000_000).toFixed(1) + 'M';
  if (value >= 1000) return (value / 1000).toFixed(1) + 'K';
  return String(value);
}

function totalUsageTokens(item) {
  return Number(item?.input_tokens || 0) + Number(item?.output_tokens || 0)
    + Number(item?.cache_read_tokens || 0) + Number(item?.cache_creation_tokens || 0);
}

function hasUsageTokens(item) {
  return ['input_tokens', 'output_tokens', 'cache_read_tokens', 'cache_creation_tokens']
    .every(key => Number.isFinite(item?.[key]));
}

function fillRecentDailyTrend(points, days) {
  const byDate = new Map((points || []).map(point => [point.date, point]));
  const end = new Date();
  end.setUTCHours(0, 0, 0, 0);
  const start = new Date(end);
  start.setUTCDate(start.getUTCDate() - Math.max(0, days - 1));
  const result = [];
  while (start <= end) {
    const date = utcDateInputValue(start);
    result.push(byDate.get(date) || {date, requests:0, known_requests:0, error_requests:0, input_tokens:0, output_tokens:0, cache_read_tokens:0, cache_creation_tokens:0, cost_usd:0});
    start.setUTCDate(start.getUTCDate() + 1);
  }
  return result;
}

// Costs here are often fractions of a cent, so a fixed 2-decimal format
// collapses real spend to "$0.00".
//
// Sub-cent amounts keep exactly six places, the precision the platform's own
// usage page reports for a run: a row can then be read against that page digit
// for digit, and a column of them lines up instead of drifting between five and
// six as trailing zeros come and go.
//
// At a cent and above, money reads as money - two places minimum, never padded
// out to six, so a $60 total does not become "$60.000000". A charge too small
// for six places to show at all keeps more of them, so a real amount never
// renders as free.
function fmtCost(v) {
  if (v == null || !isFinite(v)) return '—';
  const n = Number(v);
  if (n === 0) return '$0.00';
  const abs = Math.abs(n);
  if (abs < 0.000000001) return '$' + fmtDecimal(n);
  if (abs < 0.000001) return '$' + n.toFixed(9);
  if (abs < 0.01) return '$' + n.toFixed(6);
  return '$' + n.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 6 });
}

// A per-request average is a derived figure, not a bill, so it is rounded to a
// readable precision instead of fmtCost's full significant digits: thirteen
// decimals of an average invite the reader to trust digits that are noise.
function fmtAvgCost(v) {
  if (v == null || !isFinite(v)) return '—';
  const n = Number(v);
  if (n === 0) return '$0.00';
  const abs = Math.abs(n);
  if (abs < 0.00005) return fmtCost(n);
  if (abs < 0.001) return '$' + n.toFixed(4);
  if (abs < 0.01) return '$' + n.toFixed(3);
  return '$' + n.toFixed(2);
}

// Output tokens per second of wall time. Zero means the window held no
// measured successful request, which is unknown rather than "0 tok/s", so the
// column stays blank instead of asserting a standstill.
function fmtThroughput(v) {
  const n = Number(v);
  if (!isFinite(n) || n <= 0) return '—';
  if (n >= 100) return n.toFixed(0);
  if (n >= 10) return n.toFixed(1);
  return n.toFixed(2);
}

// Source rates are nullable: zero is a measured value, never "no samples".
function fmtGenerationThroughput(value) {
  if (typeof value !== 'number' || !Number.isFinite(value) || value < 0) return '—';
  return value.toLocaleString(localeTag(), {minimumFractionDigits: 1, maximumFractionDigits: 1}) + ' ' + t('unit.tokensPerSecond');
}

function generationThroughputHint(record, average) {
  const parts = [t('analytics.generationThroughputHint')];
  if (record.generation_samples != null) parts.push(t('analytics.generationSamples').replace('{n}', Number(record.generation_samples).toLocaleString('en-US')));
  parts.push(t('analytics.throughput') + ': ' + (average > 0 ? fmtGenerationThroughput(average) : '—'));
  return parts.join('\n');
}

// A request's own throughput, or null when nothing was measured. Shared by the
// duration cell's grading and the detail dialog so the two cannot disagree
// about the same row.
function requestThroughput(record) {
  const ms = Number(record && record.duration_ms);
  const out = Number(record && record.output_tokens);
  if (!(ms > 0) || !(out > 0)) return null;
  return out / (ms / 1000);
}

// Grade a duration by what it says about the upstream, not by how long the
// answer was.
//
// A ten-second response that produced 4,000 tokens is fast; a ten-second
// response that produced 40 is not. Colouring on elapsed time alone marks the
// first one slow, so the grade uses throughput whenever the completion is long
// enough for the ratio to mean anything, and falls back to wall-clock only
// below that - a handful of tokens divided by any duration is noise, and the
// ratio would report absurd speeds for a one-token reply.
//
// The thresholds are absolute rather than relative to this machine's history on
// purpose: "30 tok/s is healthy" is a fact about the upstream, whereas a
// percentile would make a slow week look normal.
const SLOW_COMPLETION_TOKENS = 100;   // below this, grade on seconds
const TPS_GOOD = 30;                  // >= 30 tok/s reads as fine
const TPS_OK = 15;                    // >= 15 is workable, below is a problem
const SECONDS_GOOD = 10;
const SECONDS_OK = 30;

function gradeDuration(record, text) {
  const ms = Number(record && record.duration_ms);
  if (!(ms > 0)) return escapeHtml(text);
  const tps = requestThroughput(record);
  let level;
  if (tps != null && Number(record.output_tokens) >= SLOW_COMPLETION_TOKENS) {
    level = tps >= TPS_GOOD ? 'good' : (tps >= TPS_OK ? 'ok' : 'slow');
  } else {
    const seconds = ms / 1000;
    level = seconds < SECONDS_GOOD ? 'good' : (seconds < SECONDS_OK ? 'ok' : 'slow');
  }
  const title = tps == null
    ? t('timing.gradedByTime')
    : t('timing.gradedByRate').replace('{tps}', fmtThroughput(tps));
  return `<span class="timing timing-${level}" title="${escapeHtml(title)}">${escapeHtml(text)}</span>`;
}

// Relative time with the absolute stamp kept in the tooltip and in the
// element's datetime attribute. A log table is read to answer "how long ago was
// that", and an absolute clock forces the reader to do the subtraction; the
// tooltip keeps the exact value one hover away for when precision matters.
//
// Built per call rather than cached at load: the locale has to follow the
// language the user selects, and a formatter captured at script load would keep
// phrasing Chinese rows in English after a switch. Intl is universally present
// in the browsers this dashboard targets, but the lookup is guarded so a
// missing implementation degrades to the absolute clock instead of throwing.
function fmtRelativeTime(iso) {
  if (!iso) return '—';
  const then = new Date(iso);
  if (!Number.isFinite(then.getTime())) return '—';
  if (typeof Intl === 'undefined' || !Intl.RelativeTimeFormat) return fmtTime(iso);
  const seconds = (then.getTime() - Date.now()) / 1000;
  const format = new Intl.RelativeTimeFormat(currentLang === 'zh' ? 'zh-CN' : 'en', {numeric: 'auto'});
  // Past the ~4-day mark the reader is better served by the date, so only the
  // recent window is phrased relatively.
  const abs = Math.abs(seconds);
  if (abs < 45) return format.format(Math.round(seconds), 'second');
  if (abs < 3600) return format.format(Math.round(seconds / 60), 'minute');
  if (abs < 86400) return format.format(Math.round(seconds / 3600), 'hour');
  if (abs < 345600) return format.format(Math.round(seconds / 86400), 'day');
  return fmtDate(iso);
}

// Aggregate amounts are known subtotals, not zero-cost promises for unpriced rows.
function fmtAggregateCost(item) {
  const unknown = Number(item?.unknown_cost_requests || 0);
  const requests = Number(item?.total_requests ?? item?.requests ?? 0);
  if (unknown > 0 && unknown >= requests) return '—';
  return fmtCost(item?.cost_usd ?? item?.est_cost_usd);
}

function costCoverageNote(item) {
  const unknown = Number(item?.unknown_cost_requests || 0);
  return unknown > 0 ? t('analytics.unknownCosts').replace('{n}', unknown.toLocaleString('en-US')) : t('analytics.currencyUSD');
}

function chartTooltipMarkup(title, rows, footer) {
  const body = rows.map(row => `
    <div class="tip-row">
      <span class="tip-dot" style="background:${row.color || '#818cf8'}"></span>
      <span class="tip-label">${escapeHtml(row.label)}</span>
      <strong class="tip-val">${escapeHtml(row.value)}</strong>
    </div>`).join('');
  const tail = (footer || []).length ? `<div class="tip-footer">${footer.map(row => `
    <div><span>${escapeHtml(row.label)}</span><strong>${escapeHtml(row.value)}</strong></div>`).join('')}</div>` : '';
  return `<div class="tip-title">${escapeHtml(title)}</div><div class="tip-body">${body}</div>${tail}`;
}

// Shape a tooltip's series so the reader can answer "what made this bucket
// big" without reading twenty rows.
//
// Three problems, one pass. Unsorted, the rows appear in whatever order the
// series were built, so the largest contributor can sit at the bottom of the
// list. Past a threshold the tail is a long column of near-identical small
// numbers that hides the ones that matter, so it collapses into a single
// "Other" row whose total is still accounted for. And a stacked chart's rows
// are only useful against their sum, which the reader should not have to add
// up themselves.
//
// The total is computed from the values as given rather than from a separate
// query, so it can never disagree with the rows above it.
const TOOLTIP_MAX_SERIES = 8;

// Every displayed value is formatted here, from the numeric `n`, so the rows,
// the collapsed bucket and the total cannot end up formatted differently - an
// earlier revision formatted only the bucket and passed the rows through, which
// put "1,200" beside "800" for the same quantity.
function tooltipSeries(rows, options) {
  const opts = options || {};
  const format = opts.format || (v => v.toLocaleString('en-US'));
  const numeric = (rows || []).map(row => ({...row, n: Number(row.n ?? row.value ?? 0)}));
  const sorted = numeric.slice().sort((a, b) => b.n - a.n);
  const shown = sorted.slice(0, TOOLTIP_MAX_SERIES).map(row => ({...row, value: format(row.n)}));
  const hidden = sorted.slice(TOOLTIP_MAX_SERIES);
  if (hidden.length) {
    const sum = hidden.reduce((acc, row) => acc + row.n, 0);
    shown.push({
      label: (opts.otherLabel || 'Other') + ' (' + hidden.length + ')',
      // Reuse the muted colour rather than inventing one: the bucket is not a
      // series the chart draws.
      color: 'var(--ui-muted)',
      value: format(sum),
      n: sum,
    });
  }
  const total = sorted.reduce((acc, row) => acc + row.n, 0);
  const footer = (opts.footer || []).slice();
  if (opts.totalLabel && sorted.length > 1) {
    footer.push({label: opts.totalLabel, value: format(total)});
  }
  return {rows: shown, footer, total};
}

function bindPlotTooltip(root, tip, options) {
  const svg = root?.querySelector('svg');
  const target = root?.querySelector('.usage-chart-scrub');
  const cursor = root?.querySelector('.usage-chart-cursor');
  const cursorLine = cursor?.querySelector('.usage-chart-crosshair');
  const cursorPoints = [...(cursor?.querySelectorAll('.usage-chart-cursor-point') || [])];
  if (!svg || !target || !tip || !cursor || !cursorLine || !options?.pointCount) return;

  let currentIndex = 0;
  let pinnedIndex = -1;
  let pointerInside = false;
  const maxIndex = options.pointCount - 1;
  const clampIndex = index => Math.max(0, Math.min(maxIndex, index));
  const indexFromPointer = event => {
    const bounds = svg.getBoundingClientRect();
    const viewBox = svg.viewBox.baseVal;
    const svgX = viewBox.x + (event.clientX - bounds.left) / Math.max(1, bounds.width) * viewBox.width;
    const progress = (svgX - options.plotLeft) / Math.max(1, options.plotWidth);
    return clampIndex(Math.round(progress * maxIndex));
  };
  const clientPoint = index => {
    const bounds = svg.getBoundingClientRect();
    const viewBox = svg.viewBox.baseVal;
    const x = options.xForIndex(index);
    return {
      x: bounds.left + (x - viewBox.x) / viewBox.width * bounds.width,
      y: bounds.top + (options.plotTop - viewBox.y) / viewBox.height * bounds.height,
    };
  };
  const place = (index, event) => {
    const bounds = root.getBoundingClientRect();
    const fallback = clientPoint(index);
    const x = Number.isFinite(event?.clientX) ? event.clientX : fallback.x;
    const y = Number.isFinite(event?.clientY) ? event.clientY : fallback.y;
    tip.style.display = 'block';
    const tipBounds = tip.getBoundingClientRect();
    const localX = x - bounds.left;
    const localY = y - bounds.top;
    const left = Math.max(8, Math.min(bounds.width - tipBounds.width - 8, localX + 14));
    const below = localY + 14;
    const top = below + tipBounds.height <= bounds.height - 4
      ? below
      : Math.max(4, localY - tipBounds.height - 14);
    tip.style.left = `${left}px`;
    tip.style.top = `${top}px`;
  };
  const hide = () => {
    tip.style.display = 'none';
    cursor.classList.remove('is-visible');
  };
  const show = (index, event) => {
    currentIndex = clampIndex(index);
    const x = options.xForIndex(currentIndex);
    cursorLine.setAttribute('x1', x);
    cursorLine.setAttribute('x2', x);
    const markers = options.markersForIndex(currentIndex);
    cursorPoints.forEach((point, markerIndex) => {
      const marker = markers[markerIndex];
      point.classList.toggle('is-visible', Boolean(marker));
      if (!marker) return;
      point.setAttribute('cx', marker.x);
      point.setAttribute('cy', marker.y);
    });
    cursor.classList.add('is-visible');
    tip.innerHTML = options.contentForIndex(currentIndex);
    target.setAttribute('aria-valuenow', String(currentIndex + 1));
    target.setAttribute('aria-valuetext', tip.textContent.replace(/\s+/g, ' ').trim());
    place(currentIndex, event);
  };

  target.addEventListener('pointerenter', event => {
    pointerInside = true;
    show(pinnedIndex >= 0 ? pinnedIndex : indexFromPointer(event), event);
  });
  target.addEventListener('pointermove', event => {
    if (pinnedIndex < 0) show(indexFromPointer(event), event);
  });
  target.addEventListener('pointerleave', () => {
    pointerInside = false;
    if (pinnedIndex < 0) hide();
  });
  target.addEventListener('focus', () => show(currentIndex));
  target.addEventListener('blur', () => {
    if (pinnedIndex < 0 && !pointerInside) hide();
  });
  target.addEventListener('click', event => {
    const index = indexFromPointer(event);
    pinnedIndex = pinnedIndex === index ? -1 : index;
    tip.dataset.pinned = pinnedIndex < 0 ? '' : String(pinnedIndex);
    show(index, event);
  });
  target.addEventListener('keydown', event => {
    let nextIndex = currentIndex;
    if (event.key === 'ArrowLeft') nextIndex--;
    else if (event.key === 'ArrowRight') nextIndex++;
    else if (event.key === 'Home') nextIndex = 0;
    else if (event.key === 'End') nextIndex = maxIndex;
    else if (event.key === 'Enter' || event.key === ' ') {
      pinnedIndex = pinnedIndex === currentIndex ? -1 : currentIndex;
      tip.dataset.pinned = pinnedIndex < 0 ? '' : String(pinnedIndex);
      show(currentIndex);
      event.preventDefault();
      return;
    } else if (event.key === 'Escape') {
      pinnedIndex = -1;
      tip.dataset.pinned = '';
      hide();
      return;
    } else return;
    event.preventDefault();
    currentIndex = clampIndex(nextIndex);
    if (pinnedIndex >= 0) {
      pinnedIndex = currentIndex;
      tip.dataset.pinned = String(pinnedIndex);
    }
    show(currentIndex);
  });
}

function escapeHtml(str) {
  if (!str && str !== 0) return '';
  return String(str).replace(/[&<>"']/g, function(c) {
    return ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#039;'})[c];
  });
}

function fmtTime(iso) {
  if (!iso) return '—';
  const d = new Date(iso);
  const hh = d.getHours().toString().padStart(2,'0');
  const mm = d.getMinutes().toString().padStart(2,'0');
  const ss = d.getSeconds().toString().padStart(2,'0');
  return hh + ':' + mm + ':' + ss;
}

function fmtDate(iso) {
  const date = new Date(iso);
  if (!iso || !Number.isFinite(date.getTime())) return '—';
  return date.toLocaleDateString(currentLang === 'zh' ? 'zh-CN' : 'en-US', {year: 'numeric', month: 'short', day: 'numeric'});
}

function fmtDuration(ms) {
  if (!ms && ms !== 0) return '—';
  if (ms < 1000) return fmt(ms) + ' ms';
  return (ms / 1000).toFixed(1) + ' s';
}

function fmtAge(seconds) {
  if (seconds == null || seconds < 0) return '—';
  if (seconds < 60) return seconds + (currentLang === 'zh' ? ' 秒前' : ' seconds ago');
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return minutes + (currentLang === 'zh' ? ' 分钟前' : ' minutes ago');
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return hours + (currentLang === 'zh' ? ' 小时前' : ' hours ago');
  const days = Math.floor(hours / 24);
  return days + (currentLang === 'zh' ? ' 天前' : ' days ago');
}

/* ── Proxy Config Form ─────────────────────────────────────────── */
let currentProxyConfig = null;

// Map of config field paths to element IDs for loading and saving.
// Each entry: [jsonPath, elementId, type, transform]
// Only the platforms the dashboard offers are bindable. Their inputs exist in
// index.html; a hidden platform has none, so a binding here would name an
// element that is not on the page. site_parity_test.go holds this to the
// registry.
const CONFIG_FIELDS = [
  // Server
  ['host', 'cfg-host', 'string'],
  ['port', 'cfg-port', 'int'],
  ['api_keys', 'cfg-global-keys', 'keys'],
  ['hot_reload', 'cfg-hot-reload', 'bool'],

  // OpenCode Go
  ['opencode_go.base_url', 'cfg-go-base-url', 'string'],
  ['opencode_go.anthropic_base_url', 'cfg-go-anthropic-url', 'string'],
  ['opencode_go.responses_base_url', 'cfg-go-responses-url', 'string'],
  ['opencode_go.api_keys', 'cfg-go-api-keys', 'keys'],
  ['opencode_go.timeout_ms', 'cfg-go-timeout', 'int'],
  ['opencode_go.stream_timeout_ms', 'cfg-go-stream-timeout', 'int'],
  ['opencode_go.streaming_timeout_ms', 'cfg-go-streaming-timeout', 'int'],

  // CommandCode uses independent credentials and complete native API URLs.
  ['commandcode.base_url', 'cfg-commandcode-base-url', 'string'],
  ['commandcode.anthropic_base_url', 'cfg-commandcode-anthropic-url', 'string'],
  ['commandcode.api_keys', 'cfg-commandcode-api-keys', 'keys'],
  ['commandcode.timeout_ms', 'cfg-commandcode-timeout', 'int'],
  ['commandcode.stream_timeout_ms', 'cfg-commandcode-stream-timeout', 'int'],
  ['commandcode.streaming_timeout_ms', 'cfg-commandcode-streaming-timeout', 'int'],
  ['commandcode.zero_data_retention', 'cfg-commandcode-zdr', 'bool'],

  // ClinePass. No anthropic_base_url: the Cline API publishes no Messages
  // endpoint, so there is nothing to point one at.
  ['cline_pass.base_url', 'cfg-cline-pass-base-url', 'string'],
  ['cline_pass.api_keys', 'cfg-cline-pass-api-keys', 'keys'],
  ['cline_pass.timeout_ms', 'cfg-cline-pass-timeout', 'int'],
  ['cline_pass.stream_timeout_ms', 'cfg-cline-pass-stream-timeout', 'int'],
  ['cline_pass.streaming_timeout_ms', 'cfg-cline-pass-streaming-timeout', 'int'],
  ['cline_pass.channel_pin_enabled', 'cfg-cline-pass-channel-pin-enabled', 'bool'],
  ['cline_pass.channel_pin', 'cfg-cline-pass-channel-pin', 'string'],
  ['cline_pass.channel_probe_enabled', 'cfg-cline-pass-channel-probe-enabled', 'bool'],

  // WorkBuddy. Points at a local workbuddy2api-panel gateway, which owns the
  // vendor's OAuth; there is nothing here that speaks WorkBuddy's own protocol.
  ['workbuddy.base_url', 'cfg-workbuddy-base-url', 'string'],
  ['workbuddy.api_keys', 'cfg-workbuddy-api-keys', 'keys'],
  ['workbuddy.timeout_ms', 'cfg-workbuddy-timeout', 'int'],
  ['workbuddy.stream_timeout_ms', 'cfg-workbuddy-stream-timeout', 'int'],
  ['workbuddy.streaming_timeout_ms', 'cfg-workbuddy-streaming-timeout', 'int'],

  // Logging
  // Routing scope. The option list carries the visible platforms; which of
  // them this deployment can actually use comes from /api/sites, because the
  // credential rule lives in config and must not be restated here.
  ['active_site', 'cfg-active-site', 'string'],
  ['trust_forwarded_for', 'cfg-trust-forwarded-for', 'bool'],
  ['rate_limit_per_minute', 'cfg-rate-limit', 'int'],

  ['logging.level', 'cfg-log-level', 'string'],
];

// Key pools are edited as rows, one per credential, so a pool can be grown or
// pruned without retyping the keys the operator cannot see. Each row is either
// a kept credential (its label came from the redacted GET) or a literal new
// key. What crosses the wire is {keep,hint} / {value}, never the labels alone;
// see stripMaskedKeys in internal/gui/server.go for the receiving side.
const keyHintPrefix = '••••';

function keyRowsOf(value) {
  return Array.isArray(value) ? value.map(text => String(text)) : [];
}

// describeKeys turns whatever the config carries into editor rows. A field that
// still holds a bare string (an older config, or a value the form just wrote)
// is one row.
//
// indices carries the actual file slots supplied by the server. Display
// deduplication can leave gaps; -1 is a retained single-key field. Older
// responses without this metadata keep the legacy compact file numbering.
//
// origins is the server's per-row provenance. An "env" row is shown but cannot
// be edited: the credential is not in the config file, so there is nothing to
// keep, reorder or remove - and offering those controls would promise an edit
// that cannot be written.
function describeKeys(value, origins, indices) {
  let storedIndex = 0;
  return keyRowsOf(value).map((label, index) => {
    const origin = Array.isArray(origins) ? origins[index] : undefined;
    const env = origin === 'env';
    const row = {
      label,
      index: env ? undefined : (Array.isArray(indices) ? indices[index] : storedIndex),
      kept: label === '' || label.startsWith(keyHintPrefix),
      env,
      value: '',
    };
    if (!env) storedIndex++;
    return row;
  });
}

// collectKeys converts editor rows back into the wire shape, dropping a new row
// the operator opened and left blank.
//
// An environment-backed row is left out entirely. The patch replaces the whole
// array, and a keep reference can only address a credential the config file
// holds - sending one for an env key would be refused as stale. The server
// re-merges the environment afterwards, so the row reappears in its place
// without the form having to describe it.
function collectKeys(rows) {
  return rows.filter(row => !row.env && (row.kept || row.value.trim() !== '')).map(row =>
    row.kept ? {keep: row.index, hint: row.label} : {value: row.value.trim()});
}

// keysSignature identifies the rows an operator can actually change, so an
// environment row appearing or disappearing does not look like a local edit.
function keysSignature(rows) {
  return JSON.stringify(rows.filter(row => !row.env && (row.kept || row.value.trim() !== '')).map(row =>
    row.kept ? 'k:' + row.label : 'v:' + row.value.trim()));
}

// keyEditor is the DOM behind one api_keys field, keyed by the field's element
// id so the editor survives a config reload that leaves the rows untouched.
const keyEditors = new Map();

function keyEditorRows(id) {
  const editor = keyEditors.get(id);
  return editor ? editor.rows : null;
}

// renderKeyEditor draws one row per key, laid out like the fallback chain: an
// order number, the field, then a permanent ↑ ↓ × group whose ends are
// disabled rather than missing, so a row's controls never move under the
// cursor as rows are added, removed or reordered.
//
// Row order is the pool's priority. Reserve is fill-first, so the first
// non-resting key serves the request: "which key is primary" is a position, not
// a second piece of state that could disagree with it. The rows are the merged
// pool the server sends, so row 1 is the credential that answers the first
// request - there is no longer a field outside this list that could outrank it.
function renderKeyEditor(id) {
  const editor = keyEditors.get(id);
  if (!editor) return;
  const host = document.getElementById(id);
  if (!host) return;
  if (editor.rows.length === 0) {
    host.innerHTML = '<p class="text-xs text-[#98989d] py-1" data-key-empty="true">' + escapeHtml(t('keys.none')) + '</p>';
    return;
  }
  const last = editor.rows.length - 1;
  host.innerHTML = editor.rows.map((row, index) => {
    const position = escapeHtml(String(index));
    // An environment-backed row is shown, not edited: the credential is not in
    // the config file, so there is nothing the form could write for it. It is
    // still listed because it occupies a real position in the rotation - hiding
    // it is what made the old single-key field invisible while it served the
    // first request.
    const field = row.env
      ? '<input type="text" readonly value="' + escapeHtml(row.label) + '" aria-label="' + escapeHtml(t('keys.envRow')) + '" title="' + escapeHtml(t('keys.envRow')) + '" class="flex-1 min-w-0 px-2 py-1.5 text-xs border border-[#48484a] rounded bg-[#3a3a3c] text-[#98989d] outline-none font-mono">'
      : row.kept
        ? '<input type="text" readonly value="' + escapeHtml(row.label) + '" aria-label="' + escapeHtml(t('keys.storedRow')) + '" title="' + escapeHtml(t('keys.storedRow')) + '" class="flex-1 min-w-0 px-2 py-1.5 text-xs border border-[#48484a] rounded bg-[#3a3a3c] text-[#98989d] outline-none font-mono">'
        : '<input type="password" autocomplete="new-password" value="' + escapeHtml(row.value) + '" placeholder="' + escapeHtml(t('keys.newRow')) + '" class="flex-1 min-w-0 px-2 py-1.5 text-xs border border-[#48484a] rounded bg-[#3a3a3c] text-[#f5f5f7] outline-none">';
    const badge = row.env
      ? '<span class="key-row-env">' + escapeHtml(t('keys.envBadge')) + '</span>'
      : '';
    const primary = index === 0
      ? ' data-key-primary="true" title="' + escapeHtml(t('keys.primary')) + '"'
      : '';
    // An env row has no controls at all: the buttons could only fail, so they
    // are omitted rather than shown disabled - a disabled control still reads
    // as something the operator might be able to enable.
    const actions = row.env
      ? '<span class="key-row-actions" aria-hidden="true"></span>'
      : '<span class="key-row-actions">' +
          '<button type="button" class="key-row-move" data-key-up="' + position + '" aria-label="' + escapeHtml(t('keys.moveUp')) + '" title="' + escapeHtml(t('keys.moveUp')) + '"' + (index === 0 ? ' disabled' : '') + '>↑</button>' +
          '<button type="button" class="key-row-move" data-key-down="' + position + '" aria-label="' + escapeHtml(t('keys.moveDown')) + '" title="' + escapeHtml(t('keys.moveDown')) + '"' + (index === last ? ' disabled' : '') + '>↓</button>' +
          '<button type="button" class="key-row-remove" data-key-remove="' + position + '" aria-label="' + escapeHtml(t('keys.remove')) + '" title="' + escapeHtml(t('keys.remove')) + '">×</button>' +
        '</span>';
    return '<div class="key-row" data-key-row="' + position + '"' + primary + '>' +
      '<span class="key-row-order" aria-hidden="true">' + escapeHtml(String(index + 1)) + '</span>' +
      field + badge + actions +
      '</div>';
  }).join('');
}

// confirmKeyRemoval asks before a stored credential leaves the pool. A row that
// was never saved (a blank new row, or one whose key was never filled in) is
// discarded silently: there is nothing to lose, and prompting for it would
// train the operator to dismiss the prompt that does matter.
//
// The confirmation is deliberately about the row, not about the file: removing
// a row is an unsaved edit that only takes effect on Save. The dialog says so,
// because "Delete" that silently means "stage a deletion" is the kind of label
// that makes people distrust the whole form.
function confirmKeyRemoval(row, done) {
  if (!row.kept) {
    done();
    return;
  }
  const footer = modal.querySelector('.modal-footer');
  if (footer) footer.remove();

  // The label that will be lost is shown, not just described: the whole reason
  // this dialog exists is that the key is otherwise invisible.
  modalBody.innerHTML = `
    <div class="confirm-dialog">
      <div class="confirm-icon" aria-hidden="true">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2M19 6l-1 14a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1L5 6"/>
          <path d="M10 11v6M14 11v6"/>
        </svg>
      </div>
      <div class="confirm-copy">
        <p class="confirm-title">${escapeHtml(t('keys.removeConfirm'))}</p>
        <p class="confirm-key">${escapeHtml(row.label)}</p>
        <p class="confirm-note">${escapeHtml(t('keys.removePending'))}</p>
      </div>
    </div>
  `;
  modal.querySelector('.modal-content').insertAdjacentHTML('beforeend', `
    <div class="modal-footer confirm-actions">
      <button type="button" class="btn btn-small" id="btn-key-remove-cancel">${escapeHtml(t('btn.cancel'))}</button>
      <button type="button" class="btn btn-small btn-danger" id="btn-key-remove-confirm">${escapeHtml(t('keys.remove'))}</button>
    </div>
  `);
  openHistoryModal('keys.removeTitle', '', 'confirm');

  document.getElementById('btn-key-remove-cancel').onclick = () => closeHistoryModal();
  document.getElementById('btn-key-remove-confirm').onclick = () => {
    closeHistoryModal();
    done();
  };
  // Cancel is the safe action, so it takes focus and Escape stays a no-op on
  // the key itself: Enter must not remove a credential the operator was only
  // reading about.
  document.getElementById('btn-key-remove-cancel').focus();
}

// moveKeyRow swaps a row with its neighbour. The row's index field is left
// alone: it names a position in the *stored* pool, which is reordering nothing
// the server can see, only the order it is asked to keep them in.
function moveKeyRow(id, from, to) {
  const editor = keyEditors.get(id);
  if (!editor || to < 0 || to >= editor.rows.length) return;
  const rows = editor.rows;
  [rows[from], rows[to]] = [rows[to], rows[from]];
  renderKeyEditor(id);
  focusKeyRow(id, to);
  updateConfigChangeCount();
}

// focusKeyRow restores focus after a key row is added, moved or removed. The
// host is rewritten via innerHTML, so without this the control the operator was
// using is detached and focus falls to <body>.
function focusKeyRow(id, index, preferInput = false) {
  const host = document.getElementById(id);
  if (!host) return;
  const rows = [...host.querySelectorAll('[data-key-row]')];
  if (rows.length === 0) {
    document.querySelector('[data-key-add="' + id + '"]')?.focus();
    return;
  }
  const row = rows[Math.max(0, Math.min(index, rows.length - 1))];
  const control = preferInput
    ? row.querySelector('input:not([readonly])') || row.querySelector('input')
    : row.querySelector('button:not([disabled])') || row.querySelector('input');
  control?.focus();
}

function initKeyEditors() {
  for (const [path, id, type] of CONFIG_FIELDS) {
    if (type !== 'keys' || keyEditors.has(id)) continue;
    const host = document.getElementById(id);
    if (!host) continue;
    keyEditors.set(id, {path, rows: []});
    host.addEventListener('input', event => {
      const row = event.target.closest('[data-key-row]');
      if (!row) return;
      const entry = keyEditors.get(id).rows[Number(row.dataset.keyRow)];
      if (entry && !entry.kept) entry.value = event.target.value;
      updateConfigChangeCount();
    });    host.addEventListener('click', event => {
      const remove = event.target.closest('[data-key-remove]');
      if (remove) {
        const editor = keyEditors.get(id);
        const at = Number(remove.dataset.keyRemove);
        confirmKeyRemoval(editor.rows[at], () => {
          editor.rows.splice(at, 1);
          renderKeyEditor(id);
          focusKeyRow(id, at);
          updateConfigChangeCount();
        });
        return;
      }
      const up = event.target.closest('[data-key-up]');
      if (up) {
        const from = Number(up.dataset.keyUp);
        moveKeyRow(id, from, from - 1);
        return;
      }
      const down = event.target.closest('[data-key-down]');
      if (down) {
        const from = Number(down.dataset.keyDown);
        moveKeyRow(id, from, from + 1);
      }
    });
  }
}

// The add button sits outside the row container (the container's innerHTML is
// rewritten on every render, which would take a nested button with it), so its
// clicks are delegated from the document.
function addKeyRow(id) {
  const editor = keyEditors.get(id);
  if (!editor) return;
  editor.rows.push({label: '', kept: false, value: ''});
  renderKeyEditor(id);
  focusKeyRow(id, editor.rows.length - 1, true);
  updateConfigChangeCount();
}

function loadKeysIntoEditor(id, value, origins, indices) {
  const editor = keyEditors.get(id);
  if (!editor) return;
  editor.rows = describeKeys(value, origins, indices);
  renderKeyEditor(id);
}

// Deep-set a value in an object by dot-separated path.

function deepSet(obj, path, value) {
  const parts = path.split('.');
  let cur = obj;
  for (let i = 0; i < parts.length - 1; i++) {
    if (!cur[parts[i]] || typeof cur[parts[i]] !== 'object') cur[parts[i]] = {};
    cur = cur[parts[i]];
  }
  cur[parts[parts.length - 1]] = value;
}

// Deep-get a value from an object by dot-separated path.
function deepGet(obj, path) {
  return path.split('.').reduce((o, k) => (o != null ? o[k] : undefined), obj);
}

// Read a field from the form and produce its typed value (or undefined if unchanged).
function readFieldValue(field) {
  const el = document.getElementById(field[1]);
  if (!el) return undefined;
  const raw = el.value !== undefined ? el.value : '';
  if (field[2] === 'bool') {
    const v = el.checked;
    // Compare with current config to detect actual changes
    const current = deepGet(currentProxyConfig, field[0]);
    return v === !!current ? undefined : v;
  }
  if (field[2] === 'int') {
    const current = deepGet(currentProxyConfig, field[0]);
    if (raw.trim() === '' && current == null) return undefined;
    const v = Number(raw);
    // The rate limit uses a negative value to mean "disabled"; every other
    // integer field is a count or a duration and must stay non-negative.
    const allowsNegative = field[0] === 'rate_limit_per_minute';
    if (!Number.isSafeInteger(v) || (v < 0 && !allowsNegative)) {
      throw settingsFailure(t('save.integer'), {field: field[0]});
    }
    return v === current ? undefined : v;
  }
  if (field[2] === 'keys') {
    // The editor's rows are the truth for this field, not the text content of a
    // single input: keeping a stored row must be expressible without knowing
    // its credential, which a comma-joined string cannot carry.
    const rows = keyEditorRows(field[1]);
    if (!rows) return undefined;
    const next = collectKeys(rows);
    const current = deepGet(currentProxyConfig, field[0]) || [];
    const initial = collectKeys(describeKeys(current, keyOriginsFor(field[0]), keyIndicesFor(field[0])));
    const untouched = JSON.stringify(next) === JSON.stringify(initial);
    return untouched ? undefined : next;
  }
  // string
  const v = raw;
  const current = deepGet(currentProxyConfig, field[0]) || (field[0] === 'cline_pass.channel_pin' ? 'deepseek' : '');
  return v === (current || '') ? undefined : v;
}

// keyOriginsFor returns the server's provenance list for a pool field's
// platform, or undefined when the server did not report one. The key is the
// config block name, which is the field path minus its trailing ".api_keys".
function keyOriginsFor(path) {
  const block = path.replace(/\.?api_keys$/, '');
  const origins = currentProxyConfig && currentProxyConfig.key_origins;
  return origins ? origins[block] : undefined;
}

function keyIndicesFor(path) {
  const block = path.replace(/\.?api_keys$/, '');
  return currentProxyConfig?.key_indices?.[block];
}

function configInputSnapshot() {  return new Map(CONFIG_FIELDS.map(([, id, type]) => {
    const el = document.getElementById(id);
    if (type === 'keys') return [id, keysSignature(keyEditorRows(id) || [])];
    return [id, type === 'bool' ? el?.checked : el?.value];
  }));
}

// The rows an operator touched while a save was in flight. A reload may replace
// a row that was not touched (its label comes from the server), but it must not
// erase a new key that was typed in the meantime.
function keysTouchedSince(snapshot) {
  const touched = new Set();
  for (const [id, signature] of snapshot) {
    if (keysSignature(keyEditorRows(id) || []) !== signature) touched.add(id);
  }
  return touched;
}

// The boot read of /api/proxy/config, so a tab that activates before it lands
// (the fallback editor on a #fallback deep link) waits for it instead of
// fetching the same document a second time.
let proxyConfigLoad = null;

function loadProxyConfig(options = {}) {
  const pending = loadProxyConfigNow(options);
  proxyConfigLoad = pending;
  return pending;
}

async function loadProxyConfigNow({preserveInputs = configInputSnapshot(), quiet = false} = {}) {
  try {
    const r = await settingsRequest('/api/proxy/config');
    const loaded = await r.json();
    if (!loaded || typeof loaded !== 'object' || Array.isArray(loaded)) throw settingsFailure(t('save.loadFailed'));
    currentProxyConfig = loaded;

    for (const [path, id, type] of CONFIG_FIELDS) {
      const el = document.getElementById(id);
      if (!el) continue;
      // An acknowledged save must not erase edits made while it was in flight.
      // A key pool has no single input to compare, so it is compared by the
      // rows it currently holds.
      if (type === 'keys') {
        if (!keysTouchedSince(preserveInputs).has(id)) loadKeysIntoEditor(id, deepGet(currentProxyConfig, path), keyOriginsFor(path), keyIndicesFor(path));
        continue;
      }
      if ((type === 'bool' ? el.checked : el.value) !== preserveInputs.get(id)) continue;
      const val = deepGet(currentProxyConfig, path);
      if (type === 'bool') {
        el.checked = !!val;
      } else if (type === 'int') {
        el.value = val != null ? val : '';
      } else {
        if (id === 'cfg-active-site') {
          el.querySelectorAll('option[data-current-site]').forEach(option => option.remove());
          if (val && ![...el.options].some(option => option.value === val)) {
            // A hidden but valid stored site must not become an empty form
            // value and get cleared by an unrelated settings save.
            const option = document.createElement('option');
            option.value = val;
            option.textContent = providerLabel(val);
            option.disabled = true;
            option.dataset.currentSite = 'true';
            el.appendChild(option);
          }
        }
        el.value = val || (id === 'cfg-cline-pass-channel-pin' ? 'deepseek' : '');
      }
    }
    window.CustomSelect?.syncAll();
    updateConfigChangeCount();
    return true;
  } catch (e) {
    if (!quiet) showSaveStatus(t('save.loadFailed'), 'error');
    return false;
  }
}

function fillDefaultChannel() {
  const input = document.getElementById('cfg-cline-pass-channel-pin');
  if (input && !input.value.trim()) input.value = 'deepseek';
}

let channelCatalogRequest = null;
// Set once the settings tab has asked for the catalog; later visits only
// refresh through the hourly interval or an explicit button/save.
let channelCatalogLoaded = false;

function renderChannelDiagnostics(data) {
  const status = document.getElementById('cline-pass-channel-diagnostics');
  if (!status) return;
  if (!data) { status.textContent = t('clinepass.diagnosticsUnavailable'); return; }
  if (!data.enabled) { status.textContent = t('clinepass.diagnosticsOff'); return; }
  if (!data.results.length) { status.textContent = t('clinepass.diagnosticsWaiting'); return; }
  const verdicts = {matched:'Matched', ignored:'Ignored', unsupported:'Unsupported', unknown:'Unknown'};
  const reasons = {timeout:1,cancelled:1,transport_error:1,account_refused:1,upstream_refused:1,
    stream_failed:1,response_too_large:1,invalid_metadata:1,missing_channel:1,no_alternative:1};
  status.textContent = data.results.map(row => {
    const verdict = t('clinepass.diagnostics' + (verdicts[row.verdict] || 'Unknown'));
    const expiry = Date.now() >= Date.parse(row.expires_at) ? ' · ' + t('clinepass.diagnosticsExpired') : '';
    const reason = row.reason ? t('clinepass.diagnosticReason.' + (Object.hasOwn(reasons,row.reason) ? row.reason : 'unknown')) + '\n' : '';
    const route = row.baseline || row.target || row.actual
      ? t('clinepass.diagnosticsRoute').replace(/\{(baseline|target|actual)\}/g,(_,key)=>row[key] || '—') + '\n' : '';
    const canonical = row.canonical_slug ? t('clinepass.diagnosticsCanonical').replace('{model}',()=>row.canonical_slug) + '\n' : '';
    return `${row.model} · ${row.pipeline} · ${verdict}${expiry}${row.status ? ' · HTTP ' + row.status : ''}\n`
      + reason
      + route + canonical
      + `${row.endpoint} · ${row.key_hint}\n`
      + t('clinepass.diagnosticsChecked').replace('{time}', new Date(row.checked_at).toLocaleString()) + '\n'
      + t('clinepass.diagnosticsExpires').replace('{time}', new Date(row.expires_at).toLocaleString());
  }).join('\n\n');
}

async function loadChannelCatalog() {
  const source = document.getElementById('cline-pass-channel-source');
  const list = document.getElementById('cline-pass-channel-options');
  if (!source || !list) return;
  channelCatalogLoaded = true;
  channelCatalogRequest?.abort();
  const controller = channelCatalogRequest = new AbortController();
  const deadline = setTimeout(() => controller.abort(), 15000);
  const diagnostics = document.getElementById('cline-pass-channel-diagnostics');
  if (diagnostics) diagnostics.textContent = t('clinepass.diagnosticsLoading');
  try {
    const r = await settingsRequest('/api/cline-pass/channels', {signal: controller.signal});
    const data = await r.json();
    if (channelCatalogRequest !== controller) return;
    if (controller.signal.aborted) throw settingsFailure(t('clinepass.diagnosticsFailed'));
    channelSuggestions = [...new Set(Object.values(data.channels).flatMap(channels =>
      [...(channels.actual || []), ...(channels.available || [])]))].sort();
    renderChannelOptions();
    source.textContent = data.error ? t('clinepass.channelFailed')
      : !data.capture_enabled ? t('clinepass.channelBuiltin')
      : data.last_checked ? t('clinepass.channelChecked').replace('{time}', new Date(data.last_checked).toLocaleString())
      : t('clinepass.channelWaiting');
    source.classList.toggle('is-error', !!data.error);
    renderChannelDiagnostics(data.diagnostics);
  } catch (_) {
    if (channelCatalogRequest !== controller) return;
    source.textContent = t('clinepass.channelFailed');
    source.classList.add('is-error');
    if (diagnostics) diagnostics.textContent = t('clinepass.diagnosticsFailed');
  } finally {
    clearTimeout(deadline);
    if (channelCatalogRequest === controller) channelCatalogRequest = null;
  }
}

let channelSuggestions = ['deepseek'];

function renderChannelOptions(query = document.getElementById('cfg-cline-pass-channel-pin').value) {
  const input = document.getElementById('cfg-cline-pass-channel-pin');
  const list = document.getElementById('cline-pass-channel-options');
  query = query.trim().toLowerCase();
  const options = channelSuggestions.filter(channel => {
    let position = 0;
    return [...query].every(char => (position = channel.toLowerCase().indexOf(char, position) + 1) > 0);
  }).map((channel, index) => {
    const option = document.createElement('div');
    option.id = `cline-pass-channel-option-${index}`;
    option.className = 'theme-select-option';
    option.setAttribute('role', 'option');
    option.setAttribute('aria-selected', 'false');
    option.dataset.channel = channel;
    option.textContent = channel;
    return option;
  });
  if (!options.length) {
    const empty = document.createElement('div');
    empty.className = 'channel-combobox-empty';
    empty.setAttribute('role', 'status');
    empty.textContent = t('clinepass.channelEmpty');
    options.push(empty);
  }
  list.replaceChildren(...options);
  input.removeAttribute('aria-activedescendant');
}

function initChannelCombobox() {
  const root = document.getElementById('cline-pass-channel-combobox');
  const input = document.getElementById('cfg-cline-pass-channel-pin');
  const list = document.getElementById('cline-pass-channel-options');
  const close = () => {
    list.hidden = true;
    root.classList.remove('open');
    input.setAttribute('aria-expanded', 'false');
    input.removeAttribute('aria-activedescendant');
  };
  const open = (query = input.value) => {
    window.CustomSelect?.closeAll();
    renderChannelOptions(query);
    list.hidden = false;
    root.classList.add('open');
    input.setAttribute('aria-expanded', 'true');
    const rect = input.getBoundingClientRect();
    const height = list.getBoundingClientRect().height;
    const above = rect.bottom + height + 5 > window.innerHeight && rect.top > height + 5;
    list.style.top = above ? 'auto' : 'calc(100% + 5px)';
    list.style.bottom = above ? 'calc(100% + 5px)' : 'auto';
  };
  const choose = option => {
    input.value = option.dataset.channel;
    input.dispatchEvent(new Event('input', {bubbles: true}));
    close();
    input.focus();
  };
  input.addEventListener('input', () => open());
  input.addEventListener('click', () => open());
  document.getElementById('cline-pass-channel-toggle').addEventListener('click', () => {
    if (list.hidden) open(''); else close();
    input.focus();
  });
  // Keep the input focused while choosing; blur still owns the empty default.
  root.addEventListener('pointerdown', event => {
    if (event.target !== input) event.preventDefault();
  });
  list.addEventListener('click', event => {
    const option = event.target.closest('[role="option"]');
    if (option) choose(option);
  });
  input.addEventListener('blur', close);
  document.addEventListener('pointerdown', event => {
    if (!root.contains(event.target)) close();
  });
  input.addEventListener('keydown', event => {
    if (event.isComposing) return;
    if (event.key === 'Escape') { close(); return; }
    if (!['ArrowDown', 'ArrowUp', 'Home', 'End', 'Enter'].includes(event.key)) return;
    if (list.hidden) {
      if (event.key === 'Enter') return;
      open('');
    }
    const options = [...list.querySelectorAll('[role="option"]')];
    const index = options.findIndex(option => option.id === input.getAttribute('aria-activedescendant'));
    if (event.key === 'Enter') {
      if (index >= 0) { event.preventDefault(); choose(options[index]); }
      else close();
      return;
    }
    event.preventDefault();
    if (!options.length) return;
    // Home/End match the listbox keyboard contract the CustomSelect list and
    // the command palette already follow.
    const next = event.key === 'ArrowDown' ? Math.min(index + 1, options.length - 1)
      : event.key === 'ArrowUp' ? (index < 0 ? options.length - 1 : Math.max(index - 1, 0))
      : event.key === 'Home' ? 0
      : options.length - 1;
    options.forEach((option, i) => {
      option.classList.toggle('selected', i === next);
      option.setAttribute('aria-selected', String(i === next));
    });
    input.setAttribute('aria-activedescendant', options[next].id);
    options[next].scrollIntoView({block: 'nearest'});
  });
}

// Whether the Settings form holds edits that have not been saved. Only the
// count function writes it, so the beforeunload guard cannot drift from what
// the "unsaved fields" label says.
let unsavedConfigChanges = false;

function updateConfigChangeCount() {
  const label = document.getElementById('config-change-count');
  if (!label) return;
  if (!currentProxyConfig) {
    const text = t('save.unloaded');
    if (label.textContent !== text) label.textContent = text;
    unsavedConfigChanges = false;
    return;
  }
  let changed = 0;
  let invalid = false;
  for (const field of CONFIG_FIELDS) {
    try {
      if (readFieldValue(field) !== undefined) changed++;
    } catch (_) {
      invalid = true;
    }
  }
  unsavedConfigChanges = changed > 0;
  // aria-live: write only when the sentence actually changes (every field
  // input/change event and every language switch calls this).
  const text = invalid ? t('setting.invalidChanges')
    : changed ? t('setting.changeCount').replace('{n}', changed) : t('setting.noChanges');
  if (label.textContent !== text) label.textContent = text;
}

// A reload or tab close discards the Settings form's unsaved edits; the
// browser's leave confirmation is the only warning that can reach a reader
// who is navigating away. Only armed while there is something to lose.
window.addEventListener('beforeunload', event => {
  if (!unsavedConfigChanges) return;
  event.preventDefault();
  event.returnValue = '';
});

function openProviderSettings(provider) {
  if (!PROVIDERS[provider]) return;
  const section = document.querySelector(`[data-settings-provider="${provider}"]`);
  if (!section) return;
  activateTab('settings');
  syncViewState();
  section.open = true;
  const picker = document.getElementById('settings-provider-jump');
  if (picker) picker.value = provider;
  window.CustomSelect?.syncAll();
  section.scrollIntoView({block: 'start'});
  section.querySelector('summary')?.focus();
}

document.addEventListener('DOMContentLoaded', () => {
  for (const [, id] of CONFIG_FIELDS) {
    const field = document.getElementById(id);
    field?.addEventListener('input', updateConfigChangeCount);
    field?.addEventListener('change', updateConfigChangeCount);
  }
  document.getElementById('cfg-cline-pass-channel-pin')?.addEventListener('blur', () => {
    fillDefaultChannel();
    updateConfigChangeCount();
  });
  initChannelCombobox();
  document.getElementById('btn-cline-pass-diagnostics-refresh')?.addEventListener('click', loadChannelCatalog);
  initKeyEditors();
  document.addEventListener('click', event => {
    const add = event.target.closest('[data-key-add]');
    if (add) addKeyRow(add.dataset.keyAdd);
  });
  setInterval(loadChannelCatalog, 60 * 60 * 1000);
  // The first read happens when the settings tab opens (refreshVisibleTab);
  // boot no longer fetches settings-only data for pages that never show it.
  // applySelectableSites / applyActiveSite run from the boot microtask after the
  // seed answer is in hand: calling them here started two more /api/sites reads
  // before the first tab rendered (applyActiveSite was a pre-boot no-op anyway).
  const viewControlIds = new Set(Object.values(VIEW_CONTROLS).flat());
  document.addEventListener('change', event => {
    if (!viewControlIds.has(event.target?.id)) return;
    if (suppressViewStateSync) return;
    if (VIEW_CONTROLS.platform.includes(event.target.id)) setViewPlatform(event.target.value);
    syncViewState();
  });
  document.getElementById('settings-provider-jump')?.addEventListener('change', event => {
    const provider = event.target.value;
    queueMicrotask(() => openProviderSettings(provider));
  });
});

// applyActiveSite follows a platform switch made anywhere other than this page.
// The active site is read at boot and after a save, so a change made in the
// config file (hot_reload) or in another window never reached an open dashboard:
// every view kept filtering by the platform it rendered on entry. Polling the
// same endpoint closes that, and the value is only applied when it actually
// moved, so an unchanged site causes no work.
const ACTIVE_SITE_POLL_MS = 30000;
let lastActiveSite = null;
// bootComplete gates applyActiveSite's select mutations until the boot
// microtask has applied the saved view state. Before that, the seed has
// resolved the active site and applyViewState is the only writer the selects
// should see; an early re-sync would change them and fire change events that
// start loads for a platform the view state is about to replace.
let bootComplete = false;
let activeSiteRequest = null;

// seedActiveSite resolves the active site before the first tab load without
// touching the platform selects: applyViewState sets those once, so no
// intermediate change event can start a load for a platform it is about to
// replace. The wait is bounded so an unreachable endpoint cannot hold boot;
// failure keeps the DOM default, which the polling applyActiveSite still
// corrects.
// activeSitePending is true only while boot is waiting for /api/sites and has
// no answer yet. It is what keeps the quota page from querying the first
// platform in the list - a value chosen by list order, not by this deployment -
// when a cold start or a tab waking from sleep outlives the seed deadline.
let activeSitePending = false;
// The boot seed's whole answer. The boot's own follow-up reads (applyActiveSite
// to render the note, applySelectableSites to disable unconfigured options) are
// satisfied from it instead of asking /api/sites three times before the first
// tab has rendered; the boot clears it once those run, so a later poll or a
// forced refresh still fetches.
let seedSiteAnswer = null;

async function seedActiveSite() {
  const controller = new AbortController();
  const deadline = setTimeout(() => controller.abort(), 1500);
  activeSitePending = true;
  try {
    seedSiteAnswer = await fetchJSON('/api/sites', {signal: controller.signal});
    lastActiveSite = seedSiteAnswer.active || '';
    activeSitePending = false;
  } catch (_) {
    // Keep the selects on their DOM default but leave the pending flag set:
    // applyActiveSite answers next, and until it does the quota page waits
    // instead of querying a platform nobody chose.
  } finally {
    clearTimeout(deadline);
  }
}

function cancelActiveSiteRequest() {
  activeSiteRequest?.abort();
  activeSiteRequest = null;
}

async function applyActiveSite(force = false) {
  if (force) cancelActiveSiteRequest();
  if (!bootComplete || document.hidden || activeSiteRequest) return false;
  const seeded = (!force && seedSiteAnswer) ? seedSiteAnswer : null;
  const controller = seeded ? null : (activeSiteRequest = new AbortController());
  const deadline = controller ? setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS) : 0;
  try {
    const answer = seeded || await fetchJSON('/api/sites', {signal: controller.signal});
    if (controller && (activeSiteRequest !== controller || controller.signal.aborted)) return false;
    const active = answer.active || '';
    lastActiveSite = active;
    activeSitePending = false;
    setViewPlatform(viewPlatformPinned);
    const offered = VIEW_CONTROLS.platform.some(id => {
      const select = document.getElementById(id);
      return select && [...select.options].some(option => option.value === active && !option.disabled);
    });
    renderActiveSiteNote(offered ? '' : active);
    syncViewState();
    return true;
  } catch (_) {
    return false; // leave the selectors as rendered rather than guessing
  } finally {
    clearTimeout(deadline);
    if (controller && activeSiteRequest === controller) activeSiteRequest = null;
  }
}

// renderActiveSiteNote shows why the views cannot open on the active platform.
// The last value is remembered so a language switch can redraw the sentence
// instead of waiting up to 30 seconds for the next poll.
let lastActiveSiteNote = null;

function renderActiveSiteNote(site) {
  lastActiveSiteNote = site || null;
  const el = document.getElementById('active-site-note');
  if (!el) return;
  el.hidden = !site;
  const next = site
    ? t('setting.activeSiteNotShown').replace('{site}', providerInfo(site)?.name || site)
    : '';
  // role="status" announces every textContent assignment; the poll runs every
  // 30s, so an unchanged sentence must not be rewritten.
  if (el.textContent !== next) el.textContent = next;
}

function startActiveSitePolling() {
  setInterval(() => { applyActiveSite(); }, ACTIVE_SITE_POLL_MS);
}

// Mark the platforms this deployment can actually route to. The rule lives in
// config - a platform's own keys, plus the global key for the platforms allowed
// to fall back to it - and the server answers it, so this only applies the
// answer. A platform with no credential stays visible but cannot be chosen:
// picking it would route every request into a 401.
async function applySelectableSites() {
  const select = document.getElementById('cfg-active-site');
  if (!select) return true;
  let answer;
  try {
    answer = seedSiteAnswer || await fetchJSON('/api/sites');
  } catch (_) {
    return false; // leave the selector as rendered rather than guessing
  }
  const sites = answer.sites || [];
  const selectable = new Map(sites.map(s => [s.id, s.selectable]));
  for (const option of select.options) {
    if (!option.value) continue;
    const ok = selectable.get(option.value) === true && !option.dataset?.currentSite;
    option.disabled = !ok;
    option.title = option.dataset?.currentSite
      ? t('setting.activeSiteNotShown').replace('{site}', providerLabel(option.value))
      : ok ? '' : t('setting.activeSiteUnavailable');
  }
  // Disabling choices must not edit the stored setting on the user's behalf.
  window.CustomSelect?.syncAll();
  return true;
}

async function saveProxyConfig() {
  if (!currentProxyConfig) {
    showSaveStatus(t('save.unloaded'), 'error');
    return;
  }

  const saveBtn = document.getElementById('btn-save-cfg');
  if (saveBtn.disabled) return;
  clearSettingsFieldError();
  fillDefaultChannel();
  const submittedInputs = configInputSnapshot();
  saveBtn.disabled = true;
  saveBtn.textContent = t('status.saving');
  let confirmed = false;

  try {
  // Build a patch object with only changed fields.
  const patch = {};
  for (const field of CONFIG_FIELDS) {
    const v = readFieldValue(field);
    if (v !== undefined) {
      deepSet(patch, field[0], v);
      if (field[2] === 'keys') deepSet(patch, field[0].replace(/api_keys$/, 'key_pool_edit'), true);
    }
  }

  // If nothing changed, no-op.
  if (Object.keys(patch).length === 0) {
    showSaveStatus(t('fallback.noChanges'), 'success');
    return;
  }

    await settingsRequest('/api/proxy/config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(patch)
    }, true);
    confirmed = true;
    cancelActiveSiteRequest();
    if (Object.hasOwn(patch, 'cline_pass')) loadChannelCatalog();
    // Record exactly what was acknowledged, even if the follow-up GET fails.
    // Key pools are deliberately left out: the saved form is an instruction to
    // the server, not a description of the pool, and the server's label for a
    // brand-new key is not known here. The reload below is what publishes the
    // real rows. If it fails, the rows stay as typed and a second save resends
    // the same request, which the server resolves identically.
    for (const [path, , type] of CONFIG_FIELDS) {
      if (type === 'keys') continue;
      const value = deepGet(patch, path);
      if (value !== undefined) deepSet(currentProxyConfig, path, value);
    }
    const loaded = await loadProxyConfig({preserveInputs: submittedInputs, quiet: true});
    if (Object.hasOwn(patch, 'active_site')) viewPlatformPinned = null;
    const selectable = await applySelectableSites();
    const active = await applyActiveSite(true);
    updateConfigChangeCount();
    const refreshed = loaded && selectable && active;
    const success = Object.hasOwn(patch, 'host') || Object.hasOwn(patch, 'port') ? t('save.restart') : t('status.saveOk');
    showSaveStatus(refreshed ? success : t('save.refreshFailed'), refreshed ? 'success' : 'error');
  } catch (e) {
    if (confirmed) showSaveStatus(t('save.refreshFailed'), 'error');
    else showSettingsError(e);
  } finally {
    saveBtn.disabled = false;
    saveBtn.textContent = t('btn.save');
  }
}

// Settings endpoints return safe structured errors. Never display arbitrary
// server text (which may be an HTML proxy error or contain submitted secrets).
function settingsFailure(message, details = {}) {
  return Object.assign(new Error(message), {settingsError: true}, details);
}

async function settingsRequest(url, options, writing = false) {
  // Every settings call gets a deadline. A stalled request used to leave Save
  // and Import disabled and the fallback persist queue waiting forever.
  const opts = {...(options || {})};
  if (!opts.signal) {
    const controller = new AbortController();
    opts.signal = controller.signal;
    // Deliberately not cleared: the deadline must also cover the response body,
    // which the callers read after this returns. The abort is a no-op once the
    // body has been consumed.
    setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
  }
  let response;
  try {
    response = await fetch(url, opts);
  } catch (_) {
    throw settingsFailure(t(writing ? 'save.unknown' : 'save.loadFailed'), {unknown: writing});
  }
  if (response.ok) return response;
  let detail;
  try { detail = (await response.json()).error; } catch (_) { /* Not a settings response. */ }
  if (detail && typeof detail.code === 'string' && typeof detail.message === 'string' && typeof detail.saved === 'boolean') {
    throw settingsFailure(detail.saved ? t('save.refreshFailed') : detail.message, {field: detail.field, saved: detail.saved});
  }
  const unknown = writing && response.status >= 500;
  const key = response.status === 401 || response.status === 403 ? 'save.permission'
    : unknown ? 'save.unknown' : writing ? 'save.rejected' : 'save.loadFailed';
  throw settingsFailure(t(key), {unknown});
}

let settingsFieldError = null;
function clearSettingsFieldError() {
  if (!settingsFieldError) return;
  const {controls, note} = settingsFieldError;
  for (const [control, describedBy] of controls) {
    control.removeAttribute('aria-invalid');
    if (describedBy) control.setAttribute('aria-describedby', describedBy);
    else control.removeAttribute('aria-describedby');
  }
  note.remove();
  settingsFieldError = null;
}

function showSettingsError(error, fallbackField) {
  const message = error.settingsError ? error.message : t('save.rejected');
  showSaveStatus(message, 'error');
  const field = error.field || fallbackField;
  const binding = CONFIG_FIELDS.find(([path]) => field === path || field?.startsWith(path + '['));
  const id = binding?.[1] || (['autostart', 'notify'].includes(field) ? 'toggle-' + field : null);
  const input = id && document.getElementById(id);
  if (!input) return;
  clearSettingsFieldError();
  const note = document.createElement('p');
  note.id = id + '-error';
  note.className = 'settings-field-error';
  note.textContent = message;
  note.setAttribute('role', 'alert');
  const focusTarget = window.CustomSelect?.instances.get(input)?.button || input;
  const controls = [...new Set([input, focusTarget])].map(control => [control, control.getAttribute('aria-describedby')]);
  settingsFieldError = {controls, note};
  for (const [control, describedBy] of controls) {
    control.setAttribute('aria-invalid', 'true');
    control.setAttribute('aria-describedby', [describedBy, note.id].filter(Boolean).join(' '));
  }
  (input.closest('.input-with-btn, .theme-select, .runtime-controls > div') || input).insertAdjacentElement('afterend', note);
  const section = input.closest('details');
  if (section) section.open = true;
  focusTarget.focus();
}

let saveStatusTimer = null;
function showSaveStatus(msg, type) {
  const status = document.getElementById('save-status');
  clearTimeout(saveStatusTimer);
  status.textContent = msg;
  status.className = 'save-status ' + type;
  status.setAttribute('role', type === 'error' ? 'alert' : 'status');
  if (type !== 'success') return;
  saveStatusTimer = setTimeout(() => {
    status.textContent = '';
    status.className = 'save-status';
  }, 4000);
}

/* ── Toast notifications ───────────────────────────────────────── */
// Lightweight, self-cleaning toast for transient action feedback (saved,
// synced, proxy started/stopped, errors). Reuses a single element; a second
// call while one is visible replaces it and restarts the timer.
let toastTimer = null;
function toast(message, type) {
  const el = document.getElementById('toast');
  if (!el) return;
  el.textContent = message;
  el.className = 'toast ' + (type || 'info');
  // Force reflow so re-adding the visible class on repeat messages replays
  // the fade-in transition.
  void el.offsetWidth;
  el.classList.add('visible');
  if (toastTimer) clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    el.classList.remove('visible');
    toastTimer = null;
  }, 3000);
}

/* ── History Search ────────────────────────────────────────────── */
let historyRefreshTimer = null;

function scheduleHistoryRefresh(event) {
  syncAdvancedFilters(false);
  historyLoadSeq++;
  historyRequest?.abort();
  historyRequest = null;
  historyPage = 1;
  clearHistoryView(true);
  if (event?.type === 'input') syncViewState();
  if (historyRefreshTimer) clearTimeout(historyRefreshTimer);
  historyRefreshTimer = setTimeout(() => {
    historyRefreshTimer = null;
    if (!document.hidden && activeTab === 'history') refreshHistory();
  }, 250);
}

['history-search', 'model-filter', 'scenario-filter'].forEach(id => {
  document.getElementById(id)?.addEventListener('input', scheduleHistoryRefresh);
});
['history-start', 'history-end', 'provider-filter', 'status-filter', 'streaming-filter', 'cost-source-filter', 'min-tokens-filter'].forEach(id => {
  document.getElementById(id)?.addEventListener('change', scheduleHistoryRefresh);
});
// The channel options are a function of the selected platform, so the platform
// is what has to be watched. Both listeners fire on a platform change: the
// options are refreshed first and the history load follows, so a query is never
// sent with a channel that the platform just stopped offering.
// Only while the history tab is showing: the platform key lives on five tabs,
// and the boot view-state restore dispatches its change on every page load,
// which queried /api/history/channels before the history tab was ever opened.
// Opening the history tab calls refreshHistory, which syncs the filter then.
document.getElementById('provider-filter')?.addEventListener('change', () => {
  if (activeTab === 'history') syncChannelFilter();
});
document.getElementById('channel-filter')?.addEventListener('change', scheduleHistoryRefresh);
document.getElementById('history-reset')?.addEventListener('click', () => resetHistoryFilters());
for (const id of ['history-model-breakdown', 'history-provider-breakdown', 'history-scenario-breakdown']) {
  const root = document.getElementById(id);
  if (!root) continue;
  const activate = event => {
    const row = event.target.closest?.('.compact-breakdown-row');
    if (row) filterHistoryByBreakdown(row.dataset.dimension || '', row.dataset.name || '');
  };
  root.addEventListener('click', activate);
  root.addEventListener('keydown', event => {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      activate(event);
    }
  });
}
document.getElementById('history-page-size')?.addEventListener('change', event => {
  const nextSize = Number(event.target.value);
  if (![25, 50, 100].includes(nextSize)) return;
  historySize = nextSize;
  historyPage = 1;
  // The select is also restored from the stored view state on boot (and can
  // change while another tab shows); reading history then would query a tab
  // nobody is looking at. The History tab's own load picks up the new size.
  if (!document.hidden && activeTab === 'history') refreshHistory();
});

/* ── History column chooser ────────────────────────────────────── */
// The table has ten columns on a 1130px row; on a focused session a reader
// may only care about Time/Status/Model/Tokens. This menu hides chosen columns
// (nth-child CSS, so the pinned header/row contract is untouched) and stores
// the choice as a view-state preference like every other filter.
const HISTORY_COLUMNS = [
  {key: 'time', n: 1, i18n: 'th.time'},
  {key: 'status', n: 2, i18n: 'th.status'},
  {key: 'model', n: 3, i18n: 'th.modelPlatform'},
  {key: 'effort', n: 4, i18n: 'th.effort'},
  {key: 'key', n: 5, i18n: 'th.keyHint'},
  {key: 'tokens', n: 6, i18n: 'th.tokens'},
  {key: 'cost', n: 7, i18n: 'th.cost'},
  {key: 'ttft', n: 8, i18n: 'th.firstByte'},
  {key: 'duration', n: 9, i18n: 'th.duration'},
  {key: 'toks', n: 10, i18n: 'th.tokensPerSecond'},
];
let historyHiddenColumns = new Set();

function applyHistoryColumns() {
  const el = document.getElementById('history-table');
  if (!el) return;
  for (const col of HISTORY_COLUMNS) {
    el.classList.toggle('hide-col-' + col.n, historyHiddenColumns.has(col.key));
  }
}

function renderHistoryColumnsMenu() {
  const list = document.getElementById('history-columns-list');
  if (!list) return;
  list.innerHTML = HISTORY_COLUMNS.map(col => `
    <label class="history-column-option"><input type="checkbox" data-hcol="${col.key}" ${historyHiddenColumns.has(col.key) ? '' : 'checked'}><span data-i18n="${col.i18n}">${escapeHtml(t(col.i18n))}</span></label>
  `).join('');
  list.querySelectorAll('input[data-hcol]').forEach(input => {
    input.addEventListener('change', () => {
      if (input.checked) historyHiddenColumns.delete(input.dataset.hcol);
      else historyHiddenColumns.add(input.dataset.hcol);
      applyHistoryColumns();
      syncViewState();
    });
  });
}

// Close the columns menu when a pointer press lands outside it. The menu is a
// native <details>, so the summary handles open/close itself.
document.addEventListener('pointerdown', event => {
  const menu = document.getElementById('history-columns-menu');
  if (menu && menu.open && !menu.contains(event.target)) menu.open = false;
});

function setHistoryHiddenColumns(keys) {
  historyHiddenColumns = new Set((keys || '').split(',').map(k => k.trim()).filter(Boolean));
  applyHistoryColumns();
  renderHistoryColumnsMenu();
  syncHistorySort();
}

/* ── History Sorting ───────────────────────────────────────────── */
let currentSort = { field: 'start_time', dir: 'desc' };

function syncHistorySort() {
  document.querySelectorAll('.history-table .sortable').forEach(header => {
    const selected = header.dataset.sort === currentSort.field;
    header.classList.toggle('asc', selected && currentSort.dir === 'asc');
    header.classList.toggle('desc', selected && currentSort.dir === 'desc');
    header.setAttribute('aria-sort', selected ? (currentSort.dir === 'asc' ? 'ascending' : 'descending') : 'none');
  });
}

// Scope to the History table: .perf-table has its own .sortable headers with a
// dedicated handler, and an unscoped selector would bind both, so one click
// would sort Performance and silently clear History's sort state.
document.querySelectorAll('.history-table .sortable').forEach(th => {
  th.addEventListener('click', function() {
    const field = this.dataset.sort;
    if (currentSort.field === field) {
      currentSort.dir = currentSort.dir === 'asc' ? 'desc' : 'asc';
    } else {
      currentSort.field = field;
      currentSort.dir = 'desc';
    }
    syncHistorySort();
    historyPage = 1;
    syncViewState();
    refreshHistory();
  });
});

/* ── History Detail Modal ──────────────────────────────────────── */
const modal = document.getElementById('history-modal');
const modalBody = document.getElementById('modal-body');
const modalClose = document.getElementById('modal-close');
let modalReturnFocus = null;
// Delegated once: the dialog body is replaced on every open, and a listener
// attached inside showHistoryDetail would stack one copy per open.
modalBody.addEventListener('click', async event => {
  const filter = event.target?.closest?.('[data-filter-model]');
  if (filter) {
    closeHistoryModal();
    viewDistributionHistory(filter.dataset.filterProvider || '', filter.dataset.filterModel || '');
    return;
  }
  const button = event.target?.closest?.('[data-copy]');
  if (!button) return;
  try {
    await navigator.clipboard.writeText(button.dataset.copy || '');
    toast(t('detail.copied'), 'success');
  } catch (_) {
    toast(t('detail.copyFailed'), 'error');
  }
});

// copyableId renders an identifier with a copy button: it is the value a
// reader quotes back when reporting a request, and selecting a UUID out of a
// dialog by hand is the slow way to get it.
function copyableId(value) {
  if (!value) return '—';
  return `<code class="detail-id">${escapeHtml(value)}</code><button type="button" class="detail-copy" data-copy="${escapeHtml(value)}" aria-label="${escapeHtml(t('detail.copy'))}" title="${escapeHtml(t('detail.copy'))}"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"></rect><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path></svg></button>`;
}

// filteredModelLink offers the same drill the History table's model rows give:
// from one request, jump to every request for that model on that platform.
// Only shown when the record names a routing model to filter by.
function filteredModelLink(record) {
  const model = record.model || '';
  if (!model) return '';
  return `<button type="button" class="detail-context-link" data-filter-model="${escapeHtml(model)}" data-filter-provider="${escapeHtml(record.provider || '')}" title="${escapeHtml(t('overview.drillHint'))}">${escapeHtml(t('detail.filterModel'))}</button>`;
}

function showHistoryDetail(record) {
  modal.querySelector('.modal-footer')?.remove();
  const tokenValue = value => value != null ? Number(value).toLocaleString('en-US') : '—';
  const detailsKnown = historyHasDetails(record);
  const outcomeKnown = historyHasOutcome(record);
  // Keep the legacy whole-request rate for diagnosis, not as a source-rate fallback.
  const tpsOfRow = detailsKnown && record.success ? requestThroughput(record) : null;
  const statusLabel = outcomeKnown ? (record.success ? t('detail.success') : t('detail.failed')) : t('detail.unknown');
  modalBody.innerHTML = `
    <div class="detail-summary">
      <div>
        <div class="detail-model">${escapeHtml(historyDisplayModel(record) || '—')}</div>
        <div class="detail-context">
          <span>${escapeHtml(providerLabel(record.provider))}</span>
          <span>${escapeHtml(record.scenario || '—')}</span>
          ${filteredModelLink(record)}
          ${record.requested_model ? `<span class="detail-rerouted" title="${escapeHtml(t('detail.reroutedHint'))}">${escapeHtml(t('detail.requestedModel'))}: ${escapeHtml(record.requested_model)}</span>` : ''}
          <span>${fmtDate(record.start_time)} ${fmtTime(record.start_time)}</span>
        </div>
      </div>
      <div class="detail-outcome">
        <strong class="detail-cost">${record.cost_usd != null ? fmtCost(record.cost_usd) : '—'}</strong>
        <span class="detail-status ${outcomeKnown ? (record.success ? 'success' : '') : 'unknown'}">${statusLabel}</span>
      </div>
    </div>
    <div class="detail-token-grid">
      <div class="detail-token"><span>${t('detail.inputTokens')}</span><strong>${tokenValue(record.input_tokens)}</strong></div>
      <div class="detail-token"><span>${t('detail.promptTokens')}</span><strong>${tokenValue(record.prompt_tokens)}</strong></div>
      <div class="detail-token"><span>${t('detail.cacheRead')}</span><strong>${tokenValue(record.cache_read_tokens)}</strong></div>
      <div class="detail-token"><span>${t('detail.cacheCreation')}</span><strong>${tokenValue(record.cache_creation_tokens)}</strong></div>
      <div class="detail-token"><span>${t('detail.outputTokens')}</span><strong>${tokenValue(record.output_tokens)}</strong></div>
    </div>
    <div class="detail-metadata">
      <div class="detail-row"><span class="detail-label">${t('detail.requestId')}</span><span class="detail-value">${copyableId(record.request_id)}</span></div>
      <div class="detail-row"><span class="detail-label">${t('detail.recordId')}</span><span class="detail-value">${copyableId(record.id)}</span></div>
      <div class="detail-row"><span class="detail-label">${t('history.costSource')}</span><span class="detail-value">${costSourceLabel(record.cost_source)}</span></div>
      <div class="detail-row"><span class="detail-label">${t('detail.billingWindow')}</span><span class="detail-value">${billingWindowLabel(record)}</span></div>
      <div class="detail-row"><span class="detail-label">${t('detail.requestType')}</span><span class="detail-value">${outcomeKnown ? t(record.streaming ? 'detail.streaming' : 'detail.nonStreaming') : t('detail.unavailable')}</span></div>
      ${record.upstream_channel ? `<div class="detail-row"><span class="detail-label">${t('detail.upstreamChannel')}</span><span class="detail-value">${escapeHtml(record.upstream_channel)}</span></div>` : ''}
      ${record.response_model ? `<div class="detail-row"><span class="detail-label">${t('detail.responseModel')}</span><span class="detail-value">${escapeHtml(record.response_model)}</span></div>` : ''}
      ${record.upstream_model ? `<div class="detail-row"><span class="detail-label">${t(record.provider === 'cline-pass' ? 'detail.canonicalModel' : 'detail.upstreamModel')}</span><span class="detail-value">${escapeHtml(record.upstream_model)}</span></div>` : ''}
      ${record.model && record.model !== historyDisplayModel(record) ? `<div class="detail-row"><span class="detail-label">${t('detail.routingModel')}</span><span class="detail-value">${escapeHtml(record.model)}</span></div>` : ''}
      ${record.reasoning_effort ? `<div class="detail-row"><span class="detail-label">${t('detail.effort')}</span><span class="detail-value" title="${escapeHtml(t('th.effortHint'))}">${escapeHtml(record.reasoning_effort)}</span></div>` : ''}
      ${record.key_hint ? `<div class="detail-row"><span class="detail-label">${t('detail.keyHint')}</span><span class="detail-value" title="${escapeHtml(t('th.keyHintTooltip'))}"><code>${escapeHtml(record.key_hint)}</code></span></div>` : ''}
      ${record.first_byte_ms ? `<div class="detail-row"><span class="detail-label">${t('detail.firstByte')}</span><span class="detail-value">${fmtDuration(record.first_byte_ms)}</span></div>` : ''}
      <div class="detail-row"><span class="detail-label">${t('detail.attempt')}</span><span class="detail-value" title="${escapeHtml(t('detail.attemptHint'))}">${outcomeKnown ? (record.attempt || 1) : t('detail.unavailable')}</span></div>
      <div class="detail-row"><span class="detail-label">${t('detail.candidatePosition')}</span><span class="detail-value" title="${escapeHtml(t('detail.candidatePositionHint'))}">${record.candidate_position ?? t('detail.unavailable')}</span></div>
      <div class="detail-row"><span class="detail-label">${t('detail.duration')}</span><span class="detail-value">${outcomeKnown ? gradeDuration(record, fmtDuration(record.duration_ms)) : t('detail.unavailable')}</span></div>
      <div class="detail-row"><span class="detail-label">${t('analytics.generationThroughput')}</span><span class="detail-value" title="${escapeHtml(t('analytics.generationThroughputHint'))}">${fmtGenerationThroughput(record.generation_tokens_per_second)}</span></div>
      ${tpsOfRow == null ? '' : `<div class="detail-row"><span class="detail-label">${t('analytics.throughput')}</span><span class="detail-value" title="${escapeHtml(t('analytics.throughputHint'))}">${fmtGenerationThroughput(tpsOfRow)}</span></div>`}
      ${record.streaming ? [
        ['detail.generationFirstOutput', fmtDuration(record.generation_sample?.first_output_ms)],
        ['detail.generationDuration', fmtDuration(record.generation_sample?.duration_ms)],
        ['detail.generationOutput', tokenValue(record.generation_sample?.output_tokens)],
      ].map(([key, value]) => `<div class="detail-row"><span class="detail-label">${t(key)}</span><span class="detail-value">${value}</span></div>`).join('') : ''}
    </div>
    ${record.streaming ? `<p class="page-meta detail-timing-note">${t('detail.streamTimingNote')}</p>` : ''}
    ${record.error_msg ? `<div class="detail-error"><strong>${t('detail.error')}</strong><br>${escapeHtml(record.error_msg)}</div>` : ''}
  `;
  openHistoryModal('detail.title');
}

// openHistoryModal titles the shared modal. subtitleKey is optional: a dialog
// that is not request details must not inherit "Routing, billing, and token
// details" from the markup, so passing an empty subtitle hides the line instead
// of leaving another dialog's description above this one's content.
function openHistoryModal(titleKey, subtitleKey = 'detail.subtitle', variant = 'detail') {
  const title = document.getElementById('modal-title');
  title.dataset.i18n = titleKey;
  title.textContent = t(titleKey);
  // The shared modal element carries the history-detail sizing, which is a
  // 720px two-column table shell. A short dialog must not inherit it: the
  // variant attribute lets each kind of dialog own its own box, and the detail
  // dialog keeps the one it has always had. It lives on the dialog, not on the
  // content box, because it describes which dialog this is.
  if (modal) modal.dataset.variant = variant;
  const subtitle = modal?.querySelector('.modal-subtitle');
  if (subtitle) {
    // data-i18n stays pointed at whichever line this dialog owns, so a language
    // toggle refills the right one; hidden is what actually removes it from the
    // layout. Clearing the attribute instead left the next detail dialog with
    // no text to restore.
    const show = !!subtitleKey;
    subtitle.dataset.i18n = show ? subtitleKey : 'detail.subtitle';
    subtitle.textContent = show ? t(subtitleKey) : '';
    subtitle.hidden = !show;
  }
  modalReturnFocus = document.activeElement;
  trapModalFocus(modal);
  if (typeof modal?.showModal === 'function' && !modal.open) modal.showModal();
  else modal?.classList.add('visible');
}

function closeHistoryModal() {
  if (modal?.open) modal.close();
  else modal?.classList.remove('visible');
}

modalClose?.addEventListener('click', closeHistoryModal);
// Put focus back on whatever opened an overlay, but only while that element
// is still on screen: a hidden tab's node cannot take focus, and focus() on it
// fails silently, leaving focus on <body> so the next Tab restarts from the
// top of the page.
function restoreFocusTo(target) {
  // document.body is what activeElement reads when nothing in particular has
  // focus. It has a focus method and client rects, so focusing it "succeeds"
  // and leaves focus exactly where it was - after a goto-* command that is a
  // keyboard that restarts at the top of the page.
  if (!target || target === document.body || target === document.documentElement) return false;
  if (typeof target.focus !== 'function') return false;
  const connected = target.isConnected !== false;
  const visible = typeof target.getClientRects !== 'function' || target.getClientRects().length > 0;
  if (!connected || !visible) return false;
  target.focus();
  return true;
}

modal?.addEventListener('close', function() {
  // Native close events are queued; a newer dialog may already be open.
  if (modal.open) return;
  modal.querySelector('.modal-footer')?.remove();
  const target = modalReturnFocus;
  modalReturnFocus = null;
  focusAfterOverlay(target);
});
modal?.addEventListener('click', function(e) {
  if (e.target === modal) closeHistoryModal();
});

/* ── Keyboard shortcuts sheet ──────────────────────────────────── */
const shortcutsModal = document.getElementById('shortcuts-modal');
let shortcutsReturnFocus = null;

function openShortcuts() {
  if (!shortcutsModal) return;
  if (document.querySelector('dialog[open]') || document.querySelector('.modal-overlay.visible')) return;
  shortcutsReturnFocus = document.activeElement;
  trapModalFocus(shortcutsModal);
  if (typeof shortcutsModal.showModal === 'function' && !shortcutsModal.open) shortcutsModal.showModal();
  else shortcutsModal.classList.add('visible');
}

function closeShortcuts() {
  if (!shortcutsModal) return;
  if (shortcutsModal.open) shortcutsModal.close();
  else shortcutsModal.classList.remove('visible');
}

shortcutsModal?.addEventListener('close', () => {
  const target = shortcutsReturnFocus;
  shortcutsReturnFocus = null;
  focusAfterOverlay(target);
});
shortcutsModal?.addEventListener('click', event => { if (event.target === shortcutsModal) closeShortcuts(); });
document.getElementById('shortcuts-close')?.addEventListener('click', closeShortcuts);

/* ── Command Palette ───────────────────────────────────────────── */
const commandPalette = document.getElementById('command-palette');
const commandInput = document.getElementById('command-input');
let commandPaletteOpen = false;

let commandPaletteReturnFocus = null;

function openCommandPalette() {
  // The shortcut handler refuses while a modal is open; the header button calls
  // this directly. The invariant belongs here so no caller can open the palette
  // behind a dialog.
  if (document.querySelector('dialog[open]') || document.querySelector('.modal-overlay.visible')) return;
  commandPaletteOpen = true;
  commandInput.setAttribute('aria-expanded', 'true');
  commandPaletteReturnFocus = document.activeElement;
  trapModalFocus(commandPalette);
  commandPalette.classList.add('visible');
  commandInput.value = '';
  updateCommandList('');
  // The overlay transitions `visibility`, so it stays hidden until the
  // transition has finished and focus() on a hidden element is dropped - the
  // palette opened with focus still on <body>, so typing right after Cmd+K
  // went nowhere. Zeroing the transition only removes the wait when no
  // reduced-motion rule overrides it; with that preference active the global
  // rule shrinks the duration to a tick (or removes it entirely) and the
  // computed visibility is still the pre-transition value in the same task.
  // Focusing on the next frame, after style has re-resolved, works in every
  // mode; the timeout also covers the frame being throttled.
  commandPalette.style.transition = 'opacity 0s';
  commandInput.focus();
  commandPalette.style.transition = '';
  if (document.activeElement !== commandInput) {
    const focusInput = () => { if (commandPaletteOpen) commandInput.focus(); };
    if (typeof requestAnimationFrame === 'function') requestAnimationFrame(focusInput);
    if (typeof setTimeout === 'function') setTimeout(focusInput, 50);
  }
}

function closeCommandPalette() {
  commandPaletteOpen = false;
  commandPalette.classList.remove('visible');
  commandInput.setAttribute('aria-expanded', 'false');
  const target = commandPaletteReturnFocus;
  commandPaletteReturnFocus = null;
  focusAfterOverlay(target);
}

// Put focus back on whatever opened an overlay, or - when that element is
// gone or hidden, as after a goto-* command switched tabs - on the page that
// is now showing. A custom overlay never made the page inert, so without this
// the keyboard starts over at the top of the document.
function focusAfterOverlay(target) {
  if (restoreFocusTo(target)) return;
  // The search field in the header is the one control that exists on every
  // tab and is only ever hidden by a narrow viewport; otherwise the main
  // region (tabindex="-1") takes focus so the next Tab starts in the page.
  const search = document.getElementById('btn-header-search');
  const searchShown = !!search && (typeof search.getClientRects !== 'function' || search.getClientRects().length > 0);
  (searchShown ? search : document.getElementById('main-content'))?.focus();
}

function visibleCommandItems() {
  return [...document.querySelectorAll('.command-item')].filter(item => !item.classList.contains('hidden'));
}

// selectCommandItem marks one command as the keyboard target. Nothing is
// selected on an unfiltered list: a bare Enter must not run the first command
// (which is "Start Proxy").
function selectCommandItem(item) {
  document.querySelectorAll('.command-item').forEach(candidate => {
    const on = candidate === item;
    candidate.classList.toggle('selected', on);
    candidate.setAttribute('aria-selected', String(on));
  });
  const commandInput = document.getElementById('command-input');
  if (commandInput) {
    if (item) commandInput.setAttribute('aria-activedescendant', item.id);
    else commandInput.removeAttribute('aria-activedescendant');
  }
  item?.scrollIntoView?.({block: 'nearest'});
}

function updateCommandList(query) {
  const q = String(query || '').toLowerCase();
  let firstVisible = null;
  // Start and Stop are opposites: whichever matches the proxy's current state
  // is the only one worth offering. Showing both invites picking the no-op.
  const proxyToggle = document.getElementById('toggle-proxy');
  const running = proxyToggle ? !!proxyToggle.checked : null;
  let anyVisible = false;
  document.querySelectorAll('.command-item').forEach(item => {
    if (item.classList.contains('command-item-data')) return;
    const action = item.dataset.action;
    const stale = (action === 'start-proxy' && running === true) || (action === 'stop-proxy' && running === false);
    const label = item.querySelector('.command-item-label').textContent.toLowerCase();
    const isVisible = !stale && label.includes(q);
    item.classList.toggle('hidden', !isVisible);
    if (isVisible) { anyVisible = true; if (!firstVisible) firstVisible = item; }
  });
  // Data matches (models in the current view, recent requests) live in their
  // own list so the command list's markup stays fixed. They only appear while
  // a query is typed: an empty palette is a menu, not a search.
  renderCommandDataResults(q);
  // A filtered list selects its top match, so Enter runs what the reader can
  // see. An empty query selects nothing.
  const top = firstVisible || (anyVisible ? null : document.querySelector('.command-list-dynamic .command-item'));
  selectCommandItem(q.trim() ? top : null);
}

// renderCommandDataResults fills #command-list-dynamic from data the page
// already holds: the latest overview payload (models by requests/cost, the
// newest requests) and the metric counters. Model rows narrow History to that
// model; request rows open that request's detail. No fetch is issued here - a
// palette that waits on the network is worse than one that shows what it has.
function renderCommandDataResults(q) {
  const list = document.getElementById('command-list-dynamic');
  if (!list) return;
  const syncControls = shown => commandInput?.setAttribute?.('aria-controls', shown ? 'command-list command-list-dynamic' : 'command-list');
  if (!q.trim()) {
    list.hidden = true;
    list.innerHTML = '';
    syncControls(false);
    return;
  }
  const view = lastOverviewView && lastOverviewView.data;
  const models = new Map();
  for (const m of (view && view.models) || []) {
    if (m && m.model) models.set(m.model, {model: m.model, provider: m.provider || '', requests: Number(m.requests || 0)});
  }
  for (const [model, count] of Object.entries(lastModelCounts || {})) {
    if (!models.has(model)) models.set(model, {model, provider: '', requests: Number(count || 0)});
  }
  const modelRows = [...models.values()]
    .filter(m => m.model.toLowerCase().includes(q))
    .sort((a, b) => b.requests - a.requests)
    .slice(0, 5);
  const recent = ((view && view.recent) || [])
    .filter(r => `${r.model || ''} ${r.id || ''} ${r.error_msg || ''}`.toLowerCase().includes(q))
    .slice(0, 4);
  const parts = [];
  // Rows are rebuilt on every keystroke, so they get stable ids for
  // aria-activedescendant (the combobox points at the selected option by id;
  // without one the selection was never announced). Index-based ids restart
  // at zero on each keystroke, which is fine because the list is replaced.
  let rowIndex = 0;
  if (modelRows.length) {
    // The group heading is a presentational caption, not an option: inside
    // role=listbox a non-option child is announced as stray text.
    parts.push(`<div class="command-group-label" role="presentation">${escapeHtml(t('cmd.dataModels'))}</div>`);
    for (const m of modelRows) {
      parts.push(`<div class="command-item command-item-data" role="option" id="cmd-data-${rowIndex++}" data-action="filter-model" data-model="${escapeHtml(m.model)}" data-provider="${escapeHtml(m.provider)}">
        <span class="command-item-label"><code>${escapeHtml(m.model)}</code></span>
        <span class="command-item-meta">${escapeHtml(providerLabel(m.provider))}${m.requests ? ` · ${m.requests.toLocaleString('en-US')} ${escapeHtml(t('analytics.requests'))}` : ''}</span>
      </div>`);
    }
  }
  if (recent.length) {
    parts.push(`<div class="command-group-label" role="presentation">${escapeHtml(t('cmd.dataRequests'))}</div>`);
    for (const r of recent) {
      const ok = r.outcome_known === false ? 'unknown' : (r.success ? 'ok' : 'fail');
      const label = r.model || t('detail.unknown');
      parts.push(`<div class="command-item command-item-data" role="option" id="cmd-data-${rowIndex++}" data-action="open-request" data-id="${escapeHtml(r.id || '')}">
        <span class="command-item-label"><span class="recent-dot is-${ok}" aria-hidden="true"></span>${escapeHtml(label)}</span>
        <span class="command-item-meta">${escapeHtml(fmtRelativeTime(r.start_time))}</span>
      </div>`);
    }
  }
  list.innerHTML = parts.join('');
  list.hidden = !parts.length;
  // The combobox's aria-controls names the lists it owns; the data list only
  // exists while it has rows, so name it only then.
  syncControls(parts.length > 0);
}

commandInput?.addEventListener('input', function(e) {
  updateCommandList(e.target.value);
});

commandInput?.addEventListener('keydown', function(e) {
  if (e.key === 'Escape') {
    e.preventDefault();
    closeCommandPalette();
    return;
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Home' || e.key === 'End') {
    // The palette is a combobox over a listbox (role=option rows with
    // aria-activedescendant), so Home/End belong to the same set of keys as
    // the arrows: first or last match without walking a long result list.
    const items = visibleCommandItems();
    if (items.length === 0) return;
    e.preventDefault();
    const current = items.findIndex(item => item.classList.contains('selected'));
    const next = e.key === 'ArrowDown'
      ? (current < 0 ? 0 : Math.min(items.length - 1, current + 1))
      : e.key === 'ArrowUp'
      ? (current < 0 ? items.length - 1 : Math.max(0, current - 1))
      : e.key === 'Home' ? 0 : items.length - 1;
    selectCommandItem(items[next]);
    return;
  }
  if (e.key === 'Enter') {
    e.preventDefault();
    const selected = document.querySelector('.command-item.selected');
    if (!selected) return; // no selection: do not run a command by accident
    executeCommand(selected.dataset.action, selected);
    closeCommandPalette();
  }
});

document.querySelectorAll('.command-item').forEach(item => {
  item.addEventListener('click', function() {
    executeCommand(this.dataset.action, this);
    closeCommandPalette();
  });
});
// Data rows are rebuilt on every keystroke, so they are handled by delegation
// on the list container rather than per-row listeners.
document.getElementById('command-list-dynamic')?.addEventListener('click', function(event) {
  const item = event.target?.closest?.('.command-item');
  if (!item) return;
  executeCommand(item.dataset.action, item);
  closeCommandPalette();
});

function executeCommand(action, el) {
  switch (action) {
    case 'start-proxy':
      document.getElementById('toggle-proxy').checked = true;
      toggleProxy(document.getElementById('toggle-proxy'));
      break;
    case 'stop-proxy':
      document.getElementById('toggle-proxy').checked = false;
      toggleProxy(document.getElementById('toggle-proxy'));
      break;
    case 'goto-overview':
      document.querySelector('[data-tab="overview"]').click();
      break;
    case 'goto-history':
      document.querySelector('[data-tab="history"]').click();
      break;
    case 'goto-performance':
      document.querySelector('[data-tab="performance"]').click();
      break;
    case 'goto-fallback':
      document.querySelector('[data-tab="fallback"]').click();
      break;
    case 'goto-analytics':
      document.querySelector('[data-tab="analytics"]').click();
      break;
    case 'goto-fingerprint':
      document.querySelector('[data-tab="fingerprint"]').click();
      break;
    case 'goto-quota':
      document.querySelector('[data-tab="quota"]').click();
      break;
    case 'goto-settings':
      document.querySelector('[data-tab="settings"]').click();
      break;
    case 'refresh':
      debouncedRefresh();
      break;
    case 'shortcuts':
      openShortcuts();
      break;
    case 'toggle-theme':
      cycleTheme();
      break;
    case 'toggle-lang':
      toggleLanguage();
      break;
    case 'export-csv':
      exportHistoryCSV();
      break;
    case 'filter-model': {
      // A model row narrows History to that model (and its platform when
      // known), the same drill the distribution rows use.
      const provider = el?.dataset?.provider || '';
      viewDistributionHistory(provider, el?.dataset?.model || '');
      break;
    }
    case 'open-request':
      openRecentRequest(el?.dataset?.id || '');
      break;
  }
}


commandPalette?.addEventListener('click', function(e) {
  if (e.target === commandPalette) closeCommandPalette();
});

/* ── Keyboard Shortcuts ───────────────────────────────────────── */
document.addEventListener('keydown', function(e) {
  // Command palette: Cmd/Ctrl + K
  if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
    e.preventDefault();
    if (commandPaletteOpen) {
      closeCommandPalette();
      return;
    }
    // A native <dialog open> makes the rest of the page inert and sits in the
    // top layer; opening the palette behind it would surface a phantom dialog
    // when the modal closes.
    if (document.querySelector('dialog[open]') || document.querySelector('.modal-overlay.visible')) return;
    openCommandPalette();
  }
  // Search history: Cmd/Ctrl + F
  if ((e.metaKey || e.ctrlKey) && e.key === 'f') {
    const historyTab = document.getElementById('tab-history');
    if (historyTab.classList.contains('active')) {
      e.preventDefault();
      document.getElementById('history-search')?.focus();
    }
  }
  // Tab shortcuts: Cmd/Ctrl + 1..8
  if ((e.metaKey || e.ctrlKey) && ['1', '2', '3', '4', '5', '6', '7', '8'].includes(e.key)) {
    e.preventDefault();
    const tabs = ['overview', 'history', 'performance', 'fallback', 'analytics', 'quota', 'settings', 'fingerprint'];
    document.querySelector(`[data-tab="${tabs[parseInt(e.key) - 1]}"]`)?.click();
  }
  // '?' opens the shortcut sheet when no field is focused.
  if (e.key === '?' && !e.metaKey && !e.ctrlKey && !e.altKey) {
    const tag = (document.activeElement?.tagName || '').toLowerCase();
    if (!['input', 'textarea', 'select'].includes(tag) && !document.activeElement?.isContentEditable) {
      e.preventDefault();
      if (shortcutsModal?.open) closeShortcuts();
      else openShortcuts();
    }
  }
  // Escape to close modals (use if-else to ensure only one action)
  if (e.key === 'Escape') {
    // A nested control (CustomSelect, date popover) already handled Escape;
    // closing the dialog behind it too would dismiss two layers at once.
    if (e.defaultPrevented) return;
    if (commandPaletteOpen) {
      closeCommandPalette();
    } else if (shortcutsModal?.open || shortcutsModal?.classList.contains('visible')) {
      closeShortcuts();
    } else if (TestModule.testModal?.classList.contains('visible')) {
      TestModule.close();
    } else if (document.getElementById('catalog-modal')?.classList.contains('visible')) {
      CatalogModule.close();
    } else if (modal.classList.contains('visible')) {
      closeHistoryModal();
    }
  }
});

/* ── Accordion Sections ────────────────────────────────────────── */
/* ── Config Backup/Restore ─────────────────────────────────────── */
async function exportConfig() {
  const btn = document.getElementById('btn-export-config');
  btn.disabled = true;
  btn.textContent = t('status.exporting');

  try {
    const response = await settingsRequest('/api/config/export');

    const blob = await response.blob();
    const downloadUrl = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = downloadUrl;
    a.download = 'routatic-proxy-config.json';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(downloadUrl);

    showSaveStatus(t('status.exportOk'), 'success');
  } catch (e) {
    showSaveStatus(e.settingsError ? e.message : t('save.loadFailed'), 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = t('btn.export');
    applyTranslations();
  }
}

function importConfig() {
  document.getElementById('import-file').click();
}

async function handleConfigImport(file) {
  if (!file) {
    showSaveStatus(t('status.importInvalid'), 'error');
    return;
  }

  const btn = document.getElementById('btn-import-config');
  btn.disabled = true;
  btn.textContent = t('status.importing');

  try {
    const content = await file.text();
    let config;
    try { config = JSON.parse(content); } catch (_) { throw settingsFailure(t('save.invalidJSON')); }
    const response = await settingsRequest('/api/config/import', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ config, apply: false })
    });
    const preview = await response.json();

    const previewHtml = `
      <div class="detail-row">
        <span class="detail-label">${t('modal.importConfirm')}</span>
      </div>
      <pre style="max-height: 300px; overflow: auto; padding: 12px; font-size: 12px; white-space: pre-wrap; word-break: break-all;">${escapeHtml(JSON.stringify(preview.config, null, 2))}</pre>
      <p id="import-status" class="settings-field-error" role="alert"></p>
    `;

    modalBody.innerHTML = previewHtml;

    const footerHtml = `
      <div class="modal-footer" style="padding: 12px 16px; display: flex; gap: 8px; justify-content: flex-end;">
        <button type="button" class="btn btn-small" id="btn-import-cancel">${t('btn.cancel')}</button>
        <button type="button" class="btn btn-small btn-primary" id="btn-import-apply">${t('btn.apply')}</button>
      </div>
    `;

    const existingFooter = modal.querySelector('.modal-footer');
    if (existingFooter) existingFooter.remove();

    modal.querySelector('.modal-content').insertAdjacentHTML('beforeend', footerHtml);

    openHistoryModal('modal.importPreview');

    document.getElementById('btn-import-cancel').onclick = () => {
      closeHistoryModal();
      const footer = modal.querySelector('.modal-footer');
      if (footer) footer.remove();
    };

    const applyBtn = document.getElementById('btn-import-apply');
    const importStatus = document.getElementById('import-status');
    applyBtn.onclick = async () => {
      if (applyBtn.disabled) return;
      applyBtn.disabled = true;
      const submittedInputs = configInputSnapshot();
      let confirmed = false;
      try {
        await settingsRequest('/api/config/import', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ config: config, apply: true })
        }, true);
        confirmed = true;
        cancelActiveSiteRequest();

        // The user may have closed this preview and opened another dialog
        // while the request was in flight. Do not close that newer dialog.
        if (document.getElementById('import-status') === importStatus) closeHistoryModal();

        const loaded = await loadProxyConfig({preserveInputs: submittedInputs, quiet: true});
        if (Object.hasOwn(config, 'active_site')) viewPlatformPinned = null;
        const selectable = await applySelectableSites();
        const active = await applyActiveSite(true);
        const refreshed = loaded && selectable && active;
        showSaveStatus(refreshed ? t('status.importOk') : t('save.refreshFailed'), refreshed ? 'success' : 'error');
      } catch (e) {
        if (e.saved) confirmed = true;
        const message = confirmed ? t('save.refreshFailed') : e.settingsError ? e.message : t('save.rejected');
        if (document.getElementById('import-status') === importStatus) importStatus.textContent = message;
        showSaveStatus(message, 'error');
      } finally {
        applyBtn.disabled = confirmed;
      }
    };
  } catch (e) {
    showSaveStatus(e.settingsError ? e.message : t('save.loadFailed'), 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = t('btn.import');
    applyTranslations();
    document.getElementById('import-file').value = '';
  }
}

document.addEventListener('DOMContentLoaded', () => {
  document.getElementById('btn-export-config')?.addEventListener('click', exportConfig);
  document.getElementById('btn-import-config')?.addEventListener('click', importConfig);
  document.getElementById('import-file')?.addEventListener('change', function(e) {
    if (e.target.files && e.target.files[0]) {
      handleConfigImport(e.target.files[0]);
    }
  });
});

/* ── Fallback Chain Editor ─────────────────────────────────────── */
function configModelKey(model) {
  return (model.provider || 'opencode-go').replace(/_/g, '-') + '/' + model.model_id;
}

const FallbackModule = {
  chains: {},
  currentScenario: 'default',
  availableModels: [],
  pending: null,
  persisting: null,

  init() {
    // Row clicks are delegated through data-key, never written into an inline
    // handler: HTML entities in an attribute are decoded before the handler is
    // compiled, so a quote in a model id would have escaped the string literal.
    document.getElementById('fallback-add-list')?.addEventListener('click', event => {
      const row = event.target.closest('.picker-row');
      if (row && row.dataset.key) this.chooseModel(row.dataset.key);
    });
  },

  // The fallback editor (its chains and the reachable-model listing behind the
  // picker) is read once when the tab is first opened: a page that stays on
  // Overview should not pay for /api/catalog/models?scope=all at boot.
  ensureLoaded() {
    if (this.loaded) return;
    this.loaded = true;
    this.loadConfig();
  },

  async loadConfig() {
    try {
      // The settings form already reads /api/proxy/config at boot into
      // currentProxyConfig; reusing it spares a second identical request on
      // every load. A deep link to #fallback activates before that read has
      // landed, so wait for the in-flight boot read first; only when there is
      // no read to wait on (its fetch failed, or a test calls this directly)
      // fetch the document here.
      if (!currentProxyConfig && proxyConfigLoad) await proxyConfigLoad;
      let config = currentProxyConfig;
      if (!config) {
        const r = await fetch('/api/proxy/config');
        if (!r.ok) return;
        config = await r.json();
      }

      // The picker offers what this instance can actually send to, which is the
      // proxy's own model listing - it already applies the routing rules and
      // only carries platforms holding a credential. Building the list from the
      // config file instead offered models whose platform has no key, so the
      // chain looked configured and could never serve a request.
      const modelMap = new Map();
      let reachable = [];
      try {
        // scope=all: the fallback picker asks which platforms this instance
        // could reach, not which one is routed right now. The default listing
        // hides every platform outside the active site, which made a
        // cross-platform fallback impossible to configure at all.
        const listing = await fetch('/api/catalog/models?scope=all');
        if (listing.ok) {
          const payload = await listing.json();
          reachable = payload.models || [];
          this.activeSite = payload.scope || config.active_site || '';
        }
      } catch (err) {
        // Silent here meant an empty picker with no explanation anywhere. If
        // the listing is unreachable the operator needs to know why they can
        // only see models already in the file.
        // console.error, not warn: a stripped-down DOM shim (and some embedded
        // webviews) expose only error, and an absent method would throw here and
        // take the whole module load with it.
        if (console && typeof console.error === 'function') {
          console.error('fallback: reachable model listing unavailable', err);
        }
        this.listingError = true;
      }
      this.mergeReachable(reachable, modelMap);
      // Anything already configured stays selectable even if the listing is
      // momentarily unavailable, so an existing chain is never silently
      // rewritten just because the picker could not be refreshed.
      const candidates = [
        ...Object.values(config.models || {}),
        ...Object.values(config.model_overrides || {}),
        ...Object.values(config.model_family_overrides || {}),
        ...Object.values(config.fallbacks || {}).flat(),
      ];
      for (const model of candidates) {
        if (model.model_id && !modelMap.has(configModelKey(model))) modelMap.set(configModelKey(model), { ...model });
      }
      this.availableModels = [...modelMap.values()];
      this.platformHasKey = {};
      for (const m of reachable) {
        if (m.provider) this.platformHasKey[m.provider] = true;
      }

      // Discover all scenario keys from config.models
      const scenarioKeys = [...new Set([...Object.keys(config.models || {}), ...Object.keys(config.fallbacks || {})])];
      this.chains = {};
      for (const key of scenarioKeys) {
        this.chains[key] = this.parseFallbackChain(config, key);
      }

      // The scenario dropdown is a leftover from when fallbacks were keyed per
      // routing scenario. This instance routes everything through override -
      // the client names the model, so DetectScenario never runs - which leaves
      // exactly one key and a control with nothing to choose. Showing a
      // single-option dropdown invites the question "what is this for"; the
      // branch stays for a config that really does have several.
      const scenarioField = document.getElementById('fallback-scenario-field');
      const sel = document.getElementById('fallback-scenario');
      if (sel) {
        sel.innerHTML = scenarioKeys.map(k =>
          `<option value="${escapeHtml(k)}">${escapeHtml(k.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase()))}</option>`
        ).join('');
        this.currentScenario = scenarioKeys[0] || 'default';
        sel.value = this.currentScenario;
      }
      if (scenarioField) scenarioField.hidden = scenarioKeys.length <= 1;
      this.populatePlatformFilter(scenarioKeys);
      // A restored platform has to reach the URL even when nothing else changed,
      // or a reload of a link that named one would drop it on the next sync.
      if (activeTab === 'fallback') syncViewState();

      this.populateAddSelect();
      const crossBox = document.getElementById('fallback-cross-platform');
      if (crossBox) crossBox.checked = config.enable_cross_platform_fallback === true;
      this.renderChain();
    } catch (e) {
      console.error('Failed to load fallback config:', e);
    }
  },

  parseFallbackChain(config, scenario) {
    if (config.fallbacks && config.fallbacks[scenario]) {
      return config.fallbacks[scenario].map(m => ({...m}));
    }
    return [];
  },

  // populatePlatformFilter builds the platform dropdown from the platforms that
  // actually have reachable models. Choosing one narrows the picker to it,
  // which is how an operator thinks: "fall back to a different provider" is a
  // platform decision before it is a model decision.
  // mergeReachable folds the listing into the candidate map.
  //
  // Two field shapes meet here. The listing calls the model's id `id`; every
  // consumer in this module calls it `model_id`. Spreading the record alone
  // leaves model_id undefined, and the sort then throws on
  // undefined.localeCompare - which surfaced as "no matching models" on every
  // platform, because the list never drew at all.
  //
  // The whole record is kept rather than {provider, model_id}: the rates,
  // context window and capability flags are what each row renders.
  mergeReachable(reachable, target) {
    const map = target || new Map();
    for (const m of reachable || []) {
      if (!m || !m.id || !m.provider) continue;
      const entry = { ...m, provider: m.provider, model_id: m.id };
      map.set(configModelKey(entry), entry);
    }
    return map;
  },

  populatePlatformFilter() {
    const sel = document.getElementById('fallback-platform-filter');
    if (!sel) return;
    const providers = [...new Set((this.availableModels || [])
      .map(m => m.provider || 'opencode-go')
      .concat((this.addCandidates || []).map(m => m.provider || 'opencode-go')))]
      .sort(compareProviderDisplay);
    // A value restored from the URL wins on the first pass; after that the
    // control's own selection does.
    //
    // The hash is applied in a microtask that can run after this module has
    // already loaded, so a restored value may arrive later. It is consumed
    // rather than cleared so a second call still sees it, and
    // applyPendingPlatform re-runs the filter when that happens.
    // pendingPlatform is cleared to '' after use, so ?? would never fall
    // through; || keeps the control's own selection on later calls.
    const previous = this.pendingPlatform || sel.value || this.platformFilter || '';
    const mkOption = (label, value) => {
      const item = document.createElement('option');
      item.value = value;
      item.textContent = label;
      return item;
    };
    sel.replaceChildren(
      mkOption(t('filter.allProviders'), ''),
      ...providers.map(p => mkOption(platformLabel(p), p)),
    );
    // A platform that is no longer reachable falls back to "all": keeping a
    // filter whose options vanished would show an empty list with no way to
    // tell why.
    sel.value = providers.includes(previous) ? previous : '';
    this.platformFilter = sel.value;
    this.pendingPlatform = '';
    window.CustomSelect?.sync(sel);
  },

  // applyPendingPlatform consumes a platform restored from the URL. Called by
  // the view-state applier, which may run before or after the config loads.
  applyPendingPlatform(value) {
    this.pendingPlatform = value || '';
    if (this.pendingSearch !== undefined && this.pendingSearch !== null) {
      this.pickerSearch = this.pendingSearch;
      this.pendingSearch = '';
    }
    const sel = document.getElementById('fallback-platform-filter');
    if (!sel || sel.options.length === 0) return; // the listing has not arrived yet
    this.populatePlatformFilter();
    this.populateAddSelect();
  },

  onPlatformFilterChange() {
    const sel = document.getElementById('fallback-platform-filter');
    this.platformFilter = sel ? sel.value : '';
    // The search box is cleared because a query typed against the previous
    // platform usually matches nothing in the new one, and an empty list reads
    // as "this platform has no models" rather than "your filter no longer
    // applies". populateAddSelect re-renders with the cleared box.
    const search = document.getElementById('fallback-add-search');
    if (search) search.value = '';
    this.pickerSearch = '';
    this.populateAddSelect();
    // The choice is view state, not configuration: it belongs in the URL so a
    // reload or a shared link lands on the same platform, and nothing is
    // written to the config file.
    syncViewState();
  },

  // The add-model picker: a searchable popover rather than a native select.
  //
  // A native <select> cannot be searched and cannot show the facts that decide
  // the choice. With 500+ reachable models across four platforms, scrolling a
  // dropdown is the difference between a usable page and a list nobody reads.
  // The popover shows the platform, the context window and the rates next to
  // every model, and filters as you type.
  populateAddSelect() {
    const trigger = document.getElementById('fallback-add-trigger');
    const hint = document.getElementById('fallback-add-hint');
    const chain = this.chains[this.currentScenario] || [];
    // The platform filter narrows the list before anything else runs, so a
    // chosen platform never has to compete with 500 models from the others -
    // that is the whole reason the control exists.
    const platform = this.platformFilter || '';
    const available = this.availableModels
      .filter(m => !chain.some(e => configModelKey(e) === configModelKey(m)))
      .filter(m => !platform || (m.provider || 'opencode-go') === platform)
      .sort((a, b) => compareProviderDisplay(a.provider || 'opencode-go', b.provider || 'opencode-go')
        || a.model_id.localeCompare(b.model_id));

    this.addCandidates = available;
    if (trigger) {
      trigger.disabled = available.length === 0;
      trigger.setAttribute('aria-expanded', 'false');
      const label = trigger.querySelector('.picker-value');
      if (label) {
        label.textContent = available.length === 0 ? t('fallback.noOptions') : t('fallback.addModel');
      }
    }
    const pop = document.getElementById('fallback-add-popover');
    if (pop && !pop.hidden) this.renderPickerList('');

    if (hint) {
      if (this.listingError) {
        hint.textContent = t('fallback.listingUnavailable');
      } else if (available.length === 0) {
        hint.textContent = t('fallback.noReachableModels');
      } else {
        const platforms = new Set(available.map(m => m.provider || 'opencode-go'));
        hint.textContent = t('fallback.addHint')
          .replace('{n}', String(platforms.size))
          .replace('{m}', String(available.length));
      }
    }
  },

  // renderPickerList draws the filtered, grouped rows. query is matched against
  // the model id and the platform's display name, case-insensitively.
  renderPickerList(query) {
    // The rows are about to be replaced, so any active descendant is about to
    // name an element that no longer exists. Clearing it here is what keeps the
    // search box's aria state truthful between keystrokes.
    document.getElementById('fallback-add-search')?.removeAttribute?.('aria-activedescendant');
    const list = document.getElementById('fallback-add-list');
    if (!list) return;
    const q = (query || '').trim().toLowerCase();
    const matches = (this.addCandidates || []).filter(m => {
      if (!q) return true;
      const provider = platformLabel(m.provider || 'opencode-go').toLowerCase();
      return m.model_id.toLowerCase().includes(q) || provider.includes(q);
    });

    if (matches.length === 0) {
      list.innerHTML = `<li class="picker-empty">${escapeHtml(t('fallback.noMatches'))}</li>`;
      return;
    }

    const byPlatform = new Map();
    for (const m of matches) {
      const provider = m.provider || 'opencode-go';
      if (!byPlatform.has(provider)) byPlatform.set(provider, []);
      byPlatform.get(provider).push(m);
    }
    const groups = [...byPlatform.entries()].sort((a, b) => compareProviderDisplay(a[0], b[0]));
    const activeSite = this.activeSite || '';

    list.innerHTML = groups.map(([provider, models]) => {
      const isActive = provider === activeSite;
      return `
        <li class="picker-group" role="presentation">
          <div class="picker-group-head">
            <span class="picker-group-name">${escapeHtml(platformLabel(provider))}</span>
            ${isActive ? `<span class="picker-group-site">${escapeHtml(t('fallback.currentSite'))}</span>` : ''}
            <span class="picker-group-count">${models.length}</span>
          </div>
          <ul role="none">
            ${models.map(m => this.pickerRow(m)).join('')}
          </ul>
        </li>`;
    }).join('');
  },

  // pickerRow is one selectable model. Price is highlighted relative to the
  // cheapest model in the visible set, so "expensive" is a judgement the reader
  // can see rather than a number they have to compare by hand.
  pickerRow(model) {
    const key = configModelKey(model);
    const ctx = model.context_window ? fmtCompactTokens(model.context_window) + ' ' + t('catalog.ctx') : '';
    const hasRate = model.input_per_m > 0 || model.output_per_m > 0;
    // An unpriced model shows a dash, never $0: zero is a real rate for a free
    // model, and conflating the two would make a platform with no price table
    // look like the cheapest option on the page.
    const price = hasRate
      ? `$${fmtDecimal(model.input_per_m)} / $${fmtDecimal(model.output_per_m)}`
      : '';
    const tier = this.priceTier(model);
    const badges = [];
    if (model.vision) badges.push(t('catalog.vision'));
    if (model.reasoning) badges.push(t('catalog.reasoning'));
    return `
      <li class="picker-row" role="option" tabindex="-1" aria-selected="false"
          id="picker-${escapeHtml(key).replace(/[^a-zA-Z0-9_-]/g, '-')}" data-key="${escapeHtml(key)}">
        <span class="picker-model">${escapeHtml(model.model_id)}</span>
        ${ctx ? `<span class="picker-ctx">${escapeHtml(ctx)}</span>` : ''}
        ${price
          ? `<span class="picker-price picker-price-${tier}" title="${escapeHtml(t('fallback.priceHint'))}">${escapeHtml(price)}</span>`
          : `<span class="picker-price picker-price-none" title="${escapeHtml(t('fallback.priceUnknown'))}">—</span>`}
        <span class="picker-badges">${badges.map(b => `<span class="picker-badge">${escapeHtml(b)}</span>`).join('')}</span>
      </li>`;
  },

  // priceTier buckets a model's blended rate against the cheapest visible one.
  // Absolute thresholds would be meaningless across platforms whose rates differ
  // by two orders of magnitude; the ratio is what a reader is actually judging.
  priceTier(model) {
    const rate = (model.input_per_m || 0) + (model.output_per_m || 0);
    if (!rate) return 'unknown';
    const rates = (this.addCandidates || [])
      .map(m => (m.input_per_m || 0) + (m.output_per_m || 0))
      .filter(r => r > 0);
    if (rates.length === 0) return 'unknown';
    const cheapest = Math.min(...rates);
    if (rate <= cheapest * 1.5) return 'low';
    if (rate <= cheapest * 6) return 'mid';
    return 'high';
  },

  togglePicker(force) {
    const pop = document.getElementById('fallback-add-popover');
    const trigger = document.getElementById('fallback-add-trigger');
    if (!pop || !trigger) return;
    const open = force === undefined ? pop.hidden : force;
    pop.hidden = !open;
    trigger.setAttribute('aria-expanded', String(open));
    const searchBox = document.getElementById('fallback-add-search');
    if (searchBox) {
      searchBox.setAttribute?.('aria-expanded', String(open));
      if (!open) searchBox.removeAttribute?.('aria-activedescendant');
    }
    if (!open) return;
    const search = searchBox;
    // Restore the remembered query rather than clearing it: the box is how the
    // reader narrowed 500 models, and reopening to a blank box means re-typing.
    this.renderPickerList(this.pickerSearch || '');
    if (search) {
      search.value = this.pickerSearch || '';
      search.focus();
    }
  },

  filterPicker(query) {
    // Remembered so reopening the picker - or reloading the page - does not
    // throw away a search the reader is in the middle of. It is view state, so
    // it lives beside the platform choice rather than in the config.
    this.pickerSearch = query || '';
    this.renderPickerList(query);
    syncViewState();
  },

  chooseModel(key) {
    const model = (this.availableModels || []).find(m => configModelKey(m) === key)
      || (this.addCandidates || []).find(m => configModelKey(m) === key);
    if (!model) return;
    if (!this.chains[this.currentScenario]) this.chains[this.currentScenario] = [];
    // Carry the whole config, not just the identity: wire_format, max_tokens
    // and the rest are what make the entry usable. A chain entry holding only
    // provider and model_id reaches the API without its protocol.
    this.chains[this.currentScenario].push({ ...model });
    this.togglePicker(false);
    document.getElementById('fallback-add-trigger')?.focus();
    this.renderChain();
    this.populateAddSelect();
    this.persist();
  },

  // Keyboard: arrows move, Enter picks, Escape closes. Handled on the list so
  // the search box keeps receiving typing.
  onPickerKeydown(event) {
    const list = document.getElementById('fallback-add-list');
    if (!list) return;
    if (event.key === 'Escape') {
      this.togglePicker(false);
      document.getElementById('fallback-add-trigger')?.focus();
      return;
    }
    const rows = [...list.querySelectorAll('.picker-row')];
    if (rows.length === 0) return;
    const current = rows.findIndex(r => r.classList.contains('active'));
    // Home/End are what a listbox reader expects alongside the arrows (the
    // CustomSelect list already honours them); without them End did nothing and
    // a long list had to be walked one row at a time.
    const nextKey = event.key === 'ArrowDown' ? Math.min(rows.length - 1, current + 1)
      : event.key === 'ArrowUp' ? Math.max(0, current - 1)
      : event.key === 'Home' ? 0
      : event.key === 'End' ? rows.length - 1 : -1;
    if (nextKey >= 0) {
      event.preventDefault();
      const next = nextKey;
      rows.forEach(r => {
        const on = r === rows[next];
        r.classList.toggle('active', on);
        r.setAttribute?.('aria-selected', String(on));
      });
      const search = document.getElementById('fallback-add-search');
      if (search && rows[next].id) search.setAttribute?.('aria-activedescendant', rows[next].id);
      rows[next].scrollIntoView({block: 'nearest'});
    } else if (event.key === 'Enter') {
      event.preventDefault();
      const target = rows[current >= 0 ? current : 0];
      if (target) this.chooseModel(target.dataset.key);
    }
  },

  renderChain() {
    const list = document.getElementById('fallback-chain');
    const chain = this.chains[this.currentScenario];
    // No primary card. It showed models.default, which on this instance never
    // runs: requests are routed by the model the client names, so the entry was
    // a value nobody could act on that read as a current selection. The chain
    // below is the part of this page that actually decides anything.

    if (!chain || chain.length === 0) {
      list.innerHTML = '<li class="empty-state">' + t('fallback.empty') + '</li>';
      list.classList.remove('has-items');
      this.populateAddSelect();
      return;
    }

    list.classList.add('has-items');
    const activeSite = this.activeSite || '';
    list.innerHTML = chain.map((entry, index) => {
      const modelId = entry.model_id || entry;
      const displayName = modelId;
      const provider = entry.provider || 'opencode-go';
      // A chain entry on another platform is not a fallback: the active site
      // scopes routing, so it is dropped before the request is ever sent. Say
      // so on the row rather than letting the picture imply protection.
      const unreachable = activeSite && provider !== activeSite;
      const identity = `${displayName} (${PROVIDERS[provider.replace(/_/g, '-')]?.name || provider})`;
      const label = key => escapeHtml(t(key).replace('{model}', identity));
      return `
        <li class="fallback-item" draggable="true" data-index="${index}">
          <span class="handle" aria-hidden="true">⋮⋮</span>
          <span class="chain-order" aria-hidden="true">${index + 1}</span>
          <span class="model-name">${escapeHtml(displayName)}</span>
          ${provider ? '<span class="model-meta">' + escapeHtml(platformLabel(provider)) + '</span>' : ''}
          ${unreachable ? '<span class="model-meta chain-unreachable" title="' + escapeHtml(t('fallback.unreachableHint')) + '">' + escapeHtml(t('fallback.unreachable')) + '</span>' : ''}
          <span class="chain-actions">
            <button type="button" class="chain-move" data-direction="up" onclick="FallbackModule.moveModel(${index}, ${index - 1}, 'up')" aria-label="${label('fallback.moveUp')}" title="${label('fallback.moveUp')}" ${index === 0 ? 'disabled' : ''}>↑</button>
            <button type="button" class="chain-move" data-direction="down" onclick="FallbackModule.moveModel(${index}, ${index + 1}, 'down')" aria-label="${label('fallback.moveDown')}" title="${label('fallback.moveDown')}" ${index === chain.length - 1 ? 'disabled' : ''}>↓</button>
            <button type="button" class="chain-remove" onclick="FallbackModule.removeModel(${index})" aria-label="${label('fallback.remove')}" title="${label('fallback.remove')}">×</button>
          </span>
        </li>
      `;
    }).join('');

    this.populateAddSelect();
    this.setupDragDrop();
  },

  setupDragDrop() {
    const items = document.querySelectorAll('.fallback-item');

    items.forEach(item => {
      item.addEventListener('dragstart', (e) => this.onDragStart(e));
      item.addEventListener('dragover', (e) => this.onDragOver(e));
      item.addEventListener('dragleave', (e) => this.onDragLeave(e));
      item.addEventListener('drop', (e) => this.onDrop(e));
      item.addEventListener('dragend', (e) => this.onDragEnd(e));
    });
  },

  onDragStart(e) {
    e.target.classList.add('dragging');
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', e.target.dataset.index);
  },

  onDragOver(e) {
    e.preventDefault();
    e.dataTransfer.dropEffect = 'move';
    const dragging = document.querySelector('.fallback-item.dragging');
    if (dragging !== e.currentTarget) {
      e.currentTarget.classList.add('drag-over');
    }
  },

  onDragLeave(e) {
    e.currentTarget.classList.remove('drag-over');
  },

  onDrop(e) {
    e.preventDefault();
    const source = e.dataTransfer.getData('text/plain');
    const fromIndex = source.trim() ? Number(source) : NaN;
    const toIndex = Number(e.currentTarget.dataset.index);

    e.currentTarget.classList.remove('drag-over');

    this.moveModel(fromIndex, toIndex);
  },

  moveModel(fromIndex, toIndex, direction) {
    const chain = this.chains[this.currentScenario];
    if (!chain || !Number.isInteger(fromIndex) || !Number.isInteger(toIndex)
      || fromIndex < 0 || toIndex < 0 || fromIndex >= chain.length || toIndex >= chain.length || fromIndex === toIndex) return;
    const [entry] = chain.splice(fromIndex, 1);
    chain.splice(toIndex, 0, entry);
    this.renderChain();
    this.persist();
    if (direction) {
      const row = document.querySelector(`.fallback-item[data-index="${toIndex}"]`);
      const moved = row?.querySelector(`[data-direction="${direction}"]`);
      (moved && !moved.disabled ? moved : row?.querySelector('.chain-move:not(:disabled), .chain-remove'))?.focus();
    }
  },

  onDragEnd(e) {
    e.target.classList.remove('dragging');
    document.querySelectorAll('.fallback-item').forEach(item => {
      item.classList.remove('drag-over');
    });
  },

  onScenarioChange() {
    const select = document.getElementById('fallback-scenario');
    this.currentScenario = select.value;
    this.renderChain();
    this.populateAddSelect();
  },

  removeModel(index) {
    const chain = this.chains[this.currentScenario];
    if (chain) {
      chain.splice(index, 1);
      this.renderChain();
      this.persist();
      const next = document.querySelector(`.fallback-item[data-index="${Math.min(index, chain.length - 1)}"] .chain-remove`);
      const trigger = document.getElementById('fallback-add-trigger');
      (next || trigger)?.focus();
    }
  },

  setStatus(message, type = '') {
    const status = document.getElementById('fallback-status');
    if (!status) return;
    status.textContent = message;
    status.className = 'page-meta ' + (type === 'error' ? 'is-error' : '');
  },

  // Every mutation on this page writes through to the config. There is no Save
  // button: a page whose values are live and whose preview is the chain itself
  // has nothing left for a commit step to add, and a pending-changes state is
  // one more thing that can disagree with what the proxy is actually doing.
  //
  // Writes are serialised. Two quick edits would otherwise race, and the loser
  // would return 204 to a request whose payload the winner had already
  // superseded - so the page would show the union while the config held only
  // one of the two edits.
  //
  // The cross-platform switch is sent only when it is the thing that changed,
  // or when the config could not be read and the switch is therefore the only
  // statement of intent available. A chain edit alone stays scoped to
  // `fallbacks`, so it can never silently flip a routing policy.
  persist({ crossPlatform = false } = {}) {
    const chains = JSON.parse(JSON.stringify(this.chains));
    const crossBox = document.getElementById('fallback-cross-platform');
    const cross = !!(crossBox && crossBox.checked);
    const body = { fallbacks: chains };
    if (crossPlatform || (currentProxyConfig && cross !== (currentProxyConfig.enable_cross_platform_fallback === true))) {
      body.enable_cross_platform_fallback = cross;
    }
    // A queue of one: whatever is pending is always replaced by the newest
    // complete state, so the last write always describes the page.
    this.pending = body;
    if (this.persisting) return this.persisting;
    this.persisting = (async () => {
      try {
        while (this.pending) {
          const next = this.pending;
          this.pending = null;
          await settingsRequest('/api/proxy/config', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(next)
          }, true);
          if (currentProxyConfig) {
            currentProxyConfig.fallbacks = next.fallbacks;
            if ('enable_cross_platform_fallback' in next) {
              currentProxyConfig.enable_cross_platform_fallback = next.enable_cross_platform_fallback;
            }
          }
          this.setStatus(t('fallback.saved'), 'success');
        }
      } catch (e) {
        // The page keeps the change it drew. Saying so is the only honest
        // option: silently reverting would look like the click did nothing,
        // and the config really does differ from what is on screen. Dropping
        // the queued state is safe: the next edit rebuilds the full chain from
        // this.chains, so nothing is lost by starting the queue clean.
        this.pending = null;
        this.setStatus(e.settingsError ? e.message : t('save.rejected'), 'error');
      } finally {
        this.persisting = null;
      }
    })();
    return this.persisting;
  },

  onCrossPlatformChange() {
    this.persist({crossPlatform: true});
  }
};

document.addEventListener('DOMContentLoaded', () => {
  FallbackModule.init();
  // A popover that stays open when the operator clicks elsewhere reads as
  // stuck. Closing on an outside pointer press is the whole dismissal rule.
  document.addEventListener('pointerdown', event => {
    const pop = document.getElementById('fallback-add-popover');
    if (!pop || pop.hidden) return;
    if (pop.contains(event.target)) return;
    const trigger = document.getElementById('fallback-add-trigger');
    if (trigger && trigger.contains(event.target)) return;
    FallbackModule.togglePicker(false);
  });
});

/* ── Boot ──────────────────────────────────────────────────────── */
// Activate the tab from the URL hash (deep-link / refresh resume). Defaults
// to overview when no hash is present. Deferred to a microtask so any
// const modules (e.g. AnalyticsModule) defined later in this script have
// been initialized — otherwise accessing them here hits a TDZ error.
// The first proxy-config read belongs to the boot microtask below, after the
// view state is applied.
queueMicrotask(async () => {
  // The defaults are read before the URL is applied, so a link cannot become
  // the baseline its own parameters are measured against.
  captureViewDefaults();
  // Every platform select defaults to the active site (defaultControlValue),
  // and lastActiveSite is only known after the first /api/sites answer. Seed it
  // before the view state is applied, or the first tab load renders the
  // fallback platform and is corrected afterwards - a visible flash on every
  // reload. Only the answer is recorded; applyViewState sets the selects once,
  // so no intermediate change event fires loads for a platform it is about to
  // replace.
  await seedActiveSite();
  // The tab comes from the hash (navigation); the filters come from localStorage
  // (the reader's own choices). A legacy link may still carry query parameters,
  // so those are honoured once - that keeps an old bookmark working without
  // making the URL the source of truth again.
  const {name, params} = parseViewHash(location.hash);
  applyViewState(params.toString() ? params : readSavedView());
  // Started before activateTab so the fallback editor (which waits on this
  // read) shares the one /api/proxy/config request instead of issuing its own.
  loadProxyConfig();
  // activateTab loads the visible tab's own data with the final view state
  // for the first time. Nothing was requested before this point, so there is
  // nothing for it to abort.
  activateTab(name);
  // The view state now owns the selects; the active-site note and the poll's
  // re-sync can run without racing the boot defaults. The seed already made
  // this call's select write a no-op in the common case.
  bootComplete = true;
  applySelectableSites();
  applyActiveSite();
  // Both boot reads above used the seed; from here on they fetch again.
  seedSiteAnswer = null;
  // Global reads that are not the visible tab's data: runtime switches and
  // catalog age. The history tab is already loading through activateTab; its
  // channel filter is synced by refreshHistory itself.
  refreshConfig();
  refreshCatalogAge();
  // The status badge sits at "Checking…" until the first /api/metrics answer.
  // The 3s interval was the only caller, so every cold load showed a stalled
  // header for a full tick even though the proxy was already answering. Read
  // it once here as part of boot, alongside the other global reads.
  refreshCore();
  if (activeSitePending) {
    // One quick retry covers a slow first request; the 30s poll is the fallback.
    setTimeout(() => { if (activeSitePending) applyActiveSite(); }, 2000);
  }
});

// History pagination controls.
const btnHistPrev = document.getElementById('btn-history-prev');
const btnHistNext = document.getElementById('btn-history-next');
if (btnHistPrev) btnHistPrev.addEventListener('click', () => historyGoToPage(historyPage - 1));
if (btnHistNext) btnHistNext.addEventListener('click', () => historyGoToPage(historyPage + 1));

/* ── Quick model test ────────────────────────────────────────── */
// The platform's display name, falling back to the raw id for a platform the
// dashboard carries no label for.
function platformLabel(provider) {
  return providerInfo(provider)?.name || provider || '';
}

// fmtCompactTokens renders a context window the way people say it: 1M, 256K.
function fmtCompactTokens(n) {
  if (!Number.isFinite(n) || n <= 0) return '';
  if (n >= 1e6) return (n / 1e6).toFixed(n % 1e6 === 0 ? 0 : 1) + 'M';
  if (n >= 1e3) return Math.round(n / 1e3) + 'K';
  return String(n);
}

const TestModule = {
  testModal: null,
  testPrompt: null,
  testResponse: null,
  testModelSelect: null,
  testProviderSelect: null,
  testLatency: null,
  testTokens: null,
  testSendBtn: null,
  testCopyBtn: null,
  testModalClose: null,
  testHistoryHint: null,
  // Every model the proxy can actually send to, as /api/catalog/models reports
  // it. Held here so switching platform re-filters locally instead of
  // refetching a listing that has not changed.
  catalogModels: [],

  STORAGE_KEY: 'routatic-test-prompt-history',
  MAX_HISTORY: 5,

  init() {
    this.testModal = document.getElementById('test-modal');
    this.testPrompt = document.getElementById('test-prompt');
    this.testResponse = document.getElementById('test-response');
    this.testModelSelect = document.getElementById('test-model');
    this.testProviderSelect = document.getElementById('test-provider');
    this.testLatency = document.getElementById('test-latency');
    this.testTokens = document.getElementById('test-tokens');
    this.testSendBtn = document.getElementById('btn-test-send');
    this.testCopyBtn = document.getElementById('btn-test-copy');
    this.testModalClose = document.getElementById('test-modal-close');
    this.testHistoryHint = document.getElementById('test-history-hint');

    document.getElementById('btn-test-model')?.addEventListener('click', () => this.open());
    this.testModalClose?.addEventListener('click', () => this.close());
    this.testModal?.addEventListener('click', (e) => {
      if (e.target === this.testModal) this.close();
    });
    this.testSendBtn?.addEventListener('click', () => this.sendTest());
    this.testCopyBtn?.addEventListener('click', () => this.copyResponse());
    // The platform narrows the model list; both are plain selects so a change
    // is all the wiring needed.
    this.testProviderSelect?.addEventListener('change', () => this.renderModels());
    this.testPrompt?.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
        e.preventDefault();
        this.sendTest();
      }
    });
    this.loadHistory();
  },

  open() {
    this.populateModels();
    this.previousFocus = document.activeElement;
    trapModalFocus(this.testModal);
    this.testModal?.classList.add('visible');
    if (this.testPrompt) {
      this.testPrompt.value = '';
      this.testPrompt.focus();
    }
    this.resetResponse();
  },

  close() {
    this.testModal?.classList.remove('visible');
    if (this.previousFocus && typeof this.previousFocus.focus === 'function') {
      this.previousFocus.focus();
    }
    this.previousFocus = null;
  },

  async populateModels() {
    if (!this.testModelSelect) return;

    // The candidate list is what the proxy can actually send to, not the config
    // file's routing aliases. Those aliases name scenarios or a client-side
    // model string, and on an instance whose routing points every scenario at
    // one platform the old list offered nothing but that platform's models -
    // with no way to test anything else. /api/catalog/models answers from the
    // same listing /v1/models publishes, which already applies the active-site
    // scope and the platforms' own rosters.
    try {
      const r = await fetch('/api/catalog/models');
      if (!r.ok) throw new Error('HTTP ' + r.status);
      const data = await r.json();
      this.catalogModels = Array.isArray(data.models) ? data.models : [];
      this.catalogError = null;
    } catch (err) {
      // A failed lookup is not an empty list. Reporting it as "no models"
      // would read as "this instance serves nothing", which is a different
      // and alarming claim.
      this.catalogModels = [];
      this.catalogError = err;
    }
    this.renderPlatforms();
    this.renderModels();
  },

  // The platform list is derived from the models actually present, so it never
  // offers a platform with nothing to test.
  renderPlatforms() {
    const select = this.testProviderSelect;
    if (!select) return;
    const providers = [...new Set(this.catalogModels.map(m => m.provider).filter(Boolean))]
      .sort(compareProviderDisplay);
    const previous = select.value;
    const option = (label, value) => {
      const item = document.createElement('option');
      item.value = value;
      item.textContent = label;
      return item;
    };
    select.replaceChildren(option(t('filter.allProviders'), ''), ...providers.map(p => option(platformLabel(p), p)));    select.value = providers.includes(previous) ? previous : '';
    window.CustomSelect?.sync(select);
  },

  renderModels() {
    const select = this.testModelSelect;
    if (!select) return;
    const provider = this.testProviderSelect?.value || '';
    const previous = select.value;
    const models = this.catalogModels
      .filter(m => !provider || m.provider === provider)
      .sort((a, b) => compareProviderDisplay(a.provider, b.provider) || a.id.localeCompare(b.id));

    const option = (label, value) => {
      const item = document.createElement('option');
      item.value = value;
      item.textContent = label;
      return item;
    };
    if (!models.length) {
      select.replaceChildren(option(this.catalogError ? t('test.modelsUnavailable') : t('test.noModels'), ''));
      window.CustomSelect?.sync(select);
      return;
    }
    // The id is what gets sent, so it leads; the platform and the two facts an
    // operator checks before spending a request follow it.
    select.replaceChildren(option(t('test.selectModel'), ''), ...models.map(m => {
      const facts = [platformLabel(m.provider)];
      if (m.context_window) facts.push(`${Math.round(m.context_window / 1000)}K ${t('catalog.ctx')}`);
      if (m.input_per_m || m.output_per_m) facts.push(`$${m.input_per_m}/$${m.output_per_m}`);
      // An alias resolves to a model, so name the target instead of leaving the
      // row looking like a model whose details failed to load.
      if (m.routes_to) facts.push(`→ ${m.routes_to}`);
      return option(`${m.id} · ${facts.join(' · ')}`, m.id);
    }));
    select.value = models.some(m => m.id === previous) ? previous : '';
    window.CustomSelect?.sync(select);
  },

  resetResponse() {
    if (this.testResponse) this.testResponse.innerHTML = '';
    if (this.testLatency) this.testLatency.textContent = '—';
    if (this.testTokens) this.testTokens.textContent = '—';
  },

  async sendTest() {
    if (!this.testPrompt || !this.testModelSelect || !this.testResponse) return;

    const model = this.testModelSelect.value;
    const prompt = this.testPrompt.value.trim();
    if (!model) {
      this.resetResponse();
      if (this.testResponse) this.testResponse.innerHTML = `<div class="error">${t('test.noModel')}</div>`;
      return;
    }
    if (!prompt) {
      this.resetResponse();
      if (this.testResponse) this.testResponse.innerHTML = `<div class="error">${t('test.noPrompt')}</div>`;
      return;
    }

    this.saveToHistory(prompt);
    this.testSendBtn.disabled = true;
    this.testSendBtn.textContent = t('test.sending');
    this.resetResponse();

    const start = performance.now();
    // The proxy's own test budget is five minutes; matching it here means a
    // dead connection cannot leave the Send button disabled for the session.
    const controller = new AbortController();
    const deadline = setTimeout(() => controller.abort(), 300000);
    try {
      const r = await fetch('/api/test/send', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        signal: controller.signal,
        body: JSON.stringify({
          model: model,
          max_tokens: 1024,
          messages: [{ role: 'user', content: prompt }]
        })
      });

      const latency = Math.round(performance.now() - start);
      if (this.testLatency) this.testLatency.textContent = fmtDuration(latency);

      if (!r.ok) {
        this.testResponse.innerHTML = '';
        const pre = document.createElement('pre');
        pre.textContent = t('test.error') + r.status + ': ' + (await r.text());
        this.testResponse.appendChild(pre);
        return;
      }
      const text = await r.text();
      let content = text;
      try {
        const j = JSON.parse(text);
        if (j.content && Array.isArray(j.content)) {
          content = j.content.map(c => c.text || '').join('\n');
        } else if (j.error) {
          content = 'Error: ' + (j.error.message || JSON.stringify(j.error));
        }
      } catch (_) {}

      const pre = document.createElement('pre');
      pre.textContent = content;
      this.testResponse.innerHTML = '';
      this.testResponse.appendChild(pre);

      const usage = this.extractUsage(text);
      if (usage && this.testTokens) {
        this.testTokens.textContent = `${fmt(usage.input || 0)} in / ${fmt(usage.output || 0)} out`;
      }
    } catch (e) {
      const pre = document.createElement('pre');
      pre.textContent = t('test.error') + (e.name === 'AbortError' ? t('test.timeout') : e.message);
      this.testResponse.innerHTML = '';
      this.testResponse.appendChild(pre);
    } finally {
      clearTimeout(deadline);
      this.testSendBtn.disabled = false;
      this.testSendBtn.textContent = t('test.send');
    }
  },

  extractUsage(text) {
    try {
      const j = JSON.parse(text);
      if (j.usage) return { input: j.usage.input_tokens, output: j.usage.output_tokens };
    } catch (_) {}
    const m = text.match(/"input_tokens":\s*(\d+).*?"output_tokens":\s*(\d+)/s);
    if (m) return { input: parseInt(m[1]), output: parseInt(m[2]) };
    return null;
  },

  loadHistory() {
    try {
      const history = JSON.parse(localStorage.getItem(this.STORAGE_KEY) || '[]');
      if (history.length > 0 && this.testHistoryHint) {
        this.testHistoryHint.innerHTML = history.slice(0, this.MAX_HISTORY)
          .map(p => `<span title="${escapeHtml(p)}">${escapeHtml(p.substring(0, 20))}${p.length > 20 ? '...' : ''}</span>`)
          .join('');
        this.testHistoryHint.querySelectorAll('span').forEach((el, i) => {
          el.addEventListener('click', () => {
            const history = JSON.parse(readStorage(this.STORAGE_KEY) || '[]');
            if (history[i]) {
              this.testPrompt.value = history[i];
              this.testPrompt.focus();
            }
          });
        });
      }
    } catch (e) {}
  },

  saveToHistory(prompt) {
    try {
      let history = JSON.parse(localStorage.getItem(this.STORAGE_KEY) || '[]');
      history = [prompt, ...history.filter(p => p !== prompt)].slice(0, this.MAX_HISTORY);
      localStorage.setItem(this.STORAGE_KEY, JSON.stringify(history));
      this.loadHistory();
    } catch (e) {}
  },

  async copyResponse() {
    const pre = this.testResponse.querySelector('pre');
    if (!pre || !pre.textContent) return;

    try {
      await navigator.clipboard.writeText(pre.textContent);
      const originalText = this.testCopyBtn.innerHTML;
      this.testCopyBtn.innerHTML = `<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align: middle; margin-right: 4px;"><polyline points="20 6 9 17 4 12"></polyline></svg>${t('test.copied')}`;
      this.testCopyBtn.classList.add('copied');
      setTimeout(() => {
        this.testCopyBtn.innerHTML = originalText;
        this.testCopyBtn.classList.remove('copied');
      }, 2000);
    } catch (e) {}
  }
};

document.addEventListener('DOMContentLoaded', () => {
  TestModule.init();
  CatalogModule.init();
  FingerprintModule.init();
});


/* ── Model fingerprint tab ────────────────────────────────────────── */
// Detection asks a model for a few hundred first-instinct integers and scores
// the reply against the reference bank. The backend owns the bank files and
// the job; this module only drives the form, polls the job, and renders the
// ranking. A run costs real requests, so the Detect button is disabled while
// a run for the selected model is in flight.
const FingerprintModule = {
  status: null,
  models: [],
  current: null,
  pollTimer: null,
  pollModel: null,
  pollBusy: false,
  initialized: false,

  init() {
    if (this.initialized) return;
    if (!document.getElementById('tab-fingerprint')) return;
    this.initialized = true;
    document.getElementById('btn-fp-refresh')?.addEventListener('click', () => this.refreshBank());
    document.getElementById('btn-fp-detect')?.addEventListener('click', () => this.start());
    document.getElementById('fp-model')?.addEventListener('change', () => {
      this.stopPolling();
      this.current = null;
      this.render();
      this.resumeForSelected();
    });
  },

  // First activation of the fingerprint tab: the models and status are only
  // read here, so an overview visit no longer pays for two never-seen requests.
  // Later visits only refresh the status; the picker keeps its loaded models.
  // The model fill must also survive a failed status read - both are fired
  // without waiting on each other for that reason.
  async ensureLoaded() {
    if (this.models.length) return this.loadStatus();
    this.loadModels();
    return this.loadStatus();
  },

  async loadStatus() {
    try {
      const st = await fetchJSON('/api/fingerprint/status');
      this.status = st;
      this.renderBank();
      if (st.recent) {
        const rec = st.recent.find(r => r.model === this.selectedModel());
        if (rec && !this.current) { this.current = rec; this.render(); }
      }
      // Coming back to the tab after a switch or a hidden period: a job that
      // is still running needs its 1.5s poll resumed (stopPolling cancelled it
      // when the tab went away).
      if (this.current && this.current.status === 'running' && !this.pollTimer) {
        this.startPolling(this.current.model || this.selectedModel());
      }
    } catch (e) {
      this.status = { error: String(e && e.message || e) };
      this.renderBank();
    }
  },

  async loadModels() {
    const select = document.getElementById('fp-model');
    if (!select) return;
    try {
      // The default listing is the proxy's own /v1/models answer: the exact
      // wire ids a client may request (e.g. "global:deepseek-v4.1-flash"), not
      // the catalog display names or platform-prefixed keys the scope=all
      // listing returns.
      const listing = await fetchJSON('/api/catalog/models');
      const rows = (listing.models || listing.data || []).map(m => typeof m === 'string' ? {id: m} : m);
      const ids = [...new Set(rows.map(m => m.id).filter(Boolean))].sort();
      this.models = ids;
      const prev = select.value;
      select.innerHTML = '';
      if (!ids.length) {
        const o = document.createElement('option');
        o.value = ''; o.textContent = t('fp.model.none'); select.appendChild(o);
      }
      for (const id of ids) {
        const o = document.createElement('option');
        o.value = id; o.textContent = id; select.appendChild(o);
      }
      if (prev && ids.includes(prev)) select.value = prev;
      this.resumeForSelected();
    } catch (e) {
      this.models = [];
    }
  },

  selectedModel() {
    return document.getElementById('fp-model')?.value || '';
  },

  selectedRounds() {
    return Number(document.getElementById('fp-rounds')?.value || 3);
  },

  async resumeForSelected() {
    const model = this.selectedModel();
    if (!model) return;
    try {
      const rec = await fetchJSON('/api/fingerprint/result?model=' + encodeURIComponent(model));
      if (this.selectedModel() !== model) return;
      this.current = rec;
      this.render();
      if (rec && rec.status === 'running') this.startPolling(model);
    } catch (_) { /* no result for this model yet */ }
  },

  async refreshBank() {
    const btn = document.getElementById('btn-fp-refresh');
    const hint = document.getElementById('fp-bank-sub');
    if (btn) btn.disabled = true;
    if (hint) hint.textContent = t('fp.bank.rolling');
    try {
      const st = await fetch('/api/fingerprint/refresh', { method: 'POST' });
      const body = await st.json().catch(() => ({}));
      if (!st.ok) {
        this.status = Object.assign({}, body.state || this.status || {}, { last_error: body.error || ('HTTP ' + st.status) });
      } else {
        this.status = body;
      }
    } catch (e) {
      this.status = Object.assign({}, this.status || {}, { last_error: String(e && e.message || e) });
    }
    if (btn) btn.disabled = false;
    this.renderBank();
  },

  async start() {
    const model = this.selectedModel();
    if (!model) return;
    const rounds = this.selectedRounds();
    const btn = document.getElementById('btn-fp-detect');
    const hint = document.getElementById('fp-run-hint');
    if (btn) btn.disabled = true;
    if (hint) hint.textContent = t('fp.runStarted');
    try {
      const rec = await fetchJSON('/api/fingerprint/detect', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({ model, rounds }),
      });
      this.current = rec;
      this.render();
      if (rec && rec.status === 'running') this.startPolling(model);
    } catch (e) {
      if (hint) hint.textContent = t('fp.detectFailed').replace('{err}', String(e && e.message || e));
      if (btn) btn.disabled = false;
    }
  },

  startPolling(model) {
    this.stopPolling();
    this.pollModel = model;
    this.pollTimer = setInterval(async () => {
      // A slow response must not overlap the next tick or keep polling after
      // the tab is gone: each read has its own deadline and stops the poll on
      // timeout, while a still-running job is resumed by the next status read.
      if (this.pollBusy) return;
      this.pollBusy = true;
      const controller = new AbortController();
      const deadline = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
      try {
        const rec = await fetchJSON('/api/fingerprint/result?model=' + encodeURIComponent(model), {signal: controller.signal});
        if (this.selectedModel() !== model) { this.stopPolling(); return; }
        this.current = rec;
        this.render();
        if (!rec || rec.status !== 'running') { this.stopPolling(); this.render(); }
      } catch (_) {
        this.stopPolling();
      } finally {
        clearTimeout(deadline);
        this.pollBusy = false;
      }
    }, 1500);
  },

  stopPolling() {
    if (this.pollTimer) { clearInterval(this.pollTimer); this.pollTimer = null; }
    this.pollModel = null;
  },

  renderBank() {
    const st = this.status || {};
    const dot = document.getElementById('fp-bank-dot');
    const sub = document.getElementById('fp-bank-sub');
    const meta = document.getElementById('fp-bank-meta');
    const err = document.getElementById('fp-bank-error');
    if (!dot || !sub) return;
    dot.className = 'fp-bank-dot ' + (st.installed ? 'ok' : 'missing');
    const parts = [];
    if (st.installed) {
      parts.push(t('fp.bank.version').replace('{version}', st.version || '?').replace('{models}', st.models ?? '?'));
      if (st.built_at) parts.push(t('fp.bank.built').replace('{date}', this.fmtDate(st.built_at)));
      if (st.downloaded_at) parts.push(t('fp.bank.checked').replace('{date}', this.fmtDate(st.downloaded_at)));
    } else {
      parts.push(t('fp.bank.missing'));
    }
    sub.textContent = parts.join(' · ');
    if (meta) meta.textContent = st.model_count ? '' : '';
    if (err) {
      if (st.last_error) { err.hidden = false; err.textContent = t('fp.bank.error').replace('{err}', st.last_error); }
      else { err.hidden = true; err.textContent = ''; }
    }
  },

  fmtDate(value) {
    if (!value) return '';
    const d = new Date(value);
    if (Number.isNaN(d.getTime())) return String(value);
    try { return d.toLocaleString(localeTag(), { dateStyle: 'medium', timeStyle: 'short' }); }
    catch (_) { return d.toISOString(); }
  },

  fmtPct(p) {
    if (p == null || Number.isNaN(p)) return '—';
    return (p * 100).toFixed(1) + '%';
  },

  render() {
    const rec = this.current;
    const empty = document.getElementById('fp-empty');
    const result = document.getElementById('fp-result');
    const btn = document.getElementById('btn-fp-detect');
    const hint = document.getElementById('fp-run-hint');
    if (!empty || !result) return;
    if (!rec || (!rec.report && rec.status !== 'running' && rec.status !== 'error')) {
      empty.hidden = false; result.hidden = true;
      if (btn) btn.disabled = false;
      return;
    }
    empty.hidden = true; result.hidden = false;
    const report = rec.report || {};
    const rounds = report.rounds || [];
    const totalRounds = report.requested_rounds || rounds.length;
    const running = rec.status === 'running';
    if (btn) btn.disabled = running;
    if (hint) {
      // aria-live: the 1.5s poll re-renders the same sentence; write on change.
      const text = running
        ? t('fp.detecting').replace('{done}', String(rounds.length)).replace('{total}', String(totalRounds || '?'))
        : '';
      if (hint.textContent !== text) hint.textContent = text;
    }
    if (rec.status === 'error' && rec.error) {
      hint.textContent = t('fp.detectFailed').replace('{err}', rec.error);
    }

    // Headline from the latest scored round (or the report summary when done).
    const scored = rounds.filter(rd => rd.analysis && rd.analysis.results && rd.analysis.results.length);
    const last = scored.length ? scored[scored.length - 1].analysis : null;
    const summary = report.top_model ? report : null;
    const headline = summary
      ? { model: summary.top_model, confidence: summary.top_confidence, consistent: summary.top_consistent, analysis: last, scored: scored.length, total: rounds.length }
      : (last ? { model: last.prediction, confidence: last.probability, consistent: scored.length === rounds.length, analysis: last, scored: scored.length, total: rounds.length } : null);

    const cand = document.getElementById('fp-candidate');
    const candSub = document.getElementById('fp-candidate-sub');
    const confVal = document.getElementById('fp-confidence');
    const confBar = document.getElementById('fp-confidence-bar');
    const confNote = document.getElementById('fp-confidence-note');
    if (!headline) {
      cand.textContent = running ? '…' : '—';
      candSub.innerHTML = '';
      confVal.textContent = '—';
      if (confBar) confBar.style.width = '0%';
      if (confNote) confNote.textContent = '';
    } else {
      cand.textContent = headline.model;
      const fam = headline.analysis?.family_prediction_name || '';
      candSub.innerHTML = [
        fam ? `<span>${escapeHtml(t('fp.chip.family').replace('{family}', fam))}</span>` : '',
        `<span>${escapeHtml(t('fp.chip.rounds').replace('{done}', String(headline.scored)).replace('{total}', String(headline.total)))}</span>`,
      ].join('');
      const conf = headline.confidence;
      confVal.textContent = this.fmtPct(conf);
      if (confBar) confBar.style.width = Math.max(0, Math.min(100, (Number(conf) || 0) * 100)) + '%';
      if (confNote) confNote.textContent = conf == null ? t('fp.conf.none') : t('fp.conf.closed');
    }

    // Chips
    const chips = document.getElementById('fp-meta-chips');
    if (chips) {
      const chip = [];
      if (headline) {
        if (scored.length > 1) {
          chip.push(headline.consistent
            ? `<span class="fp-chip good">${escapeHtml(t('fp.chip.consistent'))}</span>`
            : `<span class="fp-chip warn">${escapeHtml(t('fp.chip.inconsistent'))}</span>`);
        }
        const status = last?.probability_status;
        if (status === 'reference_calibrated') chip.push(`<span class="fp-chip good">${escapeHtml(t('fp.chip.calibrated'))}</span>`);
        else if (status) chip.push(`<span class="fp-chip warn">${escapeHtml(t('fp.chip.uncalibrated'))}</span>`);
        if (last) chip.push(`<span class="fp-chip">${escapeHtml(t('fp.chip.used').replace('{used}', String(last.used_outputs ?? 0)))}</span>`);
      }
      let prompts = 0;
      for (const rd of rounds) prompts += (rd.samples || []).length;
      chip.push(`<span class="fp-chip">${escapeHtml(t('fp.chip.requests').replace('{n}', String(prompts)))}</span>`);
      chip.push(`<span class="fp-chip">${escapeHtml(t('fp.chip.rounds').replace('{done}', String(rounds.length)).replace('{total}', String(totalRounds || '?')))}</span>`);
      chips.innerHTML = chip.join('');
    }

    // Candidates from last scored round
    const list = document.getElementById('fp-candidates');
    if (list) {
      if (!last || !last.results) {
        list.innerHTML = `<li class="fp-round-err">${escapeHtml(running ? '' : (rec.error || last?.evidence?.reason || ''))}</li>`;
      } else {
        const maxScore = Math.max(...last.results.map(r => r.score), 1e-9);
        list.innerHTML = last.results.slice(0, 8).map((c, i) => {
          const prob = c.probability == null ? null : c.probability;
          const width = prob == null ? Math.max(4, Math.min(100, (c.score - Math.min(...last.results.map(r => r.score))) / Math.max(1e-9, maxScore - Math.min(...last.results.map(r => r.score))) * 100)) : Math.min(100, prob * 100);
          return `<li class="fp-candidate-row">
            <span class="fp-rank">${i + 1}</span>
            <span class="fp-model-name" title="${escapeHtml(c.model)}">${escapeHtml(c.display_name || c.model)}${c.family_name ? `<span class="fp-model-family">${escapeHtml(c.family_name)}</span>` : ''}</span>
            <span class="fp-prob-track" aria-hidden="true"><span style="width:${width.toFixed(1)}%"></span></span>
            <span class="fp-prob-value ${prob == null ? 'muted' : ''}">${prob == null ? c.score.toFixed(2) : this.fmtPct(prob)}</span>
          </li>`;
        }).join('');
      }
    }

    // Rounds list
    const roundsList = document.getElementById('fp-rounds-list');
    if (roundsList) {
      const openKey = roundsList.querySelector('.fp-round.open')?.dataset.round || '';
      roundsList.innerHTML = rounds.map(rd => {
        const an = rd.analysis;
        const samples = rd.samples || [];
        const okCount = samples.filter(s => s.state === 'complete' || s.state === 'truncated').length;
        const pred = an ? `${an.prediction || '—'}` : (rd.error || '');
        const conf = an && an.probability != null ? this.fmtPct(an.probability) : (an ? t('fp.round.' + (an.decision || 'partial')).replace('{n}', String(an.used_outputs ?? 0)).replace('{total}', String(samples.length)) : '');
        const dur = rd.finishedAt && rd.startedAt ? Math.max(0, Math.round((rd.finishedAt - rd.startedAt) / 1000)) : null;
        const samplesHtml = samples.map(s => {
          if (s.state === 'complete' || s.state === 'truncated') {
            return `<span class="fp-sample ok">${escapeHtml(t('fp.sample.' + s.state).replace('{n}', String(s.count ?? 0)))}</span>`;
          }
          return `<span class="fp-sample bad" title="${escapeHtml(s.error || '')}">${escapeHtml(t('fp.sample.error').replace('{err}', s.error || 'error'))}</span>`;
        }).join('');
        const top = an && an.results ? an.results.slice(0, 4).map(c => `<span>${escapeHtml(c.display_name || c.model)} <strong>${c.probability == null ? c.score.toFixed(2) : this.fmtPct(c.probability)}</strong></span>`).join('') : '';
        return `<div class="fp-round${openKey === String(rd.index) ? ' open' : ''}" data-round="${rd.index}">
          <button type="button" class="fp-round-head" aria-expanded="${openKey === String(rd.index)}">
            <span class="fp-round-index">${escapeHtml(t('fp.round').replace('{n}', String(rd.index)))}</span>
            <span class="fp-round-pred">${pred ? escapeHtml(t('fp.prediction')) + ': ' + escapeHtml(pred) : escapeHtml(rd.error || '…')}</span>
            <span class="fp-round-conf">${escapeHtml(conf)}${dur != null ? ' · ' + escapeHtml(t('fp.round.duration').replace('{s}', String(dur))) : ''}</span>
            <svg class="fp-round-chevron" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M9 6l6 6-6 6"/></svg>
          </button>
          <div class="fp-round-body">
            <div class="fp-sample-row">${samplesHtml || escapeHtml(t('fp.round.noSamples'))}</div>
            ${rd.error ? `<div class="fp-round-err">${escapeHtml(rd.error)}</div>` : ''}
            ${top ? `<div class="fp-round-top">${top}</div>` : ''}
          </div>
        </div>`;
      }).join('');
      roundsList.querySelectorAll('.fp-round-head').forEach(head => {
        head.addEventListener('click', () => {
          const row = head.closest('.fp-round');
          const open = row.classList.toggle('open');
          head.setAttribute('aria-expanded', open ? 'true' : 'false');
        });
      });
    }
  },
};

/* ── Analytics Tab (minimal, vanilla JS + SVG/CSS) ─────────────── */
const PRICE_CACHE_TTL_MS = 60000;
const AnalyticsModule = {
  loadSeq: 0,
  loading: false,
  request: null,
  priceRequest: null,
  priceCache: null,
  ready: false,
  query: '',
  breakdownMetric: 'tokens',
  granularity: 'day',
  // Set by fillTrend when the hourly series ends at the hour in progress.
  // Cleared by a day-granularity fill so the period caption cannot carry a
  // stale partial-hour note into another view.
  partialHour: '',
  currentView: null,
  currentTrend: [],
  seriesVisibility: {},
  // The last points and drawing width each chart was rendered with, keyed by
  // container id, so a resize can redraw only the charts whose width moved.
  chartData: {},

  init() {
    const refreshBtn = document.getElementById('btn-refresh-analytics');
    if (refreshBtn) refreshBtn.addEventListener('click', () => {
      this.priceCache = null;
      return this.load(true);
    });
    document.getElementById('analytics-provider')?.addEventListener('change', () => this.load(true));
    for (const id of ['analytics-start', 'analytics-end']) {
      document.getElementById(id)?.addEventListener('change', () => {
        this.syncDateRange();
        this.load(true);
      });
    }
    document.getElementById('overview-provider')?.addEventListener('change', refreshOverviewUsage);
    document.getElementById('btn-refresh-overview')?.addEventListener('click', refreshOverviewUsage);
    document.getElementById('btn-recent-all')?.addEventListener('click', () => activateTab('history'));
    const openRecent = event => {
      const row = event.target.closest?.('.recent-row');
      if (row) openRecentRequest(row.dataset.id);
    };
    document.getElementById('recent-requests-list')?.addEventListener('click', openRecent);
    document.getElementById('recent-requests-list')?.addEventListener('keydown', event => {
      if (event.key === 'Enter' || event.key === ' ') {
        event.preventDefault();
        openRecent(event);
      }
    });
    for (const id of ['overview-provider-distribution', 'overview-model-distribution', 'provider-distribution']) {
      document.getElementById(id)?.addEventListener('click', event => {
        const row = event.target.closest?.('.analytics-distribution-row');
        if (row) viewDistributionHistory(row.dataset.provider || '', row.dataset.model || '');
      });
    }
    for (const id of ['analytics-model-tbody', 'quota-local-model-tbody', 'perf-tbody']) {
      const drill = event => {
        const row = event.target.closest?.('.drill-row');
        if (row) viewDistributionHistory(row.dataset.provider || '', row.dataset.model || '');
      };
      document.getElementById(id)?.addEventListener('click', drill);
      document.getElementById(id)?.addEventListener('keydown', event => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault();
          drill(event);
        }
      });
    }
    document.getElementById('platform-health-rows')?.addEventListener('click', event => {
      const link = event.target.closest?.('.platform-health-link');
      if (link) viewProviderHistory(link.dataset.provider || '');
    });
    document.querySelectorAll('#analytics-breakdown-metric button').forEach(button => {
      button.addEventListener('click', () => {
        this.breakdownMetric = button.dataset.metric;
        setSegmentedSelection(button);
        if (this.currentView) this.renderDistributions(this.currentView);
      });
    });
    document.querySelectorAll('#analytics-granularity button').forEach(button => {
      button.addEventListener('click', () => {
        this.granularity = button.dataset.granularity;
        setSegmentedSelection(button);
        this.load(true);
      });
    });
    document.querySelectorAll('#overview-range button').forEach(button => {
      button.addEventListener('click', () => {
        overviewDays = Number(button.dataset.days || 7);
        setSegmentedSelection(button);
        syncViewState();
        refreshOverviewUsage();
      });
    });
    document.querySelectorAll('#overview-breakdown-metric button').forEach(button => {
      button.addEventListener('click', () => {
        overviewBreakdownMetric = button.dataset.metric;
        setSegmentedSelection(button);
        if (lastOverviewView) renderOverviewUsage(lastOverviewView.data, lastOverviewView.trend, lastOverviewView.latency);
      });
    });
    this.initDateRange();
    // Charts are drawn against their container's measured width, so a viewport
    // change invalidates them. Debounced because a drag fires continuously and
    // each redraw rebuilds the SVG.
    let resizeTimer = 0;
    window.addEventListener('resize', () => {
      if (resizeTimer) clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => { resizeTimer = 0; this.redrawCharts(); }, 150);
    });
  },

  initDateRange() {
    const end = new Date();
    const start = new Date(end);
    start.setUTCDate(start.getUTCDate() - 6);
    document.getElementById('analytics-start').value = utcDateInputValue(start);
    document.getElementById('analytics-end').value = utcDateInputValue(end);
    this.syncDateRange();
    document.getElementById('analytics-date-trigger')?.addEventListener('click', () => this.toggleDateRange());
    document.getElementById('analytics-date-cancel')?.addEventListener('click', () => this.closeDateRange());
    document.getElementById('analytics-date-apply')?.addEventListener('click', () => this.applyDateRange());
    document.getElementById('analytics-through-today')?.addEventListener('change', () => syncDateRangeEnd('analytics', true));
    document.getElementById('analytics-date-popover')?.addEventListener('keydown', event => {
      if (event.key === 'Escape') {
        event.preventDefault();
        this.closeDateRange();
        document.getElementById('analytics-date-trigger')?.focus();
      }
    });
    document.querySelectorAll('#analytics-date-popover [data-days]').forEach(button => {
      button.addEventListener('click', () => this.presetDateRange(Number(button.dataset.days || 7)));
    });
    document.addEventListener('pointerdown', event => {
      if (!event.target.closest('#analytics-date-range')) this.closeDateRange();
    });
  },

  toggleDateRange() {
    const popover = document.getElementById('analytics-date-popover');
    if (!popover) return;
    if (popover.hidden) {
      this.syncDateRange();
      popover.hidden = false;
      document.getElementById('analytics-date-trigger')?.setAttribute('aria-expanded', 'true');
      document.getElementById('analytics-start-display')?.focus();
    } else {
      this.closeDateRange();
    }
  },

  closeDateRange() {
    const popover = document.getElementById('analytics-date-popover');
    if (popover) popover.hidden = true;
    document.getElementById('analytics-date-trigger')?.setAttribute('aria-expanded', 'false');
  },

  syncDateRange(syncDraft = true) {
    const start = document.getElementById('analytics-start')?.value || '';
    const endValue = document.getElementById('analytics-end')?.value || '';
    const end = resolvedEndDate(endValue, true);
    if (syncDraft) {
      const startDisplay = document.getElementById('analytics-start-display');
      const endDisplay = document.getElementById('analytics-end-display');
      if (startDisplay) startDisplay.value = start;
      if (endDisplay) endDisplay.value = end;
      document.getElementById('analytics-through-today').checked = endValue === 'today';
      document.getElementById('analytics-date-error').hidden = true;
      for (const input of [startDisplay, endDisplay]) {
        input.classList.remove('invalid');
        input.setAttribute('aria-invalid', 'false');
      }
    }
    syncDateRangeEnd('analytics', true);
    const label = document.getElementById('analytics-date-label');
    if (label) label.textContent = start && end
      ? `${start} → ${endValue === 'today' ? `${t('filter.today')} (${end})` : end} (UTC)` : t('filter.dateRange');
  },

  presetDateRange(days) {
    document.getElementById('analytics-through-today').checked = false;
    syncDateRangeEnd('analytics', true);
    const end = new Date();
    const start = new Date(end);
    start.setUTCDate(start.getUTCDate() - Math.max(0, days - 1));
    document.getElementById('analytics-start-display').value = utcDateInputValue(start);
    document.getElementById('analytics-end-display').value = utcDateInputValue(end);
  },

  applyDateRange() {
    const start = document.getElementById('analytics-start-display');
    const end = document.getElementById('analytics-end-display');
    const live = document.getElementById('analytics-through-today').checked;
    const endValue = resolvedEndDate(live ? 'today' : end.value.trim(), true);
    const error = document.getElementById('analytics-date-error');
    try {
      this.queryParams(start.value.trim(), endValue);
    } catch (e) {
      start.classList.toggle('invalid', !validDateInput(start.value.trim(), true));
      end.classList.add('invalid');
      start.setAttribute('aria-invalid', String(!validDateInput(start.value.trim(), true)));
      end.setAttribute('aria-invalid', 'true');
      error.textContent = e.message;
      error.hidden = false;
      return;
    }
    document.getElementById('analytics-start').value = start.value.trim();
    document.getElementById('analytics-end').value = live ? 'today' : endValue;
    this.syncDateRange();
    this.closeDateRange();
    syncViewState();
    this.load(true);
  },

  queryParams(start = document.getElementById('analytics-start')?.value,
    end = resolvedEndDate(document.getElementById('analytics-end')?.value, true)) {
    if (!validDateInput(start, true) || !validDateInput(end, true) || start > end) {
      throw new Error(t('filter.invalidDates'));
    }
    const from = new Date(`${start}T00:00:00Z`);
    const to = new Date(`${end}T00:00:00Z`);
    to.setUTCDate(to.getUTCDate() + 1);
    if (to - from > 92 * 86400000) throw new Error(t('filter.rangeTooLong'));
    const params = new URLSearchParams({
      from: from.toISOString(),
      to: to.toISOString(),
      granularity: this.granularity,
    });
    const provider = document.getElementById('analytics-provider')?.value;
    if (provider) params.set('provider', provider);
    return params;
  },

  cancel() {
    this.loadSeq++;
    this.request?.abort();
    this.request = null;
    this.priceRequest?.abort();
    this.priceRequest = null;
    this.loading = false;
  },

  async loadPrices() {
    if (this.priceRequest) return;
    if (this.priceCache && Date.now() < this.priceCache.expiresAt) {
      this.renderPriceTables(this.priceCache.data);
      return;
    }
    const controller = this.priceRequest = new AbortController();
    const timeout = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
    try {
      const prices = await fetchJSON('/api/prices', {signal: controller.signal});
      if (this.priceRequest === controller) {
        if (!prices?.tables || typeof prices.tables !== 'object' || Array.isArray(prices.tables)) {
          throw new Error(t('data.invalid'));
        }
        this.renderPriceTables(prices);
        this.priceCache = {data: prices, expiresAt: Date.now() + PRICE_CACHE_TTL_MS};
      }
    } catch (e) {
      if (this.priceRequest === controller) {
        this.priceCache = null;
        this.renderPriceTables(null);
        console.error('Analytics prices failed:', e);
      }
    } finally {
      clearTimeout(timeout);
      if (this.priceRequest === controller) this.priceRequest = null;
    }
  },

  async load(force) {
    if (document.hidden || activeTab !== 'analytics') return;
    if (!force && this.loading) return;
    let seq;
    let controller;
    let timeout;
    const genEl = document.getElementById('analytics-generated');
    const errorEl = document.getElementById('analytics-error');

    try {
      // Polling updates the applied range, never an open popover's draft.
      this.syncDateRange(false);
      const params = this.queryParams();
      if (this.request && this.query === params.toString()) {
        this.loadPrices();
        return;
      }
      if (this.query !== params.toString()) this.cancel();
      seq = ++this.loadSeq;
      this.request?.abort();
      controller = this.request = new AbortController();
      timeout = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
      this.loading = true;
      if (errorEl) errorEl.hidden = true;
      if (!this.ready || this.query !== params.toString()) {
        this.query = params.toString();
        this.clearView(true);
      }
      const stats = Promise.all([
        fetchJSON(`/api/analytics/summary?${params}`, {signal: controller.signal}),
        fetchJSON(`/api/analytics/tokens/trend?${params}`, {signal: controller.signal}),
      ]);
      // Prices explain costs but must not hold statistics or their next poll.
      this.loadPrices();
      const [summary, trend] = await stats;
      if (seq !== this.loadSeq) return;
      if (!summary?.summary || !trend || (trend.trend !== null && !Array.isArray(trend.trend))) {
        throw new Error(t('data.invalid'));
      }
      this.currentView = summary;
      this.currentTrend = this.fillTrend(trend.trend || [], params).map(point => ({...point, provider: summary.provider}));
      document.getElementById('analytics-empty').hidden = summary.summary.total_requests !== 0;
      document.getElementById('analytics-insights').hidden = summary.summary.total_requests === 0;
      this.renderKPIs(summary);
      this.renderDistributions(summary);
      this.renderRequestTrend(this.currentTrend, 'analytics-request-trend');
      this.renderTokenLines(this.currentTrend, 'analytics-token-trend');
      this.renderPeriodTable(this.currentTrend);
      this.renderModelTable(summary.models || []);
      this.renderRetainedRange(summary.summary || {}, params);
      this.ready = true;
      if (genEl) {
        const ts = summary.generated_at ? new Date(summary.generated_at) : new Date();
        const text = ts.toLocaleDateString(undefined, {month:'short', day:'numeric'});
        if (genEl.textContent !== text) genEl.textContent = text;
      }
    } catch (e) {
      // Invalid filters also supersede any query that was already running.
      if (seq === undefined) {
        this.cancel();
        seq = this.loadSeq;
      }
      if (seq !== this.loadSeq) return;
      this.priceRequest?.abort();
      this.priceRequest = null;
      console.error('Analytics error:', e);
      this.clearView();
      if (errorEl) {
        errorEl.textContent = t('data.loadFail') + e.message;
        errorEl.hidden = false;
      }
    } finally {
      clearTimeout(timeout);
      controller?.abort();
      if (seq === this.loadSeq) {
        this.loading = false;
        this.request = null;
      }
    }
  },

  clearView(loading = false) {
    this.ready = false;
    this.currentView = null;
    this.currentTrend = [];
    document.getElementById('analytics-empty').hidden = true;
    document.getElementById('analytics-insights').hidden = false;
    ['kpi-requests','kpi-tokens','kpi-cost','kpi-input','kpi-cache-rate','kpi-output','kpi-cache-read','kpi-cache-write'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.textContent = loading ? '…' : '—';
    });
    ['analytics-generated','analytics-period-count','analytics-retained-range','kpi-tokens-note','kpi-cost-note','kpi-cache-rate-note','provider-distribution-count','price-tables-meta'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.textContent = '';
    });
    const message = t(loading ? 'data.loading' : 'detail.unavailable');
    ['provider-distribution', 'analytics-request-trend', 'analytics-token-trend'].forEach(id => {
      delete this.chartData[id];
      document.getElementById(id).innerHTML = `<div class="empty-state">${message}</div>`;
    });
    document.getElementById('analytics-period-tbody').innerHTML = `<tr><td colspan="9" class="empty-state">${message}</td></tr>`;
    document.getElementById('analytics-model-tbody').innerHTML = `<tr><td colspan="6" class="empty-state">${message}</td></tr>`;
    document.getElementById('price-tables').hidden = true;
  },

  renderKPIs(data) {
    const s = data.summary || {};
    const tokenValue = n => n != null ? fmtTok(n) : '—';
    // The Analytics tab polls every 3s while visible and the answer usually
    // did not move; write each figure only when its text changes.
    const set = (id, value) => {
      const el = document.getElementById(id);
      if (el && el.textContent !== value) el.textContent = value;
    };
    set('kpi-requests', fmt(s.total_requests));
    // Total tokens = input (non-cached new) + output + cache (read+creation).
    // This matches the billing structure and avoids underreporting when a large
    // fraction of input is served from cache at lower cost.
    set('kpi-tokens', hasUsageTokens(s) ? fmtTok(totalUsageTokens(s)) : '—');
    set('kpi-tokens-note', t('analytics.knownRecords').replace('{n}', Number(s.known_requests || 0).toLocaleString('en-US')));
    set('kpi-input', tokenValue(s.input_tokens));
    set('kpi-output', tokenValue(s.output_tokens));

    // Cache hit rate is an input-side ratio: the denominator is everything that
    // arrived as prompt (fresh input + cache read + cache creation). Dividing by
    // total tokens instead would fold output in and drift with response length.
    const promptTok = (s.input_tokens||0) + (s.cache_read_tokens||0) + (s.cache_creation_tokens||0);
    set('kpi-cost', fmtAggregateCost(s));
    set('kpi-cost-note', costCoverageNote(s));
    set('kpi-cache-read', tokenValue(s.cache_read_tokens));
    set('kpi-cache-rate', hasUsageTokens(s) && promptTok > 0
      ? `${((s.cache_read_tokens || 0) / promptTok * 100).toFixed(1)}%`
      : '—');
    set('kpi-cache-rate-note', s.cache_read_tokens != null ? `${fmtTok(s.cache_read_tokens)} ${currentLang === 'zh' ? '读取' : 'read'}` : '');
    set('kpi-cache-write', tokenValue(s.cache_creation_tokens));
  },

  renderDistributions(summary) {
    const withTotal = (items) => (items || []).map(it => ({
      ...it,
      total_tokens: (it.input_tokens||0) + (it.output_tokens||0)
        + (it.cache_read_tokens||0) + (it.cache_creation_tokens||0),
    }));
    const valueKey = this.breakdownMetric === 'cost' ? 'cost_usd'
      : this.breakdownMetric === 'requests' ? 'requests' : 'total_tokens';
    this.renderDistribution('provider-distribution', withTotal(summary.providers), valueKey, 'provider');
  },

  // A column per day of the range, sized by that day's cost. The shape answers
  // "which day stood out" in a way a line smooths over, and the value is
  // printed above each column so the height is not the only way to read it.
  //
  // Days with no recorded cost render as empty columns rather than as zero
  // bars, because a day the proxy never saw is not the same claim as a day that
  // cost nothing. The note states how many days had no cost at all.
  renderDailySpend(points) {
    const root = document.getElementById('daily-spend');
    const bars = document.getElementById('daily-spend-bars');
    const note = document.getElementById('daily-spend-note');
    if (!root || !bars) return;
    const items = points || [];
    if (!items.length) {
      root.hidden = true;
      if (bars.innerHTML !== '') bars.innerHTML = '';
      if (note && note.textContent !== '') note.textContent = '';
      const totalEl = document.getElementById('daily-spend-total');
      if (totalEl && totalEl.textContent !== '') totalEl.textContent = '';
      return;
    }
    root.hidden = false;
    const costs = items.map(p => Number(p.cost_usd || 0));
    const max = Math.max(...costs, 0);
    const emptyDays = costs.filter(c => c <= 0).length;
    const totalEl = document.getElementById('daily-spend-total');
    if (totalEl) {
      const total = costs.reduce((sum, c) => sum + c, 0);
      const requests = items.reduce((sum, p) => sum + Number(p.requests || 0), 0);
      const unknown = items.reduce((sum, p) => sum + Number(p.unknown_cost_requests || 0), 0);
      // Coverage first: a total that silently omits unknown-cost days would
      // read as a complete bill. The aggregate needs the request count to
      // decide "all unknown" - without it fmtAggregateCost saw 0 requests and
      // rendered the total as a dash even when known costs existed.
      const suffix = unknown > 0 ? ` · ${costCoverageNote({unknown_cost_requests: unknown})}` : '';
      const totalText = total > 0 || unknown > 0
        ? `${fmtAggregateCost({est_cost_usd: total, unknown_cost_requests: unknown, total_requests: requests})}${suffix}`
        : '';
      if (totalEl.textContent !== totalText) totalEl.textContent = totalText;
    }
    // The last column is today's UTC day while the window ends today; it is
    // still accumulating, so it is marked like the hourly trend's in-progress
    // bar rather than read as a finished day's total.
    const todayKey = utcDateInputValue(new Date());
    const barsHtml = items.map((point, index) => {
      const cost = costs[index];
      const pct = max > 0 ? Math.max(cost > 0 ? 3 : 0, cost / max * 100) : 0;
      const label = String(point.date || '').slice(5);
      const today = index === items.length - 1 && String(point.date || '').slice(0, 10) === todayKey;
      const todayNote = today ? ` · ${t('analytics.dailySpendToday')}` : '';
      return `<div class="daily-bar${cost > 0 ? '' : ' is-empty'}${today ? ' is-today' : ''}" title="${escapeHtml(this.trendLabel(point.date))}: ${escapeHtml(fmtAggregateCost(point))} · ${escapeHtml(costCoverageNote(point))}${escapeHtml(todayNote)}">
        <span class="daily-bar-value">${cost > 0 ? escapeHtml(fmtCost(cost)) : ''}</span>
        <span class="daily-bar-fill" style="height:${pct.toFixed(1)}%"></span>
        <span class="daily-bar-label">${escapeHtml(label)}${today ? '*' : ''}</span>
      </div>`;
    }).join('');
    if (bars.innerHTML !== barsHtml) {
      bars.innerHTML = barsHtml;
      this.thinDailyLabels(bars, items.length);
    }
    // A single recorded day has no shape to read - one bar is just a block. The
    // row is still drawn so the date axis stays honest, but it is marked sparse
    // and the caption carries the total, which is the figure a reader actually
    // wants from a one-day range.
    const recorded = costs.filter(c => c > 0).length;
    const sparse = items.length === 1;
    bars.classList.toggle('is-sparse', sparse);
    // Once columns are too narrow for their value labels, the labels overlap
    // each other. Which columns those are depends on the panel's width, not on
    // a row count, so the decision is made from the measured column width: a
    // count threshold that looks safe at 1440px still collides at 375px.
    //
    // The chart is a shape at that density; exact figures stay on the tooltip
    // and in the period table below, so thinning labels costs no information.
    // Every Nth column keeps its pair, and N grows as the columns narrow.
    if (note) {
      const noteText = sparse && recorded === 1
        ? t('analytics.dailySpendSingle')
          .replace('{date}', this.trendLabel(items[0].date))
          .replace('{amount}', fmtAggregateCost(items[0]))
        : emptyDays > 0
          ? t('analytics.dailySpendNote').replace('{n}', String(emptyDays))
          : t('analytics.dailySpendComplete');
      if (note.textContent !== noteText) note.textContent = noteText;
    }
  },

  // One row per platform, pairing the two figures that answer "is this platform
  // healthy" - success rate and latency - with the live breaker state. The rate
  // is drawn as a bar so a row can be judged by shape before the number is read.
  //
  // Only platforms this instance actually recorded appear: a platform with no
  // traffic has no rate to report, and inventing 100% for it would be a claim
  // the data does not support. A rate of 0 over a nonzero sample is a real
  // measurement and is drawn as such; the "no known outcome" case is called out
  // in the meta line instead of being folded into the percentage.
  renderPlatformHealth(providers, breakers) {
    const root = document.getElementById('platform-health');
    const rows = document.getElementById('platform-health-rows');
    if (!root || !rows) return;
    const items = (providers || []).filter(item => Number(item.requests || 0) > 0);
    if (!items.length) {
      root.hidden = true;
      if (rows.innerHTML !== '') rows.innerHTML = '';
      return;
    }
    root.hidden = false;
    const breakerOf = provider => {
      if (!breakers) return { state: '', label: t('health.breakerUnknown'), className: '' };
      // Breakers are keyed by provider/model. A provider is only "open" when
      // one of its own models is: any open breaker marks the platform degraded,
      // and half-open is reported as recovering rather than healthy.
      const own = Object.entries(breakers).filter(([key]) => providerOfModelKey(key) === provider);
      if (!own.length) return { state: '', label: t('health.breakerUnknown'), className: '' };
      if (own.some(([, state]) => state === 'open')) return { state: 'open', label: t('health.breakerOpen'), className: 'is-crit' };
      if (own.some(([, state]) => state === 'half_open')) return { state: 'half_open', label: t('health.breakerHalf'), className: 'is-warn' };
      return { state: 'closed', label: t('health.breakerClosed'), className: 'is-ok' };
    };
    const rowsHtml = items.map(item => {
      const provider = item.provider || 'unknown';
      const known = Number(item.known_requests || 0);
      const rate = Number(item.success_rate || 0);
      const hasRate = known > 0;
      const latency = Number(item.avg_latency_ms || 0);
      const breaker = breakerOf(provider);
      const pct = hasRate ? (rate * 100) : null;
      const level = !hasRate ? 'unknown' : successLevel(rate * 100).level;
      const meta = [];
      if (latency > 0) meta.push(`${t('analytics.avgLatency')} ${fmtDuration(latency)}`);
      // Throughput is only stated when measured: a bare "—" joining the dots
      // reads as a broken figure rather than "not measured", and the tooltip
      // on the meta line already explains the missing sample count.
      const genSpeed = Number(item.generation_tokens_per_second);
      if (Number.isFinite(genSpeed) && genSpeed >= 0) meta.push(fmtGenerationThroughput(genSpeed));
      meta.push(`${Number(item.requests || 0).toLocaleString('en-US')} ${t('analytics.requests')}`);
      // Fallback rate is the share of answered requests the primary model did
      // not serve. It is computed and stored server-side; showing it here is
      // what makes a rising number visible as a platform degrading rather than
      // as a run of unrelated failures. Omitted when nothing answered.
      const fallback = Number(item.fallback_rate || 0);
      if (known > 0 && fallback > 0) meta.push(t('health.fallbackShare').replace('{v}', fallback.toFixed(0)));
      if (!hasRate) meta.push(t('health.noKnownOutcome'));
      return `<div class="platform-health-row" data-provider="${escapeHtml(provider)}">
        <div class="platform-health-name">
          <span class="status-dot platform-health-breaker ${breaker.className}" title="${escapeHtml(breaker.label)}" role="img" aria-label="${escapeHtml(breaker.label)}"></span>
          <button type="button" class="platform-health-link" data-provider="${escapeHtml(provider)}" title="${escapeHtml(t('overview.drillHint'))}">${escapeHtml(providerLabel(provider))}</button>
        </div>
        <div class="platform-health-track"><span style="width:${pct == null ? 0 : Math.max(pct > 0 ? 2 : 0, pct).toFixed(1)}%;--platform-health-color:${successColor(level)}"></span></div>
        <div class="platform-health-value" style="color:${successColor(level)}">${pct == null ? '—' : pct.toFixed(1) + '%'}</div>
        <div class="platform-health-meta" title="${escapeHtml(generationThroughputHint(item, item.tokens_per_second))}">${escapeHtml(meta.join(' · '))}</div>
      </div>`;
    }).join('');
    if (rows.innerHTML !== rowsHtml) rows.innerHTML = rowsHtml;
  },

  renderDistribution(containerId, items, valueKey, dimension) {
    const root = document.getElementById(containerId);
    if (!root) return;
    const count = document.getElementById(`${containerId}-count`);
    const normalized = (items || []).map(item => ({
      ...item,
      total_tokens: item.total_tokens ?? totalUsageTokens(item),
      cost_usd: item.cost_usd ?? item.est_cost_usd ?? 0,
    })).sort((a, b) => dimension === 'provider'
      ? compareProviderDisplay(a.provider, b.provider)
      : Number(b[valueKey] || 0) - Number(a[valueKey] || 0));
    root.classList.toggle('is-single', normalized.length === 1);
    if (!normalized.length) {
      if (count && count.textContent !== '') count.textContent = '';
      root.innerHTML = `<div class="empty-state">${t('analytics.noData')}</div>`;
      return;
    }
    const max = Math.max(...normalized.map(item => Number(item[valueKey] || 0))) || 1;
    const total = normalized.reduce((sum, item) => sum + Number(item[valueKey] || 0), 0) || 1;
    const incompleteCost = valueKey === 'cost_usd' && normalized.some(item => Number(item.unknown_cost_requests || 0) > 0);
    const formatValue = value => valueKey === 'cost_usd' ? fmtCost(value)
      : valueKey === 'requests' ? Number(value || 0).toLocaleString('en-US') : fmtTok(value);
    // Models are capped at the same depth the history tab's breakdown uses, so
    // the same figure is ranked the same way in both places. The cap is what
    // bounds this panel: a scrollbar would be pointless here, since the rows it
    // would reveal are exactly the ones the cap removed.
    const visible = dimension === 'provider' ? normalized : normalized.slice(0, MODEL_DISTRIBUTION_LIMIT);
    // A capped list that does not say it is capped reads as the whole set. The
    // heading states how many rows are shown out of how many exist, so a reader
    // can tell a complete picture from a truncated one.
    if (count) {
      const countText = normalized.length > visible.length
        ? t('analytics.showingTop').replace('{n}', String(visible.length)).replace('{total}', String(normalized.length))
        : '';
      if (count.textContent !== countText) count.textContent = countText;
    }
    const rows = visible.map(item => {
      const rawLabel = dimension === 'model' ? item.model : item.provider;
      const name = !rawLabel || rawLabel === 'unknown' ? t('detail.unknown') : rawLabel;
      const label = dimension === 'provider' ? providerLabel(rawLabel)
        : item.provider ? `${name} (${providerLabel(item.provider)})` : name;
      const value = Number(item[valueKey] || 0);
      const share = value / total * 100;
      const meta = `${Number(item.requests || 0).toLocaleString('en-US')} ${t('analytics.requests')} · ${fmtTok(item.total_tokens)} Token · ${fmtAggregateCost(item)}`;
      // Each row drills into History filtered to the platform (and the model,
      // for a model row): a breakdown row was a dead end, and the question
      // "what are these requests" is one click away.
      return `<button type="button" class="analytics-distribution-row" data-provider="${escapeHtml(item.provider || '')}" data-model="${dimension === 'model' ? escapeHtml(rawLabel || '') : ''}" title="${escapeHtml(t('overview.drillHint'))}">
        <div class="analytics-distribution-label"><span title="${escapeHtml(label)}">${escapeHtml(label)}</span><strong>${valueKey === 'cost_usd' ? fmtAggregateCost(item) : formatValue(value)}</strong></div>
        <div class="analytics-distribution-track"><span style="width:${Math.max(value > 0 ? 2 : 0, value / max * 100).toFixed(1)}%;--distribution-color:${providerColor(item.provider)}"></span></div>
        <small title="${escapeHtml(costCoverageNote(item))}">${meta}${incompleteCost ? '' : ` · ${share.toFixed(1)}%`}</small>
      </button>`;
    }).join('');
    // Re-written on every 3s overview poll; skip the DOM write when nothing
    // changed so keyboard focus on a drill-down row survives the poll.
    if (root.innerHTML !== rows) root.innerHTML = rows;
  },

  fillTrend(points, params = this.queryParams()) {
    const byKey = new Map((points || []).map(point => [point.date, point]));
    const startValue = params.get('from');
    const endValue = params.get('to');
    const rows = [];
    const blank = date => ({date, requests:0, known_requests:0, error_requests:0, input_tokens:0, output_tokens:0, cache_read_tokens:0, cache_creation_tokens:0, cost_usd:0});
    if (this.granularity === 'hour') {
      const cursor = new Date(startValue);
      const end = new Date(endValue);
      // An inclusive end date ("today") resolves to tomorrow's midnight, so
      // the raw range is 168 hours for 7 days even though only today's
      // elapsed hours exist. Padding the rest of today would draw a flat
      // zero tail and label the last tick with an hour that has not happened
      // yet; a bucket only exists once its hour has begun. Explicit past
      // ranges are unaffected because their end is already in the past.
      const now = new Date();
      now.setUTCMinutes(0, 0, 0);
      const partial = end > now;
      // The loop runs while the cursor is strictly before the exclusive end:
      // 00:00 to 24:00 is 24 buckets (00:00..23:00). An end that resolves past
      // now is cut to the hour in progress, and that hour is included because
      // it has begun - so the exclusive bound is the next hour's start.
      const last = partial ? new Date(now.getTime() + 3600000) : end;
      while (cursor < last) {
        const key = cursor.toISOString().slice(0, 13) + ':00:00Z';
        rows.push(byKey.get(key) || blank(key));
        cursor.setUTCHours(cursor.getUTCHours() + 1);
      }
      // The newest bucket is the hour in progress, not a complete hour, so
      // its value is a partial count. The caption names it instead of
      // letting the period table's last row read as a finished total.
      this.partialHour = partial ? now.toISOString() : '';
      return rows;
    }
    const cursor = new Date(startValue);
    const end = new Date(endValue);
    this.partialHour = '';
    while (cursor < end) {
      const key = utcDateInputValue(cursor);
      rows.push(byKey.get(key) || blank(key));
      cursor.setUTCDate(cursor.getUTCDate() + 1);
    }
    return rows;
  },

  trendLabel(value) {
    const date = String(value || '');
    if (date.includes('T')) {
      return new Date(date).toLocaleString(localeTag(), {month:'2-digit', day:'2-digit', hour:'2-digit', timeZone:'UTC'}) + ' UTC';
    }
    return date.slice(5);
  },

  // The chart's viewBox is its drawing space, and the SVG is stretched to the
  // container by `width: 100%`. A fixed viewBox therefore scales everything
  // inside it - including the axis text, which is why a 10px label rendered at
  // 4.3px in a half-width tile and 10.3px in the full-width one. Sizing the
  // drawing space to the container keeps that scale at 1, so a declared font
  // size is the size the reader sees at every width.
  //
  // A container that reports no width - a hidden tab, or a test DOM without
  // layout - falls back to the width these charts were previously pinned to, so
  // an unmeasurable container still renders a valid chart rather than a
  // collapsed one. The next real render measures properly.
  chartWidth(container) {
    const measured = container?.clientWidth;
    return Number.isFinite(measured) && measured > 0 ? Math.round(measured) : 720;
  },

  // A resize changes the drawing width the viewBox was built for, so the stored
  // geometry goes stale. Redraw only the charts whose width actually moved. A
  // hidden tab measures 0 and is skipped: it is redrawn when its tab is shown,
  // and treating 0 as a real width would collapse the chart to the floor while
  // nobody is looking at it.
  redrawCharts() {
    for (const [containerId, saved] of Object.entries(this.chartData)) {
      const root = document.getElementById(containerId);
      if (!root || !(root.clientWidth > 0)) continue;
      if (root.clientWidth === saved.width) continue;
      if (saved.kind === 'request') this.renderRequestTrend(saved.points, containerId);
      else this.renderTokenLines(saved.points, containerId);
    }
  },

  chartGrid(points, width, height, inset, max, formatValue) {
    const plotW = width - inset.left - inset.right;
    const plotH = height - inset.top - inset.bottom;
    const y = value => inset.top + (1 - Number(value || 0) / Math.max(1, max)) * plotH;
    const x = index => points.length <= 1 ? inset.left + plotW / 2 : inset.left + index / (points.length - 1) * plotW;
    let markup = '';
    for (let step = 0; step <= 4; step++) {
      const value = max * step / 4;
      const yy = y(value);
      markup += `<line class="usage-grid-line" x1="${inset.left}" x2="${width-inset.right}" y1="${yy}" y2="${yy}"></line>`;
      markup += `<text class="usage-axis-label" x="${inset.left-8}" y="${yy+3}" text-anchor="end">${escapeHtml(formatValue(value))}</text>`;
    }
    // The x labels are 10px tabular text whose length varies with granularity:
    // a daily point reads "12-15" (~30px) while an hourly one reads
    // "12/15, 12 PM UTC" (~100px). A fixed count of five labels fits the first
    // form and overlaps the second - seven days at hourly granularity (168
    // points) drew six ~100px labels into a ~450px plot. So the stride comes
    // from the label the points actually carry, not from their count.
    const labelOf = index => this.trendLabel(points[index].date);
    const charW = 6.2; // 10px tabular font, ~0.62em per glyph
    const gap = 10;
    const stepPx = points.length <= 1 ? plotW : plotW / (points.length - 1);
    const widest = points.reduce((w, _, i) => Math.max(w, labelOf(i).length), 0) * charW + gap;
    const stride = Math.max(1, Math.ceil(widest / stepPx));
    // Place labels by their drawn box, not by tick index: the last tick
    // anchors to the plot's right edge (a centred label there ran past the
    // edge and was clipped), so its box starts a full label-width to the left
    // of its tick. Every candidate is kept only if it clears the previous kept
    // box by `gap`; the latest tick - the "today" end of the range - always
    // keeps its label, displacing whatever would collide with it.
    const lastIndex = points.length - 1;
    const boxOf = (index, isLast) => {
      const w = labelOf(index).length * charW;
      if (isLast && points.length > 1) {
        const right = width - inset.right;
        return {left: right - w, right, anchor: 'end', tx: right};
      }
      return {left: x(index) - w / 2, right: x(index) + w / 2, anchor: 'middle', tx: x(index)};
    };
    const chosen = [];
    for (let i = 0; i < lastIndex; i += stride) {
      const box = boxOf(i, false);
      const prev = chosen[chosen.length - 1];
      if (prev && box.left < prev.box.right + gap) continue;
      chosen.push({index: i, box});
    }
    const lastBox = boxOf(lastIndex, true);
    while (chosen.length && lastBox.left < chosen[chosen.length - 1].box.right + gap) chosen.pop();
    chosen.push({index: lastIndex, box: lastBox});
    chosen.forEach(({index, box}) => {
      markup += `<text class="usage-axis-label" x="${box.tx}" y="${height-7}" text-anchor="${box.anchor}">${escapeHtml(labelOf(index))}</text>`;
    });
    return {markup, x, y, plotW, plotH};
  },

  visibleChartSeries(containerId, series) {
    const state = this.seriesVisibility[containerId] || (this.seriesVisibility[containerId] = {});
    series.forEach(item => {
      if (typeof state[item.key] !== 'boolean') state[item.key] = true;
    });
    return series.filter(item => state[item.key]);
  },

  chartLegend(series, visible) {
    const visibleKeys = new Set(visible.map(item => item.key));
    return series.map(item => `<button type="button" class="usage-legend-toggle ${item.className}" data-series="${item.key}" aria-pressed="${visibleKeys.has(item.key)}"><span>${item.label}</span></button>`).join('');
  },

  bindChartLegend(root, containerId, series, render) {
    root?.querySelectorAll('.usage-legend-toggle').forEach(button => {
      button.addEventListener('click', () => {
        const visible = this.visibleChartSeries(containerId, series);
        const key = button.dataset.series;
        if (visible.length === 1 && visible[0].key === key) return;
        this.seriesVisibility[containerId][key] = !this.seriesVisibility[containerId][key];
        render();
      });
    });
  },

  renderRequestTrend(points, containerId) {
    const root = document.getElementById(containerId);
    if (!root) return;
    if (!points.length || points.every(point => Number(point.requests || 0) === 0 && Number(point.error_requests || 0) === 0)) {
      delete this.chartData[containerId];
      root.innerHTML = `<div class="empty-state">${t('analytics.noTrend')}</div>`;
      return;
    }
    const series = [
      {key:'requests',label:t('analytics.requests'),className:'is-requests',color:'#818cf8'},
      {key:'error_requests',label:t('analytics.knownErrors'),className:'is-errors',color:'#fb7185'},
    ];
    const visible = this.visibleChartSeries(containerId, series);
    const height=236, inset={top:16,right:18,bottom:32,left:52};
    const width=this.chartWidth(root);
    this.chartData[containerId] = {kind: 'request', points, width};
    const max = Math.max(1, ...visible.flatMap(item => points.map(point => Number(point[item.key] || 0))));
    const chart = this.chartGrid(points, width, height, inset, max, value => fmtTok(Math.round(value)));
    const lines = visible.map(item => `<polyline class="usage-chart-line ${item.className}" points="${points.map((point,index) => `${chart.x(index)},${chart.y(point[item.key])}`).join(' ')}"></polyline>`).join('');
    const dots = visible.map(item => points.map((point,index) => item.key === 'requests' || Number(point[item.key] || 0) > 0 ? `<circle class="usage-chart-point ${item.className}" cx="${chart.x(index)}" cy="${chart.y(point[item.key])}" r="${item.key === 'requests' ? 3 : 2.6}"></circle>` : '').join('')).join('');
    const markup = `<div class="usage-chart-stage"><div class="usage-chart-legend">${this.chartLegend(series, visible)}</div><svg viewBox="0 0 ${width} ${height}" role="img" aria-label="${escapeHtml(t('analytics.requestTrend'))}">${chart.markup}${lines}${dots}<g class="usage-chart-cursor" aria-hidden="true"><line class="usage-chart-crosshair" y1="${inset.top}" y2="${inset.top+chart.plotH}"></line>${visible.map(item=>`<circle class="usage-chart-cursor-point ${item.className}" r="4"></circle>`).join('')}</g><rect class="usage-chart-scrub" x="${inset.left}" y="${inset.top}" width="${chart.plotW}" height="${chart.plotH}" tabindex="0" role="slider" aria-label="${escapeHtml(t('analytics.requests'))}" aria-valuemin="1" aria-valuemax="${points.length}" aria-valuenow="1"></rect></svg><div class="chart-tip" id="${containerId}-tip"></div></div>`;
    if (root.innerHTML === markup) return;
    root.innerHTML = markup;
    this.bindChartLegend(root, containerId, series, () => this.renderRequestTrend(points, containerId));
    bindPlotTooltip(root.querySelector('.usage-chart-stage'), root.querySelector('.chart-tip'), {
      pointCount: points.length,
      plotLeft: inset.left,
      plotTop: inset.top,
      plotWidth: chart.plotW,
      xForIndex: chart.x,
      markersForIndex: index => visible.map(item => ({x:chart.x(index),y:chart.y(points[index][item.key])})),
      contentForIndex: index => {
      const point=points[index];
      // Sorted, tail-collapsed and totalled: this is the chart where a model
      // count can run past what a tooltip should list.
      const shaped = tooltipSeries(
        visible.map(item => ({label:item.label, n:Number(point[item.key]||0), color:item.color})),
        {otherLabel: t('analytics.otherSeries'), totalLabel: t('analytics.seriesTotal'), format: v => v.toLocaleString('en-US')});
      const footer = shaped.footer.concat([{label:t('analytics.cost'),value:fmtAggregateCost(point)}]);
      if (point.unknown_cost_requests > 0) footer.push({label:costCoverageNote(point),value:''});
      return chartTooltipMarkup(this.trendLabel(point.date), shaped.rows, footer);
      },
    });
  },

  renderTokenLines(points, containerId='token-trend') {
    const root = document.getElementById(containerId);
    if (!root) return;
    if (!points.length || points.every(point => totalUsageTokens(point) === 0)) {
      delete this.chartData[containerId];
      root.innerHTML = `<div class="empty-state">${t('analytics.noTrend')}</div>`;
      return;
    }
    const series = [
      {key:'input_tokens',label:t('analytics.inputTokens'),className:'is-input',color:'#818cf8'},
      {key:'output_tokens',label:t('analytics.outputTokens'),className:'is-output',color:'#34d399'},
      {key:'cache_read_tokens',label:t('detail.cacheRead'),className:'is-cache-read',color:'#fbbf24'},
      {key:'cache_creation_tokens',label:t('detail.cacheCreation'),className:'is-cache-write',color:'#fb7185'},
      {key:'cache_rate',label:t('analytics.cacheHitShort'),className:'is-cache-rate',color:'#22d3ee',rate:true},
    ];
    const visible = this.visibleChartSeries(containerId, series);
    const visibleTokens = visible.filter(item => !item.rate);
    const showRate = visible.some(item => item.rate);
    const height=252, inset={top:18,right:50,bottom:32,left:56};
    const width=this.chartWidth(root);
    this.chartData[containerId] = {kind: 'token', points, width};
    const max = Math.max(1, ...visibleTokens.flatMap(item => points.map(point => Number(point[item.key]||0))));
    const chart = this.chartGrid(points,width,height,inset,max,value=>fmtTok(Math.round(value)));
    const rateY = value => inset.top + (1 - Number(value||0)/100) * chart.plotH;
    const rate = point => {
      const prompt=Number(point.input_tokens||0)+Number(point.cache_read_tokens||0)+Number(point.cache_creation_tokens||0);
      return prompt > 0 ? Number(point.cache_read_tokens||0)/prompt*100 : 0;
    };
    const lines = visibleTokens.map(item => `<polyline class="usage-chart-line ${item.className}" points="${points.map((point,index)=>`${chart.x(index)},${chart.y(point[item.key])}`).join(' ')}"></polyline>`).join('');
    const rateLine = showRate ? `<polyline class="usage-chart-line is-cache-rate" points="${points.map((point,index)=>`${chart.x(index)},${rateY(rate(point))}`).join(' ')}"></polyline>` : '';
    const dots = visibleTokens.map(item => points.map((point,index)=>Number(point[item.key]||0)>0?`<circle class="usage-chart-point ${item.className}" cx="${chart.x(index)}" cy="${chart.y(point[item.key])}" r="2.6"></circle>`:'').join('')).join('');
    const rightAxis = showRate ? [0,25,50,75,100].map(value=>`<text class="usage-axis-label is-rate" x="${width-inset.right+8}" y="${rateY(value)+3}">${value}%</text>`).join('') : '';
    const markup=`<div class="usage-chart-stage"><div class="usage-chart-legend">${this.chartLegend(series, visible)}</div><svg viewBox="0 0 ${width} ${height}" role="img" aria-label="${escapeHtml(t('analytics.tokenTrend'))}">${chart.markup}${rightAxis}${lines}${rateLine}${dots}<g class="usage-chart-cursor" aria-hidden="true"><line class="usage-chart-crosshair" y1="${inset.top}" y2="${inset.top+chart.plotH}"></line>${visible.map(item=>`<circle class="usage-chart-cursor-point ${item.className}" r="4"></circle>`).join('')}</g><rect class="usage-chart-scrub" x="${inset.left}" y="${inset.top}" width="${chart.plotW}" height="${chart.plotH}" tabindex="0" role="slider" aria-label="${escapeHtml(t('analytics.totalTokens'))}" aria-valuemin="1" aria-valuemax="${points.length}" aria-valuenow="1"></rect></svg><div class="chart-tip" id="${containerId}-tip"></div></div>`;
    if (root.innerHTML === markup) return;
    root.innerHTML = markup;
    this.bindChartLegend(root, containerId, series, () => this.renderTokenLines(points, containerId));
    bindPlotTooltip(root.querySelector('.usage-chart-stage'),root.querySelector('.chart-tip'),{
      pointCount: points.length,
      plotLeft: inset.left,
      plotTop: inset.top,
      plotWidth: chart.plotW,
      xForIndex: chart.x,
      markersForIndex: index => visible.map(item => ({x:chart.x(index),y:item.rate ? rateY(rate(points[index])) : chart.y(points[index][item.key])})),
      contentForIndex: index => {
      const point=points[index];
      const footer = [
        {label:t('analytics.requests'),value:Number(point.requests||0).toLocaleString('en-US')},
        {label:t('analytics.cost'),value:fmtAggregateCost(point)},
      ];
      if (point.unknown_cost_requests > 0) footer.push({label:costCoverageNote(point),value:''});
      if (showRate) footer.unshift({label:t('analytics.cacheHitShort'),value:`${rate(point).toFixed(1)}%`});
      // Sorted and totalled for the same reason as the requests chart. Only
      // four token classes exist, so nothing collapses here - the cap is far
      // above the series count on purpose.
      const shaped = tooltipSeries(
        visibleTokens.map(item=>({label:item.label,n:Number(point[item.key]||0),color:item.color})),
        {otherLabel: t('analytics.otherSeries'), totalLabel: t('analytics.seriesTotal'), format: v => v.toLocaleString('en-US')});
      return chartTooltipMarkup(this.trendLabel(point.date), shaped.rows, shaped.footer.concat(footer));
      },
    });
  },

  renderPeriodTable(points) {
    const body=document.getElementById('analytics-period-tbody');
    if (!body) return;
    const rowsHtml=points.map(point=>`<tr><td>${escapeHtml(this.trendLabel(point.date))}</td><td>${Number(point.requests||0).toLocaleString('en-US')}</td><td>${Number(point.known_requests||0)>0?Number(point.error_requests||0).toLocaleString('en-US'):'—'}</td><td>${Number(point.input_tokens||0).toLocaleString('en-US')}</td><td>${Number(point.output_tokens||0).toLocaleString('en-US')}</td><td>${Number(point.cache_read_tokens||0).toLocaleString('en-US')}</td><td>${Number(point.cache_creation_tokens||0).toLocaleString('en-US')}</td><td><strong>${totalUsageTokens(point).toLocaleString('en-US')}</strong></td><td title="${escapeHtml(costCoverageNote(point))}">${fmtAggregateCost(point)}</td></tr>`).join('');
    if (body.innerHTML !== rowsHtml) body.innerHTML = rowsHtml;
    const count=document.getElementById('analytics-period-count');
    if (count) {
      const one = points.length === 1;
      const unitKey = this.granularity === 'hour'
        ? (one ? 'analytics.hour' : 'analytics.hours')
        : (one ? 'analytics.day' : 'analytics.days');
      const text = `${points.length} ${t(unitKey)}${this.granularity === 'hour' && this.partialHour ? ` · ${t('analytics.partialHour').replace('{time}', this.trendLabel(this.partialHour))}` : ''}`;
      if (count.textContent !== text) count.textContent = text;
    }
  },

  renderModelTable(models, containerId = 'analytics-model-tbody') {
    const body=document.getElementById(containerId);
    if (!body) return;
    const rowsHtml=(models||[]).map(item=>{
      const prompt=Number(item.input_tokens||0)+Number(item.cache_read_tokens||0)+Number(item.cache_creation_tokens||0);
      const rate=prompt>0?Number(item.cache_read_tokens||0)/prompt*100:0;
      const tps=fmtGenerationThroughput(item.generation_tokens_per_second);
      return `<tr data-provider="${escapeHtml(item.provider || '')}" data-model="${escapeHtml(item.model || '')}" class="drill-row" tabindex="0" title="${escapeHtml(t('overview.drillHint'))}"><td><code title="${escapeHtml(item.model || '')}">${escapeHtml(item.model||t('detail.unknown'))}</code><br><small>${escapeHtml(providerLabel(item.provider))}</small></td><td>${Number(item.requests||0).toLocaleString('en-US')}</td><td>${prompt>0?rate.toFixed(1)+'%':'—'}</td><td>${totalUsageTokens(item).toLocaleString('en-US')}</td><td title="${escapeHtml(generationThroughputHint(item, item.tokens_per_second))}">${tps}</td><td title="${escapeHtml(costCoverageNote(item))}">${fmtAggregateCost(item)}</td></tr>`;
    }).join('') || `<tr><td colspan="6" class="empty-state">${t('analytics.noData')}</td></tr>`;
    // Polled every 3s; the rows are drill-down buttons, so an identical answer
    // must not replace them and drop keyboard focus.
    if (body.innerHTML !== rowsHtml) body.innerHTML = rowsHtml;
  },

  // Shows where each platform's prices came from and when they were fetched.
  // A live table and the build-time snapshot produce identical-looking cost
  // figures, so without this the two are indistinguishable - and a stale
  // snapshot is exactly the failure this project has already hit once.
  renderPriceTables(data) {
    const root = document.getElementById('price-tables');
    const tbody = document.getElementById('price-tables-tbody');
    const meta = document.getElementById('price-tables-meta');
    if (!root || !tbody) return;
    const tables = data?.tables || {};
    const names = Object.keys(tables).sort();
    if (!names.length) {
      root.hidden = true;
      if (tbody.innerHTML !== '') tbody.innerHTML = '';
      if (meta) meta.textContent = '';
      return;
    }
    root.hidden = false;
    const rows = names.map(name => {
      const state = tables[name] || {};
      // The table name is the platform's rate table, which for every platform
      // here is its site id; fall back to the raw name if a table has no site.
      const label = PROVIDERS[name]?.name || name;
      const live = !!state.live && state.refreshed_at;
      const source = state.reference_only ? 'priceReference' : (live ? 'priceLive' : 'priceSeed');
      const hint = state.reference_only ? t('analytics.priceReferenceHint') : (live ? '' : t('analytics.priceSeedHint'));
      return `<tr data-provider="${escapeHtml(name)}">
        <td>${escapeHtml(label)}</td>
        <td>${Number(state.rules || 0).toLocaleString('en-US')}</td>
        <td><span class="${live ? 'price-live' : 'price-seed'}" title="${escapeHtml(hint)}">${escapeHtml(t('analytics.' + source))}</span></td>
        <td>${live ? escapeHtml(fmtAge(Math.max(0, (Date.now() - new Date(state.refreshed_at).getTime()) / 1000))) : '—'}</td>
      </tr>`;
    }).join('');
    // loadPrices re-renders from cache on every analytics poll; write only on change.
    if (tbody.innerHTML !== rows) tbody.innerHTML = rows;
    if (meta) {
      const live = names.filter(n => tables[n]?.live && tables[n]?.refreshed_at).length;
      const metaText = t('analytics.priceTablesMeta').replace('{live}', String(live)).replace('{total}', String(names.length));
      if (meta.textContent !== metaText) meta.textContent = metaText;
    }
  },

  // Keeps as many column labels as fit, dropping the rest.
  //
  // The widest label in the row sets the step, so a range of "$1.20" keeps more
  // labels than one of "$12.345". Measured from the rendered DOM because the
  // panel is responsive and a column's width is not known until layout.
  thinDailyLabels(bars, count) {
    const all = [...bars.querySelectorAll('.daily-bar')];
    if (all.length < 2) return;
    const widest = all.reduce((max, bar) => {
      const value = bar.querySelector('.daily-bar-value');
      return Math.max(max, value ? value.getBoundingClientRect().width : 0);
    }, 0);
    const column = all[0]?.getBoundingClientRect().width || 0;
    // No measurement available (hidden panel, zero-width container) means no
    // basis for thinning, and leaving every label is the honest default.
    if (!widest || !column) return;
    const step = Math.max(1, Math.ceil((widest + 4) / column));
    if (step === 1) return;
    all.forEach((bar, index) => {
      if (index % step === 0) return;
      bar.querySelector('.daily-bar-value')?.remove();
      bar.querySelector('.daily-bar-label')?.remove();
    });
  },

  renderRetainedRange(summary, params = this.queryParams()) {
    const root=document.getElementById('analytics-retained-range');
    if (!root) return;
    const from=params.get('from').slice(0,10);
    const to=utcDateInputValue(new Date(new Date(params.get('to')).getTime()-86400000));
    const text=t('analytics.retainedRange').replace('{from}',from).replace('{to}',to);
    if (root.textContent !== text) root.textContent = text;
  },

};

// Initialize dates and listeners before the queued hash activation runs.
AnalyticsModule.init();

/* ── Platform accounts and local ledger ───────────────────────── */
// Account capabilities come from /api/quota. Local records are fetched
// independently, so an unavailable account API never hides this instance's usage.
const QUOTA_WINDOWS = [
  { key: 'rolling_5h', label: 'quota.rolling5h' },
  { key: 'weekly', label: 'quota.weekly' },
  { key: 'monthly', label: 'quota.monthly' },
];
// The dashboard polls every 3s; quota only moves as fast as real spend, so
// unforced reloads are throttled well below the server-side cache TTL.
const QUOTA_MIN_RELOAD_MS = 20000;
// Account lookup (15s) plus optional supplements (3s), with delivery headroom.
const QUOTA_ACCOUNT_TIMEOUT_MS = 20000;
const QUOTA_RING_RADIUS = 54;
const QUOTA_RING_LENGTH = 2 * Math.PI * QUOTA_RING_RADIUS;

const QuotaModule = {
  // The provider is the control's value, not a copy of it. Every other page
  // reads its selector at request time; this module kept its own field, so any
  // path that changed the control without firing `change` (restoring view
  // state, the active-site sync) left the page querying one platform while
  // showing another - and a platform whose key does not carry a subscription
  // answers with exactly that error.
  get provider() {
    const el = document.getElementById('quota-provider');
    return (el && el.value) || this._provider || 'opencode-go';
  },
  set provider(value) {
    this._provider = value;
  },
  _provider: '',
  accountProvider: '',
  view: null,
  loadSeq: 0,
  loading: false,
  accountRequest: null,
  lastLoadedAt: 0,
  accountError: '',
  localView: null,
  localQuery: '',
  localLoadSeq: 0,
  localLoading: false,
  localRequest: null,
  localLastLoadedAt: 0,
  localError: '',

  init() {
    document.getElementById('btn-refresh-quota')?.addEventListener('click', () => this.load(true));
    document.getElementById('btn-fetch-bedrock-billing')?.addEventListener('click', () => {
      if (this.provider === 'aws-bedrock') return this.loadAccounts(true, true);
    });
    document.getElementById('quota-provider')?.addEventListener('change', event => {
      this.provider = event.target.value;
      if (!document.hidden && activeTab === 'quota') return this.load(true);
    });
    document.getElementById('quota-local-days')?.addEventListener('change', () => this.loadLocalUsage(true));
    document.getElementById('quota-view-local')?.addEventListener('click', () => viewProviderHistory(this.provider));
    document.getElementById('quota-open-settings')?.addEventListener('click', () => openProviderSettings(this.provider));
    // A single ticker drives every countdown on the page and idles while the
    // Quota tab or browser page is hidden.
    setInterval(() => { if (!document.hidden && activeTab === 'quota') this.tickCountdowns(); }, 1000);
  },

  async load(force) {
    await Promise.all([this.loadAccounts(force), this.loadLocalUsage(force)]);
  },

  cancel() {
    this.loadSeq++;
    this.localLoadSeq++;
    this.accountRequest?.abort();
    this.localRequest?.abort();
    this.accountRequest = this.localRequest = null;
    this.loading = this.localLoading = false;
    this.render();
    this.renderLocalUsage();
  },

  async loadAccounts(force, billingRefresh = false) {
    if (document.hidden || activeTab !== 'quota') return;
    // Without the active site, the control holds the first option - a platform
    // chosen by list order. Querying it spends an account endpoint on a guess
    // and shows that account's error as if it were this deployment's.
    if (activeSitePending && !viewPlatformPinned) return;
    const provider = this.provider;
    const changed = this.accountProvider !== provider;
    if (!changed && this.loading) return;
    if (!changed && !force && this.view && Date.now() - this.lastLoadedAt < QUOTA_MIN_RELOAD_MS) return;
    const seq = ++this.loadSeq;
    this.accountRequest?.abort();
    const controller = this.accountRequest = new AbortController();
    const timeout = setTimeout(() => controller.abort(), QUOTA_ACCOUNT_TIMEOUT_MS);
    this.accountProvider = provider;
    this.loading = true;
    this.accountError = '';
    if (changed) this.view = null;
    this.render();
    try {
      const params = new URLSearchParams({provider});
      if (force) params.set('refresh', '1');
      const manualBilling = provider === 'aws-bedrock' && billingRefresh;
      if (manualBilling) params.set('billing_refresh', '1');
      const view = await fetchJSON(`/api/quota?${params}`, {signal: controller.signal, ...(manualBilling ? {method: 'POST'} : {})});
      if (seq !== this.loadSeq || provider !== this.provider) return;
      if (!view || view.provider !== provider || !['available', 'partial', 'not_configured', 'unavailable', 'error'].includes(view.status)) {
        throw new Error(t('data.invalid'));
      }
      this.view = view;
      this.lastLoadedAt = Date.now();
    } catch (e) {
      if (seq !== this.loadSeq || provider !== this.provider) return;
      this.view = null;
      this.accountError = e.message || String(e);
    } finally {
      clearTimeout(timeout);
      if (seq === this.loadSeq) {
        this.accountRequest = null;
        this.loading = false;
        this.render();
      }
    }
  },

  async loadLocalUsage(force) {
    if (document.hidden || activeTab !== 'quota') return;
    if (activeSitePending && !viewPlatformPinned) return;
    const provider = this.provider;
    const days = document.getElementById('quota-local-days')?.value || '30';
    const params = new URLSearchParams({provider, days});
    const changed = this.localQuery !== params.toString();
    if (!changed && this.localLoading) return;
    if (!changed && !force && this.localView && Date.now() - this.localLastLoadedAt < QUOTA_MIN_RELOAD_MS) return;
    const seq = ++this.localLoadSeq;
    this.localRequest?.abort();
    const controller = this.localRequest = new AbortController();
    const timeout = setTimeout(() => controller.abort(), DISPLAY_REQUEST_TIMEOUT_MS);
    this.localQuery = params.toString();
    this.localLoading = true;
    this.localError = '';
    if (changed) this.localView = null;
    this.renderLocalUsage();
    this.syncRefreshButton();
    try {
      const data = await fetchJSON(`/api/analytics/summary?${params}`, {signal: controller.signal});
      if (seq !== this.localLoadSeq || provider !== this.provider) return;
      if (!data?.summary || data.provider !== provider) throw new Error(t('data.invalid'));
      this.localView = data;
      this.localLastLoadedAt = Date.now();
    } catch (e) {
      if (seq !== this.localLoadSeq || provider !== this.provider) return;
      this.localView = null;
      this.localError = e.message || String(e);
    } finally {
      clearTimeout(timeout);
      if (seq === this.localLoadSeq) {
        this.localRequest = null;
        this.localLoading = false;
        this.renderLocalUsage();
        this.syncRefreshButton();
      }
    }
  },

  renderLocalUsage() {
    const days = document.getElementById('quota-local-days')?.value || '30';
    this.setText('quota-local-cost-label', t(this.provider === 'workbuddy' ? 'workbuddy.localCost' : 'history.filteredCost'));
    this.setText('quota-local-note', t('quota.localNote').replace('{provider}', PROVIDERS[this.provider]?.name || this.provider).replace('{days}', days));
    const error = document.getElementById('quota-local-error');
    if (error) {
      error.hidden = !this.localError;
      error.textContent = this.localError ? t('quota.localLoadFail') + this.localError : '';
    }
    const data = this.localView;
    if (!data) {
      ['quota-local-requests', 'quota-local-tokens', 'quota-local-cost', 'quota-local-unknown'].forEach(id => this.setText(id, this.localLoading ? '…' : '—'));
      this.setText('quota-local-cost-note', '');
      const body = document.getElementById('quota-local-model-tbody');
      if (body) body.innerHTML = `<tr><td colspan="6" class="empty-state">${t(this.localLoading ? 'data.loading' : 'detail.unavailable')}</td></tr>`;
      return;
    }
    const s = data.summary;
    this.setText('quota-local-requests', fmt(s.total_requests));
    this.setText('quota-local-tokens', hasUsageTokens(s) ? fmtTok(totalUsageTokens(s)) : '—');
    this.setText('quota-local-cost', fmtAggregateCost(s));
    this.setText('quota-local-unknown', fmt(s.unknown_cost_requests));
    this.setText('quota-local-cost-note', costCoverageNote(s));
    AnalyticsModule.renderModelTable(data.models || [], 'quota-local-model-tbody');
  },

  syncRefreshButton() {
    const button = document.getElementById('btn-refresh-quota');
    if (button) button.disabled = this.loading || this.localLoading;
    const billingButton = document.getElementById('btn-fetch-bedrock-billing');
    if (billingButton) billingButton.disabled = this.loading || this.view?.reason === 'aws_billing_disabled';
  },

  render() {
    const isGo = this.provider === 'opencode-go';
    const isOpenRouter = this.provider === 'openrouter';
    const isBedrock = this.provider === 'aws-bedrock';
    const isCommandCode = this.provider === 'commandcode';
    const isClinePass = this.provider === 'cline-pass';
    const isWorkBuddy = this.provider === 'workbuddy';
    const go = document.getElementById('quota-go');
    const openrouter = document.getElementById('quota-openrouter');
    const bedrock = document.getElementById('quota-bedrock');
    const commandcode = document.getElementById('quota-commandcode');
    const clinepass = document.getElementById('quota-cline-pass');
    const workbuddy = document.getElementById('quota-workbuddy');
    const unavailable = document.getElementById('quota-unavailable');
    if (go) go.hidden = !isGo;
    if (openrouter) openrouter.hidden = !isOpenRouter;
    if (bedrock) bedrock.hidden = !isBedrock;
    if (commandcode) commandcode.hidden = !isCommandCode;
    if (clinepass) clinepass.hidden = !isClinePass;
    if (workbuddy) workbuddy.hidden = !isWorkBuddy;
    if (unavailable) unavailable.hidden = isGo || isOpenRouter || isBedrock || isCommandCode || isClinePass || isWorkBuddy;
    this.syncRefreshButton();
    const view = this.view?.provider && this.view.provider !== this.provider ? null : this.view;
    const goSummary = document.getElementById('quota-go-summary');
    if (goSummary) goSummary.hidden = !isGo || view?.accounts?.length !== 1
      || !this.windowsOf(view.accounts[0]).some(item => item.window.has_percent);
    const meta = [];
    if (view?.status) meta.push(t('quota.status.' + view.status));
    if (view?.currency) meta.push(view.currency);
    if (view?.fetched_at) meta.push(t('quota.updated').replace('{time}', fmtTime(view.fetched_at)));
    if (view?.cached) meta.push(t('quota.cached'));
    // The status word is the one line that says whether the account data is
    // trustworthy; colour it so "lookup failed" does not read the same as
    // "retrieved". Loading and an absent view stay neutral.
    //
    // This line is also the quota tab's one live region. The card grids below
    // used to carry aria-live on the containers themselves, and they are
    // rebuilt wholesale every poll (20s) and on every loading-state toggle —
    // a screen reader re-announced the whole quota section over and over.
    // The text only changes when the answer does; the updated time moves on
    // every fresh fetch, so the line is not silent when new data landed, but
    // an identical cached answer stays unchanged and announces nothing.
    const metaEl = document.getElementById('quota-meta');
    if (metaEl) {
      const text = !view && this.loading ? t('data.loading') : meta.join(' · ');
      if (metaEl.textContent !== text) metaEl.textContent = text;
      metaEl.classList.toggle('is-error', view?.status === 'error');
      metaEl.classList.toggle('is-warn', view?.status === 'partial');
    }
    this.setText('quota-source', view?.source ? t('quota.source.' + view.source) : '');
    this.setText('quota-endpoint', view?.endpoint ? t('quota.endpoint').replace('{url}', view.endpoint) : '');
    const error = document.getElementById('quota-error');
    if (error) {
      const showError = !this.accountError;
      if (error.hidden !== showError) error.hidden = showError;
      const errorText = this.accountError ? t('quota.loadFail') + ': ' + this.accountError : '';
      if (error.textContent !== errorText) error.textContent = errorText;
    }
    const links = document.getElementById('quota-links');
    if (links) {
      const labels = {docs:'commandcode.docs', usage:'commandcode.usage', billing:'commandcode.billing', keys:'commandcode.keys'};
      const linksHtml = (view?.links || []).filter(link => labels[link.kind] && /^https?:\/\//i.test(link.url)).map(link =>
        `<a class="btn btn-small" href="${escapeHtml(link.url)}" target="_blank" rel="noopener noreferrer">${t(labels[link.kind])}</a>`).join('');
      if (links.innerHTML !== linksHtml) links.innerHTML = linksHtml;
      if (links.hidden !== !linksHtml) links.hidden = !linksHtml;
    }
    if (!isGo) {
      this.clearSummary();
      this.renderModelLimits({});
      if (isOpenRouter) {
        this.renderOpenRouter(view);
        return;
      }
      if (isBedrock) {
        this.renderBedrockBilling(view);
        return;
      }
      if (isCommandCode) {
        this.renderCommandCode(view);
        this.tickCountdowns();
        return;
      }
      if (isClinePass) {
        this.renderClinePass(view);
        this.tickCountdowns();
        return;
      }
      if (isWorkBuddy) {
        this.renderWorkBuddy(view);
        return;
      }
      this.setText('quota-unavailable-title', t('quota.notRetrieved').replace('{provider}', PROVIDERS[this.provider]?.name || this.provider));
      this.setText('quota-unavailable-note', !view && this.loading ? t('data.loading')
        : this.accountError ? t('detail.unavailable')
        : view?.reason ? t('quota.reason.' + view.reason) : t('quota.providerUnavailable'));
      return;
    }
    const root = document.getElementById('quota-accounts');
    if (!root) return;
    if (!view) {
      if (this.accountError) this.renderError(this.accountError);
      else {
        root.innerHTML = `<div class="quota-notice">${t(this.loading ? 'data.loading' : 'detail.unavailable')}</div>`;
        this.clearSummary();
        this.renderModelLimits({});
      }
      return;
    }

    if (view.error) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(view.error)}</span></div>`;
      this.clearSummary();
      this.renderModelLimits(view);
      return;
    }
    const accounts = view.accounts || [];
    if (!accounts.length) {
      root.innerHTML = `<div class="quota-notice"><strong>${t('quota.noKey')}</strong><span>${t('quota.noKeyHint')}</span></div>`;
      this.clearSummary();
      this.renderModelLimits(view);
      return;
    }
    const accountsHtml = accounts.map(account => this.renderAccount(account)).join('') +
      `<div class="quota-index-lag-notice">
        <svg width="16" height="16" fill="currentColor" aria-hidden="true"><path d="M8 1a7 7 0 100 14A7 7 0 008 1zm0 3a1 1 0 011 1v3.586l1.707 1.707a1 1 0 01-1.414 1.414l-2-2A1 1 0 017 9V5a1 1 0 011-1z"/></svg>
        <span>${t('quota.indexLagNotice')}</span>
      </div>`;
    // Rebuilt on every 20s poll and on every loading toggle; an identical
    // answer must not replace the cards (the countdown nodes inside them are
    // re-read by tickCountdowns right after, and replacing them drops any
    // text selection a reader made in the quota figures).
    if (root.innerHTML !== accountsHtml) root.innerHTML = accountsHtml;
    this.renderSummary(accounts);
    this.tickCountdowns();
    this.renderModelLimits(view);
  },

  renderError(message) {
    const root = document.getElementById('quota-accounts');
    if (root) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(message)}</span></div>`;
    }
    this.clearSummary();
    this.renderModelLimits({});
  },

  renderBedrockBilling(view) {
    const root = document.getElementById('quota-bedrock-body');
    if (!root) return;
    if (view?.error) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert">${escapeHtml(view.error)}</div>`;
      return;
    }
    const data = view?.bedrock_billing;
    if (!data || data.total_cost == null) {
      root.innerHTML = `<div class="quota-notice">${escapeHtml(t(!view ? (this.loading ? 'data.loading' : 'detail.unavailable')
        : view.reason ? 'quota.reason.' + view.reason : 'quota.reason.aws_billing_no_data'))}</div>`;
      return;
    }
    if (!Number.isFinite(data.total_cost) || !/^[A-Z]{3}$/.test(data.currency || '') || !Array.isArray(data.daily) || !Array.isArray(data.services)) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert">${t('data.invalid')}</div>`;
      return;
    }
    const money = new Intl.NumberFormat(currentLang === 'zh' ? 'zh-CN' : 'en-US', {style:'currency',currency:data.currency,maximumFractionDigits:8});
    const formatCost = value => Number.isFinite(value) ? escapeHtml(data.currency === 'USD' ? fmtCost(value) : money.format(value)) : '—';
    const status = estimated => t(estimated ? 'aws.billingEstimated' : 'aws.billingReported');
    root.innerHTML = `<dl class="quota-figures">
      <div><dt>${t('aws.billingTotal')}</dt><dd>${formatCost(data.total_cost)}</dd></div>
      <div><dt>${t('aws.billingAccount')}</dt><dd>${escapeHtml(data.linked_account_id)}</dd></div>
      <div><dt>${t('aws.billingPeriod')}</dt><dd>${escapeHtml(data.start_date)} → ${escapeHtml(data.end_date)}</dd></div>
    </dl><p class="page-meta">${escapeHtml(status(data.estimated))} · ${escapeHtml(data.currency)}</p>
    <p class="page-meta">${t('aws.billingServices')}: ${data.services.map(escapeHtml).join(' · ')}</p>
    <div class="analytics-table-scroll"><table class="analytics-table"><thead><tr><th>${t('analytics.day')} (UTC)</th><th>${t('analytics.cost')} (${escapeHtml(data.currency)})</th><th>${t('th.status')}</th></tr></thead><tbody>
      ${data.daily.map(row => `<tr><td>${escapeHtml(row.date)}</td><td>${formatCost(row.cost)}</td><td>${escapeHtml(status(row.estimated))}</td></tr>`).join('')}
    </tbody></table></div>`;
  },

  renderOpenRouter(view) {
    const creditsRoot = document.getElementById('quota-openrouter-credits');
    const heading = `<h2 class="section-heading">${t('openrouter.accountCredits')}</h2>`;
    const credits = view?.credits;
    if (creditsRoot) {
      if (view?.credits_status === 'available' && Number.isFinite(credits?.total_credits) && Number.isFinite(credits?.total_usage)) {
        creditsRoot.innerHTML = heading + `<dl class="quota-figures">
          <div><dt>${t('openrouter.totalCredits')}</dt><dd>${fmtCost(credits.total_credits)}</dd></div>
          <div><dt>${t('openrouter.totalUsage')}</dt><dd>${fmtCost(credits.total_usage)}</dd></div>
          <div><dt>${t('openrouter.balance')}</dt><dd>${fmtCost(credits.total_credits - credits.total_usage)}</dd></div>
        </dl><p class="page-meta">${escapeHtml(view.credits_endpoint || '')}</p>`;
      } else if (view?.credits_status === 'error' || view?.credits_status === 'available') {
        creditsRoot.innerHTML = heading + `<div class="quota-notice is-error" role="alert"><strong>${t('openrouter.creditsFail')}</strong><span>${escapeHtml(view.credits_error || t('data.invalid'))}</span></div>`;
      } else {
        creditsRoot.innerHTML = heading + `<div class="quota-notice">${t(!view ? (this.loading ? 'data.loading' : 'detail.unavailable')
          : view.credits_status === 'not_configured' ? 'openrouter.noManagementKey' : 'detail.unavailable')}</div>`;
      }
    }
    const root = document.getElementById('quota-openrouter-accounts');
    if (!root) return;
    if (!view) {
      root.innerHTML = `<div class="quota-notice">${t(this.loading ? 'data.loading' : 'detail.unavailable')}</div>`;
    } else if (view.error) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(view.error)}</span></div>`;
    } else if (!view.accounts?.length) {
      root.innerHTML = `<div class="quota-notice"><strong>${t('quota.noProviderKey').replace('{provider}', 'OpenRouter')}</strong><span>${t('quota.noProviderKeyHint')}</span></div>`;
    } else {
      root.innerHTML = view.accounts.map(account => this.renderOpenRouterAccount(account)).join('');
    }
  },

  renderOpenRouterAccount(account) {
    const head = `<div class="quota-account-head"><span class="quota-key">${t('quota.keyLabel')} <code>${escapeHtml(account.key_hint || '—')}</code></span></div>`;
    const data = account.openrouter;
    if (account.error || !data || !Number.isFinite(data.usage) || (data.limit !== null && !Number.isFinite(data.limit))) {
      return `<section class="quota-account analytics-section">${head}<div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(account.error || t('data.invalid'))}</span></div></section>`;
    }
    const yesNo = value => value === true ? t('quota.yes') : value === false ? t('quota.no') : '—';
    const fields = [
      ['openrouter.limit', data.limit === null ? t('openrouter.noLimit') : fmtCost(data.limit)],
      ['openrouter.limitRemaining', fmtCost(data.limit_remaining)],
      ['openrouter.limitReset', data.limit_reset ?? '—'],
      ['openrouter.includeByok', yesNo(data.include_byok_in_limit)],
      ['openrouter.freeTier', yesNo(data.is_free_tier)],
      ['openrouter.expires', data.expires_at ?? '—'],
    ];
    const periods = [
      ['perf.allTime', 'usage', 'byok_usage'],
      ['analytics.day', 'usage_daily', 'byok_usage_daily'],
      ['quota.weekly', 'usage_weekly', 'byok_usage_weekly'],
      ['quota.monthly', 'usage_monthly', 'byok_usage_monthly'],
    ];
    // Balance and burn rate both come from this key's own figures: limit_remaining
    // is what is left of this key's cap, and usage_monthly is what this key spent.
    // A key with no cap has no balance to run down, so no runway is shown.
    const monthlyUsage = Number(data.usage_monthly);
    const runway = data.limit_remaining !== null && Number.isFinite(monthlyUsage)
      ? runwayDays(data.limit_remaining, monthlyUsage, 30) : null;
    const runwayField = runway == null ? [] : [[
      t('openrouter.runway'),
      `${fmtRunway(runway)} · ${t('openrouter.runwayBasis')}`,
    ]];
    return `<section class="quota-account analytics-section">${head}
      <dl class="quota-figures">${fields.map(([label, value]) => `<div><dt>${t(label)}</dt><dd>${escapeHtml(value)}</dd></div>`).join('')}
        ${runwayField.map(([label, value]) => `<div><dt>${escapeHtml(label)}</dt><dd>${escapeHtml(value)}</dd></div>`).join('')}</dl>
      <div class="analytics-table-scroll"><table class="analytics-table"><thead><tr><th>${t('analytics.period')}</th><th>${t('openrouter.usage')}</th><th>${t('openrouter.byokUsage')}</th></tr></thead>
        <tbody>${periods.map(([label, usage, byok]) => `<tr><td>${t(label)}</td><td>${fmtCost(data[usage])}</td><td>${fmtCost(data[byok])}</td></tr>`).join('')}</tbody>
      </table></div>
    </section>`;
  },

  renderCommandCode(view) {
    const root = document.getElementById('quota-commandcode-accounts');
    if (!root) return;
    if (!view) {
      root.innerHTML = `<div class="quota-notice">${t(this.loading ? 'data.loading' : 'detail.unavailable')}</div>`;
    } else if (view.error) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert">${escapeHtml(view.error)}</div>`;
    } else if (!view.accounts?.length) {
      root.innerHTML = `<div class="quota-notice"><strong>${t('quota.noProviderKey').replace('{provider}', 'CommandCode')}</strong><span>${t('quota.noProviderKeyHint')}</span></div>`;
    } else {
      root.innerHTML = view.accounts.map(account => this.renderCommandCodeAccount(account)).join('');
    }
  },

  renderCommandCodeAccount(account) {
    const head = `<div class="quota-account-head"><span class="quota-key">${t('quota.keyLabel')} <code>${escapeHtml(account.key_hint || '—')}</code></span></div>`;
    const data = account.commandcode;
    // A failed account renders through the same shell as a healthy one: the
    // card head, then one bordered block holding the message. The analytics
    // section class it used before brought its own border and bottom margin,
    // so a failing key sat at a different height and wore a different frame
    // than the key beside it.
    const error = message => `<section class="quota-account commandcode-account">${head}
      <div class="commandcode-panels">
        <section class="commandcode-block"><div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(message)}</span></div></section>
      </div></section>`;
    if (account.error || !data) return error(account.error || t('data.invalid'));
    const figures = rows => `<dl class="quota-figures">${rows.map(([label, value]) => `<div><dt>${t(label)}</dt><dd>${escapeHtml(value)}</dd></div>`).join('')}</dl>`;
    const section = (title, content, className = '') => `<section class="commandcode-block ${className}"><h3 class="section-heading">${t(title)}</h3>${content}</section>`;
    const utc = value => {
      const date = value ? new Date(value) : null;
      return date && Number.isFinite(date.getTime()) ? date.toISOString().replace('T', ' ').replace('.000Z', ' UTC') : '—';
    };
    let credits = error(data.credits_error || t('detail.unavailable'));
    if (data.credits) {
      const balance = data.credits.credits;
      credits = '<div class="commandcode-credit-values">' + figures([
        ['commandcode.monthlyCredits', fmtCost(balance?.monthlyCredits)],
        ['commandcode.freeCredits', fmtCost(balance?.freeCredits)],
        ['commandcode.purchasedCredits', fmtCost(balance?.purchasedCredits)],
      ]) + `</div><p class="page-meta">${t('commandcode.monthlyLimitUnknown')}</p>`;
      const limits = data.credits.windowLimits;
      const windows = [['quota.rolling5h', limits?.fiveHour], ['quota.weekly', limits?.weekly]].filter(([, window]) => window);
      credits += `<h4 class="section-heading">${t('commandcode.windowLimits')}</h4>`;
      if (windows.length) {
        credits += `<div class="commandcode-windows">${windows.map(([label, window]) => {
          const percent = Number.isFinite(window.used) && Number.isFinite(window.cap) && window.cap > 0 ? window.used / window.cap * 100 : null;
          const level = window.exceeded ? 'crit' : percent == null ? 'ok' : this.levelOf(percent);
          const reset = Number.isFinite(window.resetAt) && window.resetAt > 0 ? window.resetAt : null;
          return `<div class="commandcode-window level-${level}"><div class="commandcode-window-heading"><strong>${t(label)}</strong><span>${fmtCost(window.used)} / ${fmtCost(window.cap)}${percent == null ? '' : ` · ${percent.toFixed(1)}%`}</span></div>
            ${percent == null ? '' : `<progress max="100" value="${Math.min(100, Math.max(0, percent))}" aria-label="${t(label)}"></progress>`}
            ${window.exceeded ? `<span class="quota-badge is-crit">${t('quota.exhausted')}</span>` : ''}
            <span class="quota-reset"${reset == null ? '' : ` data-deadline="${reset}"`}>${t('quota.resetUnknown')}</span></div>`;
        }).join('')}</div>`;
      } else {
        credits += `<p class="page-meta">${t(limits?.limited === false ? 'commandcode.noWindowLimits' : 'detail.unavailable')}</p>`;
      }
    }
    const sub = data.subscription;
    const subscription = data.subscription_error ? error(data.subscription_error) : sub ? figures([
      ['quota.plan', sub.planId], ['th.status', sub.status],
      ['commandcode.billingPeriod', `${utc(sub.currentPeriodStart)} → ${utc(sub.currentPeriodEnd)}`],
      ['commandcode.cancelAtEnd', sub.cancelAtPeriodEnd === true ? t('quota.yes') : sub.cancelAtPeriodEnd === false ? t('quota.no') : '—'],
    ]) : `<p class="page-meta">${t('commandcode.noSubscription')}</p>`;
    const usage = data.usage;
    const summary = data.usage_error ? error(data.usage_error) : usage ? figures([
      ['commandcode.usagePeriod', usage.periodBasis === 'billing-period' ? t('commandcode.billingPeriodScope') : usage.periodBasis || '—'],
      ['commandcode.requests', fmt(usage.totalCount)], ['metric.success', fmt(usage.completedCount)], ['metric.failed', fmt(usage.failedCount)],
      ['analytics.inputTokens', fmt(usage.totalTokensIn)], ['analytics.outputTokens', fmt(usage.totalTokensOut)],
      ['analytics.totalTokens', fmt(usage.totalTokens)], ['commandcode.usageCredits', fmtCost(usage.totalCredits)],
      ['commandcode.officialCost', fmtCost(usage.totalCost)],
    ]) : `<p class="page-meta">${t('detail.unavailable')}</p>`;
    // The account's count and this instance's count describe different things,
    // so they are shown as two blocks with their difference named rather than
    // merged into one number.
    const ledger = account.ledger ? figures([
      ['commandcode.ledgerRequests', fmt(account.ledger.requests)],
      ['commandcode.ledgerCost', fmtAggregateCost(account.ledger)],
      ...(usage && usage.totalCount != null
        ? [['commandcode.ledgerGap', `${fmt(Math.max(0, usage.totalCount - account.ledger.requests))} · ${t('commandcode.ledgerHint')}`]]
        : []),
    ]) + `<p class="page-meta">${escapeHtml(costCoverageNote(account.ledger))}</p>` : '';
    return `<section class="quota-account commandcode-account">${head}<div class="commandcode-panels">${section('commandcode.credits', credits, 'commandcode-credits')}${section('quota.plan', subscription)}${section('commandcode.usageSummary', summary)}${ledger ? section('commandcode.ledger', ledger, 'commandcode-ledger') : ''}</div></section>`;
  },

  // ClinePass shows percentages, not money: it is a flat monthly plan billed
  // against reference rates, so the platform reports only how much of each
  // window is used. There is deliberately no local-ledger block here, unlike
  // CommandCode: a local cost figure and the platform's percentage would both
  // be estimates of the same consumption rather than two independent accounts.
  renderClinePass(view) {
    const root = document.getElementById('quota-cline-pass-accounts');
    if (!root) return;
    if (!view) {
      root.innerHTML = `<div class="quota-notice">${t(this.loading ? 'data.loading' : 'detail.unavailable')}</div>`;
    } else if (view.error) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert">${escapeHtml(view.error)}</div>`;
    } else if (!view.accounts?.length) {
      root.innerHTML = `<div class="quota-notice"><strong>${t('quota.noProviderKey').replace('{provider}', 'ClinePass')}</strong><span>${t('quota.noProviderKeyHint')}</span></div>`;
    } else {
      root.innerHTML = view.accounts.map(account => this.renderClinePassAccount(account)).join('');
    }
  },

  // The platform's percentage is the figure of record and stays the headline.
  // The plan endpoint also publishes what each window is a percentage *of*, so
  // this renders the remaining amount as a quiet supplement underneath. It is
  // omitted entirely when the plan reported no ceiling rather than guessed from
  // the percentage, which would invent a number the platform never stated.
  clinePassAmount(window, percent) {
    const limit = Number.isFinite(window.limit_usd) ? window.limit_usd : null;
    if (limit == null || limit <= 0 || percent == null) return '';
    const left = Math.max(0, limit * (1 - percent / 100));
    const text = t('clinepass.remaining')
      .replace('{left}', fmtCost(left))
      .replace('{limit}', fmtCost(limit));
    return `<span class="commandcode-window-amount">${escapeHtml(text)}</span>`;
  },

  renderClinePassAccount(account) {
    const head = `<div class="quota-account-head"><span class="quota-key">${t('quota.keyLabel')} <code>${escapeHtml(account.key_hint || '—')}</code></span></div>`;
    const data = account.cline_pass;
    // A failed account renders through the same shell as a healthy one: the
    // card head, then one bordered block holding the message. The analytics
    // section class it used before brought its own border and bottom margin,
    // so a failing key sat at a different height and wore a different frame
    // than the key beside it.
    const error = message => `<section class="quota-account commandcode-account">${head}
      <div class="commandcode-panels commandcode-panels-single">
        <section class="commandcode-block"><div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(message)}</span></div></section>
      </div></section>`;
    if (account.error || !data) return error(account.error || t('data.invalid'));
    const windows = (data.windows || []).map(window => {
      const percent = Number.isFinite(window.percent_used) ? window.percent_used : null;
      const level = percent == null ? 'ok' : this.levelOf(percent);
      const reset = window.resets_at ? new Date(window.resets_at) : null;
      const deadline = reset && Number.isFinite(reset.getTime()) ? reset.getTime() : null;
      // The platform names its windows (five_hour, weekly, monthly) and may add
      // one, so a window with no translated label falls back to the raw type
      // rather than rendering an empty heading.
      const label = t('clinepass.window.' + window.type);
      const name = label === 'clinepass.window.' + window.type ? window.type : label;
      return `<div class="commandcode-window level-${level}">
        <div class="commandcode-window-heading"><strong>${escapeHtml(name)}</strong><span>${percent == null ? '—' : `${percent.toFixed(1)}%`}</span></div>
        ${percent == null ? '' : `<progress max="100" value="${Math.min(100, Math.max(0, percent))}" aria-label="${escapeHtml(name)}"></progress>`}
        ${this.clinePassAmount(window, percent)}
        <span class="quota-reset"${deadline == null ? '' : ` data-deadline="${deadline}"`}>${deadline == null ? t('quota.resetUnknown') : ''}</span></div>`;
    }).join('');
    return `<section class="quota-account commandcode-account">${head}
      <div class="commandcode-panels commandcode-panels-single">
        <section class="commandcode-block commandcode-credits"><h3 class="section-heading">${t('clinepass.windows')}</h3>
          <div class="commandcode-windows">${windows}</div>
          <p class="page-meta">${t('clinepass.percentNote')}</p>
        </section>
      </div></section>`;
  },

  renderWorkBuddy(view) {
    const root = document.getElementById('quota-workbuddy-accounts');
    if (!root) return;
    if (!view) {
      root.innerHTML = `<div class="quota-notice">${t(this.loading ? 'data.loading' : 'detail.unavailable')}</div>`;
    } else if (view.error) {
      root.innerHTML = `<div class="quota-notice is-error" role="alert">${escapeHtml(view.error)}</div>`;
    } else if (!view.accounts?.length) {
      root.innerHTML = `<div class="quota-notice"><strong>${t('quota.noProviderKey').replace('{provider}', 'WorkBuddy')}</strong><span>${t('quota.noProviderKeyHint')}</span></div>`;
    } else {
      root.innerHTML = view.accounts.map(account => this.renderWorkBuddyAccount(account)).join('');
    }
  },

  renderWorkBuddyAccount(account) {
    const head = `<div class="quota-account-head"><span class="quota-key">${t('quota.keyLabel')} <code>${escapeHtml(account.key_hint || '—')}</code></span></div>`;
    const error = message => `<div class="quota-notice is-error" role="alert">${escapeHtml(message)}</div>`;
    const data = account.workbuddy;
    if (account.error || !data) return `<section class="quota-account analytics-section">${head}${error(account.error || t('data.invalid'))}</section>`;
    const table = (labels, rows) => `<div class="analytics-table-scroll"><table class="analytics-table workbuddy-table"><thead><tr>${labels.map(label => `<th scope="col">${t(label)}</th>`).join('')}</tr></thead><tbody>${rows}</tbody></table></div>`;
    const facts = rows => `<dl class="quota-figures">${rows.map(([label, value]) => `<div><dt>${t(label)}</dt><dd>${value}</dd></div>`).join('')}</dl>`;
    const credits = row => row?.credit_samples > 0 ? fmtDecimal(row.credits) : '—';
    const overview = data.overview;
    let pool = error(data.overview_error || t('data.invalid'));
    if (overview) {
      const rows = (overview.accounts || []).map((entry, i) => {
        const unlimited = entry.credits_total === -1;
        const state = entry.disabled ? 'disabled' : entry.paused ? 'paused' : entry.cooling ? 'cooling' : entry.reserve_blocked ? 'reserve' : 'ready';
        // Remaining credits against the ceiling as a bar: the raw numbers are
        // in the columns beside it, so the bar only has to show the shape at a
        // glance (which account is running low). An unknown or unlimited
        // ceiling has no ratio to draw and renders an em dash instead.
        const known = !unlimited && entry.credits_total > 0 && entry.credits != null;
        const pct = known ? Math.max(0, Math.min(100, Number(entry.credits) / Number(entry.credits_total) * 100)) : null;
        const bar = pct == null ? '' : `<span class="workbuddy-credit-bar" aria-hidden="true"><i${pct <= 25 ? ' class="is-low"' : ''} style="width:${pct.toFixed(1)}%"></i></span>`;
        return `<tr><th scope="row">${t('workbuddy.account').replace('{n}', i + 1)}</th><td>${escapeHtml(entry.realm || '—')}</td><td>${t('workbuddy.' + state)}</td><td>${unlimited ? t('workbuddy.unlimited') : fmtDecimal(entry.credits)}</td><td>${unlimited ? t('workbuddy.unlimited') : entry.credits_total > 0 ? fmtDecimal(entry.credits_total) : '—'}</td><td>${bar}</td></tr>`;
      }).join('');
      const stamp = overview.balance_refreshed_at;
      const refreshed = stamp && !stamp.startsWith('0001-') ? `${fmtDate(stamp)} ${fmtTime(stamp)}` : '—';
      pool = `<h4>${t('workbuddy.overviewMetrics')}</h4>` + `<div class="metric-band metric-grid workbuddy-metrics">${[['total','total'], ['healthy','healthy'], ['cooling','cooling'], ['disabled','disabled'], ['paused','paused'], ['in_flight_full','full']].map(([key, label]) => `<div class="metric-cell"><div class="metric-label">${t('workbuddy.' + label)}</div><div class="metric-value">${fmt(overview[key])}</div></div>`).join('')}</div>`
        + `<p class="page-meta">${escapeHtml(t('workbuddy.snapshotNote').replace('{time}', refreshed).replace('{seconds}', fmt(overview.balance_refresh_sec)))}</p>`
        + (rows ? table(['workbuddy.pool','workbuddy.realm','th.status','workbuddy.balance','workbuddy.ceiling','workbuddy.balanceBar'], rows) : `<p class="quota-notice">${t('workbuddy.noAccounts')}</p>`);
    }
    const usage = data.usage;
    let usageHTML = error(data.usage_error || t('data.invalid'));
    if (usage) {
      const total = usage.totals;
      const metrics = [['workbuddy.attempts', fmt(total.requests)], ['workbuddy.errors', fmt(total.errors)], ['analytics.totalTokens', fmt(total.total_tokens)], ['workbuddy.credits', credits(total)]];
      usageHTML = `<h4>${t('workbuddy.usageMetrics')}</h4>` + `<div class="metric-band metric-grid workbuddy-metrics">${metrics.map(([label, value]) => `<div class="metric-cell"><div class="metric-label">${t(label)}</div><div class="metric-value">${value}</div></div>`).join('')}</div>`
        + `<p class="page-meta">${t('workbuddy.usageNote')}</p>`
        + facts([['workbuddy.prompt', fmt(total.prompt_tokens)], ['workbuddy.output', fmt(total.completion_tokens)], ['workbuddy.cache', `${fmt(total.cache_hit_tokens)} / ${fmt(total.cache_miss_tokens)}`], ['workbuddy.creditSamples', fmt(total.credit_samples)], ['workbuddy.latency', total.avg_latency_ms > 0 ? fmt(total.avg_latency_ms) : '—'], ['workbuddy.tps', total.avg_tokens_per_second > 0 ? fmtGenerationThroughput(total.avg_tokens_per_second) : '—']])
        + `<p class="page-meta">${t('workbuddy.creditNote')}</p>`;
      if (total.requests === 0) usageHTML += `<p class="quota-notice">${t('workbuddy.noUsage')}</p>`;
      const modelRows = (usage.by_model || []).map(row => `<tr><th scope="row">${escapeHtml(row.key)}</th><td>${fmt(row.requests)}</td><td>${fmt(row.errors)}</td><td>${fmt(row.total_tokens)}</td><td>${credits(row)}</td><td>${fmt(row.credit_samples)}</td></tr>`).join('');
      if (modelRows) usageHTML += table(['quota.model','workbuddy.attempts','workbuddy.errors','analytics.totalTokens','workbuddy.credits','workbuddy.creditSamples'], modelRows);
      const series = usage.series || [];
      if (series.length) {
        const max = Math.max(1, ...series.map(row => row.total_tokens));
        const bars = series.map(row => `<div class="daily-bar"><span class="daily-bar-value">${fmtTok(row.total_tokens)}</span><div class="daily-bar-fill" style="height:${row.total_tokens / max * 80}px" title="${escapeHtml(row.t)} · ${fmt(row.total_tokens)}"></div><span class="daily-bar-label">${escapeHtml(row.t.slice(11))}</span></div>`).join('');
        const hourlyRows = series.map(row => `<tr><th scope="row">${escapeHtml(row.t.replace('T', ' '))}:00</th><td>${fmt(row.requests)}</td><td>${fmt(row.errors)}</td><td>${fmt(row.total_tokens)}</td><td>${credits(row)}</td></tr>`).join('');
        usageHTML += `<h4>${t('workbuddy.trend')}</h4><div class="analytics-table-scroll"><div class="daily-bars workbuddy-bars" aria-hidden="true">${bars}</div></div><p class="page-meta">${t('workbuddy.trendNote')}</p><details class="workbuddy-hourly"><summary>${t('workbuddy.hourDetails')}</summary>${table(['th.time','workbuddy.attempts','workbuddy.errors','analytics.totalTokens','workbuddy.credits'], hourlyRows)}</details>`;
      }
      usageHTML += `<p class="page-meta">${escapeHtml(t('quota.updated').replace('{time}', fmtTime(usage.generated)))}</p>`;
    }
    return `<section class="quota-account analytics-section workbuddy-account">${head}<h3>${t('workbuddy.pool')}</h3>${pool}<h3>${t('workbuddy.usage').replace('{hours}', usage?.hours || '24')}</h3>${usageHTML}</section>`;
  },

  renderAccount(account) {
    const head = `<div class="quota-account-head">${account.key_hint ? `<span class="quota-key">${t('quota.keyLabel')} <code>${escapeHtml(account.key_hint)}</code></span>` : ''}${account.report?.plan ? `<span class="quota-account-plan">${escapeHtml(account.report.plan)}</span>` : ''}</div>`;
    if (account.error) {
      return `<section class="quota-account">${head}
        <div class="quota-notice is-error" role="alert"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(account.error)}</span></div>
      </section>`;
    }
    const windows = this.windowsOf(account);
    if (!windows.length) {
      return `<section class="quota-account">${head}
        <div class="quota-notice is-error"><strong>${t('quota.loadFail')}</strong><span>${escapeHtml(t('quota.resetUnknown'))}</span></div>
      </section>`;
    }
    return `<section class="quota-account">${head}
      <div class="quota-window-grid">${windows.map(item => this.renderWindow(item)).join('')}</div>
    </section>`;
  },

  renderWindow(item) {
    const w = item.window;
    const used = w.has_percent ? Math.min(100, Math.max(0, Number(w.used_percent))) : null;
    const left = used != null ? 100 - used : null;
    const level = used != null ? ' level-' + this.levelOf(used) : '';
    const offset = left != null ? QUOTA_RING_LENGTH * (1 - left / 100) : QUOTA_RING_LENGTH;
    const deadline = this.deadlineOf(w, item.fetchedAt);
    const limit = w.limit_dollars != null ? Number(w.limit_dollars) : null;
    const usedDollars = w.used_dollars != null ? Number(w.used_dollars) : null;
    const leftDollars = limit != null && usedDollars != null ? Math.max(0, limit - usedDollars) : null;
    const badge = used != null && used >= 100
      ? `<span class="quota-badge is-crit">${t('quota.exhausted')}</span>`
      : (w.status && w.status !== 'ok' ? `<span class="quota-badge is-warn">${escapeHtml(w.status)}</span>` : '');

    return `<article class="quota-card${level}">
      <header class="quota-card-head">
        <span class="quota-card-label">${t(item.label)}</span>
        ${badge}
      </header>
      <div class="quota-gauge">
        <svg viewBox="0 0 128 128" aria-hidden="true">
          <circle class="quota-gauge-track" cx="64" cy="64" r="${QUOTA_RING_RADIUS}"></circle>
          <circle class="quota-gauge-fill" cx="64" cy="64" r="${QUOTA_RING_RADIUS}"
                  stroke-dasharray="${QUOTA_RING_LENGTH.toFixed(2)}" stroke-dashoffset="${offset.toFixed(2)}"></circle>
        </svg>
        <div class="quota-gauge-center">
          <strong>${left != null ? `${left.toFixed(left >= 10 ? 0 : 1)}<span class="quota-unit">%</span>` : '—'}</strong>
          <span>${t('quota.leftShort')}</span>
        </div>
      </div>
      <dl class="quota-figures">
        <div><dt>${t('quota.used')}</dt><dd>${usedDollars != null ? fmtCost(usedDollars) : '—'}</dd></div>
        <div><dt>${t('quota.limit')}</dt><dd>${limit != null ? fmtCost(limit) : '—'}</dd></div>
        <div><dt>${t('quota.left')}</dt><dd class="quota-figure-strong">${leftDollars != null ? fmtCost(leftDollars) : '—'}</dd></div>
      </dl>
      <footer class="quota-card-foot">
        <span class="quota-reset"${deadline != null ? ` data-deadline="${deadline}"` : ''}>${deadline != null ? '' : t('quota.resetUnknown')}</span>
        ${w.percent_derived ? `<span class="quota-derived" title="${t('quota.derived')}">${t('quota.derived')}</span>` : ''}
      </footer>
    </article>`;
  },

  renderSummary(accounts) {
    let tightest = null;
    let nextReset = null;
    let plan = '';
    accounts.forEach(account => {
      if (account.report?.plan) plan = account.report.plan;
      this.windowsOf(account).forEach(item => {
        if (item.window.has_percent) {
          const used = Number(item.window.used_percent);
          if (!tightest || used > Number(tightest.window.used_percent)) tightest = item;
        }
        const deadline = this.deadlineOf(item.window, item.fetchedAt);
        if (deadline != null && (nextReset == null || deadline < nextReset.deadline)) {
          nextReset = { deadline, label: item.label };
        }
      });
    });

    const bottleneck = document.getElementById('quota-bottleneck');
    if (tightest) {
      const used = Math.min(100, Math.max(0, Number(tightest.window.used_percent || 0)));
      const limit = tightest.window.limit_dollars != null ? Number(tightest.window.limit_dollars) : null;
      const usedDollars = tightest.window.used_dollars != null ? Number(tightest.window.used_dollars) : null;
      const leftDollars = limit != null && usedDollars != null ? Math.max(0, limit - usedDollars) : null;
      if (bottleneck) bottleneck.className = 'metric-value quota-level-' + this.levelOf(used);
      this.setText('quota-bottleneck', t(tightest.label));
      this.setText('quota-bottleneck-note', `${used.toFixed(1)}% ${t('quota.used').toLowerCase()}`);
      this.setText('quota-remaining', leftDollars != null ? fmtCost(leftDollars) : `${(100 - used).toFixed(1)}%`);
      this.setText('quota-remaining-note', limit != null ? `${t('quota.limit')} ${fmtCost(limit)}` : '');
    } else {
      this.clearSummary();
    }

    const resetEl = document.getElementById('quota-next-reset');
    if (resetEl) {
      if (nextReset) {
        resetEl.dataset.deadline = String(nextReset.deadline);
        this.setText('quota-next-reset-note', `${t(nextReset.label)} · ${t('quota.resetsAtTime').replace('{time}', new Date(nextReset.deadline).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }))}`);
      } else {
        delete resetEl.dataset.deadline;
        resetEl.textContent = '--';
        this.setText('quota-next-reset-note', t('quota.resetUnknown'));
      }
    }
    this.setText('quota-plan', plan || 'OpenCode Go');
    const keyCount = Number(accounts.length || 0);
    this.setText('quota-plan-note', (keyCount === 1 ? t('quota.keyCountOne') : t('quota.keyCount')).replace('{n}', keyCount));
  },

  // Model costs come from this instance's Go ledger; account gauges above
  // remain authoritative for account usage. Missing rows are never free usage.
  renderModelLimits(view) {
    const root = document.getElementById('quota-model-limits');
    if (!root) return;
    if (view.model_usage_error) {
      const errorHtml = `<div class="quota-notice is-error" role="alert"><strong>${t('quota.localUsageFail')}</strong><span>${escapeHtml(view.model_usage_error)}</span></div>`;
      if (root.innerHTML !== errorHtml) root.innerHTML = errorHtml;
      return;
    }
    const ml = view.model_limits;
    const rows = view.model_usage || (ml?.models || []).map(m => ({
      model: m.model,
      used_usd: null,
      allowance_usd: m.allowance_usd,
      percent: null,
    }));
    if (!rows.length) {
      if (root.innerHTML !== '') root.innerHTML = '';
      return;
    }
    const body = rows.map(m => `<tr>
        <td>${escapeHtml(m.model)}</td>
        <td class="quota-model-number" title="${escapeHtml(costCoverageNote(m))}">${fmtAggregateCost({...m, cost_usd:m.used_usd})}</td>
        <td class="quota-model-number">${m.allowance_usd != null ? fmtCost(m.allowance_usd) : '—'}</td>
        <td class="quota-model-number">${m.percent != null ? Number(m.percent).toFixed(1) + '%' : '—'}</td>
      </tr>`).join('');
    const totals = {
      requests: rows.reduce((sum, m) => sum + Number(m.requests || 0), 0),
      unknown_cost_requests: rows.reduce((sum, m) => sum + Number(m.unknown_cost_requests || 0), 0),
      cost_usd: rows.every(m => m.used_usd != null) ? rows.reduce((sum, m) => sum + Number(m.used_usd), 0) : null,
    };
    const poolPercent = rows.every(m => m.percent != null) ? rows.reduce((sum, m) => sum + Number(m.percent), 0) : null;
    const accountNotice = (view.accounts || []).length > 1 ? `<p class="quota-disclaimer">${t('quota.multiKeyUsage')}</p>` : '';
    const limitsHtml = `${accountNotice}<div class="quota-model-head">
        <span class="quota-model-title">${t('quota.modelLimits')}</span>
        <span class="quota-model-meta">${t('quota.modelLimitsNote').replace('{time}', ml?.fetched_at ? fmtTime(ml.fetched_at) : '—')}</span>
      </div>
      <div class="analytics-table-scroll quota-model-scroll">
        <table class="analytics-table quota-model-table">
          <thead><tr><th>${t('quota.model')}</th><th class="quota-model-number">${t('quota.modelUsed')}</th><th class="quota-model-number">${t('quota.modelAllowance')}</th><th class="quota-model-number">${t('quota.percent')}</th></tr></thead>
          <tbody>${body}</tbody>
          <tfoot><tr>
            <td>${t('quota.total')}</td>
            <td class="quota-model-number" title="${escapeHtml(costCoverageNote(totals))}">${fmtAggregateCost(totals)}</td>
            <td class="quota-model-number">—</td>
            <td class="quota-model-number" title="${t('quota.poolShare')}">${poolPercent != null ? poolPercent.toFixed(1) + '%' : '—'}</td>
          </tr></tfoot>
        </table>
      </div>`;
    // Rebuilt on every Quota poll (20s) and on each render() call; skip the
    // DOM write when the markup did not change so a reader's text selection
    // and scroll position inside the table survive.
    if (root.innerHTML !== limitsHtml) root.innerHTML = limitsHtml;
  },

  clearSummary() {
    ['quota-bottleneck', 'quota-remaining', 'quota-next-reset', 'quota-plan'].forEach(id => {
      const el = document.getElementById(id);
      if (el) {
        el.textContent = '--';
        delete el.dataset.deadline;
      }
    });
    ['quota-bottleneck-note', 'quota-remaining-note', 'quota-next-reset-note', 'quota-plan-note'].forEach(id => this.setText(id, ''));
    const bottleneck = document.getElementById('quota-bottleneck');
    if (bottleneck) bottleneck.className = 'metric-value';
  },

  // tickCountdowns re-renders only the countdown text, so the gauges are not
  // rebuilt every second.
  tickCountdowns() {
    const now = Date.now();
    document.querySelectorAll('#tab-quota [data-deadline]').forEach(el => {
      const remaining = Number(el.dataset.deadline) - now;
      const text = fmtCountdown(remaining);
      el.textContent = el.classList.contains('metric-value') ? text : t('quota.resetsIn').replace('{d}', text);
    });
  },

  windowsOf(account) {
    const report = account.report;
    if (!report) return [];
    return QUOTA_WINDOWS
      .filter(spec => report[spec.key])
      .map(spec => ({ label: spec.label, window: report[spec.key], fetchedAt: report.fetched_at }));
  },

  // Thresholds mirror ocusage's alert levels: red once a window is nearly gone,
  // amber while it is going fast.
  levelOf(usedPercent) {
    if (usedPercent >= 90) return 'crit';
    if (usedPercent >= 75) return 'warn';
    return 'ok';
  },

  // deadlineOf prefers the absolute reset timestamp; a relative countdown is
  // anchored to when the report was fetched, not to now, so a cached response
  // does not restart the clock.
  deadlineOf(w, fetchedAt) {
    if (w.resets_at) {
      const parsed = Date.parse(w.resets_at);
      if (!Number.isNaN(parsed)) return parsed;
    }
    if (w.resets_in_sec != null) {
      const base = fetchedAt ? Date.parse(fetchedAt) : NaN;
      return (Number.isNaN(base) ? Date.now() : base) + Number(w.resets_in_sec) * 1000;
    }
    return null;
  },

  setText(id, value) {
    const el = document.getElementById(id);
    if (el && el.textContent !== value) el.textContent = value;
  },
};

// fmtCountdown renders a live countdown the way "2d 9h" / "3h 20m" / "12m 04s"
// reads naturally, and stays at zero instead of going negative.
function fmtCountdown(ms) {
  const total = Math.max(0, Math.floor((Number(ms) || 0) / 1000));
  const days = Math.floor(total / 86400);
  const hours = Math.floor((total % 86400) / 3600);
  const mins = Math.floor((total % 3600) / 60);
  const secs = total % 60;
  const pad = n => String(n).padStart(2, '0');
  if (currentLang === 'zh') {
    if (days > 0) return `${days} 天 ${hours} 小时`;
    if (hours > 0) return `${hours} 小时 ${pad(mins)} 分`;
    return `${mins} 分 ${pad(secs)} 秒`;
  }
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h ${pad(mins)}m`;
  return `${mins}m ${pad(secs)}s`;
}

QuotaModule.init();
// Clearing an initial view uses the same modules as later refreshes.
startPolling();
