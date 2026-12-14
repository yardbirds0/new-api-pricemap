# PriceMap Open LLM Pricing & Specs

- **Generated At (UTC)**: `2026-12-14T15:42:47Z`
- **Exchange Rate**: `1 USD = 6.688 CNY`
- **Active Official Models**: `445` across `32` vendors
- **Machine-Readable JSON**: [`/api/v1/models.json`](./api/v1/models.json) · [`/api/v1/meta.json`](./api/v1/meta.json) · [`/api/v1/pricing.csv`](./api/v1/pricing.csv)

> All prices are per 1M tokens in decimal strings. Missing fields indicate unknown/unreported (never zero).

## openai (61)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gpt-6-luna-healthcare` | 2026-12-11 | $0.1 | $0.5 | $0.01 | — | — | — |
| `gpt-6.1-terra-healthcare` | 2026-12-11 | $1 | $5 | $0.05 | — | — | — |
| `gpt-6.3-astra` | 2026-12-11 | $8 | $40 | $0.4 | — | 128K | 62 tok/s |
| `gpt-6.3-astra-healthcare` | 2026-12-11 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6-astra-healthcare` | 2026-11-24 | $10 | $50 | $1 | — | — | — |
| `gpt-6.1-sol-healthcare` | 2026-11-24 | $2 | $10 | $0.1 | — | — | — |
| `gpt-6.2-astra-healthcare` | 2026-11-24 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.2-sol-healthcare` | 2026-11-24 | $2 | $10 | $0.1 | — | — | — |
| `gpt-6.2-astra` | 2026-11-17 | $8 | $40 | $0.4 | — | 128K | 40 tok/s |
| `gpt-6.2-astra-law` | 2026-11-17 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.2-sol` | 2026-11-17 | $2 | $10 | $0.1 | — | 128K | 66 tok/s |
| `gpt-6-cyber` | 2026-11-05 | $20 | $100 | $2 | — | 128K | — |
| `gpt-6-rosalind` | 2026-10-30 | $10 | $50 | $1 | — | — | — |
| `gpt-6.1-terra` | 2026-10-26 | $1 | $5 | $0.05 | — | 128K | 67 tok/s |
| `gpt-5-search-api` | 2026-10 | $1.25 | $10 | $0.125 | — | — | — |
| `gpt-6.1-sol` | 2026-09-29 | $2 | $10 | $0.1 | — | 128K | 42 tok/s |
| `gpt-6-luna` | 2026-09-22 | $0.1 | $0.5 | $0.01 | — | 128K | 154 tok/s |
| `gpt-6-sol` | 2026-09-22 | $2 | $10 | $0.2 | — | 128K | 129 tok/s |
| `gpt-rosalind-research` | 2026-09-08 | $5 | $25 | $0.5 | — | — | — |
| `gpt-6-astra` | 2026-09-03 | $10 | $50 | $1 | — | 128K | 52 tok/s |
| `gpt-6-astra-law` | 2026-09 | $10 | $50 | $1 | — | — | — |
| `gpt-5.6-cyber` | 2026-08-07 | $12.5 | $75 | $1.25 | 400K | 128K | — |
| `gpt-5.6-luna` | 2026-07-09 | $0.2 | $1.2 | $0.02 | — | 128K | 105 tok/s |
| `gpt-5.6-sol` | 2026-07-09 | $5 | $30 | $0.5 | — | 128K | 123 tok/s |
| `gpt-5.6-terra` | 2026-07-09 | $2 | $12 | $0.2 | — | 128K | 94 tok/s |
| `gpt-realtime-2.1` | 2026-07-06 | $4 | $24 | $0.4 | 128K | 32K | — |
| `gpt-realtime-2.1-mini` | 2026-07-06 | $0.6 | $2.4 | $0.06 | 128K | 32K | — |
| `gpt-5.5-cyber-preview` | 2026-05-07 | $12.5 | $75 | $1.25 | — | — | — |
| `gpt-realtime-2` | 2026-05-07 | $4 | $24 | $0.4 | 128K | 32K | — |
| `chat-latest` | 2026-05-05 | $5 | $30 | $0.5 | 400K | 128K | — |
| `gpt-5.5` | 2026-04-24 | $5 | $30 | $0.5 | — | 128K | 81 tok/s |
| `gpt-5.5-pro` | 2026-04-24 | $30 | $180 | — | — | 128K | — |
| `gpt-rosalind-discovery` | 2026-04-16 | $5 | $25 | $0.5 | — | — | — |
| `gpt-5.4-mini` | 2026-03-17 | $0.75 | $4.5 | $0.075 | 400K | 128K | 191 tok/s |
| `gpt-5.4-nano` | 2026-03-17 | $0.2 | $1.25 | $0.02 | 400K | 128K | 164 tok/s |
| `gpt-5.4` | 2026-03-05 | $2.5 | $15 | $0.25 | — | 128K | 79 tok/s |
| `gpt-5.4-pro` | 2026-03-05 | $30 | $180 | — | — | 128K | — |
| `gpt-5.3-codex` | 2026-02-24 | $1.75 | $14 | $0.175 | 400K | 128K | 85 tok/s |
| `gpt-audio-1.5` | 2026-02-23 | $32 | $64 | — | 128K | 16.4K | — |
| `gpt-realtime-1.5` | 2026-02-23 | $4 | $16 | $0.4 | 32K | 4.1K | — |
| `gpt-5.2` | 2025-12-10 | $1.75 | $14 | $0.175 | 400K | 128K | 79 tok/s |
| `gpt-5.2-pro` | 2025-12-10 | $21 | $168 | — | 400K | 128K | — |
| `gpt-5.1` | 2025-11-13 | $1.25 | $10 | $0.125 | 400K | 128K | 93 tok/s |
| `gpt-5-pro` | 2025-10-06 | $15 | $120 | — | 400K | 272K | — |
| `gpt-audio-mini` | 2025-10-06 | $10 | $20 | — | 128K | 16.4K | — |
| `gpt-realtime-mini` | 2025-10-06 | $0.6 | $2.4 | $0.06 | 32K | 4.1K | — |
| `gpt-audio` | 2025-08-28 | $32 | $64 | — | 128K | 16.4K | — |
| `gpt-realtime` | 2025-08-28 | $4 | $16 | $0.4 | 32K | 4.1K | — |
| `gpt-5` | 2025-08-07 | $1.25 | $10 | $0.125 | 400K | 128K | 109 tok/s |
| `gpt-5-mini` | 2025-08-07 | $0.25 | $2 | $0.025 | 400K | 128K | 142 tok/s |
| `gpt-5-nano` | 2025-08-07 | $0.05 | $0.4 | $0.005 | 400K | 128K | 281 tok/s |
| `o3-pro` | 2025-06-10 | $20 | $80 | — | 200K | 100K | — |
| `o3` | 2025-04-16 | $2 | $8 | $0.5 | 200K | 100K | 130 tok/s |
| `gpt-4.1` | 2025-04-14 | $2 | $8 | $0.5 | — | 32.8K | 131 tok/s |
| `gpt-4.1-mini` | 2025-04-14 | $0.4 | $1.6 | $0.1 | — | 32.8K | 61 tok/s |
| `omni-moderation-latest` | 2024-09-26 | $0 | — | — | — | — | — |
| `gpt-4o-mini` | 2024-07-18 | $0.15 | $0.6 | $0.075 | 128K | 16.4K | 63 tok/s |
| `gpt-4o` | 2024-05-13 | $2.5 | $10 | $1.25 | 128K | 16.4K | 128 tok/s |
| `text-embedding-3-large` | 2024-01-25 | $0.13 | — | — | 8.2K | 3.1K | — |
| `text-embedding-3-small` | 2024-01-25 | $0.02 | — | — | 8.2K | 1.5K | — |
| `text-embedding-ada-002` | 2022-12-15 | $0.1 | — | — | 8.2K | 1.5K | — |

## anthropic (21)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `claude-fable-5-2` | 2026-11-09 | $8 | $40 | $0.2 | — | 128K | 108 tok/s |
| `claude-mythos-5-2` | 2026-11-09 | $8 | $40 | $0.2 | — | 128K | — |
| `claude-haiku-5-5` | 2026-10-07 | $0.1 | $0.5 | $0.01 | — | 128K | 254 tok/s |
| `claude-sonnet-5-5` | 2026-09-28 | $2 | $10 | $0.1 | — | 128K | 153 tok/s |
| `claude-opus-5-5` | 2026-09-22 | $4 | $20 | $0.2 | — | 128K | 115 tok/s |
| `claude-fable-5-1` | 2026-09-01 | $10 | $50 | $0.25 | — | 128K | 85 tok/s |
| `claude-mythos-5-1` | 2026-09-01 | $10 | $50 | $0.25 | — | 128K | — |
| `claude-opus-5` | 2026-07-24 | $5 | $25 | $0.5 | — | 128K | 81 tok/s |
| `claude-sonnet-5` | 2026-06-30 | $2 | $10 | $0.2 | — | 128K | 103 tok/s |
| `claude-fable-5` | 2026-06-09 | $10 | $50 | $1 | — | 128K | 85 tok/s |
| `claude-mythos-5` | 2026-06-09 | $10 | $50 | $1 | — | 128K | — |
| `claude-opus-4-8` | 2026-05-27 | $5 | $25 | $0.5 | — | 128K | 83 tok/s |
| `claude-opus-4-7` | 2026-04-16 | $5 | $25 | $0.5 | — | 128K | 84 tok/s |
| `claude-sonnet-4-6` | 2026-02-17 | $3 | $15 | $0.3 | — | 128K | 62 tok/s |
| `claude-opus-4-6` | 2026-02-04 | $5 | $25 | $0.5 | — | 128K | 58 tok/s |
| `claude-opus-4-5` | 2025-11-24 | $5 | $25 | $0.5 | 200K | 64K | 69 tok/s |
| `claude-haiku-4-5` | 2025-10-15 | $1 | $5 | $0.1 | 200K | 64K | 102 tok/s |
| `claude-sonnet-4-5` | 2025-09-29 | $3 | $15 | $0.3 | — | 64K | 95 tok/s |
| `claude-opus-4-1` | 2025-08-05 | $15 | $75 | $1.5 | 200K | 32K | — |
| `claude-opus-4` | 2025-05-22 | $15 | $75 | $1.5 | — | — | — |
| `claude-sonnet-4` | 2025-05-22 | $3 | $15 | $0.3 | — | — | — |

## google-gemini (23)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gemini-4-live` | 2026-12-02 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-4-neon` | 2026-11-18 | $3 | $15 | $0.15 | — | 943.7K | 112 tok/s |
| `gemini-4-hydrogen` | 2026-11-12 | $1.5 | $7.5 | $0.075 | — | 943.7K | 196 tok/s |
| `gemini-decision-1` | 2026-11-11 | $0.1 | — | — | — | — | — |
| `gemini-4-carbon` | 2026-11-10 | $4 | $20 | $0.2 | — | 943.7K | 79 tok/s |
| `gemini-omni-1.2-flash` | 2026-11-05 | $1.5 | $9 | — | 131.1K | 65.5K | — |
| `gemini-4-argon` | 2026-10-13 | $4 | $20 | $0.2 | — | 943.7K | 65 tok/s |
| `gemini-3.8-live` | 2026-09-15 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-3.8-flash` | 2026-09-02 | $0.75 | $3.75 | $0.075 | — | 65.5K | 119 tok/s |
| `gemini-omni-1.1-flash` | 2026-08-27 | $1.5 | $9 | — | 131.1K | 65.5K | — |
| `gemini-robotics-er-2-preview` | 2026-07-30 | $1 | $5 | $0.1 | — | — | — |
| `gemini-robotics-er-2-streaming-preview` | 2026-07-30 | $1 | $5 | — | — | — | — |
| `gemini-3.5-flash-lite` | 2026-07-21 | $0.3 | $2.5 | $0.03 | — | 65.5K | 328 tok/s |
| `gemini-3.6-flash` | 2026-07-21 | $0.75 | $3.75 | $0.075 | — | 65.5K | 186 tok/s |
| `gemini-3.1-flash-lite` | 2026-05-07 | $0.25 | $1.5 | $0.025 | — | 65.5K | — |
| `gemini-embedding-2` | 2026-04-22 | $0.2 | — | — | 8.2K | 1 | — |
| `gemini-3.1-pro-preview` | 2026-02-19 | $2 | $12 | $0.2 | — | 65.5K | 130 tok/s |
| `gemini-3-flash-preview` | 2025-12-17 | $0.5 | $3 | $0.05 | — | 65.5K | — |
| `gemini-2.5-flash-native-audio-preview-12-2025` | 2025-12-12 | $0.5 | $2 | — | — | 8.2K | — |
| `gemini-2.5-flash-lite` | 2025-07-22 | $0.1 | $0.4 | $0.01 | — | 65.5K | 282 tok/s |
| `gemini-embedding-001` | 2025-07-14 | $0.15 | — | — | 2K | 1 | — |
| `gemini-2.5-flash` | 2025-06-17 | $0.3 | $2.5 | $0.03 | — | 65.5K | 282 tok/s |
| `gemini-2.5-pro` | 2025-06-05 | $1.25 | $10 | $0.125 | — | 65.5K | 129 tok/s |

