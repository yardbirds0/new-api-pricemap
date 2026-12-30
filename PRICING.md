# PriceMap Open LLM Pricing & Specs

- **Generated At (UTC)**: `2026-12-30T03:27:58Z`
- **Exchange Rate**: `1 USD = 6.6822 CNY`
- **Active Official Models**: `683` across `49` vendors
- **Machine-Readable JSON**: [`/api/v1/models.json`](./api/v1/models.json) · [`/api/v1/meta.json`](./api/v1/meta.json) · [`/api/v1/pricing.csv`](./api/v1/pricing.csv)

> Token-billed models are priced per 1M tokens in decimal strings; TTS/ASR models with duration, character, or UTF-8 byte billing show their explicit unit. Missing fields indicate unknown/unreported (never zero).

## openai (73)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gpt-6.2-cyber` | 2026-12-21 | $40 | $200 | $2 | — | 128K | — |
| `gpt-6.3-astra` | 2026-12-11 | $8 | $40 | $0.4 | — | 128K | 54 tok/s |
| `gpt-6-astra-healthcare` | 2026-11-24 | $10 | $50 | $1 | — | — | — |
| `gpt-6.1-sol-healthcare` | 2026-11-24 | $2 | $10 | $0.1 | — | — | — |
| `gpt-6.2-astra-healthcare` | 2026-11-24 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.2-sol-healthcare` | 2026-11-24 | $2 | $10 | $0.1 | — | — | — |
| `gpt-6.2-astra` | 2026-11-17 | $8 | $40 | $0.4 | — | 128K | 54 tok/s |
| `gpt-6.2-astra-law` | 2026-11-17 | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.2-sol` | 2026-11-17 | $2 | $10 | $0.1 | — | 128K | 75 tok/s |
| `gpt-6-cyber` | 2026-11-05 | $20 | $100 | $2 | — | 128K | — |
| `gpt-6-rosalind` | 2026-10-30 | $10 | $50 | $1 | — | — | — |
| `gpt-6.1-terra` | 2026-10-26 | $1 | $5 | $0.05 | — | 128K | 69 tok/s |
| `gpt-5-search-api` | 2026-10 | $1.25 | $10 | $0.125 | — | — | — |
| `gpt-6.1-sol` | 2026-09-29 | $2 | $10 | $0.1 | — | 128K | 48 tok/s |
| `gpt-6-luna` | 2026-09-22 | $0.1 | $0.5 | $0.01 | — | 128K | 117 tok/s |
| `gpt-6-sol` | 2026-09-22 | $2 | $10 | $0.2 | — | 128K | 139 tok/s |
| `gpt-rosalind-research` | 2026-09-08 | $5 | $25 | $0.5 | — | — | — |
| `gpt-6-astra` | 2026-09-03 | $10 | $50 | $1 | — | 128K | 63 tok/s |
| `gpt-6-astra-law` | 2026-09 | $10 | $50 | $1 | — | — | — |
| `gpt-5.6-cyber` | 2026-08-07 | $12.5 | $75 | $1.25 | 400K | 128K | — |
| `gpt-live-transcribe` (ASR) | 2026-07-28 | $0.017 /min | — | — | — | — | TTFP 255.9ms / WER 3.85% |
| `gpt-transcribe` (ASR) | 2026-07-28 | $0.0045 /min | — | — | — | — | 67.1x / WER 3.25% |
| `gpt-5.6-luna` | 2026-07-09 | $0.2 | $1.2 | $0.02 | — | 128K | 101 tok/s |
| `gpt-5.6-sol` | 2026-07-09 | $5 | $30 | $0.5 | — | 128K | 139 tok/s |
| `gpt-5.6-terra` | 2026-07-09 | $2 | $12 | $0.2 | — | 128K | 80 tok/s |
| `gpt-realtime-2.1` | 2026-07-06 | $4 | $24 | $0.4 | 128K | 32K | — |
| `gpt-realtime-2.1-mini` | 2026-07-06 | $0.6 | $2.4 | $0.06 | 128K | 32K | — |
| `gpt-5.5-cyber-preview` | 2026-05-07 | $12.5 | $75 | $1.25 | — | — | — |
| `gpt-realtime-2` | 2026-05-07 | $4 | $24 | $0.4 | 128K | 32K | — |
| `gpt-realtime-whisper` (ASR) | 2026-05-07 | $0.017 /min | — | — | 16K | 2K | TTFP 178.4ms / WER 4.68% |
| `chat-latest` | 2026-05-05 | $5 | $30 | $0.5 | 400K | 128K | — |
| `gpt-5.5` | 2026-04-24 | $5 | $30 | $0.5 | — | 128K | 85 tok/s |
| `gpt-5.5-pro` | 2026-04-24 | $30 | $180 | — | — | 128K | 14.5 tok/s |
| `gpt-rosalind-discovery` | 2026-04-16 | $5 | $25 | $0.5 | — | — | — |
| `gpt-5.4-mini` | 2026-03-17 | $0.75 | $4.5 | $0.075 | 400K | 128K | 139 tok/s |
| `gpt-5.4-nano` | 2026-03-17 | $0.2 | $1.25 | $0.02 | 400K | 128K | 140 tok/s |
| `gpt-5.4` | 2026-03-05 | $2.5 | $15 | $0.25 | — | 128K | 83 tok/s |
| `gpt-5.4-pro` | 2026-03-05 | $30 | $180 | — | — | 128K | 5 tok/s |
| `gpt-5.3-codex` | 2026-02-24 | $1.75 | $14 | $0.175 | 400K | 128K | 109 tok/s |
| `gpt-audio-1.5` | 2026-02-23 | $2.5 | $10 | — | 128K | 16.4K | — |
| `gpt-realtime-1.5` | 2026-02-23 | $4 | $16 | $0.4 | 32K | 4.1K | — |
| `gpt-4o-mini-transcribe` (ASR) | 2025-12-15 | $3 | $5 | — | 16K | 2K | WER 3.26% |
| `gpt-4o-mini-tts` (TTS) | 2025-12-15 | $0.6 | $12 | — | — | — | TTFA 688ms |
| `gpt-5.2` | 2025-12-10 | $1.75 | $14 | $0.175 | 400K | 128K | 73 tok/s |
| `gpt-5.2-pro` | 2025-12-10 | $21 | $168 | — | 400K | 128K | 10.5 tok/s |
| `gpt-5.1` | 2025-11-13 | $1.25 | $10 | $0.125 | 400K | 128K | 74 tok/s |
| `gpt-5-pro` | 2025-10-06 | $15 | $120 | — | 400K | 272K | — |
| `gpt-audio-mini` | 2025-10-06 | $0.6 | $2.4 | — | 128K | 16.4K | — |
| `gpt-realtime-mini` | 2025-10-06 | $0.6 | $2.4 | $0.06 | 32K | 4.1K | — |
| `gpt-audio` | 2025-08-28 | $2.5 | $10 | — | 128K | 16.4K | — |
| `gpt-realtime` | 2025-08-28 | $4 | $16 | $0.4 | 32K | 4.1K | — |
| `gpt-5` | 2025-08-07 | $1.25 | $10 | $0.125 | 400K | 128K | 97 tok/s |
| `gpt-5-mini` | 2025-08-07 | $0.25 | $2 | $0.025 | 400K | 128K | 135 tok/s |
| `gpt-5-nano` | 2025-08-07 | $0.05 | $0.4 | $0.005 | 400K | 128K | 257 tok/s |
| `o3-pro` | 2025-06-10 | $20 | $80 | — | 200K | 100K | — |
| `o3` | 2025-04-16 | $2 | $8 | $0.5 | 200K | 100K | — |
| `gpt-4.1` | 2025-04-14 | $2 | $8 | $0.5 | — | 32.8K | 122 tok/s |
| `gpt-4.1-mini` | 2025-04-14 | $0.4 | $1.6 | $0.1 | — | 32.8K | 58 tok/s |
| `omni-moderation-latest` | 2024-09-26 | $0 | — | — | — | — | — |
| `gpt-4o-mini` | 2024-07-18 | $0.15 | $0.6 | $0.075 | 128K | 16.4K | 64 tok/s |
| `gpt-4o` | 2024-05-13 | $2.5 | $10 | $1.25 | 128K | 16.4K | 117 tok/s |
| `text-embedding-3-large` | 2024-01-25 | $0.13 | — | — | 8.2K | 3.1K | — |
| `text-embedding-3-small` | 2024-01-25 | $0.02 | — | — | 8.2K | 1.5K | — |
| `tts-1` (TTS) | 2023-11-06 | $15 /1M chars | — | — | — | — | TTFA 1348ms / Elo 1090.7 |
| `tts-1-hd` (TTS) | 2023-11-06 | $30 /1M chars | — | — | — | — | TTFA 2586.4ms / Elo 1108.6 |
| `text-embedding-ada-002` | 2022-12-15 | $0.1 | — | — | 8.2K | 1.5K | — |
| `gpt-4o-transcribe` (ASR) | — | $6 | $10 | — | 16K | 2K | WER 8.02% |
| `gpt-4o-transcribe-diarize` (ASR) | — | $6 | $10 | — | 16K | 2K | — |
| `gpt-6-luna-healthcare` | — | $0.1 | $0.5 | $0.01 | — | — | — |
| `gpt-6.1-terra-healthcare` | — | $1 | $5 | $0.05 | — | — | — |
| `gpt-6.3-astra-healthcare` | — | $8 | $40 | $0.4 | — | — | — |
| `gpt-6.3-astra-law` | — | $8 | $40 | $0.4 | — | — | — |
| `whisper-1` (ASR) | — | $0.006 /min | — | — | — | — | — |

