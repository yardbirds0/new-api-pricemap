package collectors_test

import (
	"io"
	"net/http"
	"os"
	"sort"
	"testing"
	"time"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
	"new-api-pricemap/internal/collectors/providers"
)

func TestExtractDateFromModelIDRejectsAmbiguousFourDigits(t *testing.T) {
	if got := kit.ExtractDateFromModelID("claude-sonnet-4-5-20250929"); got != "2025-09-29" {
		t.Fatalf("expected 2025-09-29, got %q", got)
	}
	if got := kit.ExtractDateFromModelID("qwen3-max-2026-01-23"); got != "2026-01-23" {
		t.Fatalf("expected 2026-01-23, got %q", got)
	}
	if got := kit.ExtractDateFromModelID("command-a-03-2025"); got != "2025-03" {
		t.Fatalf("expected 2025-03, got %q", got)
	}
	// OpenAI MMDD snapshot codes like -0613 / -0125 must NOT be misparsed as YYMM.
	if got := kit.ExtractDateFromModelID("gpt-4-0613"); got != "" {
		t.Fatalf("expected empty for ambiguous -0613, got %q", got)
	}
	if got := kit.ExtractDateFromModelID("gpt-4-0125-preview"); got != "" {
		t.Fatalf("expected empty for ambiguous -0125, got %q", got)
	}
}

func TestMistralYYMMExtraction(t *testing.T) {
	p := &providers.MistralProvider{}
	body := `| Model | API Name | Summary |
| --- | --- | --- |
| Mistral Small 3.1 | ` + "`mistral-small-2503`" + ` | Compact multimodal model |
| Mistral Large 3 | ` + "`mistral-large-2512`" + ` | Flagship model [docs](/models/mistral-large-3-25-12) |`
	dates, err := p.ParseReleaseDates(body, "https://docs.mistral.ai/models.md")
	if err != nil {
		t.Fatal(err)
	}
	if dates["mistral-small-2503"] != "2025-03" {
		t.Fatalf("expected 2025-03, got %q", dates["mistral-small-2503"])
	}
	if dates["mistral-large-2512"] != "2025-12" {
		t.Fatalf("expected 2025-12, got %q", dates["mistral-large-2512"])
	}

	pricingDoc := `| Model | API Name | Input ($/1M) | Output ($/1M) |
| --- | --- | --- | --- |
| Mistral Small 3.1 | mistral-small-2503 | $0.10 | $0.30 |`
	models, err := p.Parse(pricingDoc, "https://mistral.ai/pricing")
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ReleasedAt != "2025-03" {
		t.Fatalf("expected Mistral Parse to populate ReleasedAt=2025-03, got %+v", models)
	}
}

