package providers

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// AmazonNovaProvider parses Amazon Nova on-demand pricing from AWS Bedrock public pricing JSON
// and release dates from AWS Nova documentation history.
type AmazonNovaProvider struct{}

func init() {
	collectors.Register(&AmazonNovaProvider{})
}

func (p *AmazonNovaProvider) ID() string   { return "amazon-nova" }
func (p *AmazonNovaProvider) Name() string { return "Amazon / Nova" }

func (p *AmazonNovaProvider) DefaultURLs() []string {
	return []string{
		"https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonBedrock/current/us-east-1/index.json",
	}
}

func (p *AmazonNovaProvider) AllowedHosts() []string {
	return []string{"pricing.us-east-1.amazonaws.com", "docs.aws.amazon.com", "aws.amazon.com"}
}

type awsOfferDoc struct {
	Products map[string]struct {
		Attributes map[string]string `json:"attributes"`
	} `json:"products"`
	Terms struct {
		OnDemand map[string]map[string]struct {
			PriceDimensions map[string]struct {
				Unit         string            `json:"unit"`
				Description  string            `json:"description"`
				PricePerUnit map[string]string `json:"pricePerUnit"`
			} `json:"priceDimensions"`
		} `json:"OnDemand"`
	} `json:"terms"`
}

func novaCanonicalModelID(modelLabel string) string {
	norm := strings.ToLower(strings.TrimSpace(modelLabel))
	switch norm {
	case "nova micro":
		return "amazon.nova-micro-v1:0"
	case "nova lite":
		return "amazon.nova-lite-v1:0"
	case "nova pro":
		return "amazon.nova-pro-v1:0"
	case "nova premier":
		return "amazon.nova-premier-v1:0"
	case "nova sonic":
		return "amazon.nova-sonic-v1:0"
	case "nova 2.0 lite":
		return "amazon.nova-2-lite-v1:0"
	case "nova 2.0 pro":
		return "amazon.nova-2-pro-v1:0"
	case "nova 2.0 omni":
		return "amazon.nova-2-omni-v1:0"
	case "nova sonic 2.0":
		return "amazon.nova-2-sonic-v1:0"
	case "nova 2.5 sonic":
		return "amazon.nova-2.5-sonic-v1:0"
	case "nova mme":
		return "amazon.nova-multimodal-embeddings-v1:0"
	default:
		return ""
	}
}

func multiplyPer1KTo1M(raw string) (string, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || f < 0 {
		return "", false
	}
	v := f * 1000.0
	formatted := strconv.FormatFloat(v, 'f', 6, 64)
	formatted = strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
	if formatted == "" {
		formatted = "0"
	}
	return formatted, true
}