## deepseek (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `deepseek-flash` | 2026-09-10 | ¥2 (off-peak ¥1) | ¥8 | ¥0.04 | — | 393.2K | 214 tok/s |
| `deepseek-v4-pro` | 2026-04-24 | ¥9 (off-peak ¥4.5) | ¥27 | ¥0.3 | — | 393.2K | 94 tok/s |

## xai (13)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `grok-4.7` | 2026-09-21 | $2 | $6 | $0.5 | 500K | 450K | 99 tok/s |
| `grok-4.6` | 2026-08-12 | $2 | $6 | $0.5 | 500K | 450K | 99 tok/s |
| `grok-4.5` | 2026-07-08 | $2 | $6 | $0.3 | 500K | 450K | 108 tok/s |
| `grok-build-0.1` | 2026-05 | $1 | $2 | $0.2 | 256K | 256K | — |
| `grok-4.3` | 2026-04-30 | $1.25 | $2.5 | $0.2 | — | 900K | 87 tok/s |
| `grok-4.20` | 2026-03-31 | $1.25 | $2.5 | $0.2 | — | — | 131 tok/s |
| `grok-4.20-multi-agent` | 2026-03-31 | $1.25 | $2.5 | $0.2 | — | — | — |
| `grok-4.20-0309-non-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-0309-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-multi-agent-0309` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-non-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | — | 135 tok/s |
| `grok-4.20-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | — | — |
| `grok-code-fast-1` | 2025-08-28 | $1 | $2 | $0.2 | — | — | — |

## alibaba-qwen (92)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `qwen4-35b-a3b` | 2026-12-04 | ¥0.4 | ¥2.4 | — | — | 65.5K | 120 tok/s |
| `qwen4-max` | 2026-11-16 | ¥10 | ¥30 | — | — | 131.1K | 95 tok/s |
| `qwen3.8-omni-flash` | 2026-09-18 | ¥0.8 | ¥2.7 | ¥0.1 | — | 131.1K | — |
| `qwen3.8-max-0902` | 2026-09-02 | ¥12 | ¥36 | — | — | 131.1K | — |
| `qwen3.8-flash` | 2026-08-26 | ¥0.8 | ¥2.7 | — | — | 128K | — |
| `qwen3.8-27b` | 2026-08-14 | ¥3 | ¥12 | — | — | 900K | 65 tok/s |
| `qwen3.8-2.4t-a95b` | 2026-08-12 | ¥12 | ¥36 | — | — | 900K | 41 tok/s |
| `qwen3.8-max` | 2026-08-03 | ¥12 | ¥36 | — | — | 128K | 65 tok/s |
| `qwen3.7-flash` | 2026-07-27 | ¥0.2 | ¥0.8 | — | — | 65.5K | — |
| `qwen3.7-flash-2026-07-15` | 2026-07-15 | ¥0.2 | ¥0.8 | — | — | — | — |
| `qwen3.7-max-2026-06-08` | 2026-06-08 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-plus` | 2026-06-03 | ¥2 | ¥8 | — | — | 128K | 57 tok/s |
| `qwen3.7-plus-2026-05-26` | 2026-05-26 | ¥2 | ¥8 | — | — | — | — |
| `qwen3.7-max` | 2026-05-21 | ¥12 | ¥36 | — | — | 131.1K | 160 tok/s |
| `qwen3.7-max-preview` | 2026-05-21 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-max-2026-05-20` | 2026-05-20 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-max-2026-05-17` | 2026-05-17 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.6-27b` | 2026-04-27 | ¥3 | ¥18 | — | 262.1K | 81.9K | 47 tok/s |
| `qwen3.6-35b-a3b` | 2026-04-27 | ¥1.8 | ¥10.8 | — | 256K | 65.5K | 103 tok/s |
| `qwen3.6-flash` | 2026-04-27 | ¥1.2 | ¥7.2 | — | — | 65.5K | — |
| `qwen3.5-plus-2026-04-20` | 2026-04-20 | ¥0.8 | ¥4.8 | — | — | — | — |
| `qwen3.6-flash-2026-04-16` | 2026-04-16 | ¥1.2 | ¥7.2 | — | — | — | — |
| `qwen3.6-plus` | 2026-04-02 | ¥2 | ¥12 | — | — | 65.5K | 52 tok/s |
| `qwen3.6-plus-2026-04-02` | 2026-04-02 | ¥2 | ¥12 | — | — | — | — |
| `qwen3.5-omni-flash-2026-03-15` | 2026-03-15 | ¥2.2 | ¥13.3 | — | — | — | — |
| `qwen3.5-omni-plus-2026-03-15` | 2026-03-15 | ¥7 | ¥40 | — | — | — | — |
| `gui-plus-2026-02-26` | 2026-02-26 | ¥1.5 | ¥4.5 | — | — | — | — |
| `qwen-flash-character-2026-02-26` | 2026-02-26 | ¥0.18 | ¥1.5 | — | — | — | — |
| `qwen3.5-flash-2026-02-23` | 2026-02-23 | ¥0.2 | ¥2 | — | — | — | — |
| `qwen3.5-397b-a17b` | 2026-02-16 | ¥1.2 | ¥7.2 | — | 32K | 64K | 51 tok/s |
| `qwen3.5-plus` | 2026-02-15 | ¥0.8 | ¥4.8 | — | — | 65.5K | — |
| `qwen3.5-plus-2026-02-15` | 2026-02-15 | ¥0.8 | ¥4.8 | — | — | — | — |
| `qwen3.5-122b-a10b` | 2025-12-19 | ¥0.8 | ¥6.4 | — | 32K | 65.5K | 118 tok/s |
| `qwen3.5-27b` | 2025-12-19 | ¥0.6 | ¥4.8 | — | 32K | 81.9K | 25 tok/s |
| `qwen3.5-35b-a3b` | 2025-12-19 | ¥0.4 | ¥3.2 | — | 32K | 81.9K | 142 tok/s |
| `qwen3.5-flash` | 2025-12-19 | ¥0.2 | ¥2 | — | — | 65.5K | — |
| `qwen-deep-research-2025-12-15` | 2025-12-15 | ¥79 | ¥236 | — | — | — | — |
| `qwen-mt-lite` | 2025-12-15 | ¥0.6 | ¥1.6 | — | 16K | — | — |
| `qwen-plus-2025-12-01` | 2025-12-01 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen3-livetranslate-flash-2025-12-01` | 2025-12-01 | ¥10 | ¥10 | — | — | — | — |
| `text-embedding-v4` | 2025-12 | ¥0.5 | — | — | — | — | — |
| `qwen-vl-ocr-2025-11-20` | 2025-11-20 | ¥0.3 | ¥0.5 | — | — | — | — |
| `qwen3-omni-flash` | 2025-09-15 | ¥1.8 | ¥6.9 | — | 65.5K | 16.4K | — |
| `qwen3-vl-plus` | 2025-09-15 | ¥1 | ¥10 | — | 262.1K | 32.8K | — |
| `qwen2.5-vl-embedding` | 2025-08-20 | ¥0.7 | — | — | — | — | — |
| `qwen3-coder-flash` | 2025-08-20 | ¥1 | ¥4 | — | — | 65.5K | — |
| `qwen-flash` | 2025-07-28 | ¥0.15 | ¥1.5 | — | — | 32.8K | — |
| `qwen-flash-2025-07-28` | 2025-07-28 | ¥0.15 | ¥1.5 | — | — | — | — |
| `qwen3-coder-flash-2025-07-28` | 2025-07-28 | ¥1 | ¥4 | — | — | — | — |
| `qwen3-livetranslate-flash` | 2025-07-28 | ¥10 | ¥10 | — | — | — | — |
| `qwen-plus-2025-07-14` | 2025-07-14 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen3-rerank` | 2025-06-05 | ¥0.5 | — | — | — | — | — |
| `qwen-plus-2025-04-28` | 2025-04-28 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-vl-ocr` | 2025-04-13 | ¥0.3 | ¥0.5 | — | 34.1K | 4.1K | — |
| `qwen-max` | 2025-01-25 | ¥2.4 | ¥9.6 | — | 32K | 8.2K | — |
| `qwen-plus-2025-01-25` | 2025-01-25 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-plus-latest` | 2025-01-25 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-plus-2025-01-12` | 2025-01-12 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-plus-2024-12-20` | 2024-12-20 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-vl-ocr-2024-10-28` | 2024-10-28 | ¥5 | ¥5 | — | — | — | — |
| `text-embedding-v3` | 2024-09-19 | ¥0.5 | — | — | — | — | — |
| `qwen-long` | 2024-05-21 | ¥0.5 | ¥2 | — | — | — | — |
| `qwen-plus` | 2024-01-07 | ¥0.8 | ¥2 | — | — | 32.8K | — |
| `text-embedding-v2` | 2023-11 | ¥0.7 | — | — | — | — | — |
| `text-embedding-v1` | 2023-08 | ¥0.7 | — | — | — | — | — |
| `decision-model` | — | ¥0.3 | — | — | — | — | — |
| `gte-rerank-v2` | — | ¥0.8 | — | — | — | — | — |
| `gui-plus` | — | ¥1.5 | ¥4.5 | — | — | — | — |
| `multimodal-embedding-v1` | — | ¥0.7 | — | — | — | — | — |
| `qwen-deep-research` | — | ¥54 | ¥163 | — | — | — | — |
| `qwen-doc-turbo` | — | ¥0.6 | ¥1 | — | — | — | — |
| `qwen-flash-character` | — | ¥0.25 | ¥1.5 | — | 8K | — | — |
| `qwen-mt-flash` | — | ¥0.7 | ¥1.95 | — | 16K | — | — |
| `qwen-mt-plus` | — | ¥1.8 | ¥5.4 | — | 16K | 8.2K | — |
| `qwen-mt-uni` | — | ¥65 | — | — | — | — | — |
| `qwen-plus-character` | — | ¥0.8 | ¥2 | — | 32K | — | — |
| `qwen3-vl-embedding` | — | ¥0.7 | — | — | — | — | — |
| `qwen3-vl-rerank` | — | ¥0.5 | — | — | — | — | — |
| `qwen3.5-ocr` | — | ¥0.5 | ¥2 | — | — | — | — |
| `qwen3.5-omni-flash` | — | ¥2.2 | ¥13.3 | — | — | — | 25 tok/s |
| `qwen3.5-omni-plus` | — | ¥7 | ¥40 | — | — | — | 84 tok/s |
| `qwen3.7-text-embedding` | — | ¥0.5 | — | — | — | — | — |
| `qwen3.7-text-embedding-flash` | — | ¥0.125 | — | — | — | — | — |
| `qwen3.7-text-rerank` | — | ¥0.5 | — | — | — | — | — |
| `text-embedding-async-v1` | — | ¥0.7 | — | — | — | — | — |
| `text-embedding-async-v2` | — | ¥0.7 | — | — | — | — | — |
| `tongyi-embedding-vision-flash` | — | ¥0.15 | — | — | — | — | — |
| `tongyi-embedding-vision-plus` | — | ¥0.5 | — | — | — | — | — |
| `tongyi-intent-detect-v3` | — | ¥0.4 | ¥1 | — | — | — | — |
| `tongyi-xiaomi-analysis-flash` | — | ¥0.2 | ¥0.4 | — | — | — | — |
| `tongyi-xiaomi-analysis-pro` | — | ¥1 | ¥2.7 | — | — | — | — |
| `Xing/Xing4.1-Preview` | — | ¥1.5 | ¥6 | — | — | — | — |

