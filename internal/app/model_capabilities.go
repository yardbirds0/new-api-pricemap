package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"new-api-pricemap/internal/collectors/kit"
)

var reDigitHyphenDigit = regexp.MustCompile(`(\d)-(\d)`)

type capabilitySeed struct {
	SourceID   string `json:"source_id"`
	OfficialID string `json:"official_id"`
	ReleasedAt string `json:"released_at,omitempty"`
	Profiles   Object `json:"profiles"`
}

func capabilityModel(source Resource, id string) (string, Object) {
	publisher := str(source.Data, "publisher_id")
	if publisher == "" {
		publisher = source.ID
	}
	data := Object{"official_id": id, "publisher_id": publisher, "source_id": source.ID, "basis": "official", "identity_status": "verified", "origin": "collector"}
	return hash(Object{"publisher": publisher, "official_id": id}), data
}

func (a *App) modelHasOfficialPrice(modelID string) bool {
	if modelID == "" {
		return false
	}
	var one int
	err := a.store.db.QueryRow(
		`SELECT 1 FROM resources WHERE kind = 'prices' AND json_extract(data, '$.model_id') = ? LIMIT 1`,
		modelID,
	).Scan(&one)
	return err == nil
}

func (a *App) applyTargetCapabilities(source Resource, target Object, row capabilityRow, evidence Object) (string, bool, error) {
	modelID, identity := capabilityModel(source, row.ID)
	// When a vendor spec page uses hyphenated versions (e.g. doubao-seed-2-1-lite) while the
	// pricing catalog already tracks dot-versioned official IDs (doubao-seed-2.1-lite), match the
	// existing priced official model rather than writing specs onto an unpriced duplicate stub.
	if !boolean(target, "match_only") && str(target, "role") != "performance" {
		_, directErr := a.store.Get("models", modelID)
		directPriced := directErr == nil && a.modelHasOfficialPrice(modelID)
		if !directPriced {
			dotID := row.ID
			for {
				next := reDigitHyphenDigit.ReplaceAllString(dotID, "$1.$2")
				if next == dotID {
					break
				}
				dotID = next
			}
			for _, candOID := range []string{dotID, strings.ToLower(dotID), strings.ToLower(row.ID)} {
				if candOID == "" || candOID == row.ID {
					continue
				}
				altID, altIdentity := capabilityModel(source, candOID)
				if existing, gErr := a.store.Get("models", altID); gErr == nil &&
					str(existing.Data, "publisher_id") == str(altIdentity, "publisher_id") &&
					(directErr == ErrNotFound || a.modelHasOfficialPrice(altID)) {
					modelID, identity = altID, altIdentity
					break
				}
			}
		}
	}
	if boolean(target, "match_only") || str(target, "role") == "performance" {
		rows, err := a.store.List("models")
		if err != nil {
			return "", false, err
		}
		var matches []Resource
		for _, model := range rows {
			if str(model.Data, "publisher_id") == str(identity, "publisher_id") && str(model.Data, "identity_status") != "provider_id_only" && !isPureAggregatorSource(str(model.Data, "source_id")) && exactModelName(model, row.ID) {
				matches = append(matches, model)
			}
		}
		canonical, _ := canonicalModels(matches)
		if len(canonical) != 1 {
			return "", false, nil
		}
		modelID = canonical[0].ID
	}
	scope := str(target, "profile")
	if scope == "" {
		scope = "official"
	}
	if str(target, "role") == "performance" {
		scope = "performance:" + str(target, "id")
	}
	provider := str(target, "provider_id")
	if provider == "" {
		provider = source.ID
	}
	origin := str(target, "origin")
	if origin == "" {
		origin = "official"
	}
	fields := Object{}
	for name, value := range row.Fields {
		fields[name] = Object{"value": value, "origin": origin, "url": str(evidence, "url"), "evidence_id": str(evidence, "id"), "checked_at": str(evidence, "checked_at")}
	}
	profiles := Object{scope: Object{"provider_id": provider, "scope": scope, "conditions": object(target, "conditions"), "fields": fields}}
	return a.mergeModelCapabilities(modelID, identity, profiles, false)
}

