package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/moby/moby/v2/platforms/android-termux/compat"
)

func main() {
	active := flag.Bool("active-namespaces", false, "attempt harmless namespace-creation probes in child processes")
	jsonOutput := flag.Bool("json", false, "print machine-readable JSON")
	flag.Parse()

	s := compat.Detect()
	if *active {
		for _, name := range []string{"user", "mnt", "pid", "net", "ipc", "uts"} {
			s.NamespaceCreate[name] = compat.ProbeNamespaceCreation(name)
		}
	}
	plan := compat.BuildPlan(s)
	if *jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(plan); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Print(plan.Summary())
	if !*active {
		fmt.Println("Note: namespace creation was not actively tested; rerun with -active-namespaces.")
	}
}
