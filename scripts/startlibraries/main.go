// Command startlibraries makes each library a test or a consumer gives a start an engine.Library (#246): a list of names becomes engine.NewLibrary(…), and nil
// engine.Library{}. It rewrites the module of the current directory in place, leaving what is already a Library, so that it can be run again over a branch in flight;
// it is to be deleted once those have merged.
//
//	go run ./scripts/startlibraries
package main

import (
	"errors"
	"fmt"
	"go/token"
	"io"
	"maps"
	"os"
	"slices"
)

func main() {
	if err := run(".", os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "startlibraries:", err)
		os.Exit(1) //nolint:forbidigo // main is the one place that exits
	}
}

// run rewrites the module in dir and tells on out how many libraries it wrapped in each package; its error lists those it couldn't.
func run(dir string, out io.Writer) error {
	fset := token.NewFileSet()
	units, err := load(fset, dir)
	if err != nil {
		return err
	}
	sites, files := map[string]int{}, map[string]int{}
	var refused []error
	for _, u := range units {
		for _, f := range u.files {
			name := fset.Position(f.Pos()).Filename
			src, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			r, err := rewriteFile(fset, f, src, u.info, u.path)
			if err != nil {
				return err
			}
			for _, why := range r.refused {
				refused = append(refused, errors.New(why))
			}
			if r.sites == 0 {
				continue
			}
			if err := os.WriteFile(name, r.src, 0o600); err != nil { // an existing file keeps its mode
				return err
			}
			sites[u.path] += r.sites
			files[u.path]++
		}
	}
	for _, path := range slices.Sorted(maps.Keys(sites)) {
		fmt.Fprintf(out, "%s: %d libraries in %d files\n", path, sites[path], files[path])
	}
	return errors.Join(refused...)
}