## anthropic (23)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `claude-opus-5-6` | 2026-12-21 | $4 | $20 | $0.2 | — | 128K | 117 tok/s |
| `claude-sonnet-5-6` | 2026-12-21 | $2 | $10 | $0.1 | — | 128K | 155 tok/s |
| `claude-fable-5-2` | 2026-11-09 | $8 | $40 | $0.2 | — | 128K | 106 tok/s |
| `claude-mythos-5-2` | 2026-11-09 | $8 | $40 | $0.2 | — | 128K | — |
| `claude-haiku-5-5` | 2026-10-07 | $0.1 | $0.5 | $0.01 | — | 128K | 226 tok/s |
| `claude-sonnet-5-5` | 2026-09-28 | $2 | $10 | $0.1 | — | 128K | 140 tok/s |
| `claude-opus-5-5` | 2026-09-22 | $4 | $20 | $0.2 | — | 128K | 110 tok/s |
| `claude-fable-5-1` | 2026-09-01 | $10 | $50 | $0.25 | — | 128K | 85 tok/s |
| `claude-mythos-5-1` | 2026-09-01 | $10 | $50 | $0.25 | — | 128K | — |
| `claude-opus-5` | 2026-07-24 | $5 | $25 | $0.5 | — | 128K | 80 tok/s |
| `claude-sonnet-5` | 2026-06-30 | $2 | $10 | $0.2 | — | 128K | 97 tok/s |
| `claude-fable-5` | 2026-06-09 | $10 | $50 | $1 | — | 128K | 85 tok/s |
| `claude-mythos-5` | 2026-06-09 | $10 | $50 | $1 | — | 128K | — |
| `claude-opus-4-8` | 2026-05-27 | $5 | $25 | $0.5 | — | 128K | 83 tok/s |
| `claude-opus-4-7` | 2026-04-16 | $5 | $25 | $0.5 | — | 128K | 75 tok/s |
| `claude-sonnet-4-6` | 2026-02-17 | $3 | $15 | $0.3 | — | 128K | 61 tok/s |
| `claude-opus-4-6` | 2026-02-04 | $5 | $25 | $0.5 | — | 128K | 57 tok/s |
| `claude-opus-4-5` | 2025-11-24 | $5 | $25 | $0.5 | 200K | 64K | 68 tok/s |
| `claude-haiku-4-5` | 2025-10-15 | $1 | $5 | $0.1 | 200K | 64K | 96 tok/s |
| `claude-sonnet-4-5` | 2025-09-29 | $3 | $15 | $0.3 | — | 64K | 96 tok/s |
| `claude-opus-4-1` | 2025-08-05 | $15 | $75 | $1.5 | 200K | 32K | — |
| `claude-opus-4` | 2025-05-22 | $15 | $75 | $1.5 | — | — | — |
| `claude-sonnet-4` | 2025-05-22 | $3 | $15 | $0.3 | — | — | — |

