package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type SyncAction struct {
	RelPath string
	Action  string // "COPY", "UPDATE", "SKIP"
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func isExcluded(relPath string, patterns []string) bool {
	base := filepath.Base(relPath)
	for _, pat := range patterns {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		if ok, _ := filepath.Match(pat, base); ok {
			return true
		}
		if ok, _ := filepath.Match(pat, filepath.ToSlash(relPath)); ok {
			return true
		}
	}
	return false
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// SyncDirs menyinkronkan src -> dst satu arah berdasarkan perbandingan hash SHA-256.
func SyncDirs(src, dst string, excludes []string, dryRun bool) ([]SyncAction, error) {
	var actions []SyncAction
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil || rel == "." {
			return err
		}
		if isExcluded(rel, excludes) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		dstPath := filepath.Join(dst, rel)
		if _, statErr := os.Stat(dstPath); os.IsNotExist(statErr) {
			actions = append(actions, SyncAction{RelPath: rel, Action: "COPY"})
			if !dryRun {
				return copyFile(path, dstPath)
			}
			return nil
		}
		srcHash, err := hashFile(path)
		if err != nil {
			return err
		}
		dstHash, err := hashFile(dstPath)
		if err != nil {
			return err
		}
		if srcHash == dstHash {
			actions = append(actions, SyncAction{RelPath: rel, Action: "SKIP"})
			return nil
		}
		actions = append(actions, SyncAction{RelPath: rel, Action: "UPDATE"})
		if !dryRun {
			return copyFile(path, dstPath)
		}
		return nil
	})
	return actions, err
}

func main() {
	src := flag.String("src", "", "Folder sumber")
	dst := flag.String("dst", "", "Folder tujuan")
	excludeRaw := flag.String("exclude", "", "Pola pengecualian dipisahkan koma (misal: *.tmp,.git)")
	dryRun := flag.Bool("dry-run", false, "Simulasi tanpa menyalin file")
	flag.Parse()

	if *src == "" || *dst == "" {
		fmt.Fprintln(os.Stderr, "Penggunaan: filesync -src <sumber> -dst <tujuan> [-exclude *.tmp,.git] [-dry-run]")
		os.Exit(1)
	}
	var excludes []string
	if *excludeRaw != "" {
		excludes = strings.Split(*excludeRaw, ",")
	}
	actions, err := SyncDirs(*src, *dst, excludes, *dryRun)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error sinkronisasi: %v\n", err)
		os.Exit(1)
	}
	prefix := ""
	if *dryRun {
		prefix = "[DRY-RUN] "
	}
	for _, a := range actions {
		fmt.Printf("%s[%s] %s\n", prefix, a.Action, a.RelPath)
	}
}
