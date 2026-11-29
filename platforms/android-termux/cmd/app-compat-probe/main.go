// app-compat-probe classifies an app manifest against the current host.
// It does not install or execute the app.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/moby/moby/v2/platforms/android-termux/appcompat"
)

func main() {
	manifestPath := flag.String("manifest", "", "path to an app compatibility manifest (JSON)")
	flag.Parse()
	if *manifestPath == "" {
		fmt.Fprintln(os.Stderr, "usage: app-compat-probe -manifest app.json")
		os.Exit(2)
	}
	data, err := os.ReadFile(*manifestPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read manifest:", err)
		os.Exit(1)
	}
	var app appcompat.App
	if err := json.Unmarshal(data, &app); err != nil {
		fmt.Fprintln(os.Stderr, "parse manifest:", err)
		os.Exit(1)
	}
	host := appcompat.DetectHost()
	result := struct {
		Host appcompat.Host
		Result appcompat.AppResult
	}{Host: host, Result: appcompat.Classify(app, host)}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, "write result:", err)
		os.Exit(1)
	}
	if !result.Result.Installable { os.Exit(3) }
}
