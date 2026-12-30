package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

type fxProvider struct {
	Name     string
	URL      string
	Parse    func([]byte) (string, error)
	ParseAll func([]byte) (map[string]string, error)
}

func defaultFXProviders() []fxProvider {
	return []fxProvider{
		{
			Name: "open.er-api.com",
			URL:  "https://open.er-api.com/v6/latest/USD",
			Parse: func(raw []byte) (string, error) {
				var doc struct {
					Result string                 `json:"result"`
					Rates  map[string]json.Number `json:"rates"`
				}
				dec := json.NewDecoder(bytes.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&doc); err != nil {
					return "", err
				}
				if v, ok := doc.Rates["CNY"]; ok && v.String() != "" {
					return v.String(), nil
				}
				return "", fmt.Errorf("CNY rate missing")
			},
			ParseAll: func(raw []byte) (map[string]string, error) {
				var doc struct {
					Rates map[string]json.Number `json:"rates"`
				}
				dec := json.NewDecoder(bytes.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&doc); err != nil {
					return nil, err
				}
				out := map[string]string{}
				for _, code := range []string{"CNY", "EUR", "INR"} {
					if v, ok := doc.Rates[code]; ok && v.String() != "" {
						out[code] = v.String()
					}
				}
				return out, nil
			},
		},
		{
			Name: "currency-api (jsDelivr)",
			URL:  "https://cdn.jsdelivr.net/npm/@fawazahmed0/currency-api@latest/v1/currencies/usd.json",
			Parse: func(raw []byte) (string, error) {
				var doc struct {
					USD map[string]json.Number `json:"usd"`
				}
				dec := json.NewDecoder(bytes.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&doc); err != nil {
					return "", err
				}
				if v, ok := doc.USD["cny"]; ok && v.String() != "" {
					return v.String(), nil
				}
				return "", fmt.Errorf("cny rate missing")
			},
			ParseAll: func(raw []byte) (map[string]string, error) {
				var doc struct {
					USD map[string]json.Number `json:"usd"`
				}
				dec := json.NewDecoder(bytes.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&doc); err != nil {
					return nil, err
				}
				out := map[string]string{}
				for _, pair := range [][2]string{{"CNY", "cny"}, {"EUR", "eur"}, {"INR", "inr"}} {
					if v, ok := doc.USD[pair[1]]; ok && v.String() != "" {
						out[pair[0]] = v.String()
					}
				}
				return out, nil
			},
		},
		{
			Name: "frankfurter.dev (ECB)",
			URL:  "https://api.frankfurter.dev/v1/latest?base=USD&symbols=CNY,EUR,INR",
			Parse: func(raw []byte) (string, error) {
				var doc struct {
					Rates map[string]json.Number `json:"rates"`
				}
				dec := json.NewDecoder(bytes.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&doc); err != nil {
					return "", err
				}
				if v, ok := doc.Rates["CNY"]; ok && v.String() != "" {
					return v.String(), nil
				}
				return "", fmt.Errorf("CNY rate missing")
			},
			ParseAll: func(raw []byte) (map[string]string, error) {
				var doc struct {
					Rates map[string]json.Number `json:"rates"`
				}
				dec := json.NewDecoder(bytes.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&doc); err != nil {
					return nil, err
				}
				out := map[string]string{}
				for _, code := range []string{"CNY", "EUR", "INR"} {
					if v, ok := doc.Rates[code]; ok && v.String() != "" {
						out[code] = v.String()
					}
				}
				return out, nil
			},
		},
	}
}

func normalizeCurrencyRate(raw string, minVal, maxVal int64) (string, error) {
	cleaned := strings.TrimSpace(raw)
	rat, err := decimal(cleaned)
	if err != nil {
		return "", err
	}
	if rat.Cmp(big.NewRat(minVal, 1000)) <= 0 || rat.Cmp(big.NewRat(maxVal, 1)) >= 0 {
		return "", bad("货币汇率超出合理范围")
	}
	formatted := rat.FloatString(4)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")
	if !strings.Contains(formatted, ".") {
		formatted += ".00"
	} else if parts := strings.SplitN(formatted, ".", 2); len(parts[1]) == 1 {
		formatted += "0"
	}
	return formatted, nil
}

