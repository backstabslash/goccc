package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func resolveBaseDirs(flagDir string, configured []string, home string) []string {
	if flagDir != "" {
		return []string{flagDir}
	}
	var dirs []string
	for _, dir := range configured {
		if dir == "" {
			continue
		}
		dir = expandHome(dir, home)
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	if len(dirs) == 0 {
		return []string{filepath.Join(home, ".claude")}
	}
	return dirs
}

func expandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return filepath.Clean(path)
}

// Resolves symlinks because filepath.WalkDir doesn't follow a linked root.
func resolveProjectsDir(base string) (string, bool) {
	dir, err := filepath.EvalSymlinks(filepath.Join(base, "projects"))
	if err != nil {
		return "", false
	}
	info, err := os.Stat(dir)
	return dir, err == nil && info.IsDir()
}

func existingProjectsDirs(baseDirs []string) []string {
	var dirs []string
	for _, base := range baseDirs {
		if dir, ok := resolveProjectsDir(base); ok && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// Quiet when no base dir exists: parsing then fails with its own error.
func warnMissingBaseDirs(baseDirs []string) {
	if len(existingProjectsDirs(baseDirs)) == 0 {
		return
	}
	for _, base := range baseDirs {
		if _, ok := resolveProjectsDir(base); !ok {
			fmt.Fprintf(os.Stderr, "Warning: no projects directory found at %s, skipping\n", filepath.Join(base, "projects"))
		}
	}
}

// Matches once across all dirs, so accounts can't each pick a different project.
func resolveProjectSlug(projectsDirs []string, filter string) string {
	if filter == "" {
		return ""
	}
	lowerFilter := strings.ToLower(filter)
	var best string
	for _, dir := range projectsDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			slug := e.Name()
			lower := strings.ToLower(slug)
			if lower == lowerFilter {
				return slug
			}
			if strings.Contains(lower, lowerFilter) && (best == "" || len(slug) < len(best)) {
				best = slug
			}
		}
	}
	return best
}