func (p *AmazonNovaProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	var doc awsOfferDoc
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		return nil, collectors.FormatError(p.ID(), fmt.Sprintf("bedrock pricing JSON decode failed: %v", err))
	}

	type buckets struct {
		display string
		comps   map[string]string
		isGlob  map[string]bool
	}
	byModel := map[string]*buckets{}

	for sku, prod := range doc.Products {
		attrs := prod.Attributes
		modelLabel := attrs["model"]
		if !strings.Contains(strings.ToLower(modelLabel), "nova") {
			continue
		}
		officialID := novaCanonicalModelID(modelLabel)
		if officialID == "" {
			continue
		}
		feat := attrs["feature"]
		if feat != "" && !strings.Contains(feat, "On-demand") {
			continue
		}
		ut := strings.ToLower(attrs["usagetype"])
		// Skip batch, priority, flex, custom-model, provisioned throughput, training, or latency-optimized add-ons
		if strings.Contains(ut, "batch") || strings.Contains(ut, "priority") || strings.Contains(ut, "flex") ||
			strings.Contains(ut, "custom") || strings.Contains(ut, "provisioned") || strings.Contains(ut, "training") ||
			strings.Contains(ut, "latency-optimized") || strings.Contains(ut, "mantle") ||
			strings.Contains(ut, "video-token") || strings.Contains(ut, "image-token") ||
			strings.Contains(ut, "audio-token") || strings.Contains(ut, "speech-") ||
			strings.Contains(ut, "grounding") {
			continue
		}

		var dim string
		switch {
		case strings.Contains(ut, "cache-read"):
			dim = "cache_read"
		case strings.Contains(ut, "cache-write"):
			dim = "cache_write"
		case strings.Contains(ut, "input-tokens") && !strings.Contains(ut, "cache"):
			dim = "input"
		case strings.Contains(ut, "output-tokens"):
			dim = "output"
		}
		if dim == "" {
			continue
		}

		var usdRaw string
		var unitRaw string
		for _, offer := range doc.Terms.OnDemand[sku] {
			for _, pd := range offer.PriceDimensions {
				if v := pd.PricePerUnit["USD"]; v != "" {
					usdRaw = v
					unitRaw = strings.ToLower(pd.Unit)
					break
				}
			}
			if usdRaw != "" {
				break
			}
		}
		if usdRaw == "" || !strings.Contains(unitRaw, "1k token") {
			continue
		}
		amt1M, ok := multiplyPer1KTo1M(usdRaw)
		if !ok {
			continue
		}
		if amt1M == "0" && dim == "cache_write" {
			// Skip zero cache-write fees unless explicitly distinct
			continue
		}

		b := byModel[officialID]
		if b == nil {
			b = &buckets{
				display: strings.TrimSpace(modelLabel),
				comps:   map[string]string{},
				isGlob:  map[string]bool{},
			}
			byModel[officialID] = b
		}
		isGlobal := strings.Contains(ut, "cross-region-global")
		// Prefer non-global regional standard SKU if present, otherwise take global SKU
		if _, exists := b.comps[dim]; !exists || (b.isGlob[dim] && !isGlobal) {
			b.comps[dim] = amt1M
			b.isGlob[dim] = isGlobal
		}
	}

	keys := make([]string, 0, len(byModel))
	for k := range byModel {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var models []collectors.ExtractedModel
	for _, id := range keys {
		b := byModel[id]
		var comps []collectors.ExtractedComponent
		for _, dim := range []string{"input", "output", "cache_read", "cache_write"} {
			if amt, ok := b.comps[dim]; ok && amt != "" {
				comps = append(comps, collectors.ExtractedComponent{
					Dimension: dim,
					Amount:    amt,
					UnitSize:  "1000000",
					Unit:      "token",
				})
			}
		}
		if len(comps) > 0 {
			models = append(models, collectors.ExtractedModel{
				OfficialID:  id,
				DisplayName: b.display,
				Currency:    "USD",
				Components:  comps,
			})
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Amazon Nova token models extracted")
	}
	return models, nil
}

var (
	reNovaDocDate  = regexp.MustCompile(`(?i)\b(January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{1,2},\s+202\d\b`)
	reNovaModelRef = regexp.MustCompile(`(?i)\bAmazon\s+(Nova\s+(?:2\.5\s+Sonic|2\.0\s+(?:Lite|Pro|Omni)|Sonic\s+2\.0|Micro|Lite|Pro|Premier|Sonic)|Nova\s+Multimodal\s+Embeddings)\b`)
)

func (p *AmazonNovaProvider) DefaultReleaseURLs() []string {
	return []string{"https://docs.aws.amazon.com/nova/latest/userguide/doc-history.html"}
}

func (p *AmazonNovaProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}
	text := kit.ReadableText(body)
	for _, line := range strings.Split(text, "\n") {
		dm := reNovaDocDate.FindString(line)
		if dm == "" {
			continue
		}
		dt := kit.NormalizeReleaseDate(dm)
		if dt == "" {
			continue
		}
		for _, mm := range reNovaModelRef.FindAllStringSubmatch(line, -1) {
			label := strings.TrimSpace(mm[1])
			if strings.EqualFold(label, "Nova Multimodal Embeddings") {
				label = "Nova MME"
			}
			if id := novaCanonicalModelID(label); id != "" {
				out[id] = kit.MergeReleaseDate(out[id], dt)
			}
		}
	}
	return out, nil
}
