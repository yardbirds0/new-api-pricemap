package providers

import (
	"testing"
)

func TestMistralRSCParsePricingAndReleaseDates(t *testing.T) {
	html := `<!doctype html><html><body><script>self.__next_f.push([1,"1:{\"models\":[{\"id\":1,\"name\":\"Mistral Large 4\",\"slug\":\"mistral-large-4-0\",\"status\":\"ga\",\"releasedAt\":\"2026-10-05T12:00:00.000Z\",\"modelIds\":[\"mistral-large-4\",\"mistral-large-latest\"],\"tags\":[],\"inputs\":[\"text\",\"image\"],\"outputs\":[\"reasoning\",\"text\"],\"features\":[\"function-calling\",\"structured-outputs\",\"batching\"],\"contextWindow\":1000000,\"isFree\":false,\"isSelfHosted\":false,\"pricing\":[{\"direction\":\"input\",\"label\":\"Input\",\"priceUsd\":0.7,\"unit\":\"/M Tokens\"},{\"direction\":\"input\",\"label\":\"Cached input\",\"priceUsd\":0.07,\"unit\":\"/M Tokens\"},{\"direction\":\"output\",\"label\":\"Output\",\"priceUsd\":2.1,\"unit\":\"/M Tokens\"}]},{\"id\":2,\"name\":\"Mistral Large 3\",\"slug\":\"mistral-large-3\",\"status\":\"deprecated\",\"releasedAt\":\"2025-12-02T00:00:00.000Z\",\"modelIds\":[\"mistral-large-2512\"],\"pricing\":[{\"direction\":\"input\",\"label\":\"Input\",\"priceUsd\":0.5,\"unit\":\"/M Tokens\"},{\"direction\":\"output\",\"label\":\"Output\",\"priceUsd\":1.5,\"unit\":\"/M Tokens\"}]},{\"id\":3,\"name\":\"OCR 4.1\",\"slug\":\"ocr-4-1\",\"status\":\"ga\",\"modelIds\":[\"mistral-ocr-4-1\"],\"pricing\":[{\"direction\":\"input\",\"label\":\"Input\",\"priceUsd\":4,\"unit\":\"/1000 Pages\"}]},{\"id\":4,\"name\":\"Mistral Moderation 2\",\"slug\":\"mistral-moderation-26-03\",\"status\":\"ga\",\"modelIds\":[\"mistral-moderation-2603\"],\"isFree\":true,\"pricing\":[{\"direction\":\"input\",\"label\":\"Input\",\"priceUsd\":0,\"unit\":\"/M Tokens\"}]}]}"])</script></body></html>`

	p := &MistralProvider{}
	models, err := p.Parse(html, "https://docs.mistral.ai/inference/pricing")
	if err != nil {
		t.Fatalf("MistralProvider.Parse failed: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 active token-priced Mistral models (large-4 + moderation-2), got %d: %+v", len(models), models)
	}
	byID := map[string]int{}
	for i, m := range models {
		byID[m.OfficialID] = i
	}
	ml4, ok := byID["mistral-large-4"]
	if !ok {
		t.Fatalf("missing mistral-large-4 in parsed models: %+v", models)
	}
	if models[ml4].ReleasedAt != "2026-10-05" || len(models[ml4].Components) != 3 {
		t.Fatalf("unexpected mistral-large-4 parsed data: %+v", models[ml4])
	}
	if _, hasDep := byID["mistral-large-2512"]; hasDep {
		t.Fatalf("deprecated mistral-large-2512 must not be emitted as active price")
	}
	if _, hasOCR := byID["mistral-ocr-4-1"]; hasOCR {
		t.Fatalf("per-1000-pages OCR model must not be emitted as token pricing")
	}

	dates, err := p.ParseReleaseDates(html, "https://docs.mistral.ai/inference/pricing")
	if err != nil {
		t.Fatalf("ParseReleaseDates failed: %v", err)
	}
	if dates["mistral-large-4"] != "2026-10-05" || dates["mistral-large-2512"] != "2025-12-02" {
		t.Fatalf("unexpected release dates: %+v", dates)
	}
}