func normalizeFXRate(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	rat, err := decimal(cleaned)
	if err != nil {
		return "", err
	}
	minRate := big.NewRat(1, 1)
	maxRate := big.NewRat(50, 1)
	if rat.Cmp(minRate) <= 0 || rat.Cmp(maxRate) >= 0 {
		return "", bad("USD/CNY 汇率必须在 1 到 50 之间")
	}
	formatted := rat.FloatString(4)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")
	if !strings.Contains(formatted, ".") {
		formatted += ".00"
	} else if parts := strings.SplitN(formatted, ".", 2); len(parts[1]) == 1 {
		formatted += "0"
	}
	return formatted, nil
}

func (a *App) getExchangeRate() (Object, error) {
	res, err := a.store.Get("settings", "exchange_rate")
	if err == ErrNotFound {
		return Object{
			"base":       "USD",
			"quote":      "CNY",
			"rate":       "7.20",
			"source":     "default",
			"manual":     false,
			"is_default": true,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	out := clone(res.Data)
	if str(out, "base") == "" {
		out["base"] = "USD"
	}
	if str(out, "quote") == "" {
		out["quote"] = "CNY"
	}
	if str(out, "rate") == "" {
		out["rate"] = "7.20"
	}
	return out, nil
}

func (a *App) putExchangeRate(data Object) error {
	for attempt := 0; attempt < 4; attempt++ {
		existing, err := a.store.Get("settings", "exchange_rate")
		ver := int64(0)
		if err == nil {
			ver = existing.Version
		} else if err != ErrNotFound {
			return err
		}
		if _, err = a.store.Put("settings", "exchange_rate", clone(data), ver); err == nil {
			return nil
		} else if err != ErrConflict {
			return err
		}
	}
	return ErrConflict
}

func (a *App) saveManualExchangeRate(d Object) (Object, error) {
	rateStr, err := normalizeFXRate(str(d, "rate"))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	payload := Object{
		"base":       "USD",
		"quote":      "CNY",
		"rate":       rateStr,
		"source":     "manual",
		"manual":     true,
		"is_default": false,
		"updated_at": now,
	}
	if err := a.putExchangeRate(payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func (a *App) refreshExchangeRate(ctx context.Context) (Object, error) {
	providers := a.fxProviders
	if len(providers) == 0 {
		providers = defaultFXProviders()
	}

	var errs []string
	for _, p := range providers {
		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, p.URL, nil)
		if err != nil {
			cancel()
			errs = append(errs, p.Name+": "+err.Error())
			continue
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "new-api-pricemap/0.1")

		resp, err := a.client.Do(req)
		if err != nil {
			cancel()
			errs = append(errs, p.Name+": "+err.Error())
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		cancel()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			errs = append(errs, fmt.Sprintf("%s: HTTP %d", p.Name, resp.StatusCode))
			continue
		}
		if readErr != nil {
			errs = append(errs, p.Name+": "+readErr.Error())
			continue
		}
		rawRate, parseErr := p.Parse(body)
		if parseErr != nil {
			errs = append(errs, p.Name+": "+parseErr.Error())
			continue
		}
		rateStr, normErr := normalizeFXRate(rawRate)
		if normErr != nil {
			errs = append(errs, p.Name+": "+normErr.Error())
			continue
		}

		now := time.Now().UTC().Format(time.RFC3339)
		ratesMap := Object{"CNY": rateStr}
		if p.ParseAll != nil {
			if allRates, allErr := p.ParseAll(body); allErr == nil {
				if eurRaw := allRates["EUR"]; eurRaw != "" {
					if eurNorm, eErr := normalizeCurrencyRate(eurRaw, 200, 5); eErr == nil {
						ratesMap["EUR"] = eurNorm
					}
				}
				if inrRaw := allRates["INR"]; inrRaw != "" {
					if inrNorm, iErr := normalizeCurrencyRate(inrRaw, 10000, 500); iErr == nil {
						ratesMap["INR"] = inrNorm
					}
				}
			}
		}
		payload := Object{
			"base":       "USD",
			"quote":      "CNY",
			"rate":       rateStr,
			"rates":      ratesMap,
			"source":     p.Name,
			"source_url": p.URL,
			"manual":     false,
			"is_default": false,
			"updated_at": now,
		}
		if saveErr := a.putExchangeRate(payload); saveErr != nil {
			return nil, saveErr
		}
		return payload, nil
	}

	return nil, &APIError{
		Status:  502,
		Code:    "upstream_fx_failed",
		Message: "同步上游 USD/CNY 实时汇率失败",
		Details: errs,
	}
}
