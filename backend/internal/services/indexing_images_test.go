package services

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CarmenSoftware-organization/knowledge-base-carmen/backend/internal/config"
	"github.com/CarmenSoftware-organization/knowledge-base-carmen/backend/internal/database"
)

func TestStripEmbeddedImages(t *testing.T) {
	for in, want := range map[string]string{
		"a ![](data:image/png;base64,iVBORw0KGgo=) b":         "a  b",
		"![Credit note](data:image/jpeg;base64,/9j/4AAQ+w==)": "Credit note",
		"[img1]: <data:image/svg+xml;base64,PHN2Zz4=>":        "[img1]: <>",
		"![step](image-44.png) and ![](_images/x/a.png)":      "![step](image-44.png) and ![](_images/x/a.png)",
	} {
		if got := stripEmbeddedImages(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

type imageEmbedder struct{}

func (imageEmbedder) Embedding(string) ([]float32, error) { return []float32{1, 0, 0}, nil }

// TestIndexPath_SkipsEmbeddedImages: the index holds the page's text and image file links, not
// base64 data, while the page served to readers keeps its images.
func TestIndexPath_SkipsEmbeddedImages(t *testing.T) {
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

	const bu = "image_test_bu"
	if err := database.DB.Exec(`INSERT INTO public.business_units (name, slug) VALUES (?, ?) ON CONFLICT (slug) DO NOTHING`, bu, bu).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.DB.Exec(`DELETE FROM public.business_units WHERE slug = ?`, bu) })
	if err := os.MkdirAll(filepath.Join(root, bu), 0o755); err != nil {
		t.Fatal(err)
	}
	page := "# Credit note\n\n![](data:image/png;base64," + strings.Repeat("iVBORw0KGgo", 2000) + ")\n\nPress Save. ![](image-1.png)\n"
	if err := os.WriteFile(filepath.Join(root, bu, "page.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}

	s := &IndexingService{wiki: NewWikiService(), llm: imageEmbedder{}, logService: NewActivityLogService()}
	if err := s.IndexPath(context.Background(), bu, "page.md"); err != nil {
		t.Fatal(err)
	}
	var chunks []string
	if err := database.DB.Raw(`SELECT c.content FROM public.document_chunks c JOIN public.business_units b ON b.id = c.bu_id
		WHERE b.slug = ? ORDER BY c.chunk_index`, bu).Scan(&chunks).Error; err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 || strings.Contains(chunks[0], "iVBOR") || !strings.Contains(chunks[0], "Press Save. ![](image-1.png)") {
		t.Errorf("indexed %d chunks, want 1 with the text and the image link only", len(chunks))
	}
	if served, err := s.wiki.GetContent(bu, "page.md"); err != nil || !strings.Contains(served.Content, "data:image/png;base64,iVBOR") {
		t.Errorf("the served page lost its image (err %v)", err)
	}
}