## zhipu (38)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `GLM-5.4` | 2026-11-23 | ¥8 | ¥28 | ¥2 | — | 128K | 99 tok/s |
| `GLM-5.3-FlashX-Legal` | 2026-11-02 | ¥2 | ¥7 | ¥0.57 | — | 128K | — |
| `GLM-5.3-FlashX` | 2026-09-18 | ¥2 | ¥7 | ¥0.57 | — | 128K | — |
| `GLM-5.3-Flash` | 2026-08-26 | ¥0.8 | ¥2.8 | ¥0.23 | — | 128K | 61 tok/s |
| `GLM-5.3` | 2026-08-18 | ¥8 | ¥28 | ¥2 | — | 128K | 91 tok/s |
| `GLM-5.2` | 2026-06-16 | ¥8 | ¥28 | ¥2 | — | 128K | 80 tok/s |
| `GLM-5.1` | 2026-04-07 | ¥6 | ¥24 | ¥1.3 | 200K | 128K | 83 tok/s |
| `GLM-5V-Turbo` | 2026-04-01 | ¥5 | ¥22 | ¥1.2 | 200K | 128K | — |
| `GLM-5-Turbo` | 2026-03-15 | ¥5 | ¥22 | ¥1.2 | 200K | 128K | — |
| `GLM-5` | 2026-02-11 | ¥4 | ¥18 | ¥1 | 200K | 128K | 82 tok/s |
| `GLM-OCR` | 2026-02-03 | ¥0.2 | ¥0.2 | — | — | — | — |
| `GLM-4.7-Flash` | 2026-01-19 | ¥0 | ¥0 | ¥0 | 200K | 128K | 144 tok/s |
| `GLM-4.7-FlashX` | 2026-01-19 | ¥0.5 | ¥3 | ¥0.1 | 200K | 128K | — |
| `GLM-4.7` | 2025-12-22 | ¥2 | ¥8 | ¥0.4 | 200K | 128K | 89 tok/s |
| `GLM-4.6V` | 2025-12-08 | ¥1 | ¥3 | ¥0.2 | 128K | 32K | — |
| `GLM-4.6V-Flash` | 2025-12-08 | ¥0 | ¥0 | ¥0 | 128K | 32K | — |
| `GLM-4.6V-FlashX` | 2025-12-08 | ¥0.15 | ¥1.5 | ¥0.03 | — | — | — |
| `GLM-4.5V` | 2025-08-11 | ¥2 | ¥6 | ¥0.4 | 65.5K | 16.4K | — |
| `GLM-4.5-Air` | 2025-07-25 | ¥0.8 | ¥2 | ¥0.16 | 128K | 96K | 71 tok/s |
| `GLM-4.1V-Thinking-Flash` | 2025-07-02 | ¥0 | ¥0 | — | 64K | 16K | — |
| `GLM-4.1V-Thinking-FlashX` | 2025-07-02 | ¥2 | ¥2 | — | 64K | 16K | — |
| `GLM-Z1-Air` | 2025-04-15 | ¥0.5 | ¥0.5 | — | — | — | — |
| `GLM-Z1-AirX` | 2025-04-15 | ¥5 | ¥5 | — | — | — | — |
| `GLM-Z1-Flash` | 2025-04-15 | ¥0 | ¥0 | — | — | — | — |
| `GLM-Z1-FlashX` | 2025-04-15 | ¥0.1 | ¥0.1 | — | — | — | — |
| `GLM-4-Air-250414` | 2025-04-14 | ¥0.5 | ¥0.5 | ¥0.25 | — | — | — |
| `GLM-4-Flash-250414` | 2025-04-14 | ¥0 | ¥0 | — | 128K | 16K | — |
| `GLM-4-FlashX-250414` | 2025-04-14 | ¥0.1 | ¥0.1 | ¥0.05 | 128K | 16K | — |
| `GLM-4V-Plus-0111` | 2025-01-11 | ¥4 | ¥4 | ¥2 | — | — | — |
| `GLM-4V-Flash` | 2024-12-09 | ¥0 | ¥0 | — | — | — | — |
| `Embedding-3` | 2024-08-29 | ¥0.5 | — | — | — | — | — |
| `GLM-4-Plus` | 2024-08-29 | ¥5 | ¥5 | ¥2.5 | — | — | — |
| `CodeGeeX-4` | 2024-07-09 | ¥0.1 | ¥0.1 | — | — | — | — |
| `GLM-4-AirX` | 2024-06-05 | ¥10 | ¥10 | — | — | — | — |
| `GLM-4-Long` | 2024-06-05 | ¥1 | ¥1 | ¥0.5 | — | 4K | — |
| `Embedding-2` | 2024-01-16 | ¥0.5 | — | — | — | — | — |
| `GLM-4-Assistant` | — | ¥5 | ¥5 | — | — | — | — |
| `Rerank` | — | ¥0.8 | — | — | — | — | — |

