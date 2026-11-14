package providers

import (
	"encoding/json"
	"fmt"
	"strings"

	"new-api-pricemap/internal/collectors"
)

type IFlyTekSparkProvider struct{}

func init() {
	collectors.Register(&IFlyTekSparkProvider{})
}

func (p *IFlyTekSparkProvider) ID() string   { return "iflytek-spark" }
func (p *IFlyTekSparkProvider) Name() string { return "科大讯飞 / 星火" }

func (p *IFlyTekSparkProvider) DefaultURLs() []string {
	return []string{
		"https://maas.xfyun.cn/api/v1/gpt-finetune/model/base/list-v2?page=1&size=100",
	}
}

func (p *IFlyTekSparkProvider) AllowedHosts() []string {
	return []string{"maas.xfyun.cn", "www.xfyun.cn", "xfyun.cn"}
}

type iflyTekResponse struct {
	Code int `json:"code"`
	Data struct {
		Rows []struct {
			Name            string `json:"name"`
			PretrainedModel string `json:"pretrainedModel"`
			Price           struct {
				InferencePrice struct {
					InTokensPrice        float64 `json:"inTokensPrice"`
					InTokensOrigPrice    float64 `json:"inTokensOrigPrice"`
					OutTokensPrice       float64 `json:"outTokensPrice"`
					OutTokensOrigPrice   float64 `json:"outTokensOrigPrice"`
					CacheTokensPrice     float64 `json:"cacheTokensPrice"`
					CacheTokensOrigPrice float64 `json:"cacheTokensOrigPrice"`
				} `json:"inferencePrice"`
			} `json:"price"`
		} `json:"rows"`
	} `json:"data"`
}

func (p *IFlyTekSparkProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var resp iflyTekResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return nil, collectors.FormatError(p.ID(), "failed to parse iflytek json: "+err.Error())
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, row := range resp.Data.Rows {
		modelID := strings.TrimSpace(row.PretrainedModel)
		if modelID == "" {
			modelID = strings.TrimSpace(row.Name)
		}
		if modelID == "" || seen[modelID] {
			continue
		}

		inf := row.Price.InferencePrice
		inAmt := inf.InTokensPrice
		if inAmt == 0 && inf.InTokensOrigPrice > 0 {
			inAmt = inf.InTokensOrigPrice
		}
		outAmt := inf.OutTokensPrice
		if outAmt == 0 && inf.OutTokensOrigPrice > 0 {
			outAmt = inf.OutTokensOrigPrice
		}

		if inAmt == 0 && outAmt == 0 {
			continue
		}

		var comps []collectors.ExtractedComponent
		if inAmt > 0 {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    formatAmount(inAmt),
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if outAmt > 0 {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output",
				Amount:    formatAmount(outAmt),
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}

		cacheAmt := inf.CacheTokensPrice
		if cacheAmt == 0 && inf.CacheTokensOrigPrice > 0 {
			cacheAmt = inf.CacheTokensOrigPrice
		}
		if cacheAmt > 0 {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read",
				Amount:    formatAmount(cacheAmt),
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}

		seen[modelID] = true
		models = append(models, collectors.ExtractedModel{
			OfficialID:  modelID,
			DisplayName: row.Name,
			Currency:    "CNY",
			Components:  comps,
		})
	}

	return models, nil
}

func formatAmount(val float64) string {
	s := fmt.Sprintf("%.6f", val)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" {
		return "0"
	}
	return s
}