## google-gemini (48)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gemini-helium` | 2026-12-18 | $1.5 | $7.5 | $0.075 | — | 65.5K | 196 tok/s |
| `gemini-live-1` | 2026-12-16 | $0.75 | $4.5 | $0.0375 | — | 65.5K | — |
| `gemini-decision-2` | 2026-12-15 | $0.1 | — | — | — | — | — |
| `gemini-3.5-transcribe` (ASR) | 2026-12-10 | $2 | $12 | — | — | — | 118.1x / WER 2.54% |
| `gemini-3.5-transcribe-live` (ASR) | 2026-12-10 | $3.5 | $21 | — | — | — | TTFP 281.8ms / WER 2.68% |
| `gemini-transcribe-1` (ASR) | 2026-12-10 | $1.25 | $7.5 | — | — | 262.1K | 154.3x / WER 2.14% |
| `gemini-transcribe-live-1` (ASR) | 2026-12-10 | $2.5 | $15 | — | — | 8.2K | TTFP 223.6ms / WER 2.43% |
| `gemini-4-live` | 2026-12-02 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-4-neon` | 2026-11-18 | $3 | $15 | $0.15 | — | 65.5K | 118 tok/s |
| `gemini-4-hydrogen` | 2026-11-12 | $1.5 | $7.5 | $0.075 | — | 65.5K | 181 tok/s |
| `gemini-decision-1` | 2026-11-11 | $0.1 | — | — | — | — | — |
| `gemini-4-carbon` | 2026-11-10 | $4 | $20 | $0.2 | — | 65.5K | 74 tok/s |
| `gemini-omni-1.2-flash` | 2026-11-05 | $1.5 | $9 | — | 131.1K | 65.5K | — |
| `gemini-3.8-flash-tts` (TTS) | 2026-11-04 | $0.5 | $9 | — | — | 16.4K | TTFA 579.3ms / Elo 1288.1 |
| `gemini-4-argon` | 2026-10-13 | $4 | $20 | $0.2 | — | 943.7K | 78 tok/s |
| `gemini-3.8-flash-lite-tts` (TTS) | 2026-09-22 | $0.5 | $6 | — | — | 16.4K | TTFA 288.3ms / Elo 1270.6 |
| `gemini-3.8-live` | 2026-09-15 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-3.8-flash` | 2026-09-02 | $0.75 | $3.75 | $0.075 | — | 65.5K | 113 tok/s |
| `gemini-omni-1.1-flash` | 2026-08-27 | $1.5 | $9 | — | 131.1K | 65.5K | — |
| `gemini-robotics-er-2-preview` | 2026-07-30 | $1 | $5 | $0.1 | — | — | — |
| `gemini-robotics-er-2-streaming-preview` | 2026-07-30 | $1 | $5 | — | — | — | — |
| `gemini-3.5-flash-lite` | 2026-07-21 | $0.3 | $2.5 | $0.03 | — | 65.5K | 348 tok/s |
| `gemini-3.6-flash` | 2026-07-21 | $0.75 | $3.75 | $0.075 | — | 65.5K | 175 tok/s |
| `gemini-3.1-flash-lite` | 2026-05-07 | $0.25 | $1.5 | $0.025 | — | 65.5K | 157 tok/s |
| `gemini-embedding-2` | 2026-04-22 | $0.2 | — | — | 8.2K | 1 | — |
| `gemini-3.1-flash-tts-preview` (TTS) | 2026-04-15 | $1 | $20 | — | — | 16.4K | TTFA 1015.4ms / Elo 1222.3 |
| `gemini-3.1-flash-live-preview` | 2026-03-26 | $0.75 | $4.5 | — | — | 65.5K | — |
| `gemini-3.1-pro-preview` | 2026-02-19 | $2 | $12 | $0.2 | — | 65.5K | 124 tok/s |
| `gemini-3.1-pro-preview-customtools` | 2026-02-19 | $2 | $12 | $0.2 | — | 65.5K | 74 tok/s |
| `gemini-3-flash-preview` | 2025-12-17 | $0.5 | $3 | $0.05 | — | 65.5K | 171 tok/s |
| `gemini-2.5-flash-native-audio-preview-12-2025` | 2025-12-12 | $0.5 | $2 | — | — | 8.2K | — |
| `gemini-2.5-flash-lite` | 2025-07-22 | $0.1 | $0.4 | $0.01 | — | 65.5K | 338 tok/s |
| `gemini-embedding-001` | 2025-07-14 | $0.15 | — | — | 2K | 1 | — |
| `gemini-2.5-flash` | 2025-06-17 | $0.3 | $2.5 | $0.03 | — | 65.5K | 275 tok/s |
| `gemini-2.5-pro` | 2025-06-05 | $1.25 | $10 | $0.125 | — | 65.5K | 118 tok/s |
| `gemini-2.5-flash-preview-tts` (TTS) | 2025-05-20 | $0.5 | $10 | — | — | 16.4K | TTFA 3934.7ms / Elo 1077.3 |
| `gemini-2.5-pro-preview-tts` (TTS) | 2025-05-20 | $1 | $20 | — | — | 16.4K | TTFA 11906.4ms / Elo 1040.5 |
| `chirp-3-hd` (TTS) | 2025-03-12 | $30 /1M chars | — | — | — | — | TTFA 1756.3ms / Elo 1063.9 / WER 1.45% |
| `chirp-3` (ASR) | — | $0.016 /min | — | — | — | — | TTFP 1204ms / WER 4.86% |
| `chirp-3-batch` (ASR) | — | $0.003 /min | — | — | — | — | — |
| `chirp-3-instant-custom-voice` (TTS) | — | $60 /1M chars | — | — | — | — | — |
| `gemini-3.8-live-extended-thinking` | — | $0.75 | $4.5 | — | — | 65.5K | — |
| `google-cloud-stt-medical` (ASR) | — | $0.078 /min | — | — | — | — | — |
| `google-cloud-tts-neural2` (TTS) | — | $16 /1M chars | — | — | — | — | — |
| `google-cloud-tts-polyglot` (TTS) | — | $16 /1M chars | — | — | — | — | — |
| `google-cloud-tts-standard` (TTS) | — | $4 /1M chars | — | — | — | — | — |
| `google-cloud-tts-studio` (TTS) | — | $160 /1M chars | — | — | — | — | — |
| `google-cloud-tts-wavenet` (TTS) | — | $4 /1M chars | — | — | — | — | — |

## deepseek (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `deepseek-flash` | 2026-12-14 | ¥2 (off-peak ¥1) | ¥8 | ¥0.04 | — | 393.2K | 230 tok/s |
| `deepseek-v4-pro` | 2026-04-24 | ¥9 (off-peak ¥4.5) | ¥27 | ¥0.3 | — | 393.2K | 80 tok/s |