## moonshot-kimi (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `kimi-k3.1-pro` | 2026-10-23 | ¥13 | ¥68 | ¥1.3 | — | 693K | 30 tok/s |
| `kimi-k3.1-pro-highspeed` | 2026-10-23 | ¥26 | ¥136 | ¥1.3 | — | — | — |
| `kimi-k3` | 2026-07-16 | ¥20 | ¥100 | ¥2 | — | 943.7K | 45 tok/s |
| `kimi-k2.7-code` | 2026-06-12 | ¥6.5 | ¥27 | ¥1.3 | 262.1K | 235.9K | 85 tok/s |
| `kimi-k2.7-code-highspeed` | 2026-06-12 | ¥13 | ¥54 | ¥2.6 | 262.1K | 262.1K | — |
| `kimi-k2.6` | 2026-04-20 | ¥6.5 | ¥27 | ¥1.1 | 262.1K | 235.9K | 52 tok/s |

## minimax-cn (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `MiniMax-Internal-Model` | 2026-12-11 | ¥5 | ¥20 | ¥0.3 | — | — | — |
| `MiniMax-M4` | 2026-12-03 | ¥5 | ¥20 | ¥0.3 | — | 524.3K | 80 tok/s |
| `MiniMax-M3.1-Flash` | 2026-10-19 | ¥1 | ¥4 | ¥0.1 | — | 524.3K | 132 tok/s |
| `MiniMax-H3-Context-IR` | 2026-07-31 | ¥5.8 | ¥23 | — | — | — | — |
| `MiniMax-M3` | 2026-05-31 | ¥2.1 | ¥8.4 | ¥0.42 | — | 512K | 141 tok/s |
| `MiniMax-M4-Highspeed` | — | ¥10 | ¥40 | ¥0.6 | — | — | — |