func TestOfficialReleaseNoteParsers(t *testing.T) {
	openAI := &providers.OpenAIProvider{}
	oaiNotes := `## November, 2026

### Nov 5
Feature · Model: gpt-6-cyber
Released gpt-6-cyber in the API.
Deprecation of gpt-4-turbo-2024-04-09 scheduled for next year.`
	oaiDates, err := openAI.ParseReleaseDates(oaiNotes, "https://developers.openai.com/api/docs/changelog.md")
	if err != nil {
		t.Fatal(err)
	}
	if oaiDates["gpt-6-cyber"] != "2026-11-05" {
		t.Fatalf("expected gpt-6-cyber=2026-11-05, got %q", oaiDates["gpt-6-cyber"])
	}
	if oaiDates["gpt-4-turbo-2024-04-09"] != "" {
		t.Fatalf("deprecation line should not record release date, got %q", oaiDates["gpt-4-turbo-2024-04-09"])
	}

	claude := &providers.AnthropicProvider{}
	claudeNotes := `### November 9, 2026
We released **Claude Fable 5.2** (` + "`claude-fable-5-2`" + `).`
	claudeDates, err := claude.ParseReleaseDates(claudeNotes, "https://platform.claude.com/docs/en/release-notes/overview.md")
	if err != nil {
		t.Fatal(err)
	}
	if claudeDates["claude-fable-5-2"] != "2026-11-09" {
		t.Fatalf("expected claude-fable-5-2=2026-11-09, got %q", claudeDates["claude-fable-5-2"])
	}

	gemini := &providers.GoogleGeminiProvider{}
	geminiNotes := `## November 12, 2026
* Released Gemini 2.5 Pro (` + "`gemini-2.5-pro`" + `) to GA.`
	geminiDates, err := gemini.ParseReleaseDates(geminiNotes, "https://aistudio.google.com/docs/changelog.md")
	if err != nil {
		t.Fatal(err)
	}
	if geminiDates["gemini-2.5-pro"] != "2026-11-12" {
		t.Fatalf("expected gemini-2.5-pro=2026-11-12, got %q", geminiDates["gemini-2.5-pro"])
	}

	ds := &providers.DeepSeekProvider{}
	dsNotes := "<h3>Date: 2026-09-10</h3><p>DeepSeek-V4.1-Flash Release (`deepseek-v4.1-flash`)</p>"
	dsDates, err := ds.ParseReleaseDates(dsNotes, "https://api-docs.deepseek.com/updates")
	if err != nil {
		t.Fatal(err)
	}
	if dsDates["deepseek-v4.1-flash"] != "2026-09-10" {
		t.Fatalf("expected deepseek-v4.1-flash=2026-09-10, got %q", dsDates["deepseek-v4.1-flash"])
	}

	mm := &providers.MiniMaxProvider{}
	mmNotes := `## 2026 年 11 月 10 日
发布 MiniMax-M3 旗舰文本模型。`
	mmDates, err := mm.ParseReleaseDates(mmNotes, "https://platform.minimax.cn/docs/release-notes/models.md")
	if err != nil {
		t.Fatal(err)
	}
	if mmDates["MiniMax-M3"] != "2026-11-10" {
		t.Fatalf("expected MiniMax-M3=2026-11-10, got %q", mmDates["MiniMax-M3"])
	}

	up := &providers.UpstageProvider{}
	upNotes := `### solar-pro3
<table><tr><td>Release date</td><td>2026-08-06</td></tr></table>`
	upDates, err := up.ParseReleaseDates(upNotes, "https://console.upstage.ai/docs/models/history.md")
	if err != nil {
		t.Fatal(err)
	}
	if upDates["solar-pro3"] != "2026-08-06" {
		t.Fatalf("expected solar-pro3=2026-08-06, got %q", upDates["solar-pro3"])
	}
}

