package providers

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"new-api-pricemap/internal/collectors"
)

type OpenRouterProvider struct{}

func init() {
	collectors.Register(&OpenRouterProvider{})
}

func (p *OpenRouterProvider) ID() string   { return "openrouter" }
func (p *OpenRouterProvider) Name() string { return "OpenRouter" }

func (p *OpenRouterProvider) DefaultURLs() []string {
	return []string{"https://openrouter.ai/api/v1/models"}
}

func (p *OpenRouterProvider) AllowedHosts() []string {
	return []string{"openrouter.ai"}
}

type openRouterResponse struct {
	Data []struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Created int64  `json:"created"`
		Pricing struct {
			Prompt          string `json:"prompt"`
			Completion      string `json:"completion"`
			InputCacheRead  string `json:"input_cache_read"`
			InputCacheWrite string `json:"input_cache_write"`
			Request         string `json:"request"`
			Image           string `json:"image"`
		} `json:"pricing"`
	} `json:"data"`
}

func (p *OpenRouterProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var resp openRouterResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return nil, collectors.FormatError(p.ID(), fmt.Sprintf("invalid JSON response: %v", err))
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, item := range resp.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" || seen[id] || strings.HasPrefix(id, "~") || id == "openrouter/auto" || id == "openrouter/bodybuilder" {
			continue
		}

		prompt := strings.TrimSpace(item.Pricing.Prompt)
		completion := strings.TrimSpace(item.Pricing.Completion)
		cacheRead := strings.TrimSpace(item.Pricing.InputCacheRead)
		cacheWrite := strings.TrimSpace(item.Pricing.InputCacheWrite)
		if strings.HasPrefix(prompt, "-") || strings.HasPrefix(completion, "-") || (prompt == "" && completion == "") {
			continue
		}

		var comps []collectors.ExtractedComponent
		if prompt != "" && prompt != "0" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    prompt,
				UnitSize:  "1",
				Unit:      "token",
			})
		}
		if cacheWrite != "" && cacheWrite != "0" && !strings.HasPrefix(cacheWrite, "-") {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_write",
				Amount:    cacheWrite,
				UnitSize:  "1",
				Unit:      "token",
			})
		}
		if cacheRead != "" && cacheRead != "0" && !strings.HasPrefix(cacheRead, "-") {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read",
				Amount:    cacheRead,
				UnitSize:  "1",
				Unit:      "token",
			})
		}
		if completion != "" && completion != "0" {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output",
				Amount:    completion,
				UnitSize:  "1",
				Unit:      "token",
			})
		}

		if len(comps) > 0 {
			seen[id] = true
			name := strings.TrimSpace(item.Name)
			if name == "" {
				name = id
			}
			var releasedAt string
			if item.Created > 1577836800 && item.Created < 2524608000 {
				releasedAt = time.Unix(item.Created, 0).UTC().Format("2006-01-02")
			}
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: name,
				Currency:    "USD",
				ReleasedAt:  releasedAt,
				Components:  comps,
			})
		}
	}

	return models, nil
}
