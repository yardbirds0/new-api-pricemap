package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"new-api-pricemap/internal/collectors/kit"
)

type capabilityRow struct {
	ID     string
	Fields Object
}

func asCapabilityObject(v any) Object {
	return object(Object{"value": v}, "value")
}

var capabilityModelID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{1,150}$`)
var tokenLimitPattern = regexp.MustCompile(`(?i)^(?:最大\s*|up to\s*)?([\d,.]+)\s*([km亿万]?)\s*(?:tokens?)?$`)

func capabilityTokenLimit(raw string) any {
	match := tokenLimitPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return nil
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", ""), 64)
	if err != nil {
		return nil
	}
	switch strings.ToLower(match[2]) {
	case "k":
		n *= 1000
	case "m":
		n *= 1000000
	case "万":
		n *= 10000
	case "亿":
		n *= 100000000
	}
	if n <= 0 || n > 1e12 || n != float64(int64(n)) {
		return nil
	}
	return int64(n)
}

func capabilityValue(key string, value any) any {
	if value == nil {
		return nil
	}
	if slices.Contains([]string{"context_window", "max_input_tokens", "max_output_tokens", "max_reasoning_tokens", "max_batch_output_tokens", "max_combined_output_tokens", "default_output_tokens"}, key) {
		return capabilityTokenLimit(fmt.Sprint(value))
	}
	if s, ok := value.(string); ok {
		s = strings.TrimSpace(s)
		if s == "" || s == "-" || s == "—" || s == "未知" || strings.EqualFold(s, "n/a") {
			return nil
		}
		return s
	}
	return value
}

func parseCapabilityJSON(body string, parser Object) ([]capabilityRow, any, error) {
	var root any
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return nil, nil, bad("采集入口没有返回有效 JSON")
	}
	data := lookup(root, str(parser, "items_path"))
	var items []any
	switch value := data.(type) {
	case []any:
		items = value
	case map[string]any:
		if boolean(parser, "single") {
			items = []any{value}
		} else {
			keys := make([]string, 0, len(value))
			for key := range value {
				keys = append(keys, key)
			}
			slices.Sort(keys)
			for _, key := range keys {
				items = append(items, value[key])
			}
		}
	default:
		return nil, root, bad("采集规则指定的 JSON 列表不存在")
	}
	out := []capabilityRow{}
	for _, item := range items {
		if field := str(parser, "filter_field"); field != "" && fmt.Sprint(lookup(item, field)) != str(parser, "filter_value") {
			continue
		}
		id, _ := lookup(item, str(parser, "id_field")).(string)
		if alias := str(object(parser, "id_map"), id); alias != "" {
			id = alias
		} else if boolean(parser, "require_id_map") {
			continue
		}
		if prefix := str(parser, "id_prefix"); prefix != "" {
			if !strings.HasPrefix(id, prefix) {
				continue
			}
			id = strings.TrimPrefix(id, prefix)
		}
		fields := Object{}
		for key, path := range object(parser, "fields") {
			if p, ok := path.(string); ok && p != "" {
				if value := capabilityValue(key, lookup(item, p)); value != nil {
					fields[key] = value
				}
			}
		}
		if capabilityModelID.MatchString(id) && len(fields) > 0 {
			out = append(out, capabilityRow{id, fields})
		}
	}
	return out, root, nil
}

func capabilityTables(body string) [][][]string {
	return append(kit.ExtractMarkdownTables(body), kit.ExtractHTMLTables(body)...)
}

func capabilityTableValue(parser Object, key, cell string) any {
	if value := object(object(parser, "value_aliases"), key)[strings.TrimSpace(cell)]; value != nil {
		return capabilityValue(key, value)
	}
	if slices.Contains(stringsFromField(parser, "boolean_fields"), key) {
		switch strings.ToLower(strings.TrimSpace(cell)) {
		case "supported", "yes", "支持", "是":
			return true
		case "unsupported", "not supported", "no", "不支持", "否":
			return false
		}
	}
	return capabilityValue(key, cell)
}

func parseCapabilityTable(body string, parser Object) []capabilityRow {
	out := []capabilityRow{}
	idField := str(parser, "id_field")
	var idPattern *regexp.Regexp
	if pattern := str(parser, "id_pattern"); pattern != "" {
		idPattern, _ = regexp.Compile(pattern)
		if idPattern == nil {
			return nil
		}
	}
	extractors := map[string]*regexp.Regexp{}
	for key, pattern := range object(parser, "patterns") {
		if compiled, err := regexp.Compile(fmt.Sprint(pattern)); err == nil {
			extractors[key] = compiled
		}
	}
	for _, table := range capabilityTables(body) {
		if len(table) < 2 {
			continue
		}
		if boolean(parser, "transpose") {
			var columns [][]string
			for i := range table[0] {
				column := []string{}
				for _, row := range table {
					if !kit.IsSeparatorRow(row) && i < len(row) {
						column = append(column, row[i])
					}
				}
				columns = append(columns, column)
			}
			table = columns
		}
		headers := table[0]
		find := func(name string) int {
			for i, header := range headers {
				if strings.EqualFold(strings.TrimSpace(header), name) {
					return i
				}
			}
			return -1
		}
		idIdx := find(idField)
		if idField == "__first_column__" {
			idIdx = 0
		}
		if idIdx == -1 {
			continue
		}
		for _, row := range table[1:] {
			if kit.IsSeparatorRow(row) || idIdx >= len(row) {
				continue
			}
			id := strings.TrimSpace(row[idIdx])
			fields := Object{}
			for key, name := range object(parser, "fields") {
				i := find(fmt.Sprint(name))
				if i >= 0 && i < len(row) {
					cell := row[i]
					if re := extractors[key]; re != nil {
						m := re.FindStringSubmatch(cell)
						if len(m) < 2 {
							continue
						}
						cell = m[1]
					}
					if value := capabilityTableValue(parser, key, cell); value != nil {
						fields[key] = value
					}
				}
			}
			ids := []string{id}
			if idPattern != nil {
				ids = nil
				for _, match := range idPattern.FindAllStringSubmatch(id, -1) {
					if len(match) > 1 {
						ids = append(ids, match[1])
					}
				}
			}
			for _, id := range ids {
				id = strings.TrimSuffix(id, str(parser, "id_trim_suffix"))
				if capabilityModelID.MatchString(id) && len(fields) > 0 {
					out = append(out, capabilityRow{id, fields})
				}
			}
		}
	}
	return out
}

// A document rule reads explicit model IDs and extracts facts from that model's page.
func parseCapabilityDocument(body string, parser Object) []capabilityRow {
	raw := str(parser, "id_pattern")
	if raw == "" {
		raw = "(?mi)^(?:[-*] *)?(?:Model ID|模型 ID|模型标识)\\s*[:：]\\s*`([A-Za-z0-9._:/-]+)`"
	}
	idRE, err := regexp.Compile(raw)
	if err != nil {
		return nil
	}
	found := idRE.FindAllStringSubmatch(body, -1)
	ids := map[string]bool{}
	for _, match := range found {
		if len(match) > 1 && capabilityModelID.MatchString(match[1]) {
			ids[match[1]] = true
		}
	}
	if len(ids) != 1 {
		return nil
	}
	fields := Object{}
	for key, pattern := range object(parser, "fields") {
		re, err := regexp.Compile(fmt.Sprint(pattern))
		if err != nil {
			continue
		}
		match := re.FindStringSubmatch(body)
		if len(match) > 1 {
			if value := capabilityValue(key, match[1]); value != nil {
				fields[key] = value
			}
		}
	}
	for key, rule := range object(parser, "lists") {
		re, err := regexp.Compile(fmt.Sprint(rule))
		if err != nil {
			continue
		}
		match := re.FindStringSubmatch(body)
		if len(match) > 1 {
			parts := strings.FieldsFunc(strings.ToLower(match[1]), func(r rune) bool {
				return r == ',' || r == ' ' || r == '、'
			})
			values := []string{}
			for _, part := range parts {
				if part != "and" && !slices.Contains(values, part) {
					values = append(values, part)
				}
			}
			if len(values) > 0 {
				fields[key] = values
			}
		}
	}
	for key, rule := range object(parser, "support") {
		re, err := regexp.Compile(fmt.Sprint(rule))
		if err != nil {
			continue
		}
		if match := re.FindStringSubmatch(body); len(match) > 1 {
			fields[key] = strings.EqualFold(match[1], "supported") || strings.EqualFold(match[1], "true")
		}
	}
	if sections := object(parser, "feature_sections"); len(sections) > 0 {
		var heading string
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") {
				heading = strings.ToLower(strings.TrimSpace(strings.TrimLeft(line, "#")))
			}
			if supported, ok := sections[heading].(bool); ok && strings.HasPrefix(line, "- ") {
				field := strings.TrimSpace(strings.TrimPrefix(line, "- "))
				if targetIDPattern.MatchString(field) {
					fields[field] = supported
				}
			}
		}
	}
	for id := range ids {
		if len(fields) > 0 {
			return []capabilityRow{{id, fields}}
		}
	}
	return nil
}

func targetLinks(raw, body string, root any, parser Object) []string {
	out := []string{}
	pattern, err := regexp.Compile(str(parser, "link_pattern"))
	if err != nil {
		return out
	}
	if field := str(parser, "link_field"); field != "" {
		items, _ := lookup(root, str(parser, "items_path")).([]any)
		for _, item := range items {
			if filter := str(parser, "filter_field"); filter != "" && fmt.Sprint(lookup(item, filter)) != str(parser, "filter_value") {
				continue
			}
			if link, ok := lookup(item, field).(string); ok {
				out = append(out, link)
			}
		}
	} else {
		out = discoverLinks(body, raw)
	}
	base, _ := url.Parse(raw)
	links := []string{}
	for _, link := range out {
		u, err := url.Parse(link)
		if err != nil {
			continue
		}
		u = base.ResolveReference(u)
		u.Fragment = ""
		if pattern.MatchString(u.Path) {
			links = append(links, u.String())
		}
	}
	return links
}

func (a *App) collectCapabilityTarget(ctx context.Context, job string, source Resource, target Object) (Object, error) {
	start := str(target, "url")
	parser := object(target, "parser")
	base, _ := url.Parse(start)
	queue := []string{start}
	seen := map[string]bool{start: true}
	evidence, issues := []Object{}, []string{}
	updated := map[string]bool{}
	matched := 0

	enqueue := func(raw string) {
		if raw == "" {
			return
		}
		u, err := url.Parse(raw)
		if err != nil {
			return
		}
		u = base.ResolveReference(u)
		u.Fragment = ""
		address := u.String()
		if !validTargetURL(address) || !strings.EqualFold(u.Host, base.Host) || seen[address] {
			return
		}
		if len(queue) >= 500 {
			if !slices.Contains(issues, "采集入口超过 500 页上限") {
				issues = append(issues, "采集入口超过 500 页上限")
			}
			return
		}
		seen[address] = true
		queue = append(queue, address)
	}
	for i := 0; i < len(queue); i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		raw := queue[i]
		ev, err := a.fetchSourceEvidence(ctx, source, raw, target)
		if err != nil {
			issues = append(issues, err.Error())
			_, _ = a.store.Event(job, "source.fetch.failed", Object{"url": raw, "role": str(target, "role"), "target_id": str(target, "id"), "error": err.Error()})
			continue
		}
		body := str(ev, "body")
		delete(ev, "body")
		ev["role"], ev["target_id"] = target["role"], target["id"]
		evidence = append(evidence, ev)
		_, _ = a.store.Event(job, "source.fetched", ev)

		var rows []capabilityRow
		pageParser := parser
		if i > 0 && slices.Contains([]string{"index", "id_list"}, str(parser, "type")) {
			pageParser = object(parser, "detail")
		}
		switch str(pageParser, "type") {
		case "json":
			var root any
			rows, root, err = parseCapabilityJSON(body, pageParser)
			if err == nil {
				if field := str(parser, "next_path"); field != "" {
					next, _ := lookup(root, field).(string)
					enqueue(next)
				}
				if field := str(parser, "page_param"); field != "" && lookup(root, str(parser, "has_more_path")) == true {
					next := *base
					q := next.Query()
					q.Set(field, strconv.Itoa(i+2))
					next.RawQuery = q.Encode()
					enqueue(next.String())
				}
				if field := str(parser, "page_param"); field != "" && str(parser, "total_path") != "" {
					pageSize := integer(parser, "page_size")
					total, _ := strconv.ParseInt(fmt.Sprint(lookup(root, str(parser, "total_path"))), 10, 64)
					if pageSize > 0 && int64(i+1)*pageSize < total {
						next := *base
						q := next.Query()
						q.Set(field, strconv.Itoa(i+2))
						q.Set("page_size", strconv.FormatInt(pageSize, 10))
						next.RawQuery = q.Encode()
						enqueue(next.String())
					}
				}
				if field := str(parser, "cursor_param"); field != "" && (str(parser, "has_more_path") == "" || lookup(root, str(parser, "has_more_path")) == true) {
					cursor, _ := lookup(root, str(parser, "cursor_path")).(string)
					if cursor != "" {
						next := *base
						q := next.Query()
						q.Set(field, cursor)
						next.RawQuery = q.Encode()
						enqueue(next.String())
					}
				}
			}
		case "table":
			rows = parseCapabilityTable(body, pageParser)
		case "document":
			rows = parseCapabilityDocument(body, pageParser)
		case "index":
			var root any
			if str(parser, "link_field") != "" {
				err = json.Unmarshal([]byte(body), &root)
			}
			if err == nil {
				for _, link := range targetLinks(raw, body, root, parser) {
					enqueue(link)
				}
			}
		case "id_list":
			var root any
			if i > 0 {
				break
			}
			err = json.Unmarshal([]byte(body), &root)
			if err == nil {
				items, _ := lookup(root, str(parser, "items_path")).([]any)
				for _, item := range items {
					if id, ok := lookup(item, str(parser, "id_field")).(string); ok && capabilityModelID.MatchString(id) {
						template := str(parser, "detail_template")
						if strings.Count(template, "{model}") == 1 {
							enqueue(strings.Replace(template, "{model}", url.PathEscape(id), 1))
						}
					}
				}
			}
		}
		if err != nil {
			issues = append(issues, fmt.Sprintf("%s: %s", raw, err))
			continue
		}
		if len(rows) > 0 {
			current, configErr := a.refreshableTarget(source.ID, str(target, "id"))
			if configErr != nil || sourceTargetKey(source.ID, current) != sourceTargetKey(source.ID, target) {
				return nil, ErrConflict
			}
		}
		for _, row := range rows {
			if prefix := str(pageParser, "require_id_prefix"); prefix != "" && !strings.HasPrefix(row.ID, prefix) {
				continue
			}
			modelID, changed, updateErr := a.applyTargetCapabilities(source, target, row, ev)
			if updateErr != nil {
				issues = append(issues, updateErr.Error())
			} else if modelID != "" {
				matched++
				if changed {
					updated[modelID] = true
				}
			}
		}
	}
	status := fetchStatus(len(evidence), len(issues), matched)
	return Object{"source_id": source.ID, "evidence": evidence, "errors": issues, "status": status, "models_updated": len(updated), "records_matched": matched, "retained_previous_data": true}, nil
}
