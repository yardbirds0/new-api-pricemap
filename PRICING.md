# PriceMap Open LLM Pricing & Specs

- **Generated At (UTC)**: `2027-01-02T00:51:28Z`
- **Exchange Rate**: `1 USD = 6.6795 CNY`
- **Active Official Models**: `862` across `93` vendors
- **Machine-Readable JSON**: [`/api/v1/models.json`](./api/v1/models.json) · [`/api/v1/meta.json`](./api/v1/meta.json) · [`/api/v1/pricing.csv`](./api/v1/pricing.csv)

> Token-billed models are priced per 1M tokens in decimal strings; TTS/ASR models with duration, character, or UTF-8 byte billing show their explicit unit. Missing fields indicate unknown/unreported (never zero).

## openai (91)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gpt-6.2-cyber` | 2026-12-21 | $40 | $200 | $2 | — | 128K | — |
| `gpt-6.3-astra` | 2026-12-11 | $8 | $40 | $0.4 | — | 128K | 46 tok/s |
| `gpt-6-astra-healthcare` | 2026-11-24 | $10 | $50 | $1 | — | — | — |
| `gpt-6.1-sol-healthcare` | 2026-11-24 | $2 | $10 | $0.1 | — | — | — |
| `gpt-6.2-astra-healthcare` | 2026-11-24 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.2-sol-healthcare` | 2026-11-24 | $2 | $10 | $0.1 | — | — | — |
| `gpt-6.2-astra` | 2026-11-17 | $8 | $40 | $0.4 | — | 128K | 58 tok/s |
| `gpt-6.2-astra-law` | 2026-11-17 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.2-sol` | 2026-11-17 | $2 | $10 | $0.1 | — | 128K | 73 tok/s |
| `gpt-6-cyber` | 2026-11-05 | $20 | $100 | $2 | — | 128K | — |
| `gpt-6-rosalind` | 2026-10-30 | $10 | $50 | $1 | — | — | — |
| `gpt-6.1-terra` | 2026-10-26 | $1 | $5 | $0.05 | — | 128K | 69 tok/s |
| `gpt-5-search-api` | 2026-10 | $1.25 | $10 | $0.125 | — | — | — |
| `gpt-6.1-sol` | 2026-09-29 | $2 | $10 | $0.1 | — | 128K | 51 tok/s |
| `gpt-6-luna` | 2026-09-22 | $0.1 | $0.5 | $0.01 | — | 128K | 112 tok/s |
| `gpt-6-sol` | 2026-09-22 | $2 | $10 | $0.2 | — | 128K | 133 tok/s |
| `gpt-live-1` | 2026-09-10 | $0.05 /min | — | — | — | — | — |
| `gpt-rosalind-research` | 2026-09-08 | $5 | $25 | $0.5 | — | — | — |
| `gpt-6-astra` | 2026-09-03 | $10 | $50 | $1 | — | 128K | 76 tok/s |
| `gpt-6-astra-law` | 2026-09 | $10 | $50 | $1 | — | — | — |
| `gpt-5.6-cyber` | 2026-08-07 | $12.5 | $75 | $1.25 | 400K | 128K | — |
| `gpt-live-transcribe` (ASR) | 2026-07-28 | $0.017 /min | — | — | — | — | TTFP 255.9ms / WER 3.85% |
| `gpt-transcribe` (ASR) | 2026-07-28 | $0.0045 /min | — | — | — | — | 65.4x / WER 3.25% |
| `gpt-5.6-luna` | 2026-07-09 | $0.2 | $1.2 | $0.02 | — | 128K | 99 tok/s |
| `gpt-5.6-sol` | 2026-07-09 | $5 | $30 | $0.5 | — | 128K | 123 tok/s |
| `gpt-5.6-terra` | 2026-07-09 | $2 | $12 | $0.2 | — | 128K | 72 tok/s |
| `gpt-realtime-2.1` | 2026-07-06 | $4 | $24 | $0.4 | 128K | 32K | — |
| `gpt-realtime-2.1-mini` | 2026-07-06 | $0.6 | $2.4 | $0.06 | 128K | 32K | — |
| `gpt-5.5-cyber-preview` | 2026-05-07 | $12.5 | $75 | $1.25 | — | — | — |
| `gpt-realtime-2` | 2026-05-07 | $4 | $24 | $0.4 | 128K | 32K | — |
| `gpt-realtime-translate` (ASR) | 2026-05-07 | $0.034 /min | — | — | 16K | 2K | — |
| `gpt-realtime-whisper` (ASR) | 2026-05-07 | $0.017 /min | — | — | 16K | 2K | TTFP 178.4ms / WER 4.68% |
| `chat-latest` | 2026-05-05 | $5 | $30 | $0.5 | 400K | 128K | — |
| `gpt-5.5` | 2026-04-24 | $5 | $30 | $0.5 | — | 128K | 84 tok/s |
| `gpt-5.5-pro` | 2026-04-24 | $30 | $180 | — | — | 128K | 14 tok/s |
| `gpt-rosalind-discovery` | 2026-04-16 | $5 | $25 | $0.5 | — | — | — |
| `gpt-5.4-mini` | 2026-03-17 | $0.75 | $4.5 | $0.075 | 400K | 128K | 157 tok/s |
| `gpt-5.4-nano` | 2026-03-17 | $0.2 | $1.25 | $0.02 | 400K | 128K | 126 tok/s |
| `gpt-5.4` | 2026-03-05 | $2.5 | $15 | $0.25 | — | 128K | 90 tok/s |
| `gpt-5.4-pro` | 2026-03-05 | $30 | $180 | — | — | 128K | 6 tok/s |
| `gpt-5.3-codex` | 2026-02-24 | $1.75 | $14 | $0.175 | 400K | 128K | 101 tok/s |
| `gpt-audio-1.5` | 2026-02-23 | $2.5 | $10 | — | 128K | 16.4K | — |
| `gpt-realtime-1.5` | 2026-02-23 | $4 | $16 | $0.4 | 32K | 4.1K | — |
| `gpt-4o-mini-transcribe` (ASR) | 2025-12-15 | $3 | $5 | — | 16K | 2K | WER 3.26% |
| `gpt-4o-mini-tts` (TTS) | 2025-12-15 | $0.6 | $12 | — | — | — | TTFA 728ms / Elo 1024 |
| `gpt-5.2` | 2025-12-10 | $1.75 | $14 | $0.175 | 400K | 128K | 65 tok/s |
| `gpt-5.2-pro` | 2025-12-10 | $21 | $168 | — | 400K | 128K | 37 tok/s |
| `gpt-5.1` | 2025-11-13 | $1.25 | $10 | $0.125 | 400K | 128K | 104 tok/s |
| `gpt-5-pro` | 2025-10-06 | $15 | $120 | — | 400K | 272K | — |
| `gpt-audio-mini` | 2025-10-06 | $0.6 | $2.4 | — | 128K | 16.4K | — |
| `gpt-realtime-mini` | 2025-10-06 | $0.6 | $2.4 | $0.06 | 32K | 4.1K | — |
| `gpt-audio` | 2025-08-28 | $2.5 | $10 | — | 128K | 16.4K | — |
| `gpt-realtime` | 2025-08-28 | $4 | $16 | $0.4 | 32K | 4.1K | — |
| `gpt-5` | 2025-08-07 | $1.25 | $10 | $0.125 | 400K | 128K | 93 tok/s |
| `gpt-5-mini` | 2025-08-07 | $0.25 | $2 | $0.025 | 400K | 128K | 134 tok/s |
| `gpt-5-nano` | 2025-08-07 | $0.05 | $0.4 | $0.005 | 400K | 128K | 249 tok/s |
| `gpt-oss-120b` | 2025-08-04 | Open Weights (Local) · apache-2.0 | — | — | 131.1K | 118K | 225 tok/s |
| `gpt-oss-20b` | 2025-08-04 | Open Weights (Local) · apache-2.0 | — | — | 131.1K | 118K | 386 tok/s |
| `o3-pro` | 2025-06-10 | $20 | $80 | — | 200K | 100K | — |
| `o3` | 2025-04-16 | $2 | $8 | $0.5 | 200K | 100K | — |
| `gpt-4.1` | 2025-04-14 | $2 | $8 | $0.5 | — | 32.8K | 130 tok/s |
| `gpt-4.1-mini` | 2025-04-14 | $0.4 | $1.6 | $0.1 | — | 32.8K | 64 tok/s |
| `whisper-large-v3-turbo` (ASR) | 2024-10-01 | Open Weights (Local) · mit | — | — | — | — | — |
| `omni-moderation-latest` | 2024-09-26 | $0 | — | — | — | — | — |
| `gpt-4o-mini` | 2024-07-18 | $0.15 | $0.6 | $0.075 | 128K | 16.4K | 53 tok/s |
| `gpt-4o` | 2024-05-13 | $2.5 | $10 | $1.25 | 128K | 16.4K | 122 tok/s |
| `text-embedding-3-large` | 2024-01-25 | $0.13 | — | — | 8.2K | 3.1K | — |
| `text-embedding-3-small` | 2024-01-25 | $0.02 | — | — | 8.2K | 1.5K | — |
| `whisper-large-v3` (ASR) | 2023-11-07 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 7.44% |
| `tts-1` (TTS) | 2023-11-06 | $15 /1M chars | — | — | — | — | TTFA 1526.7ms / Elo 1090.6 |
| `tts-1-hd` (TTS) | 2023-11-06 | $30 /1M chars | — | — | — | — | TTFA 2561.2ms / Elo 1108.2 |
| `text-embedding-ada-002` | 2022-12-15 | $0.1 | — | — | 8.2K | 1.5K | — |
| `whisper-large-v2` (ASR) | 2022-12-05 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 7.84% |
| `whisper-base` (ASR) | 2022-09-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `whisper-large` (ASR) | 2022-09-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 7.94% |
| `whisper-medium` (ASR) | 2022-09-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `whisper-small` (ASR) | 2022-09-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `whisper-tiny` (ASR) | 2022-09-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `gpt-4o-transcribe` (ASR) | — | $6 | $10 | — | 16K | 2K | WER 8.02% |
| `gpt-4o-transcribe-diarize` (ASR) | — | $6 | $10 | — | 16K | 2K | — |
| `gpt-6-luna-healthcare` | — | $0.1 | $0.5 | $0.01 | — | — | — |
| `gpt-6.1-terra-healthcare` | — | $1 | $5 | $0.05 | — | — | — |
| `gpt-6.3-astra-healthcare` | — | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.3-astra-law` | — | $8 | $40 | $0.4 | — | — | — |
| `gpt-live-1.1` | — | $0.05 /min | — | — | — | — | — |
| `gpt-live-1.2` | — | $0.05 /min | — | — | — | — | — |
| `whisper-1` (ASR) | — | $0.006 /min | — | — | — | — | — |
| `whisper-base.en` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 10.32% |
| `whisper-medium.en` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 8.09% |
| `whisper-small.en` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 8.59% |
| `whisper-tiny.en` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 12.81% |

## anthropic (23)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `claude-opus-5-6` | 2026-12-21 | $4 | $20 | $0.2 | — | 128K | 115 tok/s |
| `claude-sonnet-5-6` | 2026-12-21 | $2 | $10 | $0.1 | — | 128K | 148 tok/s |
| `claude-fable-5-2` | 2026-11-09 | $8 | $40 | $0.2 | — | 128K | 106 tok/s |
| `claude-mythos-5-2` | 2026-11-09 | $8 | $40 | $0.2 | — | 128K | — |
| `claude-haiku-5-5` | 2026-10-07 | $0.1 | $0.5 | $0.01 | — | 128K | 221 tok/s |
| `claude-sonnet-5-5` | 2026-09-28 | $2 | $10 | $0.1 | — | 128K | 142 tok/s |
| `claude-opus-5-5` | 2026-09-22 | $4 | $20 | $0.2 | — | 128K | 114 tok/s |
| `claude-fable-5-1` | 2026-09-01 | $10 | $50 | $0.25 | — | 128K | 83 tok/s |
| `claude-mythos-5-1` | 2026-09-01 | $10 | $50 | $0.25 | — | 128K | — |
| `claude-opus-5` | 2026-07-24 | $5 | $25 | $0.5 | — | 128K | 83 tok/s |
| `claude-sonnet-5` | 2026-06-30 | $2 | $10 | $0.2 | — | 128K | 90 tok/s |
| `claude-fable-5` | 2026-06-09 | $10 | $50 | $1 | — | 128K | 86 tok/s |
| `claude-mythos-5` | 2026-06-09 | $10 | $50 | $1 | — | 128K | — |
| `claude-opus-4-8` | 2026-05-27 | $5 | $25 | $0.5 | — | 128K | 85 tok/s |
| `claude-opus-4-7` | 2026-04-16 | $5 | $25 | $0.5 | — | 128K | 74 tok/s |
| `claude-sonnet-4-6` | 2026-02-17 | $3 | $15 | $0.3 | — | 128K | 57 tok/s |
| `claude-opus-4-6` | 2026-02-04 | $5 | $25 | $0.5 | — | 128K | 55 tok/s |
| `claude-opus-4-5` | 2025-11-24 | $5 | $25 | $0.5 | 200K | 64K | 69 tok/s |
| `claude-haiku-4-5` | 2025-10-15 | $1 | $5 | $0.1 | 200K | 64K | 94 tok/s |
| `claude-sonnet-4-5` | 2025-09-29 | $3 | $15 | $0.3 | — | 64K | 95 tok/s |
| `claude-opus-4-1` | 2025-08-05 | $15 | $75 | $1.5 | 200K | 32K | — |
| `claude-opus-4` | 2025-05-22 | $15 | $75 | $1.5 | — | — | — |
| `claude-sonnet-4` | 2025-05-22 | $3 | $15 | $0.3 | — | — | — |

## google-gemini (53)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gemini-helium` | 2026-12-18 | $1.5 | $7.5 | $0.075 | — | 65.5K | 199 tok/s |
| `gemini-live-1` | 2026-12-16 | $0.75 | $4.5 | $0.0375 | — | 65.5K | — |
| `gemini-live-duplex-1` | 2026-12-16 | $0.09 /min | — | — | — | — | — |
| `gemini-decision-2` | 2026-12-15 | $0.1 | — | — | — | — | — |
| `gemini-3.5-transcribe` (ASR) | 2026-12-10 | $2 | $12 | — | — | — | 118.6x / WER 2.54% |
| `gemini-3.5-transcribe-live` (ASR) | 2026-12-10 | $3.5 | $21 | — | — | — | TTFP 281.8ms / WER 2.68% |
| `gemini-transcribe-1` (ASR) | 2026-12-10 | $1.25 | $7.5 | — | — | 262.1K | 153x / WER 2.14% |
| `gemini-transcribe-live-1` (ASR) | 2026-12-10 | $2.5 | $15 | — | — | 8.2K | TTFP 223.6ms / WER 2.43% |
| `gemini-4-live` | 2026-12-02 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-4-live-translate` | 2026-12-02 | $3.5 | $21 | — | — | 32.8K | — |
| `gemini-4-neon` | 2026-11-18 | $3 | $15 | $0.15 | — | 65.5K | 121 tok/s |
| `gemini-4-hydrogen` | 2026-11-12 | $1.5 | $7.5 | $0.075 | — | 65.5K | 184 tok/s |
| `gemini-decision-1` | 2026-11-11 | $0.1 | — | — | — | — | — |
| `gemini-4-carbon` | 2026-11-10 | $4 | $20 | $0.2 | — | 65.5K | 69 tok/s |
| `gemini-omni-1.2-flash` | 2026-11-05 | $1.5 | $9 | — | 131.1K | 65.5K | — |
| `gemini-3.8-flash-tts` (TTS) | 2026-11-04 | $0.5 | $9 | — | — | 16.4K | TTFA 564.7ms / Elo 1286.9 |
| `gemini-4-argon` | 2026-10-13 | $4 | $20 | $0.2 | — | 943.7K | 82 tok/s |
| `gemini-3.8-flash-lite-tts` (TTS) | 2026-09-22 | $0.5 | $6 | — | — | 16.4K | TTFA 286.9ms / Elo 1269.9 |
| `gemini-3.8-live` | 2026-09-15 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-3.8-flash` | 2026-09-02 | $0.75 | $3.75 | $0.075 | — | 65.5K | 109 tok/s |
| `gemini-omni-1.1-flash` | 2026-08-27 | $1.5 | $9 | — | 131.1K | 65.5K | — |
| `gemini-robotics-er-2-preview` | 2026-07-30 | $1 | $5 | $0.1 | — | — | — |
| `gemini-robotics-er-2-streaming-preview` | 2026-07-30 | $1 | $5 | — | — | — | — |
| `gemini-3.5-flash-lite` | 2026-07-21 | $0.3 | $2.5 | $0.03 | — | 65.5K | 311 tok/s |
| `gemini-3.6-flash` | 2026-07-21 | $0.75 | $3.75 | $0.075 | — | 65.5K | 170 tok/s |
| `gemini-3.1-flash-lite` | 2026-05-07 | $0.25 | $1.5 | $0.025 | — | 65.5K | 387 tok/s |
| `gemini-embedding-2` | 2026-04-22 | $0.2 | — | — | 8.2K | 1 | — |
| `gemini-3.1-flash-tts-preview` (TTS) | 2026-04-15 | $1 | $20 | — | — | 16.4K | TTFA 1001.6ms / Elo 1222.6 |
| `gemini-3.1-flash-live-preview` | 2026-03-26 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-3.1-pro-preview` | 2026-02-19 | $2 | $12 | $0.2 | — | 65.5K | 98 tok/s |
| `gemini-3.1-pro-preview-customtools` | 2026-02-19 | $2 | $12 | $0.2 | — | 65.5K | 78 tok/s |
| `medasr` (ASR) | 2025-12-18 | Open Weights (Local) | — | — | — | — | — |
| `gemini-3-flash-preview` | 2025-12-17 | $0.5 | $3 | $0.05 | — | 65.5K | 158 tok/s |
| `gemini-2.5-flash-native-audio-preview-12-2025` | 2025-12-12 | $0.5 | $2 | — | — | 8.2K | — |
| `gemini-2.5-flash-lite` | 2025-07-22 | $0.1 | $0.4 | $0.01 | — | 65.5K | 298 tok/s |
| `gemini-embedding-001` | 2025-07-14 | $0.15 | — | — | 2K | 1 | — |
| `gemini-2.5-flash` | 2025-06-17 | $0.3 | $2.5 | $0.03 | — | 65.5K | 296 tok/s |
| `gemini-2.5-pro` | 2025-06-05 | $1.25 | $10 | $0.125 | — | 65.5K | 87 tok/s |
| `gemini-2.5-flash-preview-tts` (TTS) | 2025-05-20 | $0.5 | $10 | — | — | 16.4K | TTFA 4072.6ms / Elo 1078.3 |
| `gemini-2.5-pro-preview-tts` (TTS) | 2025-05-20 | $1 | $20 | — | — | 16.4K | TTFA 21889ms / Elo 1040.6 |
| `chirp-3-hd` (TTS) | 2025-03-12 | $30 /1M chars | — | — | — | — | TTFA 1660.5ms / Elo 1063.8 / WER 1.45% |
| `gemma-7b` | 2024-02-08 | Open Weights (Local) · gemma | — | — | — | — | — |
| `chirp-3` (ASR) | — | $0.016 /min | — | — | — | — | TTFP 1204ms / WER 4.86% |
| `chirp-3-batch` (ASR) | — | $0.003 /min | — | — | — | — | — |
| `chirp-3-instant-custom-voice` (TTS) | — | $60 /1M chars | — | — | — | — | — |
| `gemini-3.5-live-translate-preview` | — | $3.5 | $21 | — | — | 65.5K | — |
| `gemini-3.8-live-extended-thinking` | — | $0.75 | $4.5 | — | — | 65.5K | — |
| `google-cloud-stt-medical` (ASR) | — | $0.078 /min | — | — | — | — | — |
| `google-cloud-tts-neural2` (TTS) | — | $16 /1M chars | — | — | — | — | — |
| `google-cloud-tts-polyglot` (TTS) | — | $16 /1M chars | — | — | — | — | — |
| `google-cloud-tts-standard` (TTS) | — | $4 /1M chars | — | — | — | — | — |
| `google-cloud-tts-studio` (TTS) | — | $160 /1M chars | — | — | — | — | — |
| `google-cloud-tts-wavenet` (TTS) | — | $4 /1M chars | — | — | — | — | — |

## deepseek (10)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `deepseek-flash` | 2026-12-14 | ¥2 (off-peak ¥1) | ¥8 | ¥0.04 | — | 393.2K | 209 tok/s |
| `DeepSeek-V4-Flash-0731` | 2026-07-31 | Open Weights (Local) · mit | — | — | — | 384K | 153 tok/s |
| `deepseek-v4-pro` | 2026-04-24 | ¥9 (off-peak ¥4.5) | ¥27 | ¥0.3 | — | 393.2K | 78 tok/s |
| `DeepSeek-V4-Flash` | 2026-04-22 | Open Weights (Local) · mit | — | — | — | 393.2K | — |
| `DeepSeek-R1-0528` | 2025-05-28 | Open Weights (Local) · mit | — | — | 163.8K | 32.8K | — |
| `DeepSeek-V3-0324` | 2025-03-24 | Open Weights (Local) · mit | — | — | — | — | — |
| `DeepSeek-R1` | 2025-01-20 | Open Weights (Local) · mit | — | — | — | — | 72 tok/s |
| `DeepSeek-V3` | 2024-12-25 | Open Weights (Local) | — | — | — | — | 40 tok/s |
| `deepseek-asr` (ASR) | — | ¥0.39 /hr | — | — | — | — | — |
| `deepseek-tts` (TTS) | — | ¥1.5 /10K chars | — | — | — | — | — |

## xai (18)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `grok-5-beta` | 2026-12-31 | $1 | $3 | $0.1 | 576K | — | — |
| `grok-4.7` | 2026-09-21 | $2 | $6 | $0.5 | 500K | 450K | 64 tok/s |
| `grok-voice-transcribe-2.0-streaming` (ASR) | 2026-09-18 | $0.2 /hr | — | — | — | — | TTFP 488.7ms / WER 2.54% |
| `grok-voice-transcribe-2.0` (ASR) | 2026-09 | $0.1 /hr | — | — | — | — | 150.3x / WER 2.23% |
| `grok-4.6` | 2026-08-12 | $2 | $6 | $0.5 | 500K | 450K | 86 tok/s |
| `grok-4.5` | 2026-07-08 | $2 | $6 | $0.3 | 500K | 450K | 81 tok/s |
| `grok-build-0.1` | 2026-05 | $1 | $2 | $0.2 | 256K | 256K | — |
| `grok-4.3` | 2026-04-30 | $1.25 | $2.5 | $0.2 | — | 900K | 80 tok/s |
| `grok-4.20` | 2026-03-31 | $1.25 | $2.5 | $0.2 | — | — | 122 tok/s |
| `grok-4.20-multi-agent` | 2026-03-31 | $1.25 | $2.5 | $0.2 | — | — | 604.5 tok/s |
| `grok-tts` (TTS) | 2026-03-16 | $15 /1M chars | — | — | — | — | TTFA 252.9ms / Elo 1168 / WER 1.47% |
| `grok-4.20-0309-non-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-0309-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-multi-agent-0309` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-non-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | — | 124 tok/s |
| `grok-4.20-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | — | — |
| `grok-code-fast-1` | 2025-08-28 | $1 | $2 | $0.2 | — | — | — |
| `grok-1` | 2024-03-17 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## alibaba-qwen (140)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `qwen4-35b-a3b` | 2026-12-04 | ¥0.4 | ¥2.4 | — | — | 65.5K | 83 tok/s |
| `qwen4-max` | 2026-11-16 | ¥10 | ¥30 | — | — | 131.1K | 90 tok/s |
| `qwen-audio-3.1-tts-plus` (TTS) | 2026-10-21 | ¥1.4 /10K chars | — | — | — | — | Elo 1365.8 |
| `qwen3.8-omni-flash` | 2026-09-18 | ¥0.8 | ¥2.7 | ¥0.1 | — | 131.1K | 51 tok/s |
| `qwen-audio-3.0-tts-plus` (TTS) | 2026-09-15 | ¥1.4 /10K chars | — | — | — | — | Elo 1266.9 |
| `qwen3.8-max-0902` | 2026-09-02 | ¥12 | ¥36 | — | — | 131.1K | 81 tok/s |
| `qwen3.8-flash` | 2026-08-26 | ¥0.8 | ¥2.7 | — | — | 128K | 76 tok/s |
| `qwen3.8-27b` | 2026-08-14 | ¥3 | ¥12 | — | — | 235.9K | 59 tok/s |
| `qwen3.8-2.4t-a95b` | 2026-08-12 | ¥12 | ¥36 | — | — | 900K | 42 tok/s |
| `qwen3.8-max` | 2026-08-03 | ¥12 | ¥36 | — | — | 128K | 70 tok/s |
| `qwen3.7-flash` | 2026-07-27 | ¥0.2 | ¥0.8 | — | — | 131.1K | 71 tok/s |
| `qwen3.7-flash-2026-07-15` | 2026-07-15 | ¥0.2 | ¥0.8 | — | — | — | — |
| `fun-asr-flash-2026-06-15` (ASR) | 2026-06-15 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3.7-max-2026-06-08` | 2026-06-08 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-plus` | 2026-06-03 | ¥2 | ¥8 | — | — | 128K | 71 tok/s |
| `qwen3.7-plus-2026-05-26` | 2026-05-26 | ¥2 | ¥8 | — | — | — | — |
| `qwen3.7-max` | 2026-05-21 | ¥12 | ¥36 | — | — | 131.1K | 161 tok/s |
| `qwen3.7-max-preview` | 2026-05-21 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-max-2026-05-20` | 2026-05-20 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-max-2026-05-17` | 2026-05-17 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.6-27b` | 2026-04-27 | ¥3 | ¥18 | — | 262.1K | 81.9K | 49 tok/s |
| `qwen3.6-35b-a3b` | 2026-04-27 | ¥1.8 | ¥10.8 | — | 256K | 65.5K | 89 tok/s |
| `qwen3.6-flash` | 2026-04-27 | ¥1.2 | ¥7.2 | — | — | 65.5K | 84 tok/s |
| `qwen3.5-plus-2026-04-20` | 2026-04-20 | ¥0.8 | ¥4.8 | — | — | — | — |
| `qwen3.6-flash-2026-04-16` | 2026-04-16 | ¥1.2 | ¥7.2 | — | — | — | — |
| `qwen3.6-plus` | 2026-04-02 | ¥2 | ¥12 | — | — | 65.5K | 52 tok/s |
| `qwen3.6-plus-2026-04-02` | 2026-04-02 | ¥2 | ¥12 | — | — | — | — |
| `qwen3.5-omni-flash-2026-03-15` | 2026-03-15 | ¥2.2 | ¥13.3 | — | — | — | — |
| `qwen3.5-omni-plus-2026-03-15` | 2026-03-15 | ¥7 | ¥40 | — | — | — | — |
| `fun-asr-realtime-2026-02-28` (ASR) | 2026-02-28 | ¥0.00033 /s | — | — | — | — | — |
| `gui-plus-2026-02-26` | 2026-02-26 | ¥1.5 | ¥4.5 | — | — | — | — |
| `qwen-flash-character-2026-02-26` | 2026-02-26 | ¥0.18 | ¥1.5 | — | — | — | — |
| `qwen3.5-flash-2026-02-23` | 2026-02-23 | ¥0.2 | ¥2 | — | — | — | — |
| `qwen3.5-397b-a17b` | 2026-02-16 | ¥1.2 | ¥7.2 | — | 256K | 235.9K | 46 tok/s |
| `qwen3.5-plus` | 2026-02-15 | ¥0.8 | ¥4.8 | — | — | 65.5K | — |
| `qwen3.5-plus-2026-02-15` | 2026-02-15 | ¥0.8 | ¥4.8 | — | — | — | — |
| `Qwen3-Coder-Next` | 2026-01-30 | Open Weights (Local) · apache-2.0 | — | — | 262.1K | 235.9K | 64 tok/s |
| `fun-asr-flash-8k-realtime-2026-01-28` (ASR) | 2026-01-28 | ¥0.00022 /s | — | — | — | — | — |
| `Qwen3-ASR-0.6B` (ASR) | 2026-01-28 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 6.42% |
| `Qwen3-ASR-1.7B` (ASR) | 2026-01-28 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 5.76% |
| `Qwen3-TTS-12Hz-1.7B-CustomVoice` (TTS) | 2026-01-21 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `Qwen3-TTS-12Hz-1.7B-VoiceDesign` (TTS) | 2026-01-21 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `qwen3.5-122b-a10b` | 2025-12-19 | ¥0.8 | ¥6.4 | — | 256K | 65.5K | 87 tok/s |
| `qwen3.5-27b` | 2025-12-19 | ¥0.6 | ¥4.8 | — | 256K | 65.5K | 21 tok/s |
| `qwen3.5-35b-a3b` | 2025-12-19 | ¥0.4 | ¥3.2 | — | 256K | 81.9K | — |
| `qwen3.5-flash` | 2025-12-19 | ¥0.2 | ¥2 | — | — | 65.5K | — |
| `qwen-deep-research-2025-12-15` | 2025-12-15 | ¥79 | ¥236 | — | — | — | — |
| `qwen-mt-lite` | 2025-12-15 | ¥0.6 | ¥1.6 | — | 16K | — | — |
| `Fun-CosyVoice3-0.5B-2512` (TTS) | 2025-12-11 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `fun-asr-mtl-realtime-2025-12-10` (ASR) | 2025-12-10 | ¥0.00033 /s | — | — | — | — | — |
| `qwen-plus-2025-12-01` | 2025-12-01 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-tts-flash` (TTS) | 2025-12-01 | ¥1.6 | ¥10 | — | — | — | — |
| `qwen3-livetranslate-flash-2025-12-01` | 2025-12-01 | ¥10 | ¥10 | — | — | — | — |
| `text-embedding-v4` | 2025-12 | ¥0.5 | — | — | — | — | — |
| `qwen-vl-ocr-2025-11-20` | 2025-11-20 | ¥0.3 | ¥0.5 | — | — | — | — |
| `qwen3-omni-flash` | 2025-09-15 | ¥1.8 | ¥6.9 | — | 65.5K | 16.4K | — |
| `qwen3-tts-flash` (TTS) | 2025-09-15 | ¥0.8 /10K chars | — | — | — | — | TTFA 640ms / Elo 944.5 |
| `qwen3-tts-flash-realtime` (TTS) | 2025-09-15 | ¥1 /10K chars | — | — | — | — | TTFA 741.6ms / WER 2.66% |
| `qwen3-vl-plus` | 2025-09-15 | ¥1 | ¥10 | — | 262.1K | 32.8K | — |
| `fun-asr` (ASR) | 2025-08-25 | ¥0.00022 /s | — | — | — | — | — |
| `fun-asr-realtime` (ASR) | 2025-08-25 | ¥0.00033 /s | — | — | — | — | 20.7x / WER 1.67% |
| `qwen2.5-vl-embedding` | 2025-08-20 | ¥0.7 | — | — | — | — | — |
| `qwen3-asr-flash` (ASR) | 2025-08-20 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3-asr-flash-filetrans` (ASR) | 2025-08-20 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3-asr-flash-realtime` (ASR) | 2025-08-20 | ¥0.00033 /s | — | — | — | — | TTFP 341.1ms / WER 3.51% |
| `qwen3-coder-flash` | 2025-08-20 | ¥1 | ¥4 | — | — | 65.5K | 84 tok/s |
| `qwen-flash` | 2025-07-28 | ¥0.15 | ¥1.5 | — | — | 32.8K | — |
| `qwen-flash-2025-07-28` | 2025-07-28 | ¥0.15 | ¥1.5 | — | — | — | — |
| `qwen3-coder-flash-2025-07-28` | 2025-07-28 | ¥1 | ¥4 | — | — | — | — |
| `qwen3-livetranslate-flash` | 2025-07-28 | ¥10 | ¥10 | — | — | — | — |
| `qwen-plus-2025-07-14` | 2025-07-14 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen3-rerank` | 2025-06-05 | ¥0.5 | — | — | — | — | — |
| `qwen-plus-2025-04-28` | 2025-04-28 | ¥0.8 | ¥2 | — | — | — | — |
| `Qwen3-0.6B` | 2025-04-27 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `qwen-vl-ocr` | 2025-04-13 | ¥0.3 | ¥0.5 | — | 34.1K | 4.1K | — |
| `QwQ-32B` | 2025-03-05 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `qwen-max` | 2025-01-25 | ¥2.4 | ¥9.6 | — | 32K | 8.2K | — |
| `qwen-plus-2025-01-25` | 2025-01-25 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-plus-latest` | 2025-01-25 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-plus-2025-01-12` | 2025-01-12 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-plus-2024-12-20` | 2024-12-20 | ¥0.8 | ¥2 | — | — | — | — |
| `QwQ-32B-Preview` | 2024-11-27 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `Qwen2.5-Coder-32B-Instruct` | 2024-11-06 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `qwen-vl-ocr-2024-10-28` | 2024-10-28 | ¥5 | ¥5 | — | — | — | — |
| `text-embedding-v3` | 2024-09-19 | ¥0.5 | — | — | — | — | — |
| `SenseVoiceSmall` (ASR) | 2024-07-03 | Open Weights (Local) | — | — | — | — | — |
| `qwen-long` | 2024-05-21 | ¥0.5 | ¥2 | — | — | — | — |
| `qwen-plus` | 2024-01-07 | ¥0.8 | ¥2 | — | — | 32.8K | 56 tok/s |
| `text-embedding-v2` | 2023-11 | ¥0.7 | — | — | — | — | — |
| `text-embedding-v1` | 2023-08 | ¥0.7 | — | — | — | — | — |
| `cosyvoice-v2` (TTS) | — | ¥2 /10K chars | — | — | — | — | Elo 1380 |
| `cosyvoice-v3-flash` (TTS) | — | ¥1 /10K chars | — | — | — | — | — |
| `cosyvoice-v3-plus` (TTS) | — | ¥2 /10K chars | — | — | — | — | — |
| `cosyvoice-v3.5-flash` (TTS) | — | ¥0.8 /10K chars | — | — | — | — | — |
| `cosyvoice-v3.5-plus` (TTS) | — | ¥1.5 /10K chars | — | — | — | — | — |
| `decision-model` | — | ¥0.3 | — | — | — | — | — |
| `fun-asr-flash-8k-realtime` (ASR) | — | ¥0.00022 /s | — | — | — | — | — |
| `gte-rerank-v2` | — | ¥0.8 | — | — | — | — | — |
| `gui-plus` | — | ¥1.5 | ¥4.5 | — | — | — | — |
| `multimodal-embedding-v1` | — | ¥0.7 | — | — | — | — | — |
| `paraformer-8k-v2` (ASR) | — | ¥0.00008 /s | — | — | — | — | — |
| `paraformer-realtime-8k-v2` (ASR) | — | ¥0.00024 /s | — | — | — | — | — |
| `paraformer-realtime-v2` (ASR) | — | ¥0.00024 /s | — | — | — | — | — |
| `paraformer-v2` (ASR) | — | ¥0.00008 /s | — | — | — | — | — |
| `qwen-audio-3.0-asr-flash` (ASR) | — | ¥0.00022 /s | — | — | — | — | — |
| `qwen-audio-3.0-asr-flash-filetrans` (ASR) | — | ¥0.00022 /s | — | — | — | — | — |
| `qwen-audio-3.0-asr-flash-streaming` (ASR) | — | ¥0.00033 /s | — | — | — | — | — |
| `qwen-audio-3.0-tts-flash` (TTS) | — | ¥1 /10K chars | — | — | — | — | — |
| `qwen-audio-3.1-asr-flash` (ASR) | — | ¥0.8 | ¥2.7 | — | — | — | — |
| `qwen-audio-3.1-asr-flash-filetrans` (ASR) | — | ¥0.8 | ¥2.7 | — | — | — | — |
| `qwen-audio-3.1-asr-flash-message` (ASR) | — | ¥6 | ¥4.5 | — | — | — | — |
| `qwen-audio-3.1-asr-flash-streaming` (ASR) | — | ¥6 | ¥4.5 | — | — | — | TTFP 210.6ms / WER 1.87% |
| `qwen-audio-3.1-tts-flash` (TTS) | — | ¥1.5 | ¥12 | — | — | — | — |
| `qwen-audio-3.1-tts-next` (TTS) | — | ¥6 | ¥12 | — | — | — | — |
| `qwen-audio-4-asr` (ASR) | — | ¥0.0002 /s | — | — | — | — | 36x / WER 1.58% |
| `qwen-audio-4-asr-streaming` (ASR) | — | ¥0.00025 /s | — | — | — | — | — |
| `qwen-audio-4-tts` (TTS) | — | ¥1.4 /10K chars | — | — | — | — | TTFA 456ms / Elo 1030 |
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
| `qwen3.5-omni-flash` | — | ¥2.2 | ¥13.3 | — | — | — | 23 tok/s |
| `qwen3.5-omni-plus` | — | ¥7 | ¥40 | — | — | — | 101 tok/s |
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

