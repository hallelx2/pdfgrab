package pdftable_test

import (
	"github.com/hallelx2/pdftable"
	"os"
	"sync"
	"testing"
)

// Documents are parsed concurrently by callers (an ingest worker pool), so
// opening, extracting words from and finding tables in many documents at once must be safe
// without a lock on the caller's side. Run under -race.
func TestConcurrentWordsAcrossDocuments(t *testing.T) {
	files := []string{"testdata/simple1.pdf", "testdata/vectorless-techdocs.pdf", "testdata/vectorless-whitepaper.pdf", "testdata/table-2x3-ruled.pdf"}
	var bufs [][]byte
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		bufs = append(bufs, b)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(b []byte) {
			defer wg.Done()
			doc, err := pdftable.OpenBytes(b)
			if err != nil {
				t.Error(err)
				return
			}
			for n := 1; n <= doc.NumPages(); n++ {
				p, err := doc.Page(n)
				if err != nil {
					continue
				}
				if _, err := p.Words(pdftable.WordOpts{XTolerance: 3, YTolerance: 3}); err != nil {
					t.Error(err)
				}
				if _, err := p.ExtractTables(pdftable.DefaultTableSettings()); err != nil {
					t.Error(err)
				}
			}
		}(bufs[i%len(bufs)])
	}
	wg.Wait()
}
