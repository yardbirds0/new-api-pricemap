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
		catalogPath    = flag.String("catalog", "data/catalog/catalog.json", "maintainer public catalog JSON path")
		sourcesPath    = flag.String("sources", "data/source-recipes.json", "bundled source recipes JSON path")
		outDir         = flag.String("out", "gh-pages-dist", "output directory for GitHub Pages static site")
		snapshotFrom   = flag.String("snapshot-from", "", "optional local data dir (e.g. var) to export sanitized catalog.json from")
		refreshSources = flag.Bool("refresh-sources", false, "fetch latest live official prices & FX rate over HTTP before building")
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

	if *refreshSources {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		refreshSummary := builder.RefreshPublicSources(ctx)
		cancel()
		printJSON("refresh_sources", refreshSummary)
	}

	if *writeCatalog {
		if res, err := builder.ExportMaintainerCatalog(*catalogPath); err == nil {
			printJSON("updated_catalog", res)
		} else {
			fatalf("write updated catalog: %v", err)
		}
	}

	if !*skipSite {
		manifest, err := builder.BuildGitHubPagesSite(*outDir, *cnyPerUSD)
		if err != nil {
			fatalf("build GitHub Pages site: %v", err)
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