## zhipu (41)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `GLM-5.4` | 2026-11-23 | ¥8 | ¥28 | ¥2 | — | 128K | 99 tok/s |
| `GLM-5.3-FlashX-Legal` | 2026-11-02 | ¥2 | ¥7 | ¥0.57 | — | 128K | 107 tok/s |
| `GLM-5.3-FlashX` | 2026-09-18 | ¥2 | ¥7 | ¥0.57 | — | 128K | 102 tok/s |
| `GLM-5.3-Flash` | 2026-08-26 | ¥0.8 | ¥2.8 | ¥0.23 | — | 128K | 59 tok/s |
| `GLM-5.3` | 2026-08-18 | ¥8 | ¥28 | ¥2 | — | 128K | 95 tok/s |
| `GLM-5.2` | 2026-06-16 | ¥8 | ¥28 | ¥2 | — | 128K | 193 tok/s |
| `GLM-5.1` | 2026-04-07 | ¥6 | ¥24 | ¥1.3 | 200K | 128K | 96 tok/s |
| `GLM-5V-Turbo` | 2026-04-01 | ¥5 | ¥22 | ¥1.2 | 200K | 128K | 37 tok/s |
| `GLM-5-Turbo` | 2026-03-15 | ¥5 | ¥22 | ¥1.2 | 200K | 128K | — |
| `GLM-5` | 2026-02-11 | ¥4 | ¥18 | ¥1 | 200K | 128K | 96 tok/s |
| `GLM-OCR` | 2026-02-03 | ¥0.2 | ¥0.2 | — | — | — | — |
| `GLM-4.7-Flash` | 2026-01-19 | ¥0 | ¥0 | ¥0 | 200K | 128K | 167 tok/s |
| `GLM-4.7-FlashX` | 2026-01-19 | ¥0.5 | ¥3 | ¥0.1 | 200K | 128K | — |
| `GLM-4.7` | 2025-12-22 | ¥2 | ¥8 | ¥0.4 | 200K | 128K | 93 tok/s |
| `GLM-TTS` (TTS) | 2025-12-11 | ¥2 /10K chars | — | — | — | — | — |
| `GLM-ASR-2512` (ASR) | 2025-12-10 | ¥16 | — | — | — | — | — |
| `GLM-ASR-Nano-2512` (ASR) | 2025-12-09 | Open Weights (Local) · mit | — | — | — | — | — |
| `GLM-4.6V` | 2025-12-08 | ¥1 | ¥3 | ¥0.2 | 128K | 32K | 73 tok/s |
| `GLM-4.6V-Flash` | 2025-12-08 | ¥0 | ¥0 | ¥0 | 128K | 32K | — |
| `GLM-4.6V-FlashX` | 2025-12-08 | ¥0.15 | ¥1.5 | ¥0.03 | — | — | — |
| `GLM-4.5V` | 2025-08-11 | ¥2 | ¥6 | ¥0.4 | 65.5K | 16.4K | — |
| `GLM-4.5-Air` | 2025-07-25 | ¥0.8 | ¥2 | ¥0.16 | 128K | 96K | 53 tok/s |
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

