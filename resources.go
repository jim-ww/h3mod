package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// resourceID reads a resource argument: 16 hex digits are a hash, anything
// else a path, hashed as the game does.
func resourceID(arg string) uint64 {
	if len(arg) == 16 {
		if h, err := strconv.ParseUint(arg, 16, 64); err == nil {
			return h
		}
	}
	return ioiHash(arg)
}

// extractResources writes game resources: their decoded data to w, or one
// file each into dir (named HASH.TYPE), or with refs their type and
// references (named from the hash list where it has them). withMods reads
// deployed mod output too, newest first, as the game does.
func extractResources(cfg *Config, args []string, dir string, refs, withMods bool, w io.Writer) error {
	idx, err := loadIndexWith(cfg.runtimeDir(), withMods)
	if err != nil {
		return err
	}

	var names map[uint64]string
	if refs {
		want := map[uint64]bool{}
		for _, arg := range args {
			if r := idx.res[resourceID(arg)]; r != nil {
				for _, ref := range r.Refs {
					want[ref.Hash] = true
				}
			}
		}
		if list, err := dataFile(cfg, "H3MOD_PATH_LIST", "hash_list.txt"); err == nil {
			names, _ = resolvePaths(list, want)
		}
	}

	var missing []string
	for _, arg := range args {
		r, err := idx.lookup(resourceID(arg))
		if err != nil {
			missing = append(missing, arg)
			continue
		}
		switch {
		case refs:
			fmt.Fprintf(w, "%016X.%s %s\n", r.Hash, r.Type, filepath.Base(r.path))
			sorted := append([]Ref(nil), r.Refs...)
			sort.SliceStable(sorted, func(i, j int) bool { return names[sorted[i].Hash] < names[sorted[j].Hash] })
			for _, ref := range sorted {
				fmt.Fprintf(w, "  %016X %02X %s\n", ref.Hash, ref.Flag, names[ref.Hash])
			}
		case dir != "":
			data, err := r.Data()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%016X.%s", r.Hash, r.Type)), data, 0o644); err != nil {
				return err
			}
		default:
			data, err := r.Data()
			if err != nil {
				return err
			}
			if _, err := w.Write(data); err != nil {
				return err
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("not in the game files: %v", missing)
	}
	return nil
}
