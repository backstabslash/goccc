package main

import (
	_ "embed"
	"flag"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"time"
)

var version string

//go:embed docs/statusline.md
var statuslineGuide string

func resolveVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			if len(s.Value) > 7 {
				return s.Value[:7]
			}
			return s.Value
		}
	}
	return "dev"
}

func init() {
	if version == "" {
		version = resolveVersion()
	}
}

func main() {
	days := flag.Int("days", 0, "Only show usage from the last N days (0 = all time)")
	project := flag.String("project", "", "Filter by project name (substring match)")
	daily := flag.Bool("daily", false, "Show daily breakdown")
	monthly := flag.Bool("monthly", false, "Show monthly breakdown")
	projects := flag.Bool("projects", false, "Show per-project breakdown")
	all := flag.Bool("all", false, "Show all breakdowns (daily + projects)")
	topN := flag.Int("top", 0, "Max entries in breakdowns (0 = all)")
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot determine home directory: %v\n", err)
		os.Exit(1)
	}
	baseDir := flag.String("base-dir", "", "Base directory for Claude Code data (default ~/.claude, or base_dirs in ~/.goccc.json)")
	jsonOutput := flag.Bool("json", false, "Output as JSON")
	noColor := flag.Bool("no-color", false, "Disable colored output")
	showVersion := flag.Bool("version", false, "Show version")
	guide := flag.Bool("guide", false, "Print the statusline guide: setup, themes and every option")
	statusline := flag.Bool("statusline", false, "Statusline mode: read session JSON from stdin, output formatted cost line")
	sessionEnd := flag.Bool("session-end", false, "Session end hook mode: read SessionEnd JSON from stdin, print cost summary")
	petState := flag.String("pet-state", "", "Hook mode: record the statusline pet state (working, done, idle) for the session on stdin")
	refreshPricing := flag.Bool("refresh-pricing", false, "Fetch the latest pricing.json into the cache (goccc runs this in the background)")
	tools := flag.Bool("tools", false, "Show tool and skill usage analytics")
	currencySymbolFlag := flag.String("currency-symbol", "", "Override currency symbol (requires -currency-rate)")
	currencyRateFlag := flag.Float64("currency-rate", 0, "Override exchange rate from USD (requires -currency-symbol)")
	utc := flag.Bool("utc", false, "Bucket days by UTC instead of local time (matches Anthropic API reporting)")

	flag.IntVar(days, "d", 0, "Short for -days")
	flag.StringVar(project, "p", "", "Short for -project")
	flag.BoolVar(monthly, "m", false, "Short for -monthly")
	flag.IntVar(topN, "n", 0, "Short for -top")
	flag.BoolVar(showVersion, "V", false, "Short for -version")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: goccc [flags]\n\n")
		fmt.Fprintf(os.Stderr, "A CLI cost calculator for Claude Code.\n")
		fmt.Fprintf(os.Stderr, "Parses JSONL logs from ~/.claude/projects/ and breaks down\n")
		fmt.Fprintf(os.Stderr, "spending by model, day, and project.\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  goccc                          All-time summary\n")
		fmt.Fprintf(os.Stderr, "  goccc -days 7 -all             Last 7 days, all breakdowns\n")
		fmt.Fprintf(os.Stderr, "  goccc -days 1                  Today's usage\n")
		fmt.Fprintf(os.Stderr, "  goccc -monthly                 Monthly cost summary\n")
		fmt.Fprintf(os.Stderr, "  goccc -project webapp -daily   Filter by project with daily breakdown\n")
		fmt.Fprintf(os.Stderr, "  goccc -json | jq '.summary'    JSON output for scripting\n")
		fmt.Fprintf(os.Stderr, "  goccc -tools -days 30           Tool & skill usage analytics\n")
		fmt.Fprintf(os.Stderr, "  goccc -guide                   How to set up and style the statusline (for you or your agent)\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if printInfo(*showVersion, *guide) {
		return
	}

	if runBackgroundMode(*petState, *refreshPricing) {
		return
	}

	if *noColor {
		noColorFlag = true
	}

	if *utc {
		parseLocation = time.UTC
	}

	if err := initConfig(*currencySymbolFlag, *currencyRateFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	initPricing()

	baseDirs := resolveBaseDirs(*baseDir, configBaseDirs, homeDir)

	if runClaudeCodeMode(*statusline, *sessionEnd, baseDirs) {
		return
	}

	warnMissingBaseDirs(baseDirs)

	if *tools {
		runToolUsage(baseDirs, *days, *project, *topN, *jsonOutput)
		return
	}

	updateCh := checkForUpdate(version)

	if *daily && *monthly {
		fmt.Fprintf(os.Stderr, "Error: -daily and -monthly are mutually exclusive\n")
		os.Exit(1)
	}

	if *all {
		*daily = true
		*projects = true
	}

	start := time.Now()
	data, err := parseLogs(baseDirs, *days, *project)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	data.Duration = time.Since(start)

	if data.TotalRecords == 0 {
		fmt.Println("No usage data found.")
		os.Exit(0)
	}

	opts := OutputOptions{
		ShowDaily:    *daily,
		ShowMonthly:  *monthly,
		ShowProjects: *projects,
		ShowBranches: *project != "",
		TopN:         *topN,
	}

	if *jsonOutput {
		printJSON(data, opts)
	} else {
		printSummary(data, opts)
	}

	printUpdateNotice(<-updateCh)
}

// printInfo prints the version or the statusline guide and reports whether it did.
func printInfo(showVersion, guide bool) bool {
	switch {
	case showVersion:
		fmt.Printf("goccc %s\n", version)
	case guide:
		fmt.Print(statuslineGuide)
	default:
		return false
	}
	return true
}

// runClaudeCodeMode runs the statusline or session-end integration and reports whether one ran.
func runClaudeCodeMode(statusline, sessionEnd bool, baseDirs []string) bool {
	switch {
	case statusline:
		runStatusline(baseDirs)
	case sessionEnd:
		runSessionEnd(baseDirs)
	default:
		return false
	}
	return true
}

// runBackgroundMode runs the pet-state hook or the detached pricing fetch, which
// skip config and pricing setup, and reports whether one ran.
func runBackgroundMode(petState string, refreshPricing bool) bool {
	switch {
	case petState != "":
		runPetState(petState)
	case refreshPricing:
		fetchAndCachePricing(pricingCachePath(), &http.Client{Timeout: pricingFetchTimeout})
	default:
		return false
	}
	return true
}