## xai (16)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `grok-4.7` | 2026-09-21 | $2 | $6 | $0.5 | 500K | 450K | 69 tok/s |
| `grok-voice-transcribe-2.0-streaming` (ASR) | 2026-09-18 | $0.2 /hr | — | — | — | — | TTFP 488.7ms / WER 2.54% |
| `grok-voice-transcribe-2.0` (ASR) | 2026-09 | $0.1 /hr | — | — | — | — | 152.8x / WER 2.23% |
| `grok-4.6` | 2026-08-12 | $2 | $6 | $0.5 | 500K | 450K | 87 tok/s |
| `grok-4.5` | 2026-07-08 | $2 | $6 | $0.3 | 500K | 450K | 93 tok/s |
| `grok-build-0.1` | 2026-05 | $1 | $2 | $0.2 | 256K | 256K | — |
| `grok-4.3` | 2026-04-30 | $1.25 | $2.5 | $0.2 | — | 900K | 82 tok/s |
| `grok-4.20` | 2026-03-31 | $1.25 | $2.5 | $0.2 | — | — | 134 tok/s |
| `grok-4.20-multi-agent` | 2026-03-31 | $1.25 | $2.5 | $0.2 | — | — | 519.5 tok/s |
| `grok-tts` (TTS) | 2026-03-16 | $15 /1M chars | — | — | — | — | TTFA 261.2ms / Elo 1168.4 / WER 1.47% |
| `grok-4.20-0309-non-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-0309-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-multi-agent-0309` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | 30K | — |
| `grok-4.20-non-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | — | 116 tok/s |
| `grok-4.20-reasoning` | 2026-03-09 | $1.25 | $2.5 | $0.2 | — | — | — |
| `grok-code-fast-1` | 2025-08-28 | $1 | $2 | $0.2 | — | — | — |

## alibaba-qwen (126)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `qwen4-35b-a3b` | 2026-12-04 | ¥0.4 | ¥2.4 | — | — | 65.5K | 85 tok/s |
| `qwen4-max` | 2026-11-16 | ¥10 | ¥30 | — | — | 131.1K | 87 tok/s |
| `qwen-audio-3.1-tts-plus` (TTS) | 2026-10-21 | ¥1.4 /10K chars | — | — | — | — | Elo 1364.8 |
| `qwen3.8-omni-flash` | 2026-09-18 | ¥0.8 | ¥2.7 | ¥0.1 | — | 131.1K | 58 tok/s |
| `qwen-audio-3.0-tts-plus` (TTS) | 2026-09-15 | ¥1.4 /10K chars | — | — | — | — | Elo 1266.9 |
| `qwen3.8-max-0902` | 2026-09-02 | ¥12 | ¥36 | — | — | 131.1K | 74 tok/s |
| `qwen3.8-flash` | 2026-08-26 | ¥0.8 | ¥2.7 | — | — | 128K | 71 tok/s |
| `qwen3.8-27b` | 2026-08-14 | ¥3 | ¥12 | — | — | 235.9K | 64 tok/s |
| `qwen3.8-2.4t-a95b` | 2026-08-12 | ¥12 | ¥36 | — | — | 900K | 42 tok/s |
| `qwen3.8-max` | 2026-08-03 | ¥12 | ¥36 | — | — | 128K | 66 tok/s |
| `qwen3.7-flash` | 2026-07-27 | ¥0.2 | ¥0.8 | — | — | 131.1K | 69.5 tok/s |
| `qwen3.7-flash-2026-07-15` | 2026-07-15 | ¥0.2 | ¥0.8 | — | — | — | — |
| `fun-asr-flash-2026-06-15` (ASR) | 2026-06-15 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3.7-max-2026-06-08` | 2026-06-08 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-plus` | 2026-06-03 | ¥2 | ¥8 | — | — | 128K | 66 tok/s |
| `qwen3.7-plus-2026-05-26` | 2026-05-26 | ¥2 | ¥8 | — | — | — | — |
| `qwen3.7-max` | 2026-05-21 | ¥12 | ¥36 | — | — | 131.1K | 149 tok/s |
| `qwen3.7-max-preview` | 2026-05-21 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-max-2026-05-20` | 2026-05-20 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.7-max-2026-05-17` | 2026-05-17 | ¥12 | ¥36 | — | — | — | — |
| `qwen3.6-27b` | 2026-04-27 | ¥3 | ¥18 | — | 262.1K | 32.8K | 58 tok/s |
| `qwen3.6-35b-a3b` | 2026-04-27 | ¥1.8 | ¥10.8 | — | 256K | 65.5K | 87 tok/s |
| `qwen3.6-flash` | 2026-04-27 | ¥1.2 | ¥7.2 | — | — | 65.5K | 96 tok/s |
| `qwen3.5-plus-2026-04-20` | 2026-04-20 | ¥0.8 | ¥4.8 | — | — | — | — |
| `qwen3.6-flash-2026-04-16` | 2026-04-16 | ¥1.2 | ¥7.2 | — | — | — | — |
| `qwen3.6-plus` | 2026-04-02 | ¥2 | ¥12 | — | — | 65.5K | 46 tok/s |
| `qwen3.6-plus-2026-04-02` | 2026-04-02 | ¥2 | ¥12 | — | — | — | — |
| `qwen3.5-omni-flash-2026-03-15` | 2026-03-15 | ¥2.2 | ¥13.3 | — | — | — | — |
| `qwen3.5-omni-plus-2026-03-15` | 2026-03-15 | ¥7 | ¥40 | — | — | — | — |
| `fun-asr-realtime-2026-02-28` (ASR) | 2026-02-28 | ¥0.00033 /s | — | — | — | — | — |
| `gui-plus-2026-02-26` | 2026-02-26 | ¥1.5 | ¥4.5 | — | — | — | — |
| `qwen-flash-character-2026-02-26` | 2026-02-26 | ¥0.18 | ¥1.5 | — | — | — | — |
| `qwen3.5-flash-2026-02-23` | 2026-02-23 | ¥0.2 | ¥2 | — | — | — | — |
| `qwen3.5-397b-a17b` | 2026-02-16 | ¥1.2 | ¥7.2 | — | 256K | 235.9K | 40 tok/s |
| `qwen3.5-plus` | 2026-02-15 | ¥0.8 | ¥4.8 | — | — | 65.5K | — |
| `qwen3.5-plus-2026-02-15` | 2026-02-15 | ¥0.8 | ¥4.8 | — | — | — | — |
| `fun-asr-flash-8k-realtime-2026-01-28` (ASR) | 2026-01-28 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3.5-122b-a10b` | 2025-12-19 | ¥0.8 | ¥6.4 | — | 256K | 65.5K | 104 tok/s |
| `qwen3.5-27b` | 2025-12-19 | ¥0.6 | ¥4.8 | — | 256K | 81.9K | 19 tok/s |
| `qwen3.5-35b-a3b` | 2025-12-19 | ¥0.4 | ¥3.2 | — | 256K | 81.9K | 91 tok/s |
| `qwen3.5-flash` | 2025-12-19 | ¥0.2 | ¥2 | — | — | 65.5K | — |
| `qwen-deep-research-2025-12-15` | 2025-12-15 | ¥79 | ¥236 | — | — | — | — |
| `qwen-mt-lite` | 2025-12-15 | ¥0.6 | ¥1.6 | — | 16K | — | — |
| `fun-asr-mtl-realtime-2025-12-10` (ASR) | 2025-12-10 | ¥0.00033 /s | — | — | — | — | — |
| `qwen-plus-2025-12-01` | 2025-12-01 | ¥0.8 | ¥2 | — | — | — | — |
| `qwen-tts-flash` (TTS) | 2025-12-01 | ¥1.6 | ¥10 | — | — | — | — |
| `qwen3-livetranslate-flash-2025-12-01` | 2025-12-01 | ¥10 | ¥10 | — | — | — | — |
| `text-embedding-v4` | 2025-12 | ¥0.5 | — | — | — | — | — |
| `qwen-vl-ocr-2025-11-20` | 2025-11-20 | ¥0.3 | ¥0.5 | — | — | — | — |
| `qwen3-omni-flash` | 2025-09-15 | ¥1.8 | ¥6.9 | — | 65.5K | 16.4K | — |
| `qwen3-tts-flash` (TTS) | 2025-09-15 | ¥0.8 /10K chars | — | — | — | — | TTFA 650.5ms / Elo 943.4 |
| `qwen3-tts-flash-realtime` (TTS) | 2025-09-15 | ¥1 /10K chars | — | — | — | — | TTFA 746.3ms / WER 2.66% |
| `qwen3-vl-plus` | 2025-09-15 | ¥1 | ¥10 | — | 262.1K | 32.8K | — |
| `fun-asr` (ASR) | 2025-08-25 | ¥0.00022 /s | — | — | — | — | — |
| `fun-asr-realtime` (ASR) | 2025-08-25 | ¥0.00033 /s | — | — | — | — | 20.7x / WER 1.67% |
| `qwen2.5-vl-embedding` | 2025-08-20 | ¥0.7 | — | — | — | — | — |
| `qwen3-asr-flash` (ASR) | 2025-08-20 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3-asr-flash-filetrans` (ASR) | 2025-08-20 | ¥0.00022 /s | — | — | — | — | — |
| `qwen3-asr-flash-realtime` (ASR) | 2025-08-20 | ¥0.00033 /s | — | — | — | — | TTFP 341.1ms / WER 3.51% |
| `qwen3-coder-flash` | 2025-08-20 | ¥1 | ¥4 | — | — | 65.5K | 91 tok/s |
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
| `qwen-plus` | 2024-01-07 | ¥0.8 | ¥2 | — | — | 32.8K | 76 tok/s |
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
| `qwen3.5-omni-flash` | — | ¥2.2 | ¥13.3 | — | — | — | 27 tok/s |
| `qwen3.5-omni-plus` | — | ¥7 | ¥40 | — | — | — | 106 tok/s |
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

## zhipu (40)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `GLM-5.4` | 2026-11-23 | ¥8 | ¥28 | ¥2 | — | 128K | 96 tok/s |
| `GLM-5.3-FlashX-Legal` | 2026-11-02 | ¥2 | ¥7 | ¥0.57 | — | 128K | 75 tok/s |
| `GLM-5.3-FlashX` | 2026-09-18 | ¥2 | ¥7 | ¥0.57 | — | 128K | 79 tok/s |
| `GLM-5.3-Flash` | 2026-08-26 | ¥0.8 | ¥2.8 | ¥0.23 | — | 128K | 61 tok/s |
| `GLM-5.3` | 2026-08-18 | ¥8 | ¥28 | ¥2 | — | 128K | 72 tok/s |
| `GLM-5.2` | 2026-06-16 | ¥8 | ¥28 | ¥2 | — | 128K | 216 tok/s |
| `GLM-5.1` | 2026-04-07 | ¥6 | ¥24 | ¥1.3 | 200K | 128K | 109 tok/s |
| `GLM-5V-Turbo` | 2026-04-01 | ¥5 | ¥22 | ¥1.2 | 200K | 128K | 33.5 tok/s |
| `GLM-5-Turbo` | 2026-03-15 | ¥5 | ¥22 | ¥1.2 | 200K | 128K | — |
| `GLM-5` | 2026-02-11 | ¥4 | ¥18 | ¥1 | 200K | 128K | 97 tok/s |
| `GLM-OCR` | 2026-02-03 | ¥0.2 | ¥0.2 | — | — | — | — |
| `GLM-4.7-Flash` | 2026-01-19 | ¥0 | ¥0 | ¥0 | 200K | 128K | 132 tok/s |
| `GLM-4.7-FlashX` | 2026-01-19 | ¥0.5 | ¥3 | ¥0.1 | 200K | 128K | — |
| `GLM-4.7` | 2025-12-22 | ¥2 | ¥8 | ¥0.4 | 200K | 128K | 90 tok/s |
| `GLM-TTS` (TTS) | 2025-12-11 | ¥2 /10K chars | — | — | — | — | — |
| `GLM-ASR-2512` (ASR) | 2025-12-10 | ¥16 | — | — | — | — | — |
| `GLM-4.6V` | 2025-12-08 | ¥1 | ¥3 | ¥0.2 | 128K | 32K | 47 tok/s |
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

## moonshot-kimi (7)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `kimi-k3.2-flash` | 2026-12-25 | ¥2 | ¥8 | ¥0.04 | — | 943.7K | 143 tok/s |
| `kimi-k3.1-pro` | 2026-10-23 | ¥13 | ¥68 | ¥1.3 | — | 943.7K | 36 tok/s |
| `kimi-k3.1-pro-highspeed` | 2026-10-23 | ¥26 | ¥136 | ¥1.3 | — | — | — |
| `kimi-k3` | 2026-07-16 | ¥20 | ¥100 | ¥2 | — | 943.7K | 50 tok/s |
| `kimi-k2.7-code` | 2026-06-12 | ¥6.5 | ¥27 | ¥1.3 | 262.1K | 235.9K | 72 tok/s |
| `kimi-k2.7-code-highspeed` | 2026-06-12 | ¥13 | ¥54 | ¥2.6 | 262.1K | 262.1K | — |
| `kimi-k2.6` | 2026-04-20 | ¥6.5 | ¥27 | ¥1.1 | 262.1K | 235.9K | 64 tok/s |

## minimax-cn (15)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `MiniMax-Internal-Model` | 2026-12-11 | ¥5 | ¥20 | ¥0.3 | — | — | — |
| `MiniMax-M4` | 2026-12-03 | ¥5 | ¥20 | ¥0.3 | — | 524.3K | 80 tok/s |
| `MiniMax-M3.1-Flash` | 2026-10-19 | ¥1 | ¥4 | ¥0.1 | — | 524.3K | 157 tok/s |
| `MiniMax-H3-Context-IR` | 2026-07-31 | ¥5.8 | ¥23 | — | — | — | — |
| `MiniMax-M3` | 2026-05-31 | ¥2.1 | ¥8.4 | ¥0.42 | — | 512K | 153 tok/s |
| `speech-2.8-hd` (TTS) | 2026-02-14 | ¥3.5 /10K chars | — | — | — | — | TTFA 459.4ms / Elo 1173.9 |
| `speech-2.8-turbo` (TTS) | 2026-02-14 | ¥2 /10K chars | — | — | — | — | TTFA 432ms / Elo 1152.9 |
| `speech-2.6-hd` (TTS) | 2025-10-30 | ¥3.5 /10K chars | — | — | — | — | TTFA 467ms / Elo 1125.2 |
| `speech-2.6-turbo` (TTS) | 2025-10-30 | ¥2 /10K chars | — | — | — | — | TTFA 432.4ms / Elo 1128.9 |
| `speech-02-hd` (TTS) | 2025-03-31 | ¥3.5 /10K chars | — | — | — | — | TTFA 456.7ms / Elo 1101.4 |
| `speech-02-turbo` (TTS) | 2025-03-31 | ¥2 /10K chars | — | — | — | — | TTFA 412.5ms / Elo 1088 |
| `speech-01-turbo` (TTS) | 2025-01-20 | ¥2 /10K chars | — | — | — | — | TTFA 607.2ms / Elo 1029 |
| `speech-01-hd` (TTS) | 2025-01-15 | ¥3.5 /10K chars | — | — | — | — | TTFA 670.3ms / Elo 1073.8 |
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

## mistral (20)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `voxtral-mini-transcribe-3-1` (ASR) | 2026-12-21 | $0.0035 /min | — | — | 64K | — | 85.5x / WER 1.98% |
| `voxtral-mini-transcribe-realtime-3-1` (ASR) | 2026-12-21 | $0.008 /min | — | — | 64K | — | — |
| `voxtral-mini-tts-3-1` (TTS) | 2026-12-21 | $13 /1M chars | — | — | — | — | Elo 1347.7 |
| `voxtral-small-transcribe-3-1` (ASR) | 2026-12-21 | $0.004 /min | — | — | 64K | — | 44.9x / WER 1.96% |
| `mistral-5-flash` | 2026-12-17 | $0.21 | $0.6 | $0.025 | — | 256K | 165 tok/s |
| `mistral-5-nano` | 2026-12-17 | $0.105 | $0.3 | $0.0125 | — | 256K | 283 tok/s |
| `voxtral-mini-transcribe-3-0` (ASR) | 2026-10-20 | $0.0035 /min | — | — | 32K | — | — |
| `voxtral-mini-transcribe-realtime-3-0` (ASR) | 2026-10-20 | $0.008 /min | — | — | — | — | TTFP 270.1ms / WER 3.32% |
| `voxtral-mini-tts-3-0` (TTS) | 2026-10-20 | $13 /1M chars | — | — | — | — | TTFA 572.7ms / Elo 1212.5 |
| `voxtral-small-transcribe-3-0` (ASR) | 2026-10-20 | $0.004 /min | — | — | 32K | — | — |
| `mistral-large-4` | 2026-10-05 | $0.7 | $2.1 | $0.07 | — | 262.1K | 112 tok/s |
| `mistral-small-2603` | 2026-03-16 | $0.15 | $0.6 | — | 256K | 209.7K | 74 tok/s |
| `mistral-moderation-2603` | 2026-03-01 | $0 | — | — | 128K | — | — |
| `ministral-14b-2512` | 2025-12-02 | $0.2 | $0.2 | — | 256K | 209.7K | 70 tok/s |
| `ministral-3b-2512` | 2025-12-02 | $0.1 | $0.1 | — | 256K | 104.9K | 188 tok/s |
| `ministral-8b-2512` | 2025-12-02 | $0.15 | $0.15 | — | 256K | 209.7K | 89 tok/s |
| `voxtral-small-2507` | 2025-07-15 | $0.1 | $0.3 | — | 32K | 32K | — |
| `codestral-2508` | 2025-07 | $0.3 | $0.9 | — | 128K | 8.2K | 127 tok/s |
| `codestral-embed-2505` | 2025-05-28 | $0.15 | — | — | 8K | — | — |
| `mistral-embed-2312` | 2023-12-11 | $0.1 | — | — | 8K | — | — |

## meta (9)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `muse-ember-1.1` | 2026-12-08 | $0.07 | $0.35 | $0.002 | — | 943.7K | 293 tok/s |
| `muse-ember-1.0` | 2026-11-09 | $0.07 | $0.35 | $0.002 | — | 524.3K | 453 tok/s |
| `muse-wonder-1.0` | 2026-10-12 | $4 | $20 | $0.2 | — | 943.7K | 245 tok/s |
| `muse-spark-1.3` | 2026-09-02 | $1.25 | $4.25 | $0.15 | — | 943.7K | 281 tok/s |
| `muse-spark-1.3-contributor` | 2026-09-02 | $0.1 | $0.2 | $0.002 | — | 943.7K | — |
| `muse-spark-1.2-contributor` | 2026-08-21 | $0.1 | $0.2 | $0.002 | — | 943.7K | — |
| `muse-spark-1.2` | 2026-08-05 | $1.25 | $4.25 | $0.15 | — | 943.7K | 390 tok/s |
| `muse-spark-1.1` | 2026-07-16 | $1.25 | $4.25 | $0.15 | — | 943.7K | 333 tok/s |
| `muse-voice-transcribe-1.0` (ASR) | — | $0.18 /hr | — | — | — | — | TTFP 127.1ms / WER 2.9% |

## microsoft (30)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mai-transcribe-2.5` (ASR) | 2026-12-03 | $0.1 /hr | — | — | — | — | 286.6x / WER 1.88% |
| `mai-transcribe-2` (ASR) | 2026-09-03 | $0.1 /hr | — | — | — | — | 349.6x / WER 1.97% |
| `mai-transcribe-1.5` (ASR) | 2026-06-02 | $0.36 /hr | — | — | — | — | 80.9x / WER 2.29% |
| `mai-voice-1` (TTS) | 2026-04-02 | $22 /1M chars | — | — | — | — | TTFA 831.4ms / Elo 1029.9 |
| `azure-speech-tts-neural-hd` (TTS) | 2026-03-30 | $22 /1M chars | — | — | — | — | TTFA 167.2ms / Elo 1158.8 |
| `phi-4` | 2025-01-10 | $0.125 | $0.5 | — | 16.4K | 14.7K | 40 tok/s |
| `azure-speech-stt-batch` (ASR) | — | $0.18 /hr | — | — | — | — | — |
| `azure-speech-stt-fast` (ASR) | — | $0.36 /hr | — | — | — | — | 274.9x / WER 2.56% |
| `azure-speech-stt-realtime` (ASR) | — | $1 /hr | — | — | — | — | TTFP 214.9ms / WER 5.25% |
| `azure-speech-tts-neural` (TTS) | — | $15 /1M chars | — | — | — | — | TTFA 185.1ms / Elo 1034 |
| `mai-code-1.1-flash` | — | $0.2 | $1.2 | $0.02 | — | — | — |
| `mai-code-2-flash` | — | $0.05 | $0.25 | $0.005 | — | — | — |
| `mai-cyber-1-flash` | — | $0.6 | $3.5 | $0.06 | — | — | — |
| `mai-cyber-1.1` | — | $0.6 | $3.5 | $0.06 | — | — | — |
| `mai-cyber-2-flash` | — | $0.05 | $0.25 | $0.005 | — | — | — |
| `mai-ds-r1` | — | $1.35 | $5.4 | — | — | — | — |
| `mai-thinking-1` | — | $2 | $8 | $0.2 | — | — | — |
| `microsoft-decision-1` | — | $0.042 | — | — | — | — | — |
| `phi-3-medium-128k-instruct` | — | $0.17 | $0.68 | — | — | — | — |
| `phi-3-medium-4k-instruct` | — | $0.17 | $0.68 | — | — | — | — |
| `phi-3-mini-128k-instruct` | — | $0.13 | $0.52 | — | — | — | — |
| `phi-3-mini-4k-instruct` | — | $0.13 | $0.52 | — | — | — | — |
| `phi-3-small-128k-instruct` | — | $0.15 | $0.6 | — | — | — | — |
| `phi-3-small-8k-instruct` | — | $0.15 | $0.6 | — | — | — | — |
| `phi-3.5-mini-instruct` | — | $0.13 | $0.52 | — | — | — | — |
| `phi-3.5-moe-instruct` | — | $0.16 | $0.64 | — | — | — | — |
| `phi-4-mini` | — | $0.075 | $0.3 | — | — | — | 21 tok/s |
| `phi-4-mini-reasoning` | — | $0.075 | $0.3 | — | — | — | — |
| `phi-4-reasoning` | — | $0.125 | $0.5 | — | — | — | — |
| `phi-4-reasoning-plus` | — | $0.125 | $0.5 | — | — | — | — |

