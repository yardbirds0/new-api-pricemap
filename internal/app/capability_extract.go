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
	"new-api-pricemap/internal/collectors/providers"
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
	byID := map[string]int{}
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
		compactHeader := func(s string) string {
			return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, "\u200b", "")), ""))
		}
		find := func(name string) int {
			for i, header := range headers {
				if strings.EqualFold(strings.TrimSpace(header), name) {
					return i
				}
			}
			wantCompact := compactHeader(name)
			if wantCompact != "" {
				for i, header := range headers {
					if compactHeader(header) == wantCompact {
						return i
					}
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
					rowFields := make(Object, len(fields))
					for k, v := range fields {
						rowFields[k] = v
					}
					enrichDerivedFeatureSpecs(rowFields)
					// When the same model appears across multiple tables in one document (e.g. Alibaba
					// Bailian's primary text-generation table with 256k context followed by a narrower
					// image/video multimodal limits table with 32k context), preserve earlier primary
					// table values and let subsequent tables only fill missing fields.
					if idx, exists := byID[id]; exists {
						for k, v := range rowFields {
							if _, already := out[idx].Fields[k]; !already {
								out[idx].Fields[k] = v
							}
						}
					} else {
						byID[id] = len(out)
						out = append(out, capabilityRow{id, rowFields})
					}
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
			if len(rows) == 0 && source.ID == "mistral" {
				rows = parseMistralRSCCapabilityRows(body)
			}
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

// enrichDerivedFeatureSpecs extracts standard boolean capability flags from Chinese/English
// capability summaries (e.g. Tencent Hunyuan / iFlytek Spark "能力支持" column) without guessing false values.
func enrichDerivedFeatureSpecs(fields Object) {
	label, ok := fields["features_label"].(string)
	if !ok || strings.TrimSpace(label) == "" {
		return
	}
	low := strings.ToLower(label)
	setTrue := func(k string) {
		if _, exists := fields[k]; !exists {
			fields[k] = true
		}
	}
	if strings.Contains(label, "深度思考") || strings.Contains(label, "慢思考") || strings.Contains(low, "reasoning") {
		setTrue("reasoning")
	}
	if strings.Contains(label, "结构化输出") || strings.Contains(low, "structured output") || strings.Contains(low, "json") {
		setTrue("structured_outputs")
	}
	if strings.Contains(low, "function calling") || strings.Contains(label, "工具调用") || strings.Contains(label, "函数调用") {
		setTrue("function_calling")
	}
	if strings.Contains(low, "cache") || strings.Contains(label, "缓存") {
		setTrue("prompt_caching")
	}
	if strings.Contains(label, "图片理解") || strings.Contains(label, "图像理解") || strings.Contains(label, "视觉理解") {
		setTrue("image_input")
	}
	if strings.Contains(label, "联网搜索") || strings.Contains(low, "web search") {
		setTrue("web_search")
	}
}

func parseMistralRSCCapabilityRows(body string) []capabilityRow {
	models := providers.ParseMistralRSCModels(body)
	if len(models) == 0 {
		return nil
	}
	var out []capabilityRow
	seen := map[string]bool{}
	for _, m := range models {
		fields := Object{}
		if m.ContextWindow > 0 {
			fields["context_window"] = m.ContextWindow
		}
		if m.MaxOutputTokens > 0 {
			fields["max_output_tokens"] = m.MaxOutputTokens
		}
		if len(m.Inputs) > 0 {
			inputs := make([]string, 0, len(m.Inputs))
			for _, in := range m.Inputs {
				v := strings.ToLower(strings.TrimSpace(in))
				if v != "" && !slices.Contains(inputs, v) {
					inputs = append(inputs, v)
				}
			}
			if len(inputs) > 0 {
				fields["input_modalities"] = inputs
				if slices.Contains(inputs, "image") {
					fields["image_input"] = true
				}
				if slices.Contains(inputs, "audio") {
					fields["audio_input"] = true
				}
			}
		}
		if len(m.Outputs) > 0 {
			outputs := make([]string, 0, len(m.Outputs))
			for _, o := range m.Outputs {
				v := strings.ToLower(strings.TrimSpace(o))
				if v == "reasoning" {
					fields["reasoning"] = true
				}
				if v != "" && !slices.Contains(outputs, v) {
					outputs = append(outputs, v)
				}
			}
			if len(outputs) > 0 {
				fields["output_modalities"] = outputs
			}
		}
		for _, feat := range m.Features {
			switch strings.ToLower(strings.TrimSpace(feat)) {
			case "function-calling":
				fields["function_calling"] = true
			case "structured-outputs":
				fields["structured_outputs"] = true
			case "batching":
				fields["batch"] = true
			case "document-qna":
				fields["pdf_input"] = true
			}
		}
		if st := strings.TrimSpace(m.Status); st != "" {
			fields["lifecycle"] = st
		}
		if dep := kit.NormalizeReleaseDate(m.DeprecationDate); dep != "" {
			fields["deprecation_scheduled_at"] = dep
		}
		if ret := kit.NormalizeReleaseDate(m.RetirementDate); ret != "" {
			fields["retired_at"] = ret
		}
		if len(fields) == 0 {
			continue
		}
		for _, rawID := range m.ModelIDs {
			id := strings.TrimSpace(rawID)
			if !capabilityModelID.MatchString(id) || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, capabilityRow{ID: id, Fields: clone(fields)})
		}
	}
	return out
}
