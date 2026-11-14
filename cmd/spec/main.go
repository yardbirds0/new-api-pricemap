package main

import (
	"encoding/json"
	"new-api-pricemap/internal/app"
	"os"
)

func main() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(app.OpenAPI()); err != nil {
		panic(err)
	}
}