## moonshot-kimi (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `kimi-k3.2-flash` | 2026-12-25 | ¥2 | ¥8 | ¥0.04 | — | 943.7K | 146 tok/s |
| `kimi-k3.1-pro` | 2026-10-23 | ¥13 | ¥68 | ¥1.3 | — | 943.7K | 39 tok/s |
| `kimi-k3.1-pro-highspeed` | 2026-10-23 | ¥26 | ¥136 | ¥1.3 | — | — | — |
| `kimi-k3` | 2026-07-16 | ¥20 | ¥100 | ¥2 | — | 943.7K | 51 tok/s |
| `kimi-k2.7-code` | 2026-06-12 | ¥6.5 | ¥27 | ¥1.3 | 262.1K | 235.9K | 71 tok/s |
| `kimi-k2.7-code-highspeed` | 2026-06-12 | ¥13 | ¥54 | ¥2.6 | 262.1K | 262.1K | — |
| `kimi-k2.6` | 2026-04-20 | ¥6.5 | ¥27 | ¥1.1 | 262.1K | 235.9K | 51 tok/s |
| `Kimi-K2-Instruct` | 2025-07-11 | Open Weights (Local) | — | — | — | — | — |

## minimax-cn (15)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `MiniMax-Internal-Model` | 2026-12-11 | ¥5 | ¥20 | ¥0.3 | — | — | — |
| `MiniMax-M4` | 2026-12-03 | ¥5 | ¥20 | ¥0.3 | — | 524.3K | 80 tok/s |
| `MiniMax-M3.1-Flash` | 2026-10-19 | ¥1 | ¥4 | ¥0.1 | — | 524.3K | 132 tok/s |
| `MiniMax-H3-Context-IR` | 2026-07-31 | ¥5.8 | ¥23 | — | — | — | — |
| `MiniMax-M3` | 2026-05-31 | ¥2.1 | ¥8.4 | ¥0.42 | — | 512K | 139 tok/s |
| `speech-2.8-hd` (TTS) | 2026-02-14 | ¥3.5 /10K chars | — | — | — | — | TTFA 456.2ms / Elo 1174.2 |
| `speech-2.8-turbo` (TTS) | 2026-02-14 | ¥2 /10K chars | — | — | — | — | TTFA 425.3ms / Elo 1152.8 |
| `speech-2.6-hd` (TTS) | 2025-10-30 | ¥3.5 /10K chars | — | — | — | — | TTFA 456ms / Elo 1125.9 |
| `speech-2.6-turbo` (TTS) | 2025-10-30 | ¥2 /10K chars | — | — | — | — | TTFA 424.2ms / Elo 1128.8 |
| `speech-02-hd` (TTS) | 2025-03-31 | ¥3.5 /10K chars | — | — | — | — | TTFA 441.6ms / Elo 1101.6 |
| `speech-02-turbo` (TTS) | 2025-03-31 | ¥2 /10K chars | — | — | — | — | TTFA 424.6ms / Elo 1087.4 |
| `speech-01-turbo` (TTS) | 2025-01-20 | ¥2 /10K chars | — | — | — | — | TTFA 588.7ms / Elo 1028.5 |
| `speech-01-hd` (TTS) | 2025-01-15 | ¥3.5 /10K chars | — | — | — | — | TTFA 599ms / Elo 1073 |
| `asr-1.0` (ASR) | — | ¥2.5 /hr | — | — | — | — | — |
| `MiniMax-M4-Highspeed` | — | ¥10 | ¥40 | ¥0.6 | — | — | — |

