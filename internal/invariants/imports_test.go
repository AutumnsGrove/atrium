// Package invariants holds the repo's architecture rules as tests.
package invariants

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

var importRe = regexp.MustCompile(`(?m)(?:\bfrom\s*|\bimport\s*\(?\s*)['"]([^'"]+)['"]`)

// violations applies the layering: apps talk only to the SDK and shared UI, packages never reach
// into the shell, and the core knows nothing about Svelte.
func violations(tree fs.FS) ([]string, error) {
	var out []string
	err := fs.WalkDir(tree, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		isApp, isPackage := strings.HasPrefix(p, "apps/"), strings.HasPrefix(p, "packages/")
		source := strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".svelte")
		if (!isApp && !isPackage) || !source {
			return nil
		}
		src, err := fs.ReadFile(tree, p)
		if err != nil {
			return err
		}
		for _, m := range importRe.FindAllStringSubmatch(string(src), -1) {
			spec := m[1]
			shell := spec == "@desktop/web" || strings.Contains(spec, "/web/") || strings.HasPrefix(spec, "$app/")
			appToCore := isApp && spec == "@desktop/core"
			svelteInCore := strings.HasPrefix(p, "packages/core/") && (spec == "svelte" || strings.HasPrefix(spec, "svelte/") || strings.HasSuffix(spec, ".svelte"))
			if shell || appToCore || svelteInCore {
				out = append(out, p+" imports "+spec)
			}
		}
		return nil
	})
	return out, err
}

func TestCheckerCatchesBreaches(t *testing.T) {
	got, err := violations(fstest.MapFS{
		"apps/files/a.ts":      {Data: []byte("import { x } from '@desktop/sdk';")},
		"apps/files/b.svelte":  {Data: []byte("import y from '../../web/src/lib/y';")},
		"apps/files/c.ts":      {Data: []byte("import z from '@desktop/core';")},
		"packages/core/d.ts":   {Data: []byte("import { tick } from 'svelte';")},
		"packages/sdk/e.ts":    {Data: []byte("await import('$app/state');")},
		"packages/ui/f.svelte": {Data: []byte("import { tick } from 'svelte';")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("want 4 breaches, got %v", got)
	}
}

func TestRepoLayering(t *testing.T) {
	got, err := violations(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) > 0 {
		t.Fatalf("layering broken:\n%s", strings.Join(got, "\n"))
	}
}