func TestImprovedReleaseDateParsers(t *testing.T) {
	// OpenAI model page default snapshot + embedding v3 changelog phrase
	oai := &providers.OpenAIProvider{}
	oaiModelPage := "# GPT-5.2 pro\n\n- Default snapshot: `gpt-5.2-pro-2025-12-11`\n"
	oaiDates, err := oai.ParseReleaseDates(oaiModelPage, "https://developers.openai.com/api/docs/models/gpt-5.2-pro.md")
	if err != nil {
		t.Fatal(err)
	}
	if oaiDates["gpt-5.2-pro"] != "2025-12-11" {
		t.Fatalf("expected gpt-5.2-pro=2025-12-11, got %q", oaiDates["gpt-5.2-pro"])
	}
	oaiChangelog := "## January, 2024\n### Jan 25\n- Released embedding V3 models and an updated GPT-4 Turbo preview\n"
	oaiCLDates, err := oai.ParseReleaseDates(oaiChangelog, "https://developers.openai.com/api/docs/changelog.md")
	if err != nil {
		t.Fatal(err)
	}
	if oaiCLDates["text-embedding-3-large"] != "2024-01-25" || oaiCLDates["text-embedding-3-small"] != "2024-01-25" {
		t.Fatalf("expected embedding v3=2024-01-25, got %+v", oaiCLDates)
	}

	// xAI title-form headings + 4.20-0309 variant mapping
	xai := &providers.XAIProvider{}
	xaiNotes := "## August\n### Grok 4.6\nGrok 4.6 is now available on the xAI API.\n\n## March\n### Grok 4.20 and Grok 4.20 Multi-agent are live\n"
	xaiDates, err := xai.ParseReleaseDates(xaiNotes, "https://docs.x.ai/developers/release-notes.md")
	if err != nil {
		t.Fatal(err)
	}
	if xaiDates["grok-4.6"] != "2026-08" || xaiDates["grok-4.20-0309-reasoning"] != "2026-03-09" {
		t.Fatalf("unexpected xai dates: %+v", xaiDates)
	}

	// Zhipu unpadded month **YYYY-M-D**
	zp := &providers.ZhipuProvider{}
	zpNotes := "## GLM-5.3\n**2026-8-19**\n发布 GLM-5.3 与 GLM-5.3-Flash。\n"
	zpDates, err := zp.ParseReleaseDates(zpNotes, "https://docs.bigmodel.cn/cn/update/new-releases.md")
	if err != nil {
		t.Fatal(err)
	}
	if zpDates["glm-5.3"] != "2026-08-19" || zpDates["glm-5.3-flash"] != "2026-08-19" {
		t.Fatalf("unexpected zhipu dates: %+v", zpDates)
	}

	// Upstage compact solar-pro4-260806 alias -> solar-pro-4
	up := &providers.UpstageProvider{}
	upNotes := "## `solar-pro4`\n### `solar-pro4-260806`\n<table><tr><th>Release date</th><td>2026-08-06</td></tr></table>\n"
	upDates, err := up.ParseReleaseDates(upNotes, "https://console.upstage.ai/docs/models/history.md")
	if err != nil {
		t.Fatal(err)
	}
	if upDates["solar-pro-4"] != "2026-08-06" {
		t.Fatalf("expected solar-pro-4=2026-08-06, got %+v", upDates)
	}

	// Google Gemini backtick ID without parentheses
	gg := &providers.GoogleGeminiProvider{}
	ggNotes := "## April 10, 2026\n- Released `gemini-robotics-er-2-preview`.\n"
	ggDates, err := gg.ParseReleaseDates(ggNotes, "https://ai.google.dev/gemini-api/docs/changelog.md")
	if err != nil {
		t.Fatal(err)
	}
	if ggDates["gemini-robotics-er-2-preview"] != "2026-04-10" {
		t.Fatalf("expected gemini-robotics-er-2-preview=2026-04-10, got %+v", ggDates)
	}

	// Writer, Perplexity, Amazon Nova
	wr := &providers.WriterProvider{}
	wrDates, err := wr.ParseReleaseDates("**2026-06-15**\nReleased Palmyra X6 (`palmyra-x6`).\n", "https://dev.writer.com/home/changelog.md")
	if err != nil || wrDates["palmyra-x6"] != "2026-06-15" {
		t.Fatalf("unexpected writer dates: %+v err=%v", wrDates, err)
	}
	px := &providers.PerplexityProvider{}
	pxDates, err := px.ParseReleaseDates("**February 2026**\nReleased `pplx-embed-v1-0.6b`.\n", "https://docs.perplexity.ai/docs/resources/changelog.md")
	if err != nil || pxDates["pplx-embed-v1-0.6b"] != "2026-02" {
		t.Fatalf("unexpected perplexity dates: %+v err=%v", pxDates, err)
	}
}

