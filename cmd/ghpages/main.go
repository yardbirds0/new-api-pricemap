package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"new-api-pricemap/internal/app"
	"os"
	"time"
)

func main() {
	var (
		catalogPath     = flag.String("catalog", "data/catalog/catalog.json", "maintainer public catalog JSON path")
		prevCatalogPath = flag.String("prev-catalog", "", "optional previous published catalog.json (e.g. from data branch) to carry forward rolling-alias archives")
		sourcesPath     = flag.String("sources", "data/source-recipes.json", "bundled source recipes JSON path")
		outDir         = flag.String("out", "gh-pages-dist", "output directory for GitHub Pages static site")
		snapshotFrom   = flag.String("snapshot-from", "", "optional local data dir (e.g. var) to export sanitized catalog.json from")
		refreshSources = flag.Bool("refresh-sources", false, "fetch latest live official prices & FX rate over HTTP before building")
		syncAA         = flag.Bool("sync-aa", true, "when ARTIFICIAL_ANALYSIS_API_KEY env var is set and -refresh-sources is enabled, sync AA v3 benchmarks")
		syncOpenRouter = flag.Bool("sync-openrouter", true, "when OPENROUTER_API_KEY env var is set and -refresh-sources is enabled, sync OpenRouter 30m latency/throughput fallback")
		writeCatalog   = flag.Bool("write-catalog", false, "write updated catalog back to -catalog after refresh")
		cnyPerUSD      = flag.String("cny-per-usd", "", "optional CNY/USD exchange rate override")
		skipSite       = flag.Bool("skip-site", false, "only export catalog without generating -out static site")
	)
	flag.Parse()

	if *snapshotFrom != "" {
		srcApp, err := app.New(app.Config{
			DataDir: *snapshotFrom,
			Sources: *sourcesPath,
		})
		if err != nil {
			fatalf("open snapshot data dir %s: %v", *snapshotFrom, err)
		}
		res, err := srcApp.ExportMaintainerCatalog(*catalogPath)
		srcApp.Close()
		if err != nil {
			fatalf("export maintainer catalog: %v", err)
		}
		printJSON("snapshot_catalog", res)
		if *skipSite {
			return
		}
	}

	tmpDir, err := os.MkdirTemp("", "pricemap-ghpages-*")
	if err != nil {
		fatalf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	builder, err := app.New(app.Config{
		DataDir: tmpDir,
		Sources: *sourcesPath,
	})
	if err != nil {
		fatalf("init builder app: %v", err)
	}
	defer builder.Close()

	if _, statErr := os.Stat(*catalogPath); statErr == nil {
		if err := builder.LoadMaintainerCatalog(*catalogPath); err != nil {
			fatalf("load maintainer catalog %s: %v", *catalogPath, err)
		}
	}
	if *prevCatalogPath != "" {
		if _, statErr := os.Stat(*prevCatalogPath); statErr == nil {
			if err := builder.LoadPreviousCatalogSnapshot(*prevCatalogPath); err != nil {
				fmt.Fprintf(os.Stderr, "warning: load previous catalog snapshot %s: %v\n", *prevCatalogPath, err)
			}
		}
	}

	syncReport := app.Object{}
	aaKey := os.Getenv("ARTIFICIAL_ANALYSIS_API_KEY")
	orKey := os.Getenv("OPENROUTER_API_KEY")

	if *refreshSources {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		refreshSummary := builder.RefreshPublicSources(ctx)
		cancel()
		printJSON("refresh_sources", refreshSummary)
		for k, v := range refreshSummary {
			syncReport[k] = v
		}

		if *syncAA && aaKey != "" {
			if err := builder.SetArtificialAnalysisAPIKeyTemp(aaKey); err != nil {
				syncReport["artificial_analysis"] = app.Object{"status": "config_error", "error": err.Error()}
			} else {
				aaCtx, aaCancel := context.WithTimeout(context.Background(), 2*time.Minute)
				aaRes, aaErr := builder.SyncArtificialAnalysisGlobal(aaCtx)
				aaCancel()
				if aaErr != nil {
					syncReport["artificial_analysis"] = app.Object{"status": "failed", "error": aaErr.Error()}
					printJSON("artificial_analysis_error", aaErr.Error())
				} else {
					aaSummary := app.Object{
						"status":                   aaRes["status"],
						"pages_fetched":            aaRes["pages_fetched"],
						"total_records":            aaRes["total_records"],
						"records_matched":          aaRes["records_matched"],
						"models_updated":           aaRes["models_updated"],
						"unmatched_tracked_count":  aaRes["unmatched_tracked_count"],
						"unmatched_tracked_sample": aaRes["unmatched_tracked_sample"],
					}
					syncReport["artificial_analysis"] = aaSummary
					printJSON("artificial_analysis", aaSummary)
				}
			}
		} else {
			syncReport["artificial_analysis"] = app.Object{"status": "skipped"}
		}

		if *syncOpenRouter && orKey != "" {
			orCtx, orCancel := context.WithTimeout(context.Background(), 2*time.Minute)
			orRes := builder.SyncOpenRouterTelemetry(orCtx, orKey)
			orCancel()
			syncReport["openrouter_telemetry"] = orRes
			printJSON("openrouter_telemetry", orRes)
		} else {
			syncReport["openrouter_telemetry"] = app.Object{"status": "skipped"}
		}
	}

	if *writeCatalog {
		if res, err := builder.ExportMaintainerCatalog(*catalogPath); err == nil {
			printJSON("updated_catalog", res)
		} else {
			fatalf("write updated catalog: %v", err)
		}
	}

	if !*skipSite {
		manifest, err := builder.BuildGitHubPagesSiteWithReport(*outDir, *cnyPerUSD, syncReport)
		if err != nil {
			fatalf("build GitHub Pages site: %v", err)
		}
		if err := app.ValidateGitHubPagesOutput(*outDir, aaKey, orKey); err != nil {
			fatalf("validate generated output: %v", err)
		}
		printJSON("gh_pages_manifest", manifest)
	}
}

func printJSON(label string, v any) {
	b, _ := json.MarshalIndent(map[string]any{label: v}, "", "  ")
	fmt.Println(string(b))
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
