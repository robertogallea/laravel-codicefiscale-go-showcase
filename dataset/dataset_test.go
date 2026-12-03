package dataset

import (
	"os"
	"testing"
)

// The benchmark's other two apps load 19,894 municipalities and 285 foreign
// countries from the same four release assets (docs/setup-notes.md of the
// benchmark). A municipality is one record of the dataset, so a comune with
// several eras counts once per era.
const (
	municipalities = 19894
	countries      = 285
)

func TestTheFixtureDatasetHasItsRecords(t *testing.T) {
	domestic, foreign, err := Counts("../testdata/places.json")
	if err != nil {
		t.Fatal(err)
	}

	if domestic != 9 || foreign != 2 {
		t.Fatalf("%d municipalities and %d countries, want 9 and 2", domestic, foreign)
	}
}

// TestTheRealDatasetHasTheSameCountsAsTheOtherApps runs against the dataset
// that `codice-fiscale:update-places` built: the image build's, extracted with
// scripts/smoke-image.sh, or one built by hand. It needs the file, so it is
// skipped without SHOWCASE_REAL_DATASET.
func TestTheRealDatasetHasTheSameCountsAsTheOtherApps(t *testing.T) {
	path := os.Getenv("SHOWCASE_REAL_DATASET")
	if path == "" {
		t.Skip("SHOWCASE_REAL_DATASET is not set")
	}

	domestic, foreign, err := Counts(path)
	if err != nil {
		t.Fatal(err)
	}

	if domestic != municipalities || foreign != countries {
		t.Fatalf("%d municipalities and %d countries, want %d and %d", domestic, foreign, municipalities, countries)
	}
}