## bytedance-ark (11)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Doubao-Seed-2.1-lite` | 2026-06-23 | ¥0.8 | ¥2.7 | ¥0.16 | — | — | — |
| `Doubao-Seed-2.1-pro` | 2026-06-23 | ¥6 | ¥30 | ¥1.2 | — | — | — |
| `Doubao-Seed-2.1-turbo` | 2026-06-23 | ¥3 | ¥15 | ¥0.6 | 262.1K | 235.9K | — |
| `doubao-seed-2.0-code` | 2026-02-14 | ¥3.2 | ¥16 | ¥0.64 | — | — | — |
| `Doubao-Seed-2.0-lite` | 2026-02-14 | ¥0.6 | ¥3.6 | ¥0.12 | 262.1K | 131.1K | — |
| `Doubao-Seed-2.0-mini` | 2026-02-14 | ¥0.2 | ¥2 | ¥0.04 | 262.1K | 131.1K | — |
| `Doubao-Seed-2.0-pro` | 2026-02-14 | ¥3.2 | ¥16 | ¥0.64 | — | — | — |
| `Doubao-Embedding-Vision` | — | ¥0.7 | — | — | — | — | — |
| `Doubao-Seed-Character` | — | ¥0.8 | ¥2 | ¥0.16 | — | — | — |
| `Doubao-Seed-Evolving` | — | ¥6 | ¥30 | ¥1.2 | — | — | — |
| `Doubao-Seed-Translation` | — | ¥1.2 | ¥3.6 | — | — | — | — |

