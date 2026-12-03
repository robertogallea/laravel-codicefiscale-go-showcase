package feature_test

import (
	"strings"
	"testing"

	"app/tests"
)

// The footer shows the most recent source date of the loaded dataset, in the
// visitor's locale (testdata/places.json's header says 2026-01-15).
func TestTheFooterShowsTheDatasetDateInTheVisitorsLocale(t *testing.T) {
	session := tests.Production(t).Session(t)

	english := session.Get(t, "/", false).Body
	session.Get(t, "/locale/it", false)
	italian := session.Get(t, "/", false).Body

	if !strings.Contains(english, "15 Jan 2026") {
		t.Error("the English footer lacks 15 Jan 2026")
	}
	if !strings.Contains(italian, "15 gen 2026") {
		t.Error("the Italian footer lacks 15 gen 2026")
	}
}