## amazon-nova (21)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `amazon.ergo-1.0` | 2026-12-01 | $1 | $3 | $0.03 | — | 131.1K | 327 tok/s |
| `amazon.nova-2.5-sonic-v1:0` | 2026-10-05 | $0.33 | $2.75 | — | — | — | — |
| `amazon.nova-2-lite-v1:0` | 2025-12-02 | $0.33 | $2.75 | $0.0825 | — | 64K | 129 tok/s |
| `amazon.nova-2-omni-v1:0` | 2025-12-02 | $0.3 | $2.8 | — | — | — | — |
| `amazon.nova-2-pro-v1:0` | 2025-12-02 | $1.375 | $11 | — | — | — | 105 tok/s |
| `amazon.nova-2-sonic-v1:0` | 2025-12-02 | $0.33 | $2.75 | — | — | — | — |
| `amazon.nova-multimodal-embeddings-v1:0` | 2025-10-31 | $0.135 | — | — | — | — | — |
| `amazon.nova-premier-v1:0` | 2025-10-31 | $2.5 | $12.5 | $0.625 | — | 32K | — |
| `amazon.nova-sonic-v1:0` | 2025-06-12 | $0.06 | $0.24 | — | — | — | — |
| `amazon.nova-lite-v1:0` | 2024-12-05 | $0.06 | $0.24 | $0.015 | 300K | 5.1K | 148 tok/s |
| `amazon.nova-micro-v1:0` | 2024-12-05 | $0.035 | $0.14 | $0.00875 | 128K | 5.1K | 233 tok/s |
| `amazon.nova-pro-v1:0` | 2024-12-05 | $0.8 | $3.2 | $0.2 | 300K | 5.1K | 102 tok/s |
| `polly-generative` (TTS) | 2024-05-08 | $30 /1M chars | — | — | — | — | TTFA 222.9ms / Elo 1066.1 |
| `polly-long-form` (TTS) | 2023-11-16 | $100 /1M chars | — | — | — | — | TTFA 1748.7ms / Elo 1037.9 |
| `amazon-transcribe-batch` (ASR) | — | $0.0001 /s | — | — | — | — | — |
| `amazon-transcribe-medical` (ASR) | — | $0.00125 /s | — | — | — | — | — |
| `amazon-transcribe-medical-streaming` (ASR) | — | $0.00125 /s | — | — | — | — | — |
| `amazon-transcribe-streaming` (ASR) | — | $0.000167 /s | — | — | — | — | TTFP 229.8ms / WER 4.96% |
| `amazon-transcribe-sync` (ASR) | — | $0.000117 /s | — | — | — | — | — |
| `polly-neural` (TTS) | — | $16 /1M chars | — | — | — | — | TTFA 185.8ms / Elo 899 |
| `polly-standard` (TTS) | — | $4 /1M chars | — | — | — | — | TTFA 77.5ms / Elo 826.4 |

