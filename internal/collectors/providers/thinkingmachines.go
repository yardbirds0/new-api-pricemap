package providers

import (
	"encoding/json"
	"fmt"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// ThinkingMachinesProvider parses official Tinker serverless inference & sampling pricing
// for Thinking Machines Lab's first-party models (Inkling family) from official JSON tables.
type ThinkingMachinesProvider struct{}

func init() {
	collectors.Register(&ThinkingMachinesProvider{})
}

func (p *ThinkingMachinesProvider) ID() string   { return "thinkingmachines" }
func (p *ThinkingMachinesProvider) Name() string { return "Thinking Machines Lab / Tinker" }

func (p *ThinkingMachinesProvider) DefaultURLs() []string {
	return []string{
		"https://tinker-docs.thinkingmachines.ai/tinker/serverless.json",
		"https://tinker-docs.thinkingmachines.ai/tinker/models.json",
	}
}

func (p *ThinkingMachinesProvider) AllowedHosts() []string {
	return []string{"tinker-docs.thinkingmachines.ai", "thinkingmachines.ai"}
}

type tinkerPricingRow struct {
	Name          string `json:"name"`
	TinkerID      string `json:"tinker_id"`
	Context       string `json:"context"`
	Input         string `json:"input"`
	CachedInput   string `json:"cached_input"`
	Output        string `json:"output"`
	Prefill       string `json:"prefill"`
	CachedPrefill string `json:"cached_prefill"`
	Sample        string `json:"sample"`
}

func (p *ThinkingMachinesProvider) Parse(body, rawURL string) ([]collectors.ExtractedModel, error) {
	var rows []tinkerPricingRow
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		return nil, collectors.FormatError(p.ID(), fmt.Sprintf("tinker pricing JSON decode failed: %v", err))
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, row := range rows {
		tid := strings.TrimSpace(row.TinkerID)
		if tid == "" {
			continue
		}
		lowerTID := strings.ToLower(tid)
		// Only import Thinking Machines first-party models; do not mix third-party open-weight models
		// hosted on Tinker into an official Thinking Machines pricing feed.
		if !strings.HasPrefix(lowerTID, "thinkingmachines/") {
			continue
		}
		// Skip free-tier capped promotional rows when standard paid rate exists.
		if strings.HasSuffix(lowerTID, ":free") || strings.Contains(strings.ToLower(row.Name), "(free)") {
			continue
		}

		// Canonical bare model ID (strip org prefix and :peft:... sampling/training suffix)
		bare := tid[len("thinkingmachines/"):]
		if colon := strings.IndexByte(bare, ':'); colon > 0 {
			bare = bare[:colon]
		}
		bare = strings.TrimSpace(bare)
		if bare == "" || seen[strings.ToLower(bare)] {
			continue
		}

		inRaw := row.Input
		if inRaw == "" {
			inRaw = row.Prefill
		}
		cacheRaw := row.CachedInput
		if cacheRaw == "" {
			cacheRaw = row.CachedPrefill
		}
		outRaw := row.Output
		if outRaw == "" {
			outRaw = row.Sample
		}

		var comps []collectors.ExtractedComponent
		if amt, ok := kit.ExtractPriceAmount(inRaw); ok {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "input",
				Amount:    amt,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if amt, ok := kit.ExtractPriceAmount(outRaw); ok {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "output",
				Amount:    amt,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if amt, ok := kit.ExtractPriceAmount(cacheRaw); ok {
			comps = append(comps, collectors.ExtractedComponent{
				Dimension: "cache_read",
				Amount:    amt,
				UnitSize:  "1000000",
				Unit:      "token",
			})
		}
		if len(comps) == 0 {
			continue
		}

		disp := strings.TrimSpace(row.Name)
		if paren := strings.IndexByte(disp, '('); paren > 0 {
			disp = strings.TrimSpace(disp[:paren])
		}
		if disp == "" {
			disp = bare
		}

		seen[strings.ToLower(bare)] = true
		models = append(models, collectors.ExtractedModel{
			OfficialID:  bare,
			DisplayName: disp,
			Currency:    "USD",
			Components:  comps,
		})
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Thinking Machines first-party models extracted")
	}
	return models, nil
}