## mistral (10)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mistral-large-4` | 2026-10-05 | $0.7 | $2.1 | $0.07 | — | 262.1K | 90 tok/s |
| `mistral-small-2603` | 2026-03-16 | $0.15 | $0.6 | — | 256K | 209.7K | 146 tok/s |
| `mistral-moderation-2603` | 2026-03-01 | $0 | — | — | 128K | — | — |
| `ministral-14b-2512` | 2025-12-02 | $0.2 | $0.2 | — | 256K | 209.7K | 79 tok/s |
| `ministral-3b-2512` | 2025-12-02 | $0.1 | $0.1 | — | 256K | 104.9K | 171 tok/s |
| `ministral-8b-2512` | 2025-12-02 | $0.15 | $0.15 | — | 256K | 209.7K | 99 tok/s |
| `voxtral-small-2507` | 2025-07-15 | $0.1 | $0.3 | — | 32K | 32K | — |
| `codestral-2508` | 2025-07 | $0.3 | $0.9 | — | 128K | 204.8K | — |
| `codestral-embed-2505` | 2025-05-28 | $0.15 | — | — | 8K | — | — |
| `mistral-embed-2312` | 2023-12-11 | $0.1 | — | — | 8K | — | — |

## meta (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `muse-ember-1.0` | 2026-11-09 | $0.07 | $0.35 | $0.002 | — | 943.7K | 310 tok/s |
| `muse-wonder-1.0` | 2026-10-12 | $4 | $20 | $0.2 | — | 943.7K | 121 tok/s |
| `muse-spark-1.3` | 2026-09-02 | $1.25 | $4.25 | $0.15 | — | 943.7K | 133 tok/s |
| `muse-spark-1.3-contributor` | 2026-09-02 | $0.1 | $0.2 | $0.002 | — | 943.7K | — |
| `muse-spark-1.2-contributor` | 2026-08-21 | $0.1 | $0.2 | $0.002 | — | 943.7K | — |
| `muse-spark-1.2` | 2026-08-05 | $1.25 | $4.25 | $0.15 | — | 943.7K | 254 tok/s |
| `muse-spark-1.1` | 2026-07-16 | $1.25 | $4.25 | $0.15 | — | 943.7K | 261 tok/s |
| `muse-ember-1.1` | — | $0.07 | $0.35 | $0.002 | — | — | 170 tok/s |

## amazon-nova (12)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `amazon.ergo-1.0` | 2026-12-01 | $1 | $3 | $0.03 | — | 131.1K | 336 tok/s |
| `amazon.nova-2.5-sonic-v1:0` | 2026-10-05 | $0.33 | $2.75 | — | — | — | — |
| `amazon.nova-2-lite-v1:0` | 2025-12-02 | $0.33 | $2.75 | $0.0825 | — | 64K | 118 tok/s |
| `amazon.nova-2-omni-v1:0` | 2025-12-02 | $0.3 | $2.8 | — | — | — | — |
| `amazon.nova-2-pro-v1:0` | 2025-12-02 | $1.375 | $11 | — | — | — | 110 tok/s |
| `amazon.nova-2-sonic-v1:0` | 2025-12-02 | $0.33 | $2.75 | — | — | — | — |
| `amazon.nova-multimodal-embeddings-v1:0` | 2025-10-31 | $0.135 | — | — | — | — | — |
| `amazon.nova-premier-v1:0` | 2025-10-31 | $2.5 | $12.5 | $0.625 | — | 32K | — |
| `amazon.nova-sonic-v1:0` | 2025-06-12 | $0.06 | $0.24 | — | — | — | — |
| `amazon.nova-lite-v1:0` | 2024-12-05 | $0.06 | $0.24 | $0.015 | 300K | 5.1K | 126 tok/s |
| `amazon.nova-micro-v1:0` | 2024-12-05 | $0.035 | $0.14 | $0.00875 | 128K | 5.1K | 227 tok/s |
| `amazon.nova-pro-v1:0` | 2024-12-05 | $0.8 | $3.2 | $0.2 | 300K | 5.1K | 98 tok/s |

## tencent-hunyuan (12)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `hy4-flash` | 2026-11-16 | ¥0.5 | ¥2 | ¥0.02 | — | 64K | 136 tok/s |
| `hy4` | 2026-11-04 | ¥6 | ¥18 | ¥0.3 | — | 64K | 97 tok/s |
| `hy4-preview` | 2026-08-28 | ¥6 | ¥18 | ¥0.3 | — | 64K | — |
| `hy3` | 2026-07-06 | ¥1 | ¥4 | ¥0.25 | 256K | 128K | 74 tok/s |
| `hy-mt2-lite` | 2026-05-21 | ¥0.3 | ¥1.2 | — | 8K | 4K | — |
| `hy-mt2-plus` | 2026-05-21 | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hy-mt2-pro` | 2026-05-21 | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hunyuan-role-latest` | — | ¥2.4 | ¥9.6 | — | — | — | — |
| `hy-mt3-lite` | — | ¥0.3 | ¥1.2 | — | 8K | 4K | — |
| `hy-mt3-plus` | — | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hy-mt3-pro` | — | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hy-role` | — | ¥2.4 | ¥9.6 | — | 32K | 4K | — |

## stepfun (11)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `step-5` | 2026-11-30 | ¥7 | ¥20 | ¥0.7 | — | 64K | 128 tok/s |
| `step-5-preview` | 2026-10-08 | ¥7 | ¥20 | ¥0.7 | — | 64K | 79 tok/s |
| `step-3.7-flash` | 2026-05-28 | ¥1.35 | ¥8.1 | ¥0.27 | 256K | 230.4K | 167 tok/s |
| `step-audio-r1.5` | 2026-04-28 | ¥10 | ¥105 | ¥2 | — | — | — |
| `stepaudio-2.5-chat` | 2026-04 | ¥13 | ¥32 | ¥3 | — | — | — |
| `stepaudio-2.5-realtime` | 2026-04 | ¥13 | ¥90 | ¥3 | — | — | — |
| `step-3.5-flash-2603` | 2026-03 | ¥0.7 | ¥2.1 | ¥0.14 | 256K | 256K | — |
| `step-3.5-flash` | 2026-01-29 | ¥0.7 | ¥2.1 | ¥0.14 | 256K | 256K | 112 tok/s |
| `step-audio-2` | 2025-07 | ¥10 | ¥70 | ¥2 | — | — | — |
| `step-1o-audio` | 2025-02 | ¥25 | ¥60 | ¥5 | — | — | — |
| `step-1o-turbo-vision` | 2025-01 | ¥2.5 | ¥8 | ¥0.5 | — | — | — |