## tencent-hunyuan (12)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `hy4-flash` | 2026-11-16 | ¥0.5 | ¥2 | ¥0.02 | — | 64K | 125 tok/s |
| `hy4` | 2026-11-04 | ¥6 | ¥18 | ¥0.3 | — | 64K | 93 tok/s |
| `hy4-preview` | 2026-08-28 | ¥6 | ¥18 | ¥0.3 | — | 64K | — |
| `hy3` | 2026-07-06 | ¥1 | ¥4 | ¥0.25 | 256K | 128K | 82 tok/s |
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
| `step-5` | 2026-11-30 | ¥7 | ¥20 | ¥0.7 | — | 64K | 164 tok/s |
| `stepaudio-3-tts` (TTS) | 2026-11-19 | ¥95 /1M chars | — | — | — | — | TTFA 1404.2ms / Elo 1310.7 |
| `step-5-preview` | 2026-10-08 | ¥7 | ¥20 | ¥0.7 | — | 64K | 173 tok/s |
| `stepaudio-3-asr` (ASR) | 2026-09-14 | ¥0.35 /hr | — | — | — | — | 79.7x / WER 2.46% |
| `stepaudio-2.5-tts` (TTS) | 2026-08-26 | ¥580 /1M chars | — | — | — | — | TTFA 3103.4ms / Elo 1218.5 |
| `step-3.7-flash` | 2026-05-28 | ¥1.35 | ¥8.1 | ¥0.27 | 256K | 230.4K | 166 tok/s |
| `step-audio-r1.5` | 2026-04-28 | ¥10 | ¥105 | ¥2 | — | — | — |
| `stepaudio-2.5-chat` | 2026-04 | ¥13 | ¥32 | ¥3 | — | — | — |
| `stepaudio-2.5-realtime` | 2026-04 | ¥13 | ¥90 | ¥3 | — | — | — |
| `step-3.5-flash-2603` | 2026-03 | ¥0.7 | ¥2.1 | ¥0.14 | 256K | 256K | 115 tok/s |
| `step-tts-2` (TTS) | 2026-02-12 | ¥280 /1M chars | — | — | — | — | TTFA 4020.6ms / Elo 1138.8 |
| `step-3.5-flash` | 2026-01-29 | ¥0.7 | ¥2.1 | ¥0.14 | 256K | 256K | 118 tok/s |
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
| `ERNIE-5.5-Flash-Preview` | 2026-11-11 | ¥2 (off-peak ¥1) | ¥8 | ¥0.2 | — | 921.6K | 204 tok/s |
| `ERNIE-5.1` | 2026-05 | ¥4 | ¥18 | — | — | — | — |
| `bce-reranker-base` | — | ¥0.5 | — | — | — | — | — |
| `Embedding-V1` | — | ¥0.5 | — | — | — | — | — |
| `ERNIE-Light-DT-1.0` | — | ¥8 | ¥28 | ¥0.8 | — | — | — |
| `Qianfan-OCR` | — | ¥0.45 | ¥1.8 | — | — | — | — |
| `tao-8k` | — | ¥0.5 | — | — | — | — | — |
| `Unlimited-SVG` | — | ¥2 | ¥8 | — | — | — | — |