## bytedance-ark (18)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `doubao-seed-asr-2-5-streaming` (ASR) | 2026-12-24 | ¥1 /hr | — | — | — | — | 28.1x / WER 1.59% |
| `doubao-seed-2.1-lite` | 2026-06-23 | ¥0.8 | ¥2.7 | ¥0.16 | — | — | — |
| `doubao-seed-2.1-pro` | 2026-06-23 | ¥6 | ¥30 | ¥1.2 | — | — | — |
| `doubao-seed-2.1-turbo` | 2026-06-23 | ¥3 | ¥15 | ¥0.6 | 262.1K | 235.9K | — |
| `doubao-seed-2.0-code` | 2026-02-14 | ¥3.2 | ¥16 | ¥0.64 | — | — | — |
| `doubao-seed-2.0-lite` | 2026-02-14 | ¥0.6 | ¥3.6 | ¥0.12 | 262.1K | 131.1K | — |
| `doubao-seed-2.0-mini` | 2026-02-14 | ¥0.2 | ¥2 | ¥0.04 | 256K | 131.1K | — |
| `doubao-seed-2.0-pro` | 2026-02-14 | ¥3.2 | ¥16 | ¥0.64 | — | — | — |
| `coze-2.2-turbo` | — | ¥3 | ¥15 | ¥0.15 | — | — | — |
| `doubao-embedding-vision` | — | ¥0.7 | — | — | — | — | — |
| `doubao-seed-2.2-turbo` | — | ¥3 | ¥15 | ¥0.15 | — | — | — |
| `doubao-seed-asr-2-0` (ASR) | — | ¥0.8 /hr | — | — | — | — | — |
| `doubao-seed-asr-2-0-streaming` (ASR) | — | ¥1 /hr | — | — | — | — | — |
| `doubao-seed-character` | — | ¥0.8 | ¥2 | ¥0.16 | — | — | — |
| `doubao-seed-evolving` | — | ¥3 | ¥15 | ¥0.15 | — | — | — |
| `doubao-seed-translation` | — | ¥1.2 | ¥3.6 | — | 4K | — | — |
| `doubao-seed-tts-2-0` (TTS) | — | ¥3 /10K chars | — | — | — | — | — |
| `doubao-seed-tts-3-0` (TTS) | — | ¥1.5 /10K chars | — | — | — | — | — |