## baidu-qianfan (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `ERNIE-5.5-Flash-Preview` | 2026-11-10 | ¥2 (off-peak ¥1) | ¥8 | ¥0.2 | — | 921.6K | 183 tok/s |
| `ERNIE-5.1` | 2026-05 | ¥4 | ¥18 | — | — | — | — |
| `bce-reranker-base` | — | ¥0.5 | — | — | — | — | — |
| `Embedding-V1` | — | ¥0.5 | — | — | — | — | — |
| `ERNIE-Light-DT-1.0` | — | ¥8 | ¥28 | ¥0.8 | — | — | — |
| `Qianfan-OCR` | — | ¥0.45 | ¥1.8 | — | — | — | — |
| `tao-8k` | — | ¥0.5 | — | — | — | — | — |
| `Unlimited-SVG` | — | ¥2 | ¥8 | — | — | — | — |

## cohere (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `command-r-plus-08-2024` | 2024-08-30 | $2.5 | $10 | — | 128K | 4K | — |
| `command-r-plus-04-2024` | 2024-04 | $3 | $15 | — | 128K | 4K | — |
| `command-r-03-2024` | 2024-03 | $0.5 | $1.5 | — | 128K | 4K | — |
| `command` | 2023-03 | $1 | $2 | — | — | — | — |
| `command-light` | 2023-03 | $0.3 | $0.6 | — | 4K | 4K | — |

## perplexity (10)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `pplx-decider-flash-v1.3` | 2026-11 | $0.01 | $0 | — | — | — | — |
| `pplx-decider-v1.3` | 2026-11 | $0.02 | $0 | — | — | — | — |
| `pplx-embed-v2-context-0.6b` | 2026-11 | $0.4 | — | — | — | — | — |
| `pplx-embed-v2-context-9b` | 2026-11 | $0.42 | — | — | — | — | — |
| `pplx-decider-flash-v1.2` | 2026-10-16 | $0.01 | $0 | — | — | — | — |
| `pplx-decider-v1.2` | 2026-10-16 | $0.02 | $0 | — | — | — | — |
| `pplx-embed-context-v1-0.6b` | 2026-02-26 | $0.008 | — | — | — | — | — |
| `pplx-embed-context-v1-4b` | 2026-02-26 | $0.05 | — | — | — | — | — |
| `pplx-embed-v1-0.6b` | 2026-02-26 | $0.004 | — | — | — | — | — |
| `pplx-embed-v1-4b` | 2026-02-26 | $0.03 | — | — | — | — | — |

## inception (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mercury-voice` | 2026-10-29 | $0.2 | $0.75 | $0.02 | — | — | — |
| `mercury-3` | 2026-10-19 | $0.1 | $0.35 | $0.01 | — | 131.1K | — |
| `mercury-decide` | 2026-09-30 | $0.02 | $0 | $0 | — | — | — |
| `mercury-2.5` | 2026-09-08 | $0.2 | $0.75 | $0.02 | 260K | 65.5K | 406 tok/s |
| `mercury-edit-2` | 2026-03-30 | $0.25 | $0.75 | $0.025 | — | — | — |
| `mercury-2` | 2026-02-24 | $0.25 | $0.75 | $0.025 | 128K | 50K | 366 tok/s |

## upstage (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `solar-mini-4.5` | 2026-11-24 | $0.1 | $0.4 | $0.01 | 512K | 131.1K | 281 tok/s |
| `solar-mini-4` | 2026-09-22 | $0.1 | $0.4 | $0.01 | 512K | — | — |
| `solar-pro-4` | 2026-08-06 | $0.3 | $1.2 | $0.06 | 512K | 131.1K | — |
| `solar-pro-3` | 2026-01-26 | $0.15 | $0.6 | $0.015 | — | — | — |
| `solar-pro-2` | 2025-05-20 | $0.15 | $0.6 | $0.015 | — | — | — |
| `solar-mini` | 2024-06-12 | $0.15 | $0.15 | — | — | — | — |
| `embedding-2` | 2024-05 | $0.02 | — | — | — | — | — |
| `embedding-query` | 2024-05 | $0.1 | — | — | — | — | — |

## xiaomi-mimo (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mimo-v2.6-flash` | 2026-09-21 | ¥1 | ¥2 | ¥0.02 | — | 128K | 39 tok/s |
| `mimo-v2.6-pro` | 2026-09-21 | ¥3 | ¥6 | ¥0.025 | — | 128K | 46 tok/s |
| `mimo-v2.6-pro-ultraspeed` | 2026-09-21 | ¥30 | ¥60 | ¥0.25 | — | 128K | — |

## meituan-longcat (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `LongCat-2.5` | 2026-11-01 | ¥2 | ¥8 | ¥0.04 | — | 262.1K | — |

## ant-ling (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Ling-3.2-air` | 2026-11-25 | ¥0.5 | ¥1.5 | ¥0.1 | — | 32.8K | — |
| `Ling-3.2-flash` | 2026-11-13 | ¥2 | ¥6 | ¥0.4 | — | 235.9K | 111 tok/s |
| `Ling-3.1-flash` | 2026-10-02 | ¥2 | ¥6 | ¥0.4 | — | 262.1K | — |
| `Ling-3.0-flash-VL` | 2026-09-10 | ¥0.5 | ¥1.5 | ¥0.1 | 131.1K | 32.8K | — |
| `Ling-3.0-flash` | 2026-07-23 | ¥0.5 | ¥1.5 | ¥0.1 | 256K | 32.8K | 220 tok/s |

## baichuan (12)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Baichuan-M3` | 2026-01-13 | ¥10 | ¥30 | — | — | — | — |
| `Baichuan-M3-Plus` | 2026-01-13 | ¥5 | ¥9 | — | — | — | — |
| `Baichuan-M2` | 2025-08 | ¥2 | ¥20 | — | — | — | — |
| `Baichuan-M2-Plus` | 2025-08 | ¥10 | ¥30 | — | — | — | — |
| `Baichuan4-Air` | 2024-10 | ¥0.98 | ¥0.98 | — | — | 2K | — |
| `Baichuan4-Turbo` | 2024-10 | ¥15 | ¥15 | — | — | 2K | — |
| `Baichuan4` | 2024-05-22 | ¥100 | ¥100 | — | — | 2K | — |
| `Baichuan3-Turbo` | 2024-01-29 | ¥12 | ¥12 | — | — | 2K | — |
| `Baichuan3-Turbo-128k` | 2024-01-29 | ¥24 | ¥24 | — | — | 2K | — |
| `Baichuan-Text-Embedding` | 2023-12 | ¥0.5 | — | — | — | — | — |
| `Baichuan2-53B` | 2023-09-25 | ¥20 (off-peak ¥10) | ¥20 | — | — | — | — |
| `Baichuan2-Turbo` | 2023-09-25 | ¥8 | ¥8 | — | — | — | — |