func mergeProfiles(next, incoming Object, fillOnly bool) {
	profiles := object(next, "capability_profiles")
	for key, raw := range incoming {
		update := asCapabilityObject(raw)
		profile := object(profiles, key)
		if len(profile) == 0 {
			profile = Object{"scope": key, "provider_id": str(update, "provider_id"), "conditions": object(update, "conditions")}
		} else if str(profile, "provider_id") != str(update, "provider_id") || encoded(object(profile, "conditions")) != encoded(object(update, "conditions")) {
			continue
		}
		fields := object(profile, "fields")
		for name, fact := range object(update, "fields") {
			previous := object(fields, name)
			if previous["value"] != nil && (fillOnly || str(previous, "origin") == "local" ||
				(str(previous, "origin") == "official" && str(asCapabilityObject(fact), "origin") == "reference")) {
				continue
			}
			fields[name] = fact
		}
		profile["fields"] = fields
		profiles[key] = profile
	}
	next["capability_profiles"] = profiles
}

func (a *App) mergeModelCapabilities(id string, identity, profiles Object, fillOnly bool) (string, bool, error) {
	for attempt := 0; attempt < 8; attempt++ {
		old, err := a.store.Get("models", id)
		next := clone(identity)
		version := int64(0)
		if err == nil {
			if boolean(old.Data, "locked") || str(old.Data, "origin") == "local" {
				return id, false, nil
			}
			if str(old.Data, "publisher_id") != str(identity, "publisher_id") || str(old.Data, "identity_status") == "provider_id_only" {
				return "", false, nil
			}
			version = old.Version
			next = clone(old.Data)
			if fillOnly && str(next, "released_at") == "" && str(identity, "released_at") != "" {
				next["released_at"] = identity["released_at"]
			}
		} else if err != ErrNotFound {
			return "", false, err
		}
		mergeProfiles(next, profiles, fillOnly)
		if version > 0 && encoded(old.Data) == encoded(next) {
			return id, false, nil
		}
		if _, err = a.store.Put("models", id, next, version); err == ErrConflict {
			continue
		} else {
			return id, err == nil, err
		}
	}
	return id, false, ErrConflict
}

func (a *App) seedModelCapabilities() ([]Resource, error) {
	path := filepath.Join(filepath.Dir(a.cfg.Sources), "model-capabilities.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var seeds []capabilitySeed
	if err := json.Unmarshal(data, &seeds); err != nil {
		return nil, fmt.Errorf("invalid bundled model capabilities: %w", err)
	}
	baseline := []Resource{}
	for _, seed := range seeds {
		if !capabilityModelID.MatchString(seed.OfficialID) || len(seed.Profiles) == 0 {
			return nil, fmt.Errorf("invalid bundled model capability %q", seed.OfficialID)
		}
		source, err := a.store.Get("sources", seed.SourceID)
		if err == ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		id, identity := capabilityModel(source, seed.OfficialID)
		identity["origin"] = "bundled_baseline"
		if dt := kit.NormalizeReleaseDate(seed.ReleasedAt); dt != "" {
			identity["released_at"] = dt
		}
		identity["display_name"] = strings.TrimSpace(seed.OfficialID)
		if _, _, err = a.mergeModelCapabilities(id, identity, seed.Profiles, true); err != nil {
			return nil, err
		}
		mergeProfiles(identity, seed.Profiles, true)
		baseline = append(baseline, Resource{Kind: "models", ID: id, Data: identity})
	}
	return baseline, nil
}

func mergeCapabilityBaseline(historical, capabilities []Resource) []Resource {
	index := map[string]int{}
	for i, row := range historical {
		if row.Kind == "models" {
			index[row.ID] = i
		}
	}
	for _, row := range capabilities {
		if i, ok := index[row.ID]; ok {
			mergeProfiles(historical[i].Data, object(row.Data, "capability_profiles"), true)
		} else {
			historical = append(historical, row)
		}
	}
	return historical
}