## mistral (26)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `voxtral-mini-transcribe-3-1` (ASR) | 2026-12-21 | $0.0035 /min | — | — | 64K | — | 81.9x / WER 1.98% |
| `voxtral-mini-transcribe-realtime-3-1` (ASR) | 2026-12-21 | $0.008 /min | — | — | 64K | — | — |
| `voxtral-mini-tts-3-1` (TTS) | 2026-12-21 | $13 /1M chars | — | — | — | — | Elo 1346.3 |
| `voxtral-small-transcribe-3-1` (ASR) | 2026-12-21 | $0.004 /min | — | — | 64K | — | 46x / WER 1.96% |
| `mistral-5-flash` | 2026-12-17 | $0.21 | $0.6 | $0.025 | — | 256K | 255 tok/s |
| `mistral-5-nano` | 2026-12-17 | $0.105 | $0.3 | $0.0125 | — | 256K | 347 tok/s |
| `voxtral-mini-transcribe-3-0` (ASR) | 2026-10-20 | $0.0035 /min | — | — | 32K | — | — |
| `voxtral-mini-transcribe-realtime-3-0` (ASR) | 2026-10-20 | $0.008 /min | — | — | — | — | TTFP 270.1ms / WER 3.32% |
| `voxtral-mini-tts-3-0` (TTS) | 2026-10-20 | $13 /1M chars | — | — | — | — | TTFA 571ms / Elo 1213 |
| `voxtral-small-transcribe-3-0` (ASR) | 2026-10-20 | $0.004 /min | — | — | 32K | — | — |
| `mistral-large-4` | 2026-10-05 | $0.7 | $2.1 | $0.07 | — | 262.1K | 102 tok/s |
| `mistral-small-2603` | 2026-03-16 | $0.15 | $0.6 | — | 256K | 209.7K | 80 tok/s |
| `mistral-moderation-2603` | 2026-03-01 | $0 | — | — | 128K | — | — |
| `Voxtral-Mini-4B-Realtime-2602` (ASR) | 2026-01-21 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `ministral-14b-2512` | 2025-12-02 | $0.2 | $0.2 | — | 256K | 209.7K | 68 tok/s |
| `ministral-3b-2512` | 2025-12-02 | $0.1 | $0.1 | — | 256K | 104.9K | 183 tok/s |
| `ministral-8b-2512` | 2025-12-02 | $0.15 | $0.15 | — | 256K | 209.7K | 90 tok/s |
| `Voxtral-4B-TTS-2603` (TTS) | 2025-11-17 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | — |
| `voxtral-small-2507` | 2025-07-15 | $0.1 | $0.3 | — | 32K | 32K | — |
| `codestral-2508` | 2025-07 | $0.3 | $0.9 | — | 128K | 8.2K | — |
| `codestral-embed-2505` | 2025-05-28 | $0.15 | — | — | 8K | — | — |
| `Mistral-7B-Instruct-v0.2` | 2023-12-11 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `mistral-embed-2312` | 2023-12-11 | $0.1 | — | — | 8K | — | — |
| `Mistral-7B-Instruct-v0.1` | 2023-09-27 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `Mistral-7B-v0.1` | 2023-09-20 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `Voxtral-Mini-3B-2507` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.05% |

## meta (31)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `muse-ember-1.1` | 2026-12-08 | $0.07 | $0.35 | $0.002 | — | 524.3K | 292 tok/s |
| `muse-ember-1.0` | 2026-11-09 | $0.07 | $0.35 | $0.002 | — | 524.3K | 501 tok/s |
| `muse-wonder-1.0` | 2026-10-12 | $4 | $20 | $0.2 | — | 943.7K | 236 tok/s |
| `muse-spark-1.3` | 2026-09-02 | $1.25 | $4.25 | $0.15 | — | 943.7K | 308 tok/s |
| `muse-spark-1.3-contributor` | 2026-09-02 | $0.1 | $0.2 | $0.002 | — | 943.7K | — |
| `muse-spark-1.2-contributor` | 2026-08-21 | $0.1 | $0.2 | $0.002 | — | 943.7K | — |
| `muse-spark-1.2` | 2026-08-05 | $1.25 | $4.25 | $0.15 | — | 943.7K | 387 tok/s |
| `muse-spark-1.1` | 2026-07-16 | $1.25 | $4.25 | $0.15 | — | 943.7K | 332 tok/s |
| `Llama-3.3-70B-Instruct` | 2024-11-26 | Open Weights (Local) · llama3.3 | — | — | 131.1K | 32.8K | — |
| `Llama-3.2-1B` | 2024-09-18 | Open Weights (Local) · llama3.2 | — | — | — | — | — |
| `Llama-3.2-1B-Instruct` | 2024-09-18 | Open Weights (Local) · llama3.2 | — | — | — | — | — |
| `Llama-3.2-3B-Instruct` | 2024-09-18 | Open Weights (Local) · llama3.2 | — | — | 131.1K | 118K | — |
| `Llama-3.1-8B-Instruct` | 2024-07-18 | Open Weights (Local) · llama3.1 | — | — | 131.1K | 118K | — |
| `Llama-3.1-8B` | 2024-07-14 | Open Weights (Local) · llama3.1 | — | — | — | — | — |
| `Meta-Llama-3-8B` | 2024-04-17 | Open Weights (Local) · llama3 | — | — | — | — | — |
| `Meta-Llama-3-8B-Instruct` | 2024-04-17 | Open Weights (Local) · llama3 | — | — | — | — | — |
| `seamless-m4t-v2-large` (ASR) | 2023-11-29 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | — |
| `seamless-m4t-large` (ASR) | 2023-08-18 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | — |
| `wav2vec2-base-960h` (ASR) | 2022-03-02 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 29.4% |
| `data2vec-audio-base-960h` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 28.3% |
| `data2vec-audio-large-960h` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 23.21% |
| `hubert-large-ls960-ft` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 22.69% |
| `hubert-xlarge-ls960-ft` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 22.55% |
| `mms-1b-all` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 22.54% |
| `mms-1b-fl102` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 39.8% |
| `muse-voice-transcribe-1.0` (ASR) | — | $0.18 /hr | — | — | — | — | TTFP 127.1ms / WER 2.9% |
| `wav2vec2-conformer-rel-pos-large-960h-ft` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 23.29% |
| `wav2vec2-conformer-rope-large-960h-ft` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 23.28% |
| `wav2vec2-large-960h` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 26.77% |
| `wav2vec2-large-960h-lv60-self` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 21.27% |
| `wav2vec2-large-robust-ft-libri-960h` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 22.93% |

## microsoft (37)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mai-transcribe-2.5` (ASR) | 2026-12-03 | $0.1 /hr | — | — | — | — | 285.1x / WER 1.88% |
| `mai-transcribe-2` (ASR) | 2026-09-03 | $0.1 /hr | — | — | — | — | 351.9x / WER 1.97% |
| `mai-transcribe-1.5` (ASR) | 2026-06-02 | $0.36 /hr | — | — | — | — | 80.4x / WER 2.29% |
| `mai-voice-1` (TTS) | 2026-04-02 | $22 /1M chars | — | — | — | — | TTFA 840.9ms / Elo 1029.3 |
| `azure-speech-tts-neural-hd` (TTS) | 2026-03-30 | $22 /1M chars | — | — | — | — | TTFA 167.7ms / Elo 1159.1 |
| `VibeVoice-ASR` (ASR) | 2026-01-21 | Open Weights (Local) · mit | — | — | — | — | — |
| `VibeVoice-Realtime-0.5B` (TTS) | 2025-12-04 | Open Weights (Local) · mit | — | — | — | — | — |
| `VibeVoice-1.5B` (TTS) | 2025-08-25 | Open Weights (Local) · mit | — | — | — | — | — |
| `Phi-4-multimodal-instruct` (ASR) | 2025-02-24 | Open Weights (Local) · mit | — | — | — | — | 19 tok/s |
| `phi-4` | 2025-01-10 | $0.125 | $0.5 | — | 16.4K | 14.7K | 38 tok/s |
| `speecht5_tts` (TTS) | 2023-02-02 | Open Weights (Local) · mit | — | — | — | — | — |
| `azure-speech-stt-batch` (ASR) | — | $0.18 /hr | — | — | — | — | — |
| `azure-speech-stt-fast` (ASR) | — | $0.36 /hr | — | — | — | — | 277.4x / WER 2.56% |
| `azure-speech-stt-realtime` (ASR) | — | $1 /hr | — | — | — | — | TTFP 214.9ms / WER 5.25% |
| `azure-speech-tts-neural` (TTS) | — | $15 /1M chars | — | — | — | — | TTFA 179.9ms / Elo 1034.1 |
| `mai-code-1.1-flash` | — | $0.2 | $1.2 | $0.02 | — | — | — |
| `mai-code-2-flash` | — | $0.05 | $0.25 | $0.005 | — | — | — |
| `mai-cyber-1-flash` | — | $0.6 | $3.5 | $0.06 | — | — | — |
| `mai-cyber-1.1` | — | $0.6 | $3.5 | $0.06 | — | — | — |
| `mai-cyber-2-flash` | — | $0.05 | $0.25 | $0.005 | — | — | — |
| `mai-ds-r1` | — | $1.35 | $5.4 | — | — | — | — |
| `mai-thinking-1` | — | $2 | $8 | $0.2 | — | — | — |
| `mai-voice-2.1` (TTS) | — | $22 /1M chars | — | — | — | — | TTFA 1011ms / Elo 946 |
| `microsoft-decision-1` | — | $0.042 | — | — | — | — | — |
| `phi-3-medium-128k-instruct` | — | $0.17 | $0.68 | — | — | — | — |
| `phi-3-medium-4k-instruct` | — | $0.17 | $0.68 | — | — | — | — |
| `phi-3-mini-128k-instruct` | — | $0.13 | $0.52 | — | — | — | — |
| `phi-3-mini-4k-instruct` | — | $0.13 | $0.52 | — | — | — | — |
| `phi-3-small-128k-instruct` | — | $0.15 | $0.6 | — | — | — | — |
| `phi-3-small-8k-instruct` | — | $0.15 | $0.6 | — | — | — | — |
| `phi-3.5-mini-instruct` | — | $0.13 | $0.52 | — | — | — | — |
| `phi-3.5-moe-instruct` | — | $0.16 | $0.64 | — | — | — | — |
| `phi-4-mini` | — | $0.075 | $0.3 | — | — | — | 20 tok/s |
| `phi-4-mini-reasoning` | — | $0.075 | $0.3 | — | — | — | — |
| `phi-4-reasoning` | — | $0.125 | $0.5 | — | — | — | — |
| `phi-4-reasoning-plus` | — | $0.125 | $0.5 | — | — | — | — |
| `VibeVoice-ASR-HF` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.77% |