func TestBytedanceArkRouterMDContentParse(t *testing.T) {
	// Simulate Volcengine 910KB response with ZERO HTML <table> tags, carrying MDContent in window._ROUTER_DATA.
	html := `<!doctype html><html><head><script>window._ROUTER_DATA = {"loaderData":{"docs/(libid)/(docid$)/page":{"curDoc":{"MDContent":"# 大语言模型\n## 在线推理（常规）\n|模型名称 |条件<br><br>输入长度：K token |输入(非音频)<br><br>元/M token |输入(音频)<br><br>元/M token |缓存存储<br><br>元/M token/小时 |缓存命中(非音频)<br><br>元/M token |缓存命中(音频)<br><br>元/M token |输出<br><br>元/M token |\n|---|---|---|---|---|---|---|---|\n|doubao\\-seed\\-2.1\\-pro |输入长度 [0, 1024] |6.00 |\\- |0.017 |1.20 |\\- |30.00 |\n|deepseek\\-v4\\-1\\-flash |空闲时段 |1.00 |\\- |0.017 |0.02 |\\- |4.00 |\n||高峰时段 |2.00 |\\- |0.017 |0.04 |\\- |8.00 |\n## 在线推理（低延迟）\n|模型名称 |条件 |输入(非音频) |输出 |\n|---|---|---|---|\n|doubao\\-seed\\-2.1\\-pro |输入长度 [0, 1024] |99.00 |99.00 |\n|doubao\\-lowlatency\\-only |输入长度 [0, 32] |50.00 |50.00 |\n# 向量模型\n|模型 |文本输入<br><br>元/M token |图片输入<br><br>元/M token |\n|---|---|---|\n|doubao\\-embedding\\-vision |0.70 |1.80 |\n"}}}};</script></head><body></body></html>`

	p := &BytedanceArkProvider{}
	models, err := p.Parse(html, "https://docs.volcengine.com/docs/ark/model-pricing?lang=zh")
	if err != nil {
		t.Fatalf("BytedanceArkProvider.Parse failed: %v", err)
	}
	byID := map[string]int{}
	for i, m := range models {
		byID[m.OfficialID] = i
	}
	if _, ok := byID["doubao-seed-2.1-pro"]; !ok {
		t.Fatalf("expected doubao-seed-2.1-pro from MDContent, got %+v", models)
	}
	if _, ok := byID["doubao-embedding-vision"]; !ok {
		t.Fatalf("expected doubao-embedding-vision from vector section, got %+v", models)
	}
	if _, ok := byID["doubao-lowlatency-only"]; ok {
		t.Fatalf("low-latency section should be excluded from standard pricing, got %+v", models)
	}
	dsIdx, ok := byID["deepseek-v4-1-flash"]
	if !ok {
		t.Fatalf("expected deepseek-v4-1-flash, got %+v", models)
	}
	comps := map[string]string{}
	for _, c := range models[dsIdx].Components {
		comps[c.Dimension] = c.Amount
	}
	if comps["input"] != "2.00" || comps["output"] != "8.00" || comps["input_offpeak"] != "1.00" || comps["output_offpeak"] != "4.00" {
		t.Fatalf("expected peak/offpeak split for deepseek-v4-1-flash, got %+v", comps)
	}
}

func TestXAIAllowsDocsGrokAndUpstageConsoleMarkdownParse(t *testing.T) {
	xai := &XAIProvider{}
	foundGrok := false
	for _, h := range xai.AllowedHosts() {
		if h == "docs.grok.com" {
			foundGrok = true
			break
		}
	}
	if !foundGrok {
		t.Fatalf("expected docs.grok.com in XAIProvider.AllowedHosts, got %+v", xai.AllowedHosts())
	}

	upstageMD := `> For the complete documentation index, see [/llms.txt](/llms.txt).

# Solar Decide

> Source: /docs/models/solar-decide

- **Intelligence**: 4 (Higher)
- **Price**: $0.1/1M tokens (Input Token)
- **Price**: Free (Output Token)
- **Price**: $0.1/1M tokens (Cached Token)
`
	up := &UpstageProvider{}
	models, err := up.Parse(upstageMD, "https://console.upstage.ai/docs/models/solar-decide.md")
	if err != nil || len(models) != 1 {
		t.Fatalf("expected 1 Upstage model from console .md, got len=%d err=%v", len(models), err)
	}
	if models[0].OfficialID != "solar-decide" || models[0].DisplayName != "Solar Decide" {
		t.Fatalf("unexpected Upstage model metadata: %+v", models[0])
	}
	byDim := map[string]string{}
	for _, c := range models[0].Components {
		byDim[c.Dimension] = c.Amount
	}
	if byDim["input"] != "0.1" || byDim["output"] != "0" || byDim["cache_read"] != "0.1" {
		t.Fatalf("unexpected Upstage console .md prices: %+v", byDim)
	}
}

