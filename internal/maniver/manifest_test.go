package maniver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/LYH2263/go-manifest-ver/internal/maniver"
)

func TestInstallUpdatesCurrent(t *testing.T) {
	dir := t.TempDir()
	if err := maniver.Install(dir, 1, []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := maniver.Install(dir, 2, []byte("v2")); err != nil {
		t.Fatal(err)
	}
	cur, err := maniver.Current(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cur != "MANIFEST-2" {
		t.Fatalf("CURRENT=%q want MANIFEST-2", cur)
	}
	b, err := os.ReadFile(filepath.Join(dir, cur))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "v2" {
		t.Fatalf("payload=%q", b)
	}
}