## nvidia (21)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Nemotron-Labs-Cascade-3-30B-A3B` | 2026-12-18 | Open Weights (Local) | — | — | — | — | — |
| `NVIDIA-Nemotron-3.5-Transcribe-30B-A4B` (ASR) | 2026-10-07 | Open Weights (Local) | — | — | — | — | — |
| `nemotron-3.5-asr-streaming-0.6b` (ASR) | 2026-05-15 | Open Weights (Local) | — | — | — | — | — |
| `nemotron-speech-streaming-en-0.6b` (ASR) | 2025-12-17 | Open Weights (Local) | — | — | — | — | — |
| `canary-1b-v2` (ASR) | 2025-08-04 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | WER 7.15% |
| `parakeet-tdt-0.6b-v3` (ASR) | 2025-08-04 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | — |
| `canary-qwen-2.5b` (ASR) | 2025-06-26 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | — |
| `parakeet-tdt-0.6b-v2` (ASR) | 2025-04-15 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | WER 6.05% |
| `canary-1b-flash` (ASR) | 2025-03-07 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | WER 6.35% |
| `Llama-3.1-Nemotron-70B-Instruct-HF` | 2024-10-12 | Open Weights (Local) · llama3.1 | — | — | — | — | — |
| `canary-1b` (ASR) | 2024-02-07 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | WER 6.5% |
| `canary-180m-flash` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.12% |
| `parakeet-ctc-0.6b` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.69% |
| `parakeet-rnnt-0.6b` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.5% |
| `parakeet-rnnt-1.1b` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.12% |
| `parakeet-tdt-1.1b` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.02% |
| `parakeet-tdt_ctc-110m` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.49% |
| `stt_en_conformer_ctc_large` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 8.32% |
| `stt_en_conformer_ctc_small` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 11.16% |
| `stt_en_fastconformer_ctc_large` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 8.97% |
| `stt_en_fastconformer_transducer_large` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 9.06% |

## amazon-nova (22)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `amazon.ergo-1.0` | 2026-12-01 | $1 | $3 | $0.03 | — | 131.1K | 332 tok/s |
| `Ergo` | 2026-11-23 | Open Weights (Local) | — | — | — | — | — |
| `amazon.nova-2.5-sonic-v1:0` | 2026-10-05 | $0.33 | $2.75 | — | — | — | — |
| `amazon.nova-2-lite-v1:0` | 2025-12-02 | $0.33 | $2.75 | $0.0825 | — | 64K | 127 tok/s |
| `amazon.nova-2-omni-v1:0` | 2025-12-02 | $0.3 | $2.8 | — | — | — | — |
| `amazon.nova-2-pro-v1:0` | 2025-12-02 | $1.375 | $11 | — | — | — | 107 tok/s |
| `amazon.nova-2-sonic-v1:0` | 2025-12-02 | $0.33 | $2.75 | — | — | — | — |
| `amazon.nova-multimodal-embeddings-v1:0` | 2025-10-31 | $0.135 | — | — | — | — | — |
| `amazon.nova-premier-v1:0` | 2025-10-31 | $2.5 | $12.5 | $0.625 | — | 32K | — |
| `amazon.nova-sonic-v1:0` | 2025-06-12 | $0.06 | $0.24 | — | — | — | — |
| `amazon.nova-lite-v1:0` | 2024-12-05 | $0.06 | $0.24 | $0.015 | 300K | 5.1K | 142 tok/s |
| `amazon.nova-micro-v1:0` | 2024-12-05 | $0.035 | $0.14 | $0.00875 | 128K | 5.1K | 218 tok/s |
| `amazon.nova-pro-v1:0` | 2024-12-05 | $0.8 | $3.2 | $0.2 | 300K | 5.1K | 96 tok/s |
| `polly-generative` (TTS) | 2024-05-08 | $30 /1M chars | — | — | — | — | TTFA 223.8ms / Elo 1066.5 |
| `polly-long-form` (TTS) | 2023-11-16 | $100 /1M chars | — | — | — | — | TTFA 1753.4ms / Elo 1038.4 |
| `amazon-transcribe-batch` (ASR) | — | $0.0001 /s | — | — | — | — | — |
| `amazon-transcribe-medical` (ASR) | — | $0.00125 /s | — | — | — | — | — |
| `amazon-transcribe-medical-streaming` (ASR) | — | $0.00125 /s | — | — | — | — | — |
| `amazon-transcribe-streaming` (ASR) | — | $0.000167 /s | — | — | — | — | TTFP 229.8ms / WER 4.96% |
| `amazon-transcribe-sync` (ASR) | — | $0.000117 /s | — | — | — | — | — |
| `polly-neural` (TTS) | — | $16 /1M chars | — | — | — | — | TTFA 175.2ms / Elo 900.5 |
| `polly-standard` (TTS) | — | $4 /1M chars | — | — | — | — | TTFA 86.1ms / Elo 826.1 |

