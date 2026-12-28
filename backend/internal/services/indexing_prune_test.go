package services

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/CarmenSoftware-organization/knowledge-base-carmen/backend/internal/config"
	"github.com/CarmenSoftware-organization/knowledge-base-carmen/backend/internal/database"
)

type pruneEmbedder struct{}

func (pruneEmbedder) Embedding(string) ([]float32, error) { return []float32{1, 0, 0}, nil }

// TestIndexAll_RemovesDeletedPages: a page removed from disk leaves the index on the next
// reindex, while other BUs, non-wiki documents and an empty or missing folder lose nothing.
func TestIndexAll_RemovesDeletedPages(t *testing.T) {
	if os.Getenv("RUN_DB_TESTS") != "1" {
		t.Skip("set RUN_DB_TESTS=1 to run DB-backed tests")
	}
	if err := config.Load(); err != nil {
		t.Skipf("config load failed: %v", err)
	}
	if err := database.Connect(); err != nil {
		t.Skipf("DB unreachable: %v", err)
	}
	root := t.TempDir()
	oldRepo := config.AppConfig.Git.RepoPath
	config.AppConfig.Git.RepoPath = root
	t.Cleanup(func() { config.AppConfig.Git.RepoPath = oldRepo })

	const bu, other = "prune_test_bu", "prune_test_other"
	for _, slug := range []string{bu, other} {
		if err := database.DB.Exec(`INSERT INTO public.business_units (name, slug) VALUES (?, ?) ON CONFLICT (slug) DO NOTHING`, slug, slug).Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { database.DB.Exec(`DELETE FROM public.business_units WHERE slug = ?`, slug) })
		if err := os.MkdirAll(filepath.Join(root, slug), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"keep.md", "gone.md"} {
			if err := os.WriteFile(filepath.Join(root, slug, name), []byte("# "+name), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	paths := func(slug string) []string {
		t.Helper()
		var out []string
		if err := database.DB.Raw(`SELECT d.path FROM public.documents d JOIN public.business_units b ON b.id = d.bu_id
			WHERE b.slug = ? ORDER BY d.path`, slug).Scan(&out).Error; err != nil {
			t.Fatal(err)
		}
		return out
	}
	expect := func(when, slug string, want ...string) {
		t.Helper()
		if got := paths(slug); !slices.Equal(got, want) {
			t.Fatalf("%s: %s has %v, want %v", when, slug, got, want)
		}
	}

	s := &IndexingService{wiki: NewWikiService(), llm: pruneEmbedder{}, logService: NewActivityLogService()}
	for _, slug := range []string{bu, other} {
		if err := s.IndexAll(context.Background(), slug); err != nil {
			t.Fatal(err)
		}
	}
	if err := database.DB.Exec(`INSERT INTO public.documents (bu_id, path, title, source)
		SELECT id, 'upload.md', 'upload', 'manual' FROM public.business_units WHERE slug = ?`, bu).Error; err != nil {
		t.Fatal(err)
	}
	expect("first index", bu, "gone.md", "keep.md", "upload.md")

	if err := os.Remove(filepath.Join(root, bu, "gone.md")); err != nil {
		t.Fatal(err)
	}
	if err := s.IndexAll(context.Background(), bu); err != nil {
		t.Fatal(err)
	}
	expect("after deleting gone.md", bu, "keep.md", "upload.md")
	expect("other BU", other, "gone.md", "keep.md")

	if err := os.Remove(filepath.Join(root, bu, "keep.md")); err != nil {
		t.Fatal(err)
	}
	_ = s.IndexAll(context.Background(), bu)
	expect("empty folder", bu, "keep.md", "upload.md")
	if err := os.Remove(filepath.Join(root, bu)); err != nil {
		t.Fatal(err)
	}
	if err := s.IndexAll(context.Background(), bu); err == nil {
		t.Fatal("missing folder: want an error")
	}
	expect("missing folder", bu, "keep.md", "upload.md")
}