func TestBytedanceArkNormalizesTitleCaseIDs(t *testing.T) {
	html := `<!doctype html><html><head><script>window._ROUTER_DATA = {"curDoc":{"MDContent":"# 大语言模型\n## 在线推理（常规）\n|模型名称 |条件 |输入(非音频) |缓存命中(非音频) |输出 |\n|---|---|---|---|---|\n|Doubao\\-Seed\\-Evolving |输入长度 [0, 256] |3.00 |0.15 |15.00 |\n|Coze\\-2.2\\-turbo |输入长度 [0, 256] |3.00 |0.15 |15.00 |\n"}};</script></head><body></body></html>`

	p := &BytedanceArkProvider{}
	models, err := p.Parse(html, "https://docs.volcengine.com/docs/ark/model-pricing?lang=zh")
	if err != nil {
		t.Fatalf("BytedanceArkProvider.Parse failed: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 models, got %d: %+v", len(models), models)
	}
	if models[0].OfficialID != "doubao-seed-evolving" || models[0].DisplayName != "Doubao-Seed-Evolving" {
		t.Fatalf("expected lowercase OfficialID with preserved DisplayName, got %+v", models[0])
	}
	if models[1].OfficialID != "coze-2.2-turbo" || models[1].DisplayName != "Coze-2.2-turbo" {
		t.Fatalf("expected lowercase OfficialID for coze-2.2-turbo, got %+v", models[1])
	}
}

func TestAlibabaQwenSkipsNonTokenPerSongAndKeepsInputOnly(t *testing.T) {
	html := `<html><body>
<table>
  <tr><th>模型 ID</th><th>输入单价（每百万 Token）</th><th>输出单价（每百万 Token）</th></tr>
  <tr><td>qwen3.5-plus</td><td>0.8 元</td><td>2.0 元</td></tr>
</table>
<table>
  <tr><th>模型 ID</th><th>参考音频输入</th><th>输出单价（元/首）</th></tr>
  <tr><td>happyshrimp-2.0</td><td>未传入参考音频</td><td>0.2</td></tr>
  <tr><td>new-music-gen-1.0</td><td>未传入参考音频</td><td>0.3</td></tr>
</table>
<table>
  <tr><th>模型 ID</th><th>输出单价（元/张）</th></tr>
  <tr><td>custom-painter-v1</td><td>0.15</td></tr>
</table>
<table>
  <tr><th>模型 ID（Model ID）</th><th>输入单价（每百万 Token）</th><th>免费额度</th></tr>
  <tr><td>qwen-mt-uni</td><td>65 元</td><td>100 万 Token</td></tr>
</table>
</body></html>`

	p := &AlibabaQwenProvider{}
	models, err := p.Parse(html, "https://help.aliyun.com/zh/model-studio/model-pricing")
	if err != nil {
		t.Fatalf("AlibabaQwenProvider.Parse failed: %v", err)
	}
	byID := map[string]bool{}
	for _, m := range models {
		byID[m.OfficialID] = true
	}
	if !byID["qwen3.5-plus"] || !byID["qwen-mt-uni"] {
		t.Fatalf("expected qwen3.5-plus and qwen-mt-uni, got %+v", models)
	}
	for _, forbidden := range []string{"happyshrimp-2.0", "new-music-gen-1.0", "custom-painter-v1"} {
		if byID[forbidden] {
			t.Fatalf("non-token priced model %q must not be extracted as per-token pricing", forbidden)
		}
	}
}

func TestBaichuanDefaultURLsExcludeDeadNextChunk(t *testing.T) {
	p := &BaichuanProvider{}
	for _, u := range p.DefaultURLs() {
		if len(u) == 0 {
			t.Fatalf("empty default URL")
		}
		if u == "https://platform.baichuan-ai.com/_next/static/chunks/pages/prices-f18e810b14b65a1e.js" {
			t.Fatalf("dead hardcoded Next.js chunk URL should be removed from DefaultURLs")
		}
	}
}