## tencent-hunyuan (12)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `hy4-flash` | 2026-11-16 | ¥0.5 | ¥2 | ¥0.02 | — | 64K | 124 tok/s |
| `hy4` | 2026-11-04 | ¥6 | ¥18 | ¥0.3 | — | 64K | 100 tok/s |
| `hy4-preview` | 2026-08-28 | ¥6 | ¥18 | ¥0.3 | — | 64K | — |
| `hy3` | 2026-07-06 | ¥1 | ¥4 | ¥0.25 | 256K | 128K | 133 tok/s |
| `hy-mt2-lite` | 2026-05-21 | ¥0.3 | ¥1.2 | — | 8K | 4K | — |
| `hy-mt2-plus` | 2026-05-21 | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hy-mt2-pro` | 2026-05-21 | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hunyuan-role-latest` | — | ¥2.4 | ¥9.6 | — | — | — | — |
| `hy-mt3-lite` | — | ¥0.3 | ¥1.2 | — | 8K | 4K | — |
| `hy-mt3-plus` | — | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hy-mt3-pro` | — | ¥0.5 | ¥2 | — | 8K | 4K | — |
| `hy-role` | — | ¥2.4 | ¥9.6 | — | 32K | 4K | — |

## stepfun (24)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `step-5` | 2026-11-30 | ¥7 | ¥20 | ¥0.7 | — | 64K | 169 tok/s |
| `stepaudio-3-tts` (TTS) | 2026-11-19 | ¥95 /1M chars | — | — | — | — | TTFA 1497.3ms / Elo 1309.3 |
| `step-5-preview` | 2026-10-08 | ¥7 | ¥20 | ¥0.7 | — | 64K | 177 tok/s |
| `stepaudio-3-asr` (ASR) | 2026-09-14 | ¥0.35 /hr | — | — | — | — | 80x / WER 1.6% |
| `stepaudio-2.5-tts` (TTS) | 2026-08-26 | ¥580 /1M chars | — | — | — | — | TTFA 3414.3ms / Elo 1216.8 |
| `step-3.7-flash` | 2026-05-28 | ¥1.35 | ¥8.1 | ¥0.27 | 256K | 230.4K | 168 tok/s |
| `step-audio-r1.5` | 2026-04-28 | ¥10 | ¥105 | ¥2 | — | — | — |
| `stepaudio-2.5-chat` | 2026-04 | ¥13 | ¥32 | ¥3 | — | — | — |
| `stepaudio-2.5-realtime` | 2026-04 | ¥13 | ¥90 | ¥3 | — | — | — |
| `step-3.5-flash-2603` | 2026-03 | ¥0.7 | ¥2.1 | ¥0.14 | 256K | 256K | 123 tok/s |
| `step-tts-2` (TTS) | 2026-02-12 | ¥280 /1M chars | — | — | — | — | TTFA 4097.4ms / Elo 1138.4 |
| `step-3.5-flash` | 2026-01-29 | ¥0.7 | ¥2.1 | ¥0.14 | 256K | 256K | 144 tok/s |
| `step-audio-2` | 2025-07 | ¥10 | ¥70 | ¥2 | — | — | — |
| `step-1o-audio` | 2025-02 | ¥25 | ¥60 | ¥5 | — | — | — |
| `step-1o-turbo-vision` | 2025-01 | ¥2.5 | ¥8 | ¥0.5 | — | — | — |
| `step-asr` (ASR) | — | ¥0.9 /hr | — | — | — | — | — |
| `step-asr-1.1` (ASR) | — | ¥2.2 /hr | — | — | — | — | — |
| `step-asr-1.1-stream` (ASR) | — | ¥5.5 /hr | — | — | — | — | — |
| `step-tts-mini` (TTS) | — | ¥90 /1M chars | — | — | — | — | — |
| `stepaudio-2-asr-pro` (ASR) | — | ¥2 /hr | — | — | — | — | — |
| `stepaudio-2.5-asr` (ASR) | — | ¥0.45 /hr | — | — | — | — | — |
| `stepaudio-2.5-asr-stream` (ASR) | — | ¥4.2 /hr | — | — | — | — | TTFP 180.3ms / WER 6.08% |
| `stepaudio-3-asr-max` (ASR) | — | ¥7.5 /hr | — | — | — | — | — |
| `stepaudio-3-chat` | — | ¥2.7 | ¥22 | ¥0.7 | — | — | — |

## baidu-qianfan (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `ERNIE-5.5-Flash-Preview` | 2026-11-11 | ¥2 (off-peak ¥1) | ¥8 | ¥0.2 | — | 921.6K | 216 tok/s |
| `ERNIE-5.1` | 2026-05 | ¥4 | ¥18 | — | — | — | — |
| `bce-reranker-base` | — | ¥0.5 | — | — | — | — | — |
| `Embedding-V1` | — | ¥0.5 | — | — | — | — | — |
| `ERNIE-Light-DT-1.0` | — | ¥8 | ¥28 | ¥0.8 | — | — | — |
| `Qianfan-OCR` | — | ¥0.45 | ¥1.8 | — | — | — | — |
| `tao-8k` | — | ¥0.5 | — | — | — | — | — |
| `Unlimited-SVG` | — | ¥2 | ¥8 | — | — | — | — |

## cohere (12)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `cohere-transcribe-2.0` (ASR) | 2026-12-04 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `cohere-transcribe-2.0-nano` (ASR) | 2026-12-04 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `cohere-transcribe-arabic-07-2026` (ASR) | 2026-06-18 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `cohere-transcribe-03-2026` (ASR) | 2026-03-24 | Open Weights (Local) · apache-2.0 | — | — | — | — | WER 5.42% |
| `command-r-plus-08-2024` | 2024-08-30 | $2.5 | $10 | — | 128K | 4K | 26 tok/s |
| `c4ai-command-r-plus` | 2024-04-03 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | — |
| `command-r-plus-04-2024` | 2024-04 | $3 | $15 | — | 128K | 4K | — |
| `command-r-03-2024` | 2024-03 | $0.5 | $1.5 | — | 128K | 4K | — |
| `command` | 2023-03 | $1 | $2 | — | — | — | — |
| `command-light` | 2023-03 | $0.3 | $0.6 | — | 4K | 4K | — |
| `c4ai-aya-expanse-32b` | — | $0.5 | $1.5 | — | — | — | — |
| `c4ai-aya-expanse-8b` | — | $0.5 | $1.5 | — | — | — | — |

## telegram (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `TinyASR` (ASR) | 2026-12-17 | On-Device (Local) · apache-2.0 | — | — | — | — | — |

## elevenlabs (11)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `scribe_v3` (ASR) | 2026-11-10 | $0.2 /hr | — | — | — | — | 98.7x / WER 1.87% |
| `scribe_v3_live` (ASR) | 2026-11-10 | $0.22 /hr | — | — | — | — | TTFP 72.4ms / WER 2.66% |
| `eleven_v4` (TTS) | 2026-09-28 | $0.08 /1K chars | — | — | — | — | TTFA 747.3ms / Elo 1343 |
| `eleven_v4_turbo` (TTS) | 2026-09-28 | $0.04 /1K chars | — | — | — | — | TTFA 193ms / Elo 1344.3 / WER 1.53% |
| `eleven_v3` (TTS) | 2026-02-02 | $0.08 /1K chars | — | — | — | — | TTFA 468.5ms / Elo 1200 |
| `scribe_v2` (ASR) | 2026-01-09 | $0.2 /hr | — | — | — | — | 93x / WER 2.11% |
| `eleven_flash_v2_5` (TTS) | 2024-12-18 | $0.04 /1K chars | — | — | — | — | TTFA 157.7ms / Elo 1073.8 / WER 1.71% |
| `eleven_multilingual_v2` (TTS) | 2023-08-22 | $0.08 /1K chars | — | — | — | — | TTFA 691.1ms / Elo 1092.7 |
| `eleven_v3_conversational` (TTS) | — | $0.04 /1K chars | — | — | — | — | — |
| `scribe_v2_medical` (ASR) | — | $0.2 /hr | — | — | — | — | — |
| `scribe_v2_realtime` (ASR) | — | $0.22 /hr | — | — | — | — | TTFP 30.3ms / WER 3.29% |

## deepgram (9)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `flux-tts` (TTS) | 2026-08-12 | $0.045 /1K chars | — | — | — | — | TTFA 273.3ms / Elo 1047.6 / WER 1.65% |
| `nova-3` (ASR) | 2025-02-12 | $0.0043 /min | — | — | — | — | 669x / WER 3.31% |
| `aura-1` (TTS) | — | $0.015 /1K chars | — | — | — | — | — |
| `aura-2` (TTS) | — | $0.03 /1K chars | — | — | — | — | TTFA 273ms / Elo 954 / WER 1.71% |
| `flux-general-en` (ASR) | — | $0.0065 /min | — | — | — | — | TTFP 43.8ms / WER 5.72% |
| `flux-general-multi` (ASR) | — | $0.0078 /min | — | — | — | — | TTFP 492.4ms / WER 8.96% |
| `nova-3-multilingual` (ASR) | — | $0.0052 /min | — | — | — | — | — |
| `nova-3-multilingual-streaming` (ASR) | — | $0.0058 /min | — | — | — | — | — |
| `nova-3-streaming` (ASR) | — | $0.0048 /min | — | — | — | — | TTFP 63.7ms / WER 4.19% |

## assemblyai (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `assemblyai-tts-1-1` (TTS) | 2026-12-09 | $15 /1M chars | — | — | — | — | TTFA 204.1ms / Elo 1112.8 / WER 1.47% |
| `assemblyai-stt-3-7` (ASR) | 2026-11-18 | $0.21 /hr | — | — | — | — | 117.7x / WER 2.44% |
| `assemblyai-stt-3-7-realtime-agent` (ASR) | 2026-11-18 | $0.45 /hr | — | — | — | — | TTFP 99.6ms / WER 3.03% |
| `assemblyai-tts-1` (TTS) | 2026-10-27 | $15 /1M chars | — | — | — | — | TTFA 215.3ms / Elo 1205.7 / WER 1.58% |
| `assemblyai-stt-3-7-realtime` (ASR) | — | $0.3 /hr | — | — | — | — | — |
| `universal-2` (ASR) | — | $0.15 /hr | — | — | — | — | — |

## fish-audio (10)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `s3-pro` (TTS) | 2026-12-02 | $15 /1M UTF-8 B | — | — | — | — | TTFA 380ms / Elo 1344.6 |
| `drama-3` (TTS) | 2026-10-29 | $50 /1M UTF-8 B | — | — | — | — | TTFA 264.8ms / Elo 1285.7 |
| `s2.1-pro` (TTS) | 2026-10-14 | $15 /1M UTF-8 B | — | — | — | — | TTFA 218.1ms / Elo 1177.4 / WER 1.41% |
| `s2-pro` (TTS) | 2026-03-10 | $15 /1M UTF-8 B | — | — | — | — | TTFA 176.5ms / Elo 1101.3 |
| `s1-mini` (TTS) | 2025-05-31 | Open Weights (Local) · cc-by-nc-sa-4.0 | — | — | — | — | — |
| `fish-speech-1.5` (TTS) | 2024-11-24 | Open Weights (Local) · cc-by-nc-sa-4.0 | — | — | — | — | — |
| `transcribe-1-pro` (ASR) | — | $0.36 /hr | — | — | — | — | — |
| `transcribe-2-pro` (ASR) | — | $0.16 /hr | — | — | — | — | — |
| `transcribe-stream-1` (ASR) | — | $0.36 /hr | — | — | — | — | WER 2.32% |
| `transcribe-stream-2` (ASR) | — | $0.26 /hr | — | — | — | — | WER 2.09% |

## cartesia (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `sonic-3.6` (TTS) | 2026-08-17 | $39.2 /1M chars | — | — | — | — | TTFA 268.5ms / Elo 1298.5 / WER 1.32% |
| `ink-2` (ASR) | — | $0.4234 /hr | — | — | — | — | TTFP 117ms / WER 2.93% |

## speechmatics (9)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `speechmatics-linden-1-realtime` (ASR) | 2026-09-16 | $0.3 /hr | — | — | — | — | TTFP 128ms / WER 4.23% |
| `speechmatics-enhanced` (ASR) | — | $0.75 /hr | — | — | — | — | — |
| `speechmatics-enhanced-realtime` (ASR) | — | $0.8 /hr | — | — | — | — | TTFP 201.4ms / WER 8.05% |
| `speechmatics-melia-1` (ASR) | — | $0.24 /hr | — | — | — | — | — |
| `speechmatics-melia-1-realtime` (ASR) | — | $0.4 /hr | — | — | — | — | — |
| `speechmatics-oak-1` (ASR) | — | $0.3 /hr | — | — | — | — | — |
| `speechmatics-oak-1-realtime` (ASR) | — | $0.46 /hr | — | — | — | — | — |
| `speechmatics-standard` (ASR) | — | $0.45 /hr | — | — | — | — | — |
| `speechmatics-standard-realtime` (ASR) | — | $0.45 /hr | — | — | — | — | — |

## gladia (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `solaria-3` (ASR) | 2026-06-10 | €0.17 /hr | — | — | — | — | 94.6x / WER 3.15% |
| `solaria-1` (ASR) | — | €0.28 /hr | — | — | — | — | — |
| `solaria-1-realtime` (ASR) | — | €0.43 /hr | — | — | — | — | TTFP 430.9ms / WER 7.82% |
| `solaria-3-realtime` (ASR) | — | €0.35 /hr | — | — | — | — | — |

## inworld (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `inworld-tts-2` (TTS) | 2026-08-31 | $20 /1M chars | — | — | — | — | TTFA 187.2ms / Elo 1280.3 / WER 1.48% |
| `inworld-tts-2-flash` (TTS) | 2026-08-25 | $15 /1M chars | — | — | — | — | TTFA 73.6ms / Elo 1217.3 / WER 1.6% |
| `inworld-stt-1` (ASR) | — | $0.1 /hr | — | — | — | — | TTFP 67.8ms / WER 3.9% |

## soniox (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `stt-async-v6` (ASR) | 2026-11-03 | $0.1 /hr | — | — | — | — | 66.4x / WER 2.86% |
| `stt-rt-v6` (ASR) | 2026-11-03 | $0.12 /hr | — | — | — | — | TTFP 60.9ms / WER 4.35% |
| `tts-rt-v2` (TTS) | 2026-08-12 | $4 | — | — | — | — | TTFA 306ms / Elo 1184.3 / WER 1.84% |

## rime (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `coda-v2` (TTS) | 2026-10-22 | $0.05 /min | — | — | — | — | TTFA 144ms / Elo 1127.4 / WER 1.6% |
| `mist-v3` (TTS) | — | $0.03 /min | — | — | — | — | TTFA 292ms |
| `rime-stt` (ASR) | — | $0.002 /min | — | — | — | — | WER 3.02% |

## gradium (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gradium-tts` (TTS) | 2026-08-31 | $33 /1M chars | — | — | — | — | TTFA 86.2ms / Elo 1157.2 |
| `gradium-stt` (ASR) | — | $0.2376 /hr | — | — | — | — | TTFP 141.6ms / WER 7.34% |

## smallest (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `lightning-v3.1-pro` (TTS) | 2026-10-29 | $0.195 /10K chars | — | — | — | — | TTFA 176.4ms / Elo 1300.3 / WER 1.41% |
| `lightning-v3.1` (TTS) | 2026-03-24 | $0.175 /10K chars | — | — | — | — | TTFA 408.9ms / Elo 1033.3 |
| `pulse` (ASR) | 2026-02-18 | $0.003 /min | — | — | — | — | 270x / WER 3.28% |
| `pulse-realtime` (ASR) | — | $0.004 /min | — | — | — | — | TTFP 122.1ms / WER 4.8% |

## revai (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `reverb` (ASR) | — | $0.2 /hr | — | — | — | — | TTFP 180.2ms / WER 10.12% |
| `reverb-foreign` (ASR) | — | $0.3 /hr | — | — | — | — | — |

## boson (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `higgs-tts-3` (TTS) | 2026-06-04 | $0.014 /1K chars | — | — | — | — | TTFA 159ms / Elo 1030.8 |
| `higgs-tts-3-4b` (TTS) | 2026-06-04 | Open Weights (Local) | — | — | — | — | — |
| `higgs-tts-2-3b-base` (TTS) | 2025-07-01 | Open Weights (Local) | — | — | — | — | — |
| `higgs-realtime` | — | $0.75 | $4.5 | $0.25 | — | — | — |
| `higgs-tts-3.1` (TTS) | — | $0.014 /1K chars | — | — | — | — | TTFA 347ms / Elo 998 |

## sarvam (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `bulbul-v3` (TTS) | — | ₹3 /1K chars | — | — | — | — | — |
| `bulbul-v4-flash` (TTS) | — | ₹2 /1K chars | — | — | — | — | — |
| `saaras-v4` (ASR) | — | ₹0.49 /min | — | — | — | — | TTFP 206.1ms / WER 3.31% |

## perplexity (11)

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
| `guardian-1-decider` | — | $0.02 | $0 | — | — | — | — |

## inception (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mercury-voice` | 2026-10-29 | $0.2 | $0.75 | $0.02 | — | — | — |
| `mercury-3` | 2026-10-19 | $0.1 | $0.35 | $0.01 | — | 131.1K | — |
| `mercury-decide` | 2026-09-30 | $0.02 | $0 | $0 | — | — | — |
| `mercury-2.5` | 2026-09-08 | $0.2 | $0.75 | $0.02 | 260K | 65.5K | 377 tok/s |
| `mercury-edit-2` | 2026-03-30 | $0.25 | $0.75 | $0.025 | — | — | — |
| `mercury-2` | 2026-02-24 | $0.25 | $0.75 | $0.025 | 128K | 50K | 381 tok/s |

## upstage (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `solar-mini-4.5` | 2026-11-24 | $0.1 | $0.4 | $0.01 | 512K | 131.1K | 140 tok/s |
| `solar-mini-4` | 2026-09-22 | $0.1 | $0.4 | $0.01 | 512K | — | — |
| `solar-pro-4` | 2026-08-06 | $0.3 | $1.2 | $0.06 | 512K | 131.1K | 140.64 tok/s |
| `solar-pro-3` | 2026-01-26 | $0.15 | $0.6 | $0.015 | — | — | — |
| `solar-pro-2` | 2025-05-20 | $0.15 | $0.6 | $0.015 | — | — | — |
| `solar-mini` | 2024-06-12 | $0.15 | $0.15 | — | — | — | — |
| `embedding-2` | 2024-05 | $0.02 | — | — | — | — | — |
| `embedding-query` | 2024-05 | $0.1 | — | — | — | — | — |

