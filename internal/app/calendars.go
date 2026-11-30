package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type holidayCNDay struct {
	Name     string `json:"name"`
	Date     string `json:"date"`
	IsOffDay bool   `json:"isOffDay"`
}

type holidayCNDocument struct {
	Year   int            `json:"year"`
	Papers []string       `json:"papers"`
	Days   []holidayCNDay `json:"days"`
}

func (a *App) seedCalendars() ([]Resource, error) {
	if a.cfg.Sources == "" {
		return nil, nil
	}
	calPath := filepath.Join(filepath.Dir(a.cfg.Sources), "calendars.json")
	b, err := os.ReadFile(calPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var doc struct {
		Calendars []Object `json:"calendars"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("invalid bundled calendars.json: %w", err)
	}
	baseline := make([]Resource, 0, len(doc.Calendars))
	for _, raw := range doc.Calendars {
		id := strings.TrimSpace(str(raw, "id"))
		if id == "" {
			continue
		}
		data := clone(raw)
		delete(data, "id")
		data["origin"] = "bundled_baseline"
		if err := a.validate("calendars", id, data); err != nil {
			return nil, fmt.Errorf("invalid bundled calendar %q: %w", id, err)
		}
		baseline = append(baseline, Resource{Kind: "calendars", ID: id, Data: data})
		old, err := a.store.Get("calendars", id)
		if err == ErrNotFound {
			if _, err = a.store.Put("calendars", id, data, 0); err != nil {
				return nil, err
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		if boolean(old.Data, "locked") || str(old.Data, "origin") == "local" {
			continue
		}
		// Only upgrade bundled calendar if bundled coverage extends beyond existing coverage.
		if str(data, "coverage_to") > str(old.Data, "coverage_to") {
			if _, err = a.store.Put("calendars", id, data, old.Version); err != nil && err != ErrConflict {
				return nil, err
			}
		}
	}
	return baseline, nil
}

func allowedCalendarURL(raw string, configured []string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	host := strings.ToLower(u.Host)
	switch host {
	case "raw.githubusercontent.com", "cdn.jsdelivr.net", "fastly.jsdelivr.net", "timor.tech":
		return true
	}
	for _, c := range configured {
		cu, err := url.Parse(strings.TrimSpace(c))
		if err == nil && strings.EqualFold(cu.Host, u.Host) {
			return true
		}
	}
	return false
}

func defaultCalendarRefreshURLs(cal Object) []string {
	urls := []string{}
	seen := map[string]bool{}
	add := func(u string) {
		u = strings.TrimSpace(u)
		if u != "" && !seen[u] {
			seen[u] = true
			urls = append(urls, u)
		}
	}
	for _, u := range stringsFromField(cal, "source_urls") {
		add(u)
	}
	if strings.EqualFold(str(cal, "region"), "CN") {
		yr := time.Now().UTC().Year()
		for _, y := range []int{yr, yr + 1} {
			add(fmt.Sprintf("https://raw.githubusercontent.com/NateScarlet/holiday-cn/master/%d.json", y))
		}
	}
	return urls
}

func parseHolidayCNPayload(body []byte) (year int, holidays []string, makeupWorkdays []string, papers []string, err error) {
	var doc holidayCNDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return 0, nil, nil, nil, fmt.Errorf("invalid holiday-cn JSON: %w", err)
	}
	if doc.Year < 2020 || doc.Year > 2050 || len(doc.Days) == 0 {
		return 0, nil, nil, nil, bad("节假日数据源缺少有效年份或日期列表")
	}
	for _, d := range doc.Days {
		dt := strings.TrimSpace(d.Date)
		if _, err := time.Parse("2006-01-02", dt); err != nil {
			return 0, nil, nil, nil, bad("节假日数据包含无效日期：" + dt)
		}
		if d.IsOffDay {
			holidays = append(holidays, dt)
		} else {
			makeupWorkdays = append(makeupWorkdays, dt)
		}
	}
	for _, p := range doc.Papers {
		p = strings.TrimSpace(p)
		if p != "" {
			papers = append(papers, p)
		}
	}
	return doc.Year, holidays, makeupWorkdays, papers, nil
}

func (a *App) refreshCalendar(ctx context.Context, id string) (any, error) {
	cal, err := a.store.Get("calendars", id)
	if err != nil {
		return nil, err
	}
	if boolean(cal.Data, "locked") {
		return nil, &APIError{423, "locked", "该日历已锁定，请先解锁后再刷新", nil}
	}
	configured := stringsFromField(cal.Data, "source_urls")
	urls := defaultCalendarRefreshURLs(cal.Data)
	if len(urls) == 0 {
		return nil, bad("该日历未配置可刷新的公开来源 URL")
	}

	holidaySet := map[string]bool{}
	makeupSet := map[string]bool{}
	paperSet := map[string]bool{}
	evidenceIDs := []string{}
	fetchedURLs := []string{}
	errors := []string{}
	minYear, maxYear := 0, 0

	fetchCalendarURL := func(targetURL string) ([]byte, string, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; PriceMap/1.0)")
		resp, err := a.client.Do(req)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", targetURL, err)
		}
		body, rerr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if rerr != nil {
			return nil, "", fmt.Errorf("%s: %w", targetURL, rerr)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, "", fmt.Errorf("%s: HTTP %d", targetURL, resp.StatusCode)
		}
		return body, resp.Header.Get("Content-Type"), nil
	}

	for _, rawURL := range urls {
		if !allowedCalendarURL(rawURL, configured) {
			errors = append(errors, "不允许的日历来源域名："+rawURL)
			continue
		}
		usedURL := rawURL
		body, ct, ferr := fetchCalendarURL(rawURL)
		if ferr != nil {
			// Automatic jsDelivr CDN fallback for NateScarlet/holiday-cn when raw.githubusercontent.com is unreachable.
			const ghPrefix = "https://raw.githubusercontent.com/NateScarlet/holiday-cn/master/"
			if strings.HasPrefix(rawURL, ghPrefix) {
				mirrorURL := "https://cdn.jsdelivr.net/gh/NateScarlet/holiday-cn@master/" + strings.TrimPrefix(rawURL, ghPrefix)
				if mBody, mCT, mErr := fetchCalendarURL(mirrorURL); mErr == nil {
					body, ct, usedURL, ferr = mBody, mCT, mirrorURL, nil
				} else {
					ferr = fmt.Errorf("%v (mirror failed: %v)", ferr, mErr)
				}
			}
		}
		if ferr != nil {
			errors = append(errors, ferr.Error())
			continue
		}
		yr, hols, makeups, papers, perr := parseHolidayCNPayload(body)
		if perr != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", usedURL, perr))
			continue
		}
		sha := sha256.Sum256(body)
		shaStr := hex.EncodeToString(sha[:])
		evID := hash(Object{"url": usedURL, "sha256": shaStr})
		at := now()
		_, _ = a.store.db.Exec(
			"INSERT INTO evidence(id,url,sha256,checked_at,content_type,body) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET checked_at=excluded.checked_at",
			evID, usedURL, shaStr, at, ct, body,
		)
		evidenceIDs = append(evidenceIDs, evID)
		fetchedURLs = append(fetchedURLs, usedURL)
		if minYear == 0 || yr < minYear {
			minYear = yr
		}
		if yr > maxYear {
			maxYear = yr
		}
		for _, d := range hols {
			holidaySet[d] = true
		}
		for _, d := range makeups {
			makeupSet[d] = true
		}
		for _, p := range papers {
			paperSet[p] = true
		}
	}

	if len(fetchedURLs) == 0 {
		// Retain previous calendar data on failure.
		return nil, &APIError{502, "calendar_refresh_failed", "所有节假日来源抓取失败，已保留原日历数据：" + strings.Join(errors, "；"), Object{"errors": errors}}
	}

	holidays := make([]string, 0, len(holidaySet))
	for d := range holidaySet {
		holidays = append(holidays, d)
	}
	sort.Strings(holidays)
	makeups := make([]string, 0, len(makeupSet))
	for d := range makeupSet {
		makeups = append(makeups, d)
	}
	sort.Strings(makeups)
	papers := make([]string, 0, len(paperSet))
	for p := range paperSet {
		papers = append(papers, p)
	}
	sort.Strings(papers)

	next := clone(cal.Data)
	next["coverage_from"] = fmt.Sprintf("%04d-01-01", minYear)
	next["coverage_to"] = fmt.Sprintf("%04d-12-31", maxYear)
	next["holidays"] = holidays
	next["makeup_workdays"] = makeups
	if len(papers) > 0 {
		next["papers"] = papers
	}
	next["source_urls"] = fetchedURLs
	next["evidence_ids"] = evidenceIDs
	next["checked_at"] = now()
	next["origin"] = "collector"
	if len(errors) > 0 {
		next["last_errors"] = errors
	} else {
		delete(next, "last_errors")
	}

	updated, err := a.store.Put("calendars", id, next, cal.Version)
	if err != nil {
		return nil, err
	}
	return Object{
		"calendar":      updated,
		"fetched_urls":  fetchedURLs,
		"holiday_count": len(holidays),
		"makeup_count":  len(makeups),
		"errors":        errors,
		"status":        fetchStatus(len(fetchedURLs), len(errors), len(holidays)),
	}, nil
}

// compileHolidayExclusionClause builds a compact New API billing_expr exclusion clause
// for holidays within the given year that fall inside the active dayMode.
// Returns ("", false) if the calendar does not cover the target year.
func compileHolidayExclusionClause(cal Object, tz string, year int, dayMode string) (string, bool) {
	if len(cal) == 0 || year < 2020 {
		return "", false
	}
	yearStart := fmt.Sprintf("%04d-01-01", year)
	yearEnd := fmt.Sprintf("%04d-12-31", year)
	from, to := str(cal, "coverage_from"), str(cal, "coverage_to")
	if from == "" || to == "" || yearStart < from || yearEnd > to {
		return "", false
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return "", false
	}

	byMonth := map[int][]int{}
	for _, raw := range array(cal, "holidays") {
		ds := strings.TrimSpace(fmt.Sprint(raw))
		if !strings.HasPrefix(ds, fmt.Sprintf("%04d-", year)) {
			continue
		}
		dt, err := time.ParseInLocation("2006-01-02", ds, loc)
		if err != nil {
			continue
		}
		wd := dt.Weekday()
		if dayMode == "workdays" && (wd == time.Saturday || wd == time.Sunday) {
			// Weekends are already excluded by weekday >= 1 && weekday <= 5.
			continue
		}
		if dayMode == "weekends" && wd != time.Saturday && wd != time.Sunday {
			continue
		}
		byMonth[int(dt.Month())] = append(byMonth[int(dt.Month())], dt.Day())
	}
	if len(byMonth) == 0 {
		return "", true
	}

	months := make([]int, 0, len(byMonth))
	for m := range byMonth {
		months = append(months, m)
	}
	sort.Ints(months)

	monthClauses := make([]string, 0, len(months))
	for _, m := range months {
		days := byMonth[m]
		sort.Ints(days)
		// Deduplicate and coalesce consecutive days into ranges
		type dayRange struct{ start, end int }
		var ranges []dayRange
		for _, d := range days {
			if len(ranges) == 0 {
				ranges = append(ranges, dayRange{d, d})
				continue
			}
			last := &ranges[len(ranges)-1]
			if d == last.end {
				continue
			}
			if d == last.end+1 {
				last.end = d
			} else {
				ranges = append(ranges, dayRange{d, d})
			}
		}
		dayParts := make([]string, 0, len(ranges))
		for _, r := range ranges {
			if r.start == r.end {
				dayParts = append(dayParts, fmt.Sprintf(`day(%q) == %d`, tz, r.start))
			} else if r.end == r.start+1 {
				dayParts = append(dayParts, fmt.Sprintf(`day(%q) == %d`, tz, r.start), fmt.Sprintf(`day(%q) == %d`, tz, r.end))
			} else {
				dayParts = append(dayParts, fmt.Sprintf(`(day(%q) >= %d && day(%q) <= %d)`, tz, r.start, tz, r.end))
			}
		}
		var dayExpr string
		if len(dayParts) == 1 {
			dayExpr = dayParts[0]
		} else {
			dayExpr = "(" + strings.Join(dayParts, " || ") + ")"
		}
		monthClauses = append(monthClauses, fmt.Sprintf(`(month(%q) == %d && %s)`, tz, m, dayExpr))
	}

	if len(monthClauses) == 1 {
		return "!" + monthClauses[0], true
	}
	return "!(" + strings.Join(monthClauses, " || ") + ")", true
}

func (a *App) ensureSourceScheduleCalendars(ctx context.Context, sourceID string, callerURLs []string) Object {
	prices, err := a.store.List("prices")
	if err != nil {
		return nil
	}
	calIDs := map[string]bool{}
	for _, p := range prices {
		if str(p.Data, "source_id") != sourceID || boolean(p.Data, "stale") {
			continue
		}
		if cid := strings.TrimSpace(str(object(p.Data, "schedule"), "calendar_id")); cid != "" {
			calIDs[cid] = true
		}
	}
	if len(calIDs) == 0 {
		return nil
	}

	today := time.Now().UTC().Format("2006-01-02")
	var firstID string
	for cid := range calIDs {
		if firstID == "" || cid < firstID {
			firstID = cid
		}
	}

	cal, err := a.store.Get("calendars", firstID)
	if err != nil {
		return Object{
			"calendar_id":   firstID,
			"covered_today": false,
			"error":         "未找到对应节假日日历资源",
		}
	}

	covered := str(cal.Data, "coverage_from") != "" &&
		str(cal.Data, "coverage_to") != "" &&
		today >= str(cal.Data, "coverage_from") &&
		today <= str(cal.Data, "coverage_to")

	autoRefreshed := false
	refreshErrStr := ""
	if !covered {
		calURLs := defaultCalendarRefreshURLs(cal.Data)
		if !(isLoopbackURLList(callerURLs) && !isLoopbackURLList(calURLs)) {
			calCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			_, rErr := a.refreshCalendar(calCtx, firstID)
			cancel()
			if rErr != nil {
				refreshErrStr = rErr.Error()
			} else {
				autoRefreshed = true
				if updated, gErr := a.store.Get("calendars", firstID); gErr == nil {
					cal = updated
					covered = str(cal.Data, "coverage_from") != "" &&
						str(cal.Data, "coverage_to") != "" &&
						today >= str(cal.Data, "coverage_from") &&
						today <= str(cal.Data, "coverage_to")
				}
			}
		}
	}

	out := Object{
		"calendar_id":    firstID,
		"name":           str(cal.Data, "name"),
		"coverage_from":  str(cal.Data, "coverage_from"),
		"coverage_to":    str(cal.Data, "coverage_to"),
		"holiday_count":  len(stringsFromField(cal.Data, "holidays")),
		"makeup_count":   len(stringsFromField(cal.Data, "makeup_workdays")),
		"covered_today":  covered,
		"auto_refreshed": autoRefreshed,
	}
	if refreshErrStr != "" {
		out["refresh_error"] = refreshErrStr
	}
	return out
}

func (a *App) ensureAllCalendarsUpToDate(ctx context.Context) {
	cals, err := a.store.List("calendars")
	if err != nil {
		return
	}
	nowUTC := time.Now().UTC()
	needUntil := fmt.Sprintf("%d-12-31", nowUTC.Year())
	if nowUTC.Month() >= time.November {
		needUntil = fmt.Sprintf("%d-12-31", nowUTC.Year()+1)
	}
	for _, cal := range cals {
		if boolean(cal.Data, "locked") {
			continue
		}
		if len(defaultCalendarRefreshURLs(cal.Data)) == 0 {
			continue
		}
		covTo := strings.TrimSpace(str(cal.Data, "coverage_to"))
		if covTo != "" && covTo >= needUntil {
			continue
		}
		calCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		_, _ = a.refreshCalendar(calCtx, cal.ID)
		cancel()
	}
}