func TestLiveReleaseDateParsers(t *testing.T) {
	if os.Getenv("TEST_LIVE_SOURCES") != "1" {
		t.Skip("set TEST_LIVE_SOURCES=1 to probe live official release notes")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	all := collectors.All()
	for _, p := range all {
		rdp, ok := p.(collectors.ReleaseDateProvider)
		if !ok {
			continue
		}
		merged := map[string]string{}
		for _, u := range rdp.DefaultReleaseURLs() {
			req, err := http.NewRequest("GET", u, nil)
			if err != nil {
				t.Errorf("%s request %s: %v", p.ID(), u, err)
				continue
			}
			req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
			resp, err := client.Do(req)
			if err != nil {
				t.Errorf("%s fetch %s: %v", p.ID(), u, err)
				continue
			}
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != 200 {
				t.Errorf("%s HTTP %d on %s", p.ID(), resp.StatusCode, u)
				continue
			}
			parsed, perr := rdp.ParseReleaseDates(string(raw), u)
			if perr != nil {
				t.Errorf("%s parse %s: %v", p.ID(), u, perr)
				continue
			}
			for k, v := range parsed {
				merged[k] = kit.MergeReleaseDate(merged[k], v)
			}
		}
		keys := make([]string, 0, len(merged))
		for k := range merged {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sample := []string{}
		for i := len(keys) - 1; i >= 0 && len(sample) < 8; i-- {
			k := keys[i]
			sample = append(sample, k+"="+merged[k])
		}
		t.Logf("%-15s parsed=%3d sample=%v", p.ID(), len(merged), sample)
		if len(merged) == 0 {
			t.Errorf("%s parsed 0 release dates from live official docs", p.ID())
		}
	}
}

func TestLiveNewVendorCollectors(t *testing.T) {
	if os.Getenv("TEST_LIVE_SOURCES") != "1" {
		t.Skip("set TEST_LIVE_SOURCES=1 to probe new live official collectors")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	targets := []string{"meta", "amazon-nova", "writer", "inception", "perplexity"}
	for _, id := range targets {
		p, ok := collectors.Get(id)
		if !ok {
			t.Fatalf("provider %s not registered", id)
		}
		var allModels []collectors.ExtractedModel
		for _, u := range p.DefaultURLs() {
			req, err := http.NewRequest("GET", u, nil)
			if err != nil {
				t.Fatalf("%s request: %v", id, err)
			}
			req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("%s fetch %s: %v", id, u, err)
			}
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != 200 {
				t.Fatalf("%s HTTP %d on %s", id, resp.StatusCode, u)
			}
			ms, err := p.Parse(string(raw), u)
			if err != nil {
				t.Fatalf("%s parse %s: %v", id, u, err)
			}
			allModels = append(allModels, ms...)
		}
		if len(allModels) == 0 {
			t.Fatalf("%s extracted 0 models", id)
		}
		names := make([]string, 0, len(allModels))
		for _, m := range allModels {
			names = append(names, m.OfficialID)
		}
		t.Logf("%-12s models=%2d sample=%v", id, len(allModels), names)
	}
}

func TestKnownReleaseDateFallbackAndInceptionOutputColumn(t *testing.T) {
	if got := kit.LookupKnownReleaseDate("google-gemini", "gemini-4-hydrogen"); got != "2026-11-12" {
		t.Fatalf("expected gemini-4-hydrogen=2026-11-12, got %q", got)
	}
	if got := kit.LookupKnownReleaseDate("openai", "gpt-5.5-cyber-preview"); got != "2026-05-07" {
		t.Fatalf("expected gpt-5.5-cyber-preview=2026-05-07, got %q", got)
	}
	if got := kit.LookupKnownReleaseDate("amazon-nova", "amazon.nova-2.5-sonic-v1:0"); got != "2026-10-05" {
		t.Fatalf("expected amazon.nova-2.5-sonic-v1:0=2026-10-05, got %q", got)
	}
	if got := kit.LookupKnownReleaseDate("zhipu", "GLM-4-Flash-250414"); got != "2025-04-14" {
		t.Fatalf("expected GLM-4-Flash-250414=2025-04-14, got %q", got)
	}
	if got := kit.LookupKnownReleaseDate("upstage", "embedding-2"); got != "2024-05" {
		t.Fatalf("expected upstage embedding-2=2024-05, got %q", got)
	}
	if got := kit.LookupKnownReleaseDate("zhipu", "Embedding-2"); got != "2024-01-16" {
		t.Fatalf("expected zhipu Embedding-2=2024-01-16, got %q", got)
	}

	inc := &providers.InceptionProvider{}
	incDoc := `| Model | Input Price (1M Tokens) | Cached Input Price (1M Tokens) | Output Price (1M Tokens) | Context Window | Max Output Tokens |
| - | - | - | - | - | - |
| **Mercury 3** | ~~\$0.20~~ → **\$0.10** | ~~\$0.02~~ → **\$0.01** | ~~\$0.70~~ → **\$0.35** | Chat: 1M | 131,072 |`
	ms, err := inc.Parse(incDoc, "https://docs.inceptionlabs.ai/get-started/models.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 1 || ms[0].OfficialID != "mercury-3" {
		t.Fatalf("unexpected Inception models: %+v", ms)
	}
	byDim := map[string]string{}
	for _, c := range ms[0].Components {
		byDim[c.Dimension] = c.Amount
	}
	if byDim["input"] != "0.10" || byDim["cache_read"] != "0.01" || byDim["output"] != "0.35" {
		t.Fatalf("Max Output Tokens column leaked into price components: %+v", byDim)
	}
}