## xiaomi-mimo (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mimo-v2.6-flash` | 2026-09-21 | ¥1 | ¥2 | ¥0.02 | — | 128K | 80 tok/s |
| `mimo-v2.6-pro` | 2026-09-21 | ¥3 | ¥6 | ¥0.025 | — | 128K | 157 tok/s |
| `mimo-v2.6-pro-ultraspeed` | 2026-09-21 | ¥30 | ¥60 | ¥0.25 | — | 128K | 165.5 tok/s |
| `mimo-v2.5-asr` (ASR) | 2026-06-02 | ¥0.5 /hr | — | — | 8K | 2K | — |

## meituan-longcat (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `LongCat-2.5` | 2026-11-01 | ¥2 | ¥8 | ¥0.04 | — | 262.1K | — |

## ant-ling (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `LLaDA3.0-Live` (TTS) | 2026-12-28 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `Ling-3.2-air` | 2026-11-25 | ¥0.5 | ¥1.5 | ¥0.1 | — | 32.8K | — |
| `Ling-3.2-flash` | 2026-11-13 | ¥2 | ¥6 | ¥0.4 | — | 235.9K | 105 tok/s |
| `Ling-3.1-flash` | 2026-10-02 | ¥2 | ¥6 | ¥0.4 | — | 262.1K | — |
| `Ming-3.0-tts-0.5B` (TTS) | 2026-09-22 | Open Weights (Local) · mit | — | — | — | — | — |
| `Ling-3.0-flash-VL` | 2026-09-10 | ¥0.5 | ¥1.5 | ¥0.1 | 131.1K | 32.8K | — |
| `Ling-3.0-flash` | 2026-07-23 | ¥0.5 | ¥1.5 | ¥0.1 | 256K | 32.8K | 264 tok/s |
| `Ling-3.3-flash` | — | ¥2.2 | ¥8.8 | ¥0.22 | — | — | 201 tok/s |

## baichuan (13)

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
| `Baichuan-Tongue` | — | ¥6 | ¥17 | — | — | — | — |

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

## mixedbread (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `toast-1` | — | $0.3 | $0.72 | $0.036 | — | — | — |

## ai21 (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `jamba-large` | 2025-08-03 | $2 | $8 | — | 256K | — | — |
| `jamba-mini` | 2025-05-06 | $0.2 | $0.4 | — | 256K | — | — |

## writer (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `palmyra-x6` | 2026-08-13 | $2 | $8 | — | — | 8.2K | — |

## ibm (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `granite-4.0-1b-speech` (ASR) | 2026-02-27 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## arcee (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Neo-Flash-Base` | 2027-01-01 | Open Weights (Local) | — | — | — | — | — |
| `Neo-Lite-Base` | 2027-01-01 | Open Weights (Local) | — | — | — | — | — |

## hexgrad (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Kokoro-82M` (TTS) | 2024-12-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | Elo 1477 |

## resemble (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `chatterbox-turbo` (TTS) | 2025-12-02 | Open Weights (Local) · mit | — | — | — | — | — |
| `chatterbox` (TTS) | 2025-04-24 | Open Weights (Local) · mit | — | — | — | — | Elo 1489 |

## nari-labs (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Dia-1.6B` (TTS) | 2025-04-20 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## sesame (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `csm-1b` (TTS) | 2025-03-06 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## coqui (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `XTTS-v2` (TTS) | 2023-10-31 | Open Weights (Local) | — | — | — | — | — |

## ai-sage (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `GigaAM-Multilingual-v2` (ASR) | 2026-11-26 | Open Weights (Local) · mit | — | — | — | — | — |
| `GigaAM-v4` (ASR) | 2026-11-26 | Open Weights (Local) · mit | — | — | — | — | — |

## kyutai (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `stt-2.6b-en` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 6.4% |

## ai4bharat (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `indic-conformer-600m-multilingual` (ASR) | 2025-03-15 | Open Weights (Local) · mit | — | — | — | — | — |
| `IndicF5` (TTS) | 2025-03-11 | Open Weights (Local) · mit | — | — | — | — | — |
| `indic-parler-tts` (TTS) | 2024-10-28 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## bigcode (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `starcoder` | 2023-04-24 | Open Weights (Local) · bigcode-openrail-m | — | — | — | — | — |

## breezeblue (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Breeze-TTS-2` (TTS) | 2026-08-25 | Open Weights (Local) | — | — | — | — | — |

## cactus-compute (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `whistle` (ASR) | 2026-09-30 | On-Device (Local) · apache-2.0 | — | — | — | — | — |

## canopylabs (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `orpheus-3b-0.1-ft` (TTS) | 2025-03-17 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## distil-whisper (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `distil-large-v2` (ASR) | 2023-10-24 | Open Weights (Local) · mit | — | — | — | — | — |

## edge0 (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Audio8-ASR-Infinite` (ASR) | 2026-09-21 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `ARK-ASR-0.6B` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 5.53% |
| `ARK-ASR-3B` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 4.76% |
| `Audio8-ASR-0.1B` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.03% |

## espnet (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `owsm_ctc_v3.1_1B` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 8.12% |
| `owsm_ctc_v4_1B` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 7.42% |

## f5-tts (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `F5-TTS` (TTS) | 2024-10-07 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | — |

## fermion (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Neutrino-2` | 2026-12-23 | Open Weights (Local) | — | — | — | — | — |
| `Phonon-2` (ASR) | 2026-09-28 | On-Device (Local) · cc-by-4.0 | — | — | — | — | — |

## hkustaudio (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Llasa-3B` (TTS) | 2025-01-07 | Open Weights (Local) · cc-by-nc-4.0 | — | — | — | — | — |

## huggingfaceh4 (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `zephyr-7b-beta` | 2023-10-26 | Open Weights (Local) · mit | — | — | — | — | — |

## indexteam (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `IndexTTS-2` (TTS) | 2025-06-18 | Open Weights (Local) | — | — | — | — | — |

## jonatasgrosman (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `wav2vec2-large-xlsr-53-english` (ASR) | 2022-03-02 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## k2-fsa (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `OmniVoice` (TTS) | 2026-03-30 | Open Weights (Local) | — | — | — | — | — |

## kingnish (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Chotu-TTS-v0.3` (TTS) | 2026-11-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## liquid (9)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `lfm3-1.7b` | 2026-11-06 | $0.08 | $0.2 | $0.02 | 128K | 8.2K | 292 tok/s |
| `lfm2.5-24b-a2b` | 2026-10-13 | $0.05 | $0.7 | $0.025 | 128K | 8.2K | 351.5 tok/s |
| `d1.2` | — | $0.02 | $0 | — | 65.5K | — | — |
| `d1.2-ultra` | — | $0.042 | $0 | — | 65.5K | — | — |
| `d1.3` | — | $0.02 | $0 | — | 65.5K | — | — |
| `d1.3-ultra` | — | $0.042 | $0 | — | 65.5K | — | — |
| `lfm3-audio-2b` | — | $0.1 | $1 | $0.02 | 128K | — | — |
| `lfm3-omni-2b` | — | $0.1 | $1 | $0.02 | 128K | — | — |
| `lfm3-vl-2b` | — | $0.1 | $0.5 | $0.02 | 128K | — | 309 tok/s |

## loyalai (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `loyal-6gb` | 2026-12-16 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## maya-research (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `maya2-native` (TTS) | 2026-10-26 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `maya1` (TTS) | 2025-10-18 | Open Weights (Local) · apache-2.0 | — | — | — | — | Elo 1411 |

## metavoiceio (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `metavoice-1B-v0.1` (TTS) | 2024-02-06 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## moondream (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `parakeet-ultra` (ASR) | 2026-09-22 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | WER 5.32% |
| `parakeet-redux` (ASR) | 2026-09-18 | Open Weights (Local) · cc-by-4.0 | — | — | — | — | WER 6.05% |

## naklecha (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `caramel-2` (TTS) | 2026-12-16 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## nanbeige (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Nanbeige4.3-3B` | 2026-12-08 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## netease-youdao (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Confucius4-R2T2` (ASR) | 2026-09-10 | Open Weights (Local) | — | — | — | — | — |

## neuphonic (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `neutts-mini-1` (TTS) | 2026-12-15 | On-Device (Local) | — | — | — | — | — |
| `neutts-air` (TTS) | 2025-09-15 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## openbmb (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `MiniCPM5-15B-A2.5B` | 2026-11-18 | On-Device (Local) · apache-2.0 | — | — | — | — | 119 tok/s |
| `VoxCPM2` (TTS) | 2026-04-03 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `VoxCPM-0.5B` (TTS) | 2025-09-16 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## openmoss (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `MOSS-Transcribe-Diarize` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 5.17% |
| `MOSS-Transcribe-preview-2B` (ASR) | — | Open Weights (Local) | — | — | — | — | WER 4.87% |

## sakana (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `longtail-tts` (TTS) | 2026-12-23 | Open Weights (Local) | — | — | — | — | — |
| `fugu-max` | 2026-09-11 | $1 | $4.5 | $0.1 | — | 128K | — |
| `fugu-max-v1.0` | 2026-09-11 | $2 | $6 | $0.25 | — | 128K | — |
| `fugu-ultra-v2.0` | 2026-09-11 | $5 | $30 | $0.5 | — | 128K | — |
| `sakana-namazu-v1.0` | 2026-08-11 | $1.9 | $6 | $0.3 | 262.1K | 65.5K | — |
| `fugu` | — | $5 | $25 | $0.25 | — | — | — |

## sparkaudio (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Spark-TTS-0.5B` (TTS) | 2025-02-27 | Open Weights (Local) · cc-by-nc-sa-4.0 | — | — | — | — | — |

## strata-engine (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Qwen4-35B-A3B-Strata` | 2026-12-04 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## suno (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `bark` (TTS) | 2023-04-25 | Open Weights (Local) · mit | — | — | — | — | — |

## supertone (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `supertonic-3` (TTS) | 2026-05-06 | On-Device (Local) · openrail | — | — | — | — | — |

## systran (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `faster-whisper-large-v3` (ASR) | 2023-11-23 | Open Weights (Local) · mit | — | — | — | — | — |

## thinkingmachines (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Inkling-2-Mini` | 2026-11-21 | $0.15 | $0.5 | $0.015 | — | 65.5K | 103 tok/s |
| `Inkling-2-Small` | 2026-11-09 | $0.3 | $1 | $0.03 | — | 41K | 121 tok/s |
| `Inkling-Small` | 2026-07-30 | $0.58 | $1.44 | $0.116 | 524.3K | 262.1K | 146 tok/s |
| `Inkling` | 2026-07-17 | $1 | $4.05 | $0.17 | — | 262.1K | 124 tok/s |
| `Inkling-2-Mini-Base` | — | $0.15 | $0.5 | $0.015 | — | — | — |

## tii (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `falcon-40b` | 2023-05-24 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## tinyllama (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `TinyLlama-1.1B-Chat-v1.0` | 2023-12-30 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

## zyphra (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `ZONOS3-Mini` (TTS) | 2026-11-09 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |
| `Zonos-v0.1-hybrid` (TTS) | 2025-02-06 | Open Weights (Local) · apache-2.0 | — | — | — | — | — |

