// Package dataset is the freshness of the birthplace data shown in the footer.
//
// The adapter's package serves the repository but not the dataset's header, so
// the header is read from the dataset file through the core's LoadDataset, as
// the Rust showcase does. The parsed date is cached against the file's
// modification time and length, so a request costs a `stat`, and a dataset
// replaced by `codice-fiscale:update-places` is noticed.
package dataset

import (
	"context"
	"os"
	"sync"
	"time"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"

	"app/locale"
)

type stamp struct {
	modified time.Time
	size     int64
}

type cached struct {
	stamp stamp
	date  codicefiscale.Date
	ok    bool
}

var (
	mu    sync.Mutex
	cache = map[string]cached{}
)

// latestSourceDate is the most recent source date of the dataset file at
// path; ok is false when there is no file, it cannot be loaded or its header
// lists no source.
func latestSourceDate(path string) (codicefiscale.Date, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return codicefiscale.Date{}, false
	}
	seen := stamp{info.ModTime(), info.Size()}

	mu.Lock()
	defer mu.Unlock()
	if entry, ok := cache[path]; ok && entry.stamp == seen {
		return entry.date, entry.ok
	}

	entry := cached{stamp: seen}
	if loaded, err := codicefiscale.LoadDataset(path); err == nil {
		for _, date := range loaded.Header().Sources {
			if !entry.ok || date.After(entry.date) {
				entry.date, entry.ok = date, true
			}
		}
	}
	cache[path] = entry

	return entry.date, entry.ok
}

// LatestSourceDate is the most recent source date of the loaded birthplace
// dataset, formatted as the visitor's locale writes it (`2 Dec 2026`), or ""
// when no dataset is loaded.
func LatestSourceDate(ctx context.Context) string {
	date, ok := latestSourceDate(laravelcf.From(ctx).Config().DatasetPath)
	if !ok {
		return ""
	}

	return locale.FormatDate(locale.From(ctx), date.Year, int(date.Month), date.Day)
}

// Counts is how many domestic birthplace records (municipalities, one per
// era) and foreign ones (countries) the dataset file at path holds.
func Counts(path string) (domestic, foreign int, err error) {
	loaded, err := codicefiscale.LoadDataset(path)
	if err != nil {
		return 0, 0, err
	}
	for place := range loaded.Places() {
		if _, ok := place.(codicefiscale.DomesticBirthPlace); ok {
			domestic++
		} else {
			foreign++
		}
	}

	return domestic, foreign, nil
}