## cohere (7)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `command-r-plus-08-2024` | 2024-08-30 | $2.5 | $10 | — | 128K | 4K | 16 tok/s |
| `command-r-plus-04-2024` | 2024-04 | $3 | $15 | — | 128K | 4K | — |
| `command-r-03-2024` | 2024-03 | $0.5 | $1.5 | — | 128K | 4K | — |
| `command` | 2023-03 | $1 | $2 | — | — | — | — |
| `command-light` | 2023-03 | $0.3 | $0.6 | — | 4K | 4K | — |
| `c4ai-aya-expanse-32b` | — | $0.5 | $1.5 | — | — | — | — |
| `c4ai-aya-expanse-8b` | — | $0.5 | $1.5 | — | — | — | — |

## elevenlabs (11)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `scribe_v3` (ASR) | 2026-11-10 | $0.2 /hr | — | — | — | — | 107.3x / WER 1.87% |
| `scribe_v3_live` (ASR) | 2026-11-10 | $0.22 /hr | — | — | — | — | TTFP 72.4ms / WER 2.66% |
| `eleven_v4` (TTS) | 2026-09-28 | $0.08 /1K chars | — | — | — | — | TTFA 708.4ms / Elo 1343.4 |
| `eleven_v4_turbo` (TTS) | 2026-09-28 | $0.04 /1K chars | — | — | — | — | TTFA 181.8ms / Elo 1344.2 / WER 1.53% |
| `eleven_v3` (TTS) | 2026-02-02 | $0.08 /1K chars | — | — | — | — | TTFA 449.7ms / Elo 1200.4 |
| `scribe_v2` (ASR) | 2026-01-09 | $0.2 /hr | — | — | — | — | 95.7x / WER 2.11% |
| `eleven_flash_v2_5` (TTS) | 2024-12-18 | $0.04 /1K chars | — | — | — | — | TTFA 155.3ms / Elo 1073.7 / WER 1.71% |
| `eleven_multilingual_v2` (TTS) | 2023-08-22 | $0.08 /1K chars | — | — | — | — | TTFA 798.1ms / Elo 1092.4 |
| `eleven_v3_conversational` (TTS) | — | $0.04 /1K chars | — | — | — | — | — |
| `scribe_v2_medical` (ASR) | — | $0.2 /hr | — | — | — | — | — |
| `scribe_v2_realtime` (ASR) | — | $0.22 /hr | — | — | — | — | TTFP 30.3ms / WER 3.29% |

## deepgram (9)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `flux-tts` (TTS) | 2026-08-12 | $0.045 /1K chars | — | — | — | — | TTFA 289.3ms / Elo 1047.5 / WER 1.65% |
| `nova-3` (ASR) | 2025-02-12 | $0.0043 /min | — | — | — | — | 592.9x / WER 3.31% |
| `aura-1` (TTS) | — | $0.015 /1K chars | — | — | — | — | — |
| `aura-2` (TTS) | — | $0.03 /1K chars | — | — | — | — | TTFA 247.9ms / WER 1.71% |
| `flux-general-en` (ASR) | — | $0.0065 /min | — | — | — | — | TTFP 43.8ms / WER 5.72% |
| `flux-general-multi` (ASR) | — | $0.0078 /min | — | — | — | — | TTFP 492.8ms / WER 8.96% |
| `nova-3-multilingual` (ASR) | — | $0.0052 /min | — | — | — | — | — |
| `nova-3-multilingual-streaming` (ASR) | — | $0.0058 /min | — | — | — | — | — |
| `nova-3-streaming` (ASR) | — | $0.0048 /min | — | — | — | — | TTFP 63.7ms / WER 4.19% |

## assemblyai (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `assemblyai-tts-1-1` (TTS) | 2026-12-09 | $15 /1M chars | — | — | — | — | TTFA 205.6ms / Elo 1113.7 / WER 1.47% |
| `assemblyai-stt-3-7` (ASR) | 2026-11-18 | $0.21 /hr | — | — | — | — | 118.9x / WER 2.44% |
| `assemblyai-stt-3-7-realtime-agent` (ASR) | 2026-11-18 | $0.45 /hr | — | — | — | — | TTFP 99.6ms / WER 3.03% |
| `assemblyai-tts-1` (TTS) | 2026-10-27 | $15 /1M chars | — | — | — | — | TTFA 219.2ms / Elo 1207.3 / WER 1.58% |
| `assemblyai-stt-3-7-realtime` (ASR) | — | $0.3 /hr | — | — | — | — | — |
| `universal-2` (ASR) | — | $0.15 /hr | — | — | — | — | — |

## fish-audio (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `s3-pro` (TTS) | 2026-12-02 | $15 /1M UTF-8 B | — | — | — | — | TTFA 190ms / Elo 1344.6 |
| `drama-3` (TTS) | 2026-10-29 | $50 /1M UTF-8 B | — | — | — | — | TTFA 253.9ms / Elo 1285.1 |
| `s2.1-pro` (TTS) | 2026-10-14 | $15 /1M UTF-8 B | — | — | — | — | TTFA 254.7ms / Elo 1177.4 / WER 1.41% |
| `s2-pro` (TTS) | 2026-03-10 | $15 /1M UTF-8 B | — | — | — | — | TTFA 176.3ms / Elo 1101.2 |
| `transcribe-1-pro` (ASR) | — | $0.36 /hr | — | — | — | — | — |
| `transcribe-2-pro` (ASR) | — | $0.06 /hr | — | — | — | — | — |
| `transcribe-stream-1` (ASR) | — | $0.36 /hr | — | — | — | — | WER 2.32% |
| `transcribe-stream-2` (ASR) | — | $0.12 /hr | — | — | — | — | WER 2.09% |

## cartesia (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `sonic-3.6` (TTS) | 2026-08-17 | $39.2 /1M chars | — | — | — | — | TTFA 281ms / Elo 1299.4 / WER 1.32% |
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
| `solaria-3` (ASR) | 2026-06-10 | €0.17 /hr | — | — | — | — | 95.2x / WER 3.15% |
| `solaria-1` (ASR) | — | €0.28 /hr | — | — | — | — | — |
| `solaria-1-realtime` (ASR) | — | €0.43 /hr | — | — | — | — | TTFP 430.9ms / WER 7.82% |
| `solaria-3-realtime` (ASR) | — | €0.35 /hr | — | — | — | — | — |

## inworld (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `inworld-tts-2` (TTS) | 2026-08-31 | $20 /1M chars | — | — | — | — | TTFA 188ms / Elo 1280.5 / WER 1.48% |
| `inworld-tts-2-flash` (TTS) | 2026-08-25 | $15 /1M chars | — | — | — | — | TTFA 76.6ms / Elo 1216.8 / WER 1.6% |
| `inworld-stt-1` (ASR) | — | $0.1 /hr | — | — | — | — | TTFP 67.8ms / WER 3.9% |

