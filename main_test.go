package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSyncDirsHashDryRunAndExclude(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	_ = os.WriteFile(filepath.Join(src, "a.txt"), []byte("versi-baru"), 0644)
	_ = os.WriteFile(filepath.Join(src, "sama.txt"), []byte("tetap"), 0644)
	_ = os.WriteFile(filepath.Join(src, "skip.tmp"), []byte("sementara"), 0644)

	_ = os.WriteFile(filepath.Join(dst, "a.txt"), []byte("versi-lama"), 0644)
	_ = os.WriteFile(filepath.Join(dst, "sama.txt"), []byte("tetap"), 0644)

	// Dry-run tidak mengubah dst
	actions, err := SyncDirs(src, dst, []string{"*.tmp"}, true)
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if len(actions) != 2 {
		t.Fatalf("expected 2 actions (a.txt, sama.txt), got %+v", actions)
	}
	data, _ := os.ReadFile(filepath.Join(dst, "a.txt"))
	if string(data) != "versi-lama" {
		t.Fatalf("dry-run modified destination!")
	}

	// Sinkronisasi nyata
	if _, err := SyncDirs(src, dst, []string{"*.tmp"}, false); err != nil {
		t.Fatalf("sync failed: %v", err)
	}
	data, _ = os.ReadFile(filepath.Join(dst, "a.txt"))
	if string(data) != "versi-baru" {
		t.Fatalf("expected updated content, got %q", string(data))
	}
	if _, err := os.Stat(filepath.Join(dst, "skip.tmp")); !os.IsNotExist(err) {
		t.Fatal("excluded file should not be copied")
	}
}
