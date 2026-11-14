package providers

import (
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors"
	"new-api-pricemap/internal/collectors/kit"
)

// WriterProvider parses official Palmyra token pricing and changelog dates from Writer docs.
type WriterProvider struct{}

func init() {
	collectors.Register(&WriterProvider{})
}

func (p *WriterProvider) ID() string   { return "writer" }
func (p *WriterProvider) Name() string { return "Writer / Palmyra" }

func (p *WriterProvider) DefaultURLs() []string {
	return []string{"https://dev.writer.com/home/pricing.md"}
}

func (p *WriterProvider) AllowedHosts() []string {
	return []string{"dev.writer.com"}
}

var (
	reWriterPalmyraID    = regexp.MustCompile("(?i)`?(palmyra-[a-z0-9._-]+)`?")
	reWriterBoldISODate  = regexp.MustCompile(`^\*\*(202\d-\d{2}-\d{2})\*\*$`)
	reWriterPalmyraTitle = regexp.MustCompile(`(?i)\bPalmyra\s+(X[456]|Vision|Fin|Med|Creative)\b`)
)

func (p *WriterProvider) Parse(body, url string) ([]collectors.ExtractedModel, error) {
	tables := kit.ExtractMarkdownTables(body)
	if len(tables) == 0 {
		return nil, collectors.FormatError(p.ID(), "no markdown tables found in Writer pricing page")
	}

	seen := map[string]bool{}
	var models []collectors.ExtractedModel

	for _, table := range tables {
		if len(table) < 2 {
			continue
		}
		header := table[0]
		idCol, nameCol, inCol, outCol := -1, -1, -1, -1
		for idx, h := range header {
			hl := strings.ToLower(kit.CleanTableCell(h))
			switch {
			case idCol == -1 && strings.Contains(hl, "model id"):
				idCol = idx
			case nameCol == -1 && strings.Contains(hl, "model name"):
				nameCol = idx
			case inCol == -1 && strings.Contains(hl, "input"):
				inCol = idx
			case outCol == -1 && strings.Contains(hl, "output"):
				outCol = idx
			}
		}
		if idCol == -1 || (inCol == -1 && outCol == -1) {
			continue
		}

		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || len(row) <= idCol {
				continue
			}
			id := strings.ToLower(strings.TrimSpace(kit.CleanTableCell(row[idCol])))
			if !strings.HasPrefix(id, "palmyra-") || !kit.IsValidModelID(id) || seen[id] {
				continue
			}
			disp := id
			if nameCol >= 0 && nameCol < len(row) {
				if dn := strings.TrimSpace(kit.CleanTableCell(row[nameCol])); dn != "" {
					disp = dn
				}
			}
			var comps []collectors.ExtractedComponent
			if inCol >= 0 && inCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[inCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "input",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if outCol >= 0 && outCol < len(row) {
				if amt, ok := kit.ExtractPriceAmount(row[outCol]); ok {
					comps = append(comps, collectors.ExtractedComponent{
						Dimension: "output",
						Amount:    amt,
						UnitSize:  "1000000",
						Unit:      "token",
					})
				}
			}
			if len(comps) > 0 {
				seen[id] = true
				models = append(models, collectors.ExtractedModel{
					OfficialID:  id,
					DisplayName: disp,
					Currency:    "USD",
					Components:  comps,
				})
			}
		}
	}

	if len(models) == 0 {
		return nil, collectors.FormatError(p.ID(), "no Writer Palmyra models extracted")
	}
	return models, nil
}

func (p *WriterProvider) DefaultReleaseURLs() []string {
	return []string{"https://dev.writer.com/home/changelog.md"}
}

func (p *WriterProvider) ParseReleaseDates(body, url string) (map[string]string, error) {
	out := map[string]string{}
	activeDate := ""
	var block []string

	flush := func() {
		if activeDate == "" || len(block) == 0 {
			block = nil
			return
		}
		text := strings.Join(block, " ")
		lower := strings.ToLower(text)
		isRelease := strings.Contains(lower, "now available") || strings.Contains(lower, "is here") || strings.Contains(lower, "released")
		isDep := strings.Contains(lower, "deprecat") || strings.Contains(lower, "removed")
		if isRelease && !isDep {
			for _, m := range reWriterPalmyraID.FindAllStringSubmatch(text, -1) {
				id := strings.ToLower(strings.TrimSpace(m[1]))
				if kit.IsValidModelID(id) {
					out[id] = kit.MergeReleaseDate(out[id], activeDate)
				}
			}
			for _, m := range reWriterPalmyraTitle.FindAllStringSubmatch(text, -1) {
				id := "palmyra-" + strings.ToLower(strings.TrimSpace(m[1]))
				if kit.IsValidModelID(id) {
					out[id] = kit.MergeReleaseDate(out[id], activeDate)
				}
			}
		}
		block = nil
	}

	for _, rawLine := range strings.Split(body, "\n") {
		line := strings.TrimSpace(rawLine)
		if m := reWriterBoldISODate.FindStringSubmatch(line); m != nil {
			flush()
			activeDate = kit.NormalizeReleaseDate(m[1])
			continue
		}
		if line == "" {
			continue
		}
		block = append(block, line)
	}
	flush()
	return out, nil
}
