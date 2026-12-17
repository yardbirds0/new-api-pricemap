package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"new-api-pricemap/internal/collectors/kit"
)

type historicalPriceBundle struct {
	SchemaVersion string                 `json:"schema_version"`
	UpdatedAt     string                 `json:"updated_at"`
	Models        []historicalPriceEntry `json:"models"`
}

type historicalPriceEntry struct {
	SourceID    string   `json:"source_id"`
	OfficialID  string   `json:"official_id"`
	DisplayName string   `json:"display_name,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	PublisherID string   `json:"publisher_id,omitempty"`
	Currency    string   `json:"currency"`
	Basis       string   `json:"basis,omitempty"`
	Input       string   `json:"input,omitempty"`
	Output      string   `json:"output,omitempty"`
	CacheRead   string   `json:"cache_read,omitempty"`
	CacheWrite  string   `json:"cache_write,omitempty"`
	LegacyNote  string   `json:"legacy_note,omitempty"`
	ReleasedAt  string   `json:"released_at,omitempty"`
}

func (a *App) seedHistoricalPrices(sources []Object) ([]Resource, string, map[string]int, error) {
	if a.cfg.Sources == "" {
		return nil, "", nil, nil
	}
	histPath := filepath.Join(filepath.Dir(a.cfg.Sources), "historical-prices.json")
	b, err := os.ReadFile(histPath)
	if os.IsNotExist(err) {
		return nil, "", nil, nil
	}
	if err != nil {
		return nil, "", nil, err
	}

	var bundle historicalPriceBundle
	if err := json.Unmarshal(b, &bundle); err != nil {
		return nil, "", nil, fmt.Errorf("historical-prices.json decode: %w", err)
	}

	sourcesByID := make(map[string]Object, len(sources))
	for _, s := range sources {
		if id := str(s, "id"); id != "" {
			sourcesByID[id] = s
		}
	}

	baselineRows := make([]Resource, 0, len(bundle.Models)*2)
	countsBySource := make(map[string]int, len(sources))
	for idx, entry := range bundle.Models {
		sourceID := strings.TrimSpace(entry.SourceID)
		officialID := strings.TrimSpace(entry.OfficialID)
		currency := strings.ToUpper(strings.TrimSpace(entry.Currency))
		if sourceID == "" || officialID == "" || currency == "" {
			return nil, "", nil, fmt.Errorf("historical-prices.json[%d]: source_id, official_id and currency required", idx)
		}

		srcData, ok := sourcesByID[sourceID]
		if !ok {
			if srcRes, e := a.store.Get("sources", sourceID); e == nil {
				srcData = srcRes.Data
			}
		}
		sourcePub := str(srcData, "publisher_id")
		if sourcePub == "" {
			sourcePub = sourceID
		}

		displayName := strings.TrimSpace(entry.DisplayName)
		authorPub := strings.TrimSpace(entry.PublisherID)
		if authorPub == "" {
			authorPub = inferModelPublisher(sourceID, sourcePub, officialID, displayName)
		}
		basis := strings.TrimSpace(entry.Basis)
		if basis == "" {
			basis = inferPriceBasis(sourceID, sourcePub, authorPub)
		}

		components := make([]Object, 0, 4)
		for _, slot := range []struct {
			dim string
			raw string
		}{
			{"input", entry.Input},
			{"output", entry.Output},
			{"cache_read", entry.CacheRead},
			{"cache_write", entry.CacheWrite},
		} {
			val := strings.TrimSpace(slot.raw)
			if val == "" {
				continue
			}
			n, e := decimal(val)
			if e != nil || n.Sign() < 0 {
				return nil, "", nil, fmt.Errorf("historical-prices.json[%d] (%s/%s) invalid %s=%q", idx, sourceID, officialID, slot.dim, val)
			}
			components = append(components, Object{
				"dimension": slot.dim,
				"amount":    amount(n),
				"unit_size": "1000000",
				"unit":      "token",
			})
		}
		if len(components) == 0 {
			return nil, "", nil, fmt.Errorf("historical-prices.json[%d] (%s/%s): at least one price component required", idx, sourceID, officialID)
		}

		mid := hash(Object{"publisher": sourcePub, "official_id": officialID})
		modelObj := Object{
			"official_id":     officialID,
			"publisher_id":    authorPub,
			"source_id":       sourceID,
			"basis":           basis,
			"identity_status": "verified",
			"origin":          "bundled_baseline",
			"status":          "legacy",
			"legacy":          true,
		}
		if displayName != "" && displayName != officialID {
			modelObj["display_name"] = displayName
		}
		var cleanAliases []string
		if len(entry.Aliases) > 0 {
			seenAlias := map[string]bool{}
			for _, rawAlias := range entry.Aliases {
				al := strings.TrimSpace(rawAlias)
				low := strings.ToLower(al)
				if al == "" || seenAlias[low] || strings.EqualFold(al, officialID) {
					continue
				}
				seenAlias[low] = true
				cleanAliases = append(cleanAliases, al)
			}
			if len(cleanAliases) > 0 {
				modelObj["aliases"] = cleanAliases
			}
		}
		releasedAt := kit.NormalizeReleaseDate(entry.ReleasedAt)
		if releasedAt == "" {
			releasedAt = kit.ExtractDateFromModelID(officialID)
		}
		if releasedAt == "" {
			releasedAt = kit.LookupKnownReleaseDate(sourceID, officialID)
		}
		if releasedAt != "" {
			modelObj["released_at"] = releasedAt
		}
		if note := strings.TrimSpace(entry.LegacyNote); note != "" {
			modelObj["legacy_note"] = note
		}
		if err := a.validate("models", mid, modelObj); err != nil {
			return nil, "", nil, fmt.Errorf("historical-prices.json[%d] model validate (%s/%s): %w", idx, sourceID, officialID, err)
		}
		if err := a.seedBundledResource("models", mid, modelObj); err != nil {
			return nil, "", nil, err
		}
		if releasedAt != "" || len(cleanAliases) > 0 {
			if existing, getErr := a.store.Get("models", mid); getErr == nil &&
				!boolean(existing.Data, "locked") &&
				str(existing.Data, "origin") != "local" {
				nextModel := clone(existing.Data)
				changed := false
				if releasedAt != "" {
					curDate := kit.NormalizeReleaseDate(str(existing.Data, "released_at"))
					merged := kit.MergeReleaseDate(curDate, releasedAt)
					if merged != "" && merged != curDate {
						nextModel["released_at"] = merged
						changed = true
					}
				}
				if len(cleanAliases) > 0 {
					mergedAliases, aliasChanged := mergeUniqueStringList(stringsFromField(existing.Data, "aliases"), cleanAliases)
					if aliasChanged {
						nextModel["aliases"] = mergedAliases
						changed = true
					}
				}
				if changed {
					if _, putErr := a.store.Put("models", mid, nextModel, existing.Version); putErr != nil && putErr != ErrConflict {
						return nil, "", nil, putErr
					}
				}
			}
		}
		baselineRows = append(baselineRows, Resource{Kind: "models", ID: mid, Data: clone(modelObj)})

		pid := hash(Object{"source": sourceID, "model": mid, "basis": basis, "currency": currency})
		priceObj := Object{
			"model_id":                   mid,
			"provider_id":                sourceID,
			"source_id":                  sourceID,
			"currency":                   currency,
			"basis":                      basis,
			"components":                 components,
			"collector_metadata_version": 1,
			"status":                     "historical_reference",
			"origin":                     "bundled_baseline",
			"legacy":                     true,
		}
		if note := strings.TrimSpace(entry.LegacyNote); note != "" {
			priceObj["legacy_note"] = note
		}
		if err := a.validate("prices", pid, priceObj); err != nil {
			return nil, "", nil, fmt.Errorf("historical-prices.json[%d] price validate (%s/%s): %w", idx, sourceID, officialID, err)
		}
		if err := a.seedBundledResource("prices", pid, priceObj); err != nil {
			return nil, "", nil, err
		}
		baselineRows = append(baselineRows, Resource{Kind: "prices", ID: pid, Data: clone(priceObj)})
		countsBySource[sourceID]++
	}

	return baselineRows, strings.TrimSpace(bundle.UpdatedAt), countsBySource, nil
}

func (a *App) ensureSeededSourceFetchHistory(sources []Object, bundledUpdatedAt string, countBySource map[string]int) error {
	baselineDate := strings.TrimSpace(bundledUpdatedAt)
	if baselineDate == "" {
		baselineDate = "2026-11-13"
	}
	for _, s := range sources {
		id := str(s, "id")
		if id == "" {
			continue
		}
		has, err := a.store.HasSourceFetchHistory(id)
		if err != nil {
			return err
		}
		if has {
			continue
		}

		// Insert the bundled price-list baseline record first (oldest seq).
		// On a fresh deployment this is the sole entry so it becomes "(最新)".
		urls := targetPricingURLs(Resource{ID: id, Data: s})
		primaryURL := ""
		if len(urls) > 0 {
			primaryURL = urls[0]
		}
		if countBySource[id] > 0 || str(s, "origin") == "bundled_baseline" {
			if _, err := a.store.AppendSourceFetchHistory(
				id,
				baselineDate,
				"bundled_baseline",
				"bundled_baseline",
				primaryURL,
				countBySource[id],
				nil,
				nil,
			); err != nil {
				return err
			}
		}

		// Backfill any prior live refresh runs already stored in resources/history before upgrade.
		histRows, err := a.store.History("sources", id)
		if err != nil {
			return err
		}
		type fetchSnap struct {
			checkedAt string
			status    string
			url       string
			models    int
			evidence  []Object
			errors    []string
		}
		snaps := []fetchSnap{}
		lastKey := ""
		// histRows is ORDER BY seq DESC; iterate backwards (oldest -> newest)
		for i := len(histRows) - 1; i >= 0; i-- {
			h := histRows[i]
			checked := str(h.Data, "last_checked_at")
			if checked == "" {
				continue
			}
			evList := []Object{}
			evKeyParts := []string{}
			for _, rawEv := range array(h.Data, "latest_evidence") {
				if em, ok := rawEv.(map[string]any); ok {
					evObj := Object(em)
					evList = append(evList, evObj)
					evKeyParts = append(evKeyParts, str(evObj, "id")+":"+str(evObj, "checked_at"))
				}
			}
			snapKey := checked + "|" + strings.Join(evKeyParts, ",")
			if snapKey == lastKey {
				continue
			}
			lastKey = snapKey
			u := primaryURL
			if len(evList) > 0 && str(evList[0], "url") != "" {
				u = str(evList[0], "url")
			} else if target := targetPricingURLs(h); len(target) > 0 {
				u = target[0]
			}
			errs := []string{}
			for _, rawErr := range array(h.Data, "last_errors") {
				if es, ok := rawErr.(string); ok && strings.TrimSpace(es) != "" {
					errs = append(errs, es)
				}
			}
			snaps = append(snaps, fetchSnap{
				checkedAt: checked,
				status:    str(h.Data, "status"),
				url:       u,
				models:    int(integer(h.Data, "normalized_models")),
				evidence:  evList,
				errors:    errs,
			})
		}
		for _, snap := range snaps {
			if _, err := a.store.AppendSourceFetchHistory(
				id,
				snap.checkedAt,
				"live_fetch",
				snap.status,
				snap.url,
				snap.models,
				snap.evidence,
				snap.errors,
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func mergeUniqueStringList(existing, additions []string) ([]string, bool) {
	seen := make(map[string]bool, len(existing)+len(additions))
	out := make([]string, 0, len(existing)+len(additions))
	for _, s := range existing {
		s = strings.TrimSpace(s)
		low := strings.ToLower(s)
		if s == "" || seen[low] {
			continue
		}
		seen[low] = true
		out = append(out, s)
	}
	changed := false
	for _, s := range additions {
		s = strings.TrimSpace(s)
		low := strings.ToLower(s)
		if s == "" || seen[low] {
			continue
		}
		seen[low] = true
		out = append(out, s)
		changed = true
	}
	return out, changed
}

func (a *App) seedBundledResource(kind, id string, next Object) error {
	normalized := clone(next)
	old, err := a.store.Get(kind, id)
	if err == ErrNotFound {
		_, err = a.store.Put(kind, id, normalized, 0)
		return err
	}
	if err != nil {
		return err
	}
	if boolean(old.Data, "locked") || str(old.Data, "origin") != "bundled_baseline" {
		return nil
	}
	if kind == "models" && old.Data["capability_profiles"] != nil {
		normalized["capability_profiles"] = old.Data["capability_profiles"]
	}
	if encoded(old.Data) == encoded(normalized) {
		return nil
	}
	_, err = a.store.Put(kind, id, normalized, old.Version)
	return err
}

func (a *App) backfillFromCatalogSnapshot() error {
	if a.cfg.Sources == "" {
		return nil
	}
	catPath := filepath.Join(filepath.Dir(a.cfg.Sources), "catalog", "catalog.json")
	b, err := os.ReadFile(catPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var snap struct {
		Resources []Resource `json:"resources"`
	}
	if err := json.Unmarshal(b, &snap); err != nil {
		return nil // Do not break startup on malformed optional snapshot
	}

	catalogDates := make(map[string]string, len(snap.Resources))
	catalogSources := make(map[string]Object)
	catalogBySource := make(map[string][]Resource)
	for _, r := range snap.Resources {
		switch r.Kind {
		case "sources":
			if r.ID != "" && r.Data != nil {
				catalogSources[r.ID] = r.Data
			}
		case "models":
			if dt := kit.NormalizeReleaseDate(str(r.Data, "released_at")); dt != "" {
				if r.ID != "" {
					catalogDates[r.ID] = kit.MergeReleaseDate(catalogDates[r.ID], dt)
				}
				if sid, oid := str(r.Data, "source_id"), str(r.Data, "official_id"); sid != "" && oid != "" {
					key := sid + "\x00" + strings.ToLower(oid)
					catalogDates[key] = kit.MergeReleaseDate(catalogDates[key], dt)
				}
			}
			if sid := str(r.Data, "source_id"); sid != "" {
				catalogBySource[sid] = append(catalogBySource[sid], r)
			}
		case "prices":
			if sid := str(r.Data, "source_id"); sid != "" {
				catalogBySource[sid] = append(catalogBySource[sid], r)
			}
		}
	}

	// 1. Backfill missing release dates on existing non-locked, non-local models
	if existingModels, err := a.store.List("models"); err == nil {
		for _, m := range existingModels {
			if boolean(m.Data, "locked") || str(m.Data, "origin") == "local" {
				continue
			}
			sid := str(m.Data, "source_id")
			oid := str(m.Data, "official_id")
			cand := catalogDates[m.ID]
			if cand == "" && sid != "" && oid != "" {
				cand = catalogDates[sid+"\x00"+strings.ToLower(oid)]
			}
			if cand == "" && oid != "" {
				cand = kit.ExtractDateFromModelID(oid)
			}
			if cand == "" && oid != "" {
				cand = kit.LookupKnownReleaseDate(sid, oid)
			}
			if cand == "" {
				continue
			}
			existing := kit.NormalizeReleaseDate(str(m.Data, "released_at"))
			merged := kit.MergeReleaseDate(existing, cand)
			if merged == "" || merged == existing {
				continue
			}
			next := clone(m.Data)
			next["released_at"] = merged
			_, _ = a.store.Put("models", m.ID, next, m.Version)
		}
	}

	// 2. Seed any missing models and prices from catalog.json (new vendors and newly released models
	// such as Gemini 4 Hydrogen) without overwriting existing records or altering live-fetch history.
	for sid, srcSnap := range catalogSources {
		snapStatus := str(srcSnap, "status")
		if snapStatus != "fetched" && snapStatus != "normalized" {
			continue
		}
		cur, err := a.store.Get("sources", sid)
		if err != nil || boolean(cur.Data, "locked") || str(cur.Data, "origin") == "local" {
			continue
		}
		addedModels := 0
		for _, r := range catalogBySource[sid] {
			if _, gErr := a.store.Get(r.Kind, r.ID); gErr == ErrNotFound {
				data := clone(r.Data)
				if r.Kind == "models" && str(data, "released_at") == "" {
					oid := str(data, "official_id")
					dt := kit.ExtractDateFromModelID(oid)
					if dt == "" {
						dt = kit.LookupKnownReleaseDate(sid, oid)
					}
					if dt != "" {
						data["released_at"] = dt
					}
				}
				if _, pErr := a.store.Put(r.Kind, r.ID, data, 0); pErr == nil && r.Kind == "models" {
					addedModels++
				}
			}
		}
		curStatus := str(cur.Data, "status")
		snapCount := integer(srcSnap, "normalized_models")
		curCount := integer(cur.Data, "normalized_models")
		if curStatus == "not_refreshed" || curStatus == "" {
			nextSrc := clone(cur.Data)
			nextSrc["status"] = snapStatus
			if snapCount > curCount {
				nextSrc["normalized_models"] = snapCount
			}
			_, _ = a.store.Put("sources", sid, nextSrc, cur.Version)
		} else if addedModels > 0 && snapCount > curCount {
			nextSrc := clone(cur.Data)
			nextSrc["normalized_models"] = snapCount
			_, _ = a.store.Put("sources", sid, nextSrc, cur.Version)
		}
	}
	return nil
}
