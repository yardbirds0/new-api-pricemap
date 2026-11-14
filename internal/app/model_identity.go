package app

import "sort"

func modelNames(m Resource) []string {
	names := []string{str(m.Data, "official_id"), str(m.Data, "provider_model_id")}
	for _, v := range array(m.Data, "aliases") {
		if s, ok := v.(string); ok {
			names = append(names, s)
		}
	}
	return names
}

func canonicalModels(models []Resource) ([]Resource, map[string]string) {
	// Join only literal, explicitly recorded names for the same author. Do not
	// lowercase, remove namespaces, or infer equivalence from version suffixes.
	parents := make([]int, len(models))
	for i := range parents {
		parents[i] = i
	}
	var root func(int) int
	root = func(i int) int {
		if parents[i] != i {
			parents[i] = root(parents[i])
		}
		return parents[i]
	}
	seen := map[string]int{}
	for i, m := range models {
		if str(m.Data, "identity_status") == "provider_id_only" || str(m.Data, "publisher_id") == "" {
			continue
		}
		for _, name := range modelNames(m) {
			if name == "" {
				continue
			}
			key := str(m.Data, "publisher_id") + "\x00" + name
			if prior, ok := seen[key]; ok {
				parents[root(i)] = root(prior)
			} else {
				seen[key] = i
			}
		}
	}
	groups := map[int][]Resource{}
	for i, m := range models {
		key := root(i)
		groups[key] = append(groups[key], m)
	}
	canonical := []Resource{}
	ids := map[string]string{}
	for _, group := range groups {
		sort.Slice(group, func(i, j int) bool {
			a, b := group[i], group[j]
			authorA := str(a.Data, "source_id") == str(a.Data, "publisher_id")
			authorB := str(b.Data, "source_id") == str(b.Data, "publisher_id")
			if authorA != authorB {
				return authorA
			}
			return a.ID < b.ID
		})
		canonical = append(canonical, group[0])
		for _, m := range group {
			ids[m.ID] = group[0].ID
		}
	}
	sort.Slice(canonical, func(i, j int) bool { return canonical[i].ID < canonical[j].ID })
	return canonical, ids
}

func exactModelName(m Resource, name string) bool {
	for _, alias := range modelNames(m) {
		if name != "" && alias == name {
			return true
		}
	}
	return false
}