## iflytek-spark (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `spark-x2.6` | 2026-10 | ¥0.9 | ¥3.6 | ¥0.08 | — | — | — |
| `Spark-X2-Flash` | 2026-09-01 | ¥1 | ¥2 | — | — | — | — |
| `spark-x2.5` | 2026-09-01 | ¥0.96 | ¥3.6 | ¥0.14 | 256K | — | — |
| `spark_2.6b_lingsi` | — | ¥2 | ¥8 | — | — | — | — |
| `spark_mini` | — | ¥2 | ¥8 | — | — | — | — |
| `spark_tiny` | — | ¥2 | ¥8 | — | — | — | — |

## voyage-ai (34)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `rerank-3` | 2026-09-30 | $0.05 | — | — | — | — | — |
| `rerank-3-lite` | 2026-09-30 | $0.02 | — | — | — | — | — |
| `voyage-code-4` | 2026-08-13 | $0.12 | — | — | 32K | — | — |
| `voyage-context-4` | 2026-06-29 | $0.12 | — | — | — | — | — |
| `voyage-4` | 2026-01-15 | $0.06 | — | — | 32K | — | — |
| `voyage-4-large` | 2026-01-15 | $0.12 | — | — | 32K | — | — |
| `voyage-4-lite` | 2026-01-15 | $0.02 | — | — | 32K | — | — |
| `voyage-multimodal-3.5` | 2026-01-15 | $0.6 | — | — | — | — | — |
| `rerank-2.5` | 2025-08-11 | $0.05 | — | — | — | — | — |
| `rerank-2.5-lite` | 2025-08-11 | $0.02 | — | — | — | — | — |
| `voyage-context-3` | 2025-07-23 | $0.18 | — | — | — | — | — |
| `voyage-3.5` | 2025-05-20 | $0.06 | — | — | 32K | — | — |
| `voyage-3.5-lite` | 2025-05-20 | $0.02 | — | — | 32K | — | — |
| `voyage-3-large` | 2025-01-07 | $0.18 | — | — | 32K | — | — |
| `voyage-code-3` | 2024-12-04 | $0.18 | — | — | 32K | — | — |
| `voyage-multimodal-3` | 2024-11-12 | $0.6 | — | — | — | — | — |
| `rerank-2` | 2024-09-30 | $0.05 | — | — | — | — | — |
| `rerank-2-lite` | 2024-09-30 | $0.02 | — | — | — | — | — |
| `voyage-3` | 2024-09-18 | $0.06 | — | — | 32K | — | — |
| `voyage-3-lite` | 2024-09-18 | $0.02 | — | — | 32K | — | — |
| `voyage-multilingual-2` | 2024-06-10 | $0.12 | — | — | 32K | — | — |
| `voyage-finance-2` | 2024-06-03 | $0.12 | — | — | 32K | — | — |
| `rerank-1` | 2024-05-29 | $0.05 | — | — | — | — | — |
| `voyage-large-2-instruct` | 2024-05-05 | $0.12 | — | — | 16K | — | — |
| `voyage-law-2` | 2024-04-15 | $0.12 | — | — | 16K | — | — |
| `rerank-lite-1` | 2024-03-25 | $0.02 | — | — | — | — | — |
| `voyage-2` | 2024-01-23 | $0.1 | — | — | 4K | — | — |
| `voyage-code-2` | 2024-01-23 | $0.12 | — | — | — | — | — |
| `voyage-large-2` | 2024-01-23 | $0.12 | — | — | 16K | — | — |
| `voyage-02` | 2023-12-18 | $0.1 | — | — | 4K | — | — |
| `voyage-lite-02-instruct` | 2023-12-18 | $0.1 | — | — | 4K | — | — |
| `voyage-01` | 2023-10-24 | $0.1 | — | — | 4K | — | — |
| `voyage-lite-01` | 2023-10-24 | $0.1 | — | — | 4K | — | — |
| `voyage-lite-01-instruct` | 2023-10-24 | $0.1 | — | — | 4K | — | — |

## ai21 (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `jamba-large` | 2025-08-03 | $2 | $8 | — | 256K | — | — |
| `jamba-mini` | 2025-05-06 | $0.2 | $0.4 | — | 256K | — | — |

## writer (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `palmyra-x6` | 2026-08-13 | $2 | $8 | — | — | 8.2K | — |
| `palmyra-x5` | 2025-04-28 | $0.6 | $6 | — | — | 8.2K | — |
| `palmyra-x4` | 2025-02-27 | $2.5 | $10 | — | 128K | 4.1K | — |

## liquid (7)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `lfm3-1.7b` | 2026-11-06 | $0.08 | $0.2 | $0.02 | 128K | 8.2K | 234 tok/s |
| `lfm2.5-24b-a2b` | 2026-10-13 | $0.05 | $0.7 | $0.025 | 128K | 8.2K | — |
| `d1.2` | — | $0.02 | $0 | — | 65.5K | — | — |
| `d1.2-ultra` | — | $0.042 | $0 | — | 65.5K | — | — |
| `lfm3-audio-2b` | — | $0.1 | $1 | $0.02 | 128K | — | — |
| `lfm3-omni-2b` | — | $0.1 | $1 | $0.02 | 128K | — | — |
| `lfm3-vl-2b` | — | $0.1 | $0.5 | $0.02 | 128K | — | 239 tok/s |

## sakana (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `fugu-max-v1.0` | 2026-09-11 | $2 | $6 | $0.25 | — | 128K | — |
| `fugu-ultra-v2.0` | 2026-09-11 | $5 | $30 | $0.5 | — | 128K | — |
| `sakana-namazu-v1.0` | 2026-08-11 | $1.9 | $6 | $0.3 | 262.1K | 65.5K | — |
| `fugu` | — | $5 | $25 | $0.25 | — | — | — |

## thinkingmachines (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Inkling-2-Mini` | 2026-11-21 | $0.15 | $0.5 | $0.015 | — | 943.7K | 153 tok/s |
| `Inkling-2-Small` | 2026-11-09 | $0.3 | $1 | $0.03 | — | 943.7K | 136 tok/s |
| `Inkling-Small` | 2026-07-30 | $0.58 | $1.44 | $0.116 | 524.3K | 262.1K | 153 tok/s |
| `Inkling` | 2026-07-17 | $1.87 | $4.68 | $0.374 | — | 262.1K | 68 tok/s |
| `Inkling-2-Mini-Base` | — | $0.15 | $0.5 | $0.015 | — | — | — |