## soniox (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `stt-async-v6` (ASR) | 2026-11-03 | $0.1 /hr | — | — | — | — | 61.5x / WER 2.86% |
| `stt-rt-v6` (ASR) | 2026-11-03 | $0.12 /hr | — | — | — | — | TTFP 60.9ms / WER 4.35% |
| `tts-rt-v2` (TTS) | 2026-08-12 | $4 | — | — | — | — | TTFA 300.4ms / Elo 1184.3 / WER 1.84% |

## rime (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `coda-v2` (TTS) | 2026-10-22 | $0.05 /min | — | — | — | — | TTFA 142ms / Elo 1126.5 / WER 1.6% |
| `mist-v3` (TTS) | — | $0.03 /min | — | — | — | — | TTFA 292ms |
| `rime-stt` (ASR) | — | $0.002 /min | — | — | — | — | WER 3.02% |

## gradium (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `gradium-tts` (TTS) | 2026-08-31 | $33 /1M chars | — | — | — | — | TTFA 87.8ms / Elo 1156.4 |
| `gradium-stt` (ASR) | — | $0.2376 /hr | — | — | — | — | TTFP 141.6ms / WER 7.34% |

## smallest (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `lightning-v3.1-pro` (TTS) | 2026-10-29 | $0.195 /10K chars | — | — | — | — | TTFA 177.7ms / Elo 1301.2 / WER 1.41% |
| `lightning-v3.1` (TTS) | 2026-03-24 | $0.175 /10K chars | — | — | — | — | TTFA 412.4ms / Elo 1032.8 |
| `pulse` (ASR) | 2026-02-18 | $0.003 /min | — | — | — | — | 265.8x / WER 3.28% |
| `pulse-realtime` (ASR) | — | $0.004 /min | — | — | — | — | TTFP 122.1ms / WER 4.8% |

## revai (2)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `reverb` (ASR) | — | $0.2 /hr | — | — | — | — | TTFP 180.2ms / WER 10.12% |
| `reverb-foreign` (ASR) | — | $0.3 /hr | — | — | — | — | — |

## boson (3)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `higgs-tts-3` (TTS) | 2026-06-04 | $0.014 /1K chars | — | — | — | — | TTFA 159ms / Elo 1031 |
| `higgs-realtime` | — | $0.75 | $4.5 | $0.25 | — | — | — |
| `higgs-tts-3.1` (TTS) | — | $0.014 /1K chars | — | — | — | — | TTFA 134ms |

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
| `mercury-2.5` | 2026-09-08 | $0.2 | $0.75 | $0.02 | 260K | 65.5K | 335 tok/s |
| `mercury-edit-2` | 2026-03-30 | $0.25 | $0.75 | $0.025 | — | — | — |
| `mercury-2` | 2026-02-24 | $0.25 | $0.75 | $0.025 | 128K | 50K | 312 tok/s |

## upstage (8)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `solar-mini-4.5` | 2026-11-24 | $0.1 | $0.4 | $0.01 | 512K | 131.1K | 281 tok/s |
| `solar-mini-4` | 2026-09-22 | $0.1 | $0.4 | $0.01 | 512K | — | — |
| `solar-pro-4` | 2026-08-06 | $0.3 | $1.2 | $0.06 | 512K | 131.1K | 123.87 tok/s |
| `solar-pro-3` | 2026-01-26 | $0.15 | $0.6 | $0.015 | — | — | — |
| `solar-pro-2` | 2025-05-20 | $0.15 | $0.6 | $0.015 | — | — | — |
| `solar-mini` | 2024-06-12 | $0.15 | $0.15 | — | — | — | — |
| `embedding-2` | 2024-05 | $0.02 | — | — | — | — | — |
| `embedding-query` | 2024-05 | $0.1 | — | — | — | — | — |

## xiaomi-mimo (4)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `mimo-v2.6-flash` | 2026-09-21 | ¥1 | ¥2 | ¥0.02 | — | 128K | 92 tok/s |
| `mimo-v2.6-pro` | 2026-09-21 | ¥3 | ¥6 | ¥0.025 | — | 128K | 225 tok/s |
| `mimo-v2.6-pro-ultraspeed` | 2026-09-21 | ¥30 | ¥60 | ¥0.25 | — | 128K | 108 tok/s |
| `mimo-v2.5-asr` (ASR) | 2026-06-02 | ¥0.5 /hr | — | — | 8K | 2K | — |

## meituan-longcat (1)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `LongCat-2.5` | 2026-11-01 | ¥2 | ¥8 | ¥0.04 | — | 262.1K | — |

## ant-ling (6)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Ling-3.2-air` | 2026-11-25 | ¥0.5 | ¥1.5 | ¥0.1 | — | 32.8K | — |
| `Ling-3.2-flash` | 2026-11-13 | ¥2 | ¥6 | ¥0.4 | — | 235.9K | 112 tok/s |
| `Ling-3.1-flash` | 2026-10-02 | ¥2 | ¥6 | ¥0.4 | — | 262.1K | — |
| `Ling-3.0-flash-VL` | 2026-09-10 | ¥0.5 | ¥1.5 | ¥0.1 | 131.1K | 32.8K | — |
| `Ling-3.0-flash` | 2026-07-23 | ¥0.5 | ¥1.5 | ¥0.1 | 256K | 32.8K | 290 tok/s |
| `Ling-3.3-flash` | — | ¥2.2 | ¥8.8 | ¥0.22 | — | — | 205 tok/s |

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

## liquid (9)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `lfm3-1.7b` | 2026-11-06 | $0.08 | $0.2 | $0.02 | 128K | 8.2K | 319 tok/s |
| `lfm2.5-24b-a2b` | 2026-10-13 | $0.05 | $0.7 | $0.025 | 128K | 8.2K | 285 tok/s |
| `d1.2` | — | $0.02 | $0 | — | 65.5K | — | — |
| `d1.2-ultra` | — | $0.042 | $0 | — | 65.5K | — | — |
| `d1.3` | — | $0.02 | $0 | — | 65.5K | — | — |
| `d1.3-ultra` | — | $0.042 | $0 | — | 65.5K | — | — |
| `lfm3-audio-2b` | — | $0.1 | $1 | $0.02 | 128K | — | — |
| `lfm3-omni-2b` | — | $0.1 | $1 | $0.02 | 128K | — | — |
| `lfm3-vl-2b` | — | $0.1 | $0.5 | $0.02 | 128K | — | 316 tok/s |

## sakana (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `fugu-max` | 2026-09-11 | $1 | $4.5 | $0.1 | — | 128K | — |
| `fugu-max-v1.0` | 2026-09-11 | $2 | $6 | $0.25 | — | 128K | — |
| `fugu-ultra-v2.0` | 2026-09-11 | $5 | $30 | $0.5 | — | 128K | — |
| `sakana-namazu-v1.0` | 2026-08-11 | $1.9 | $6 | $0.3 | 262.1K | 65.5K | — |
| `fugu` | — | $5 | $25 | $0.25 | — | — | — |

## thinkingmachines (5)

| Model ID | Released | Input / 1M | Output / 1M | Cache Read | Context | Max Output | Speed (TPS) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `Inkling-2-Mini` | 2026-11-21 | $0.15 | $0.5 | $0.015 | — | 65.5K | 114 tok/s |
| `Inkling-2-Small` | 2026-11-09 | $0.3 | $1 | $0.03 | — | 41K | 128 tok/s |
| `Inkling-Small` | 2026-07-30 | $0.58 | $1.44 | $0.116 | 524.3K | 262.1K | 155 tok/s |
| `Inkling` | 2026-07-17 | $1 | $4.05 | $0.17 | — | 262.1K | 136 tok/s |
| `Inkling-2-Mini-Base` | — | $0.15 | $0.5 | $0.015 | — | — | — |

