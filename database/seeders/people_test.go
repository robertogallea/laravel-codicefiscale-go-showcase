package seeders

import "testing"

// The literals are what the Rust showcase's seeder produced (they are on its
// /people page, testdata/rust/people.html). The Go seeder generates its codes
// from each person's details with the library's Generator and must arrive at
// the same ones.
func TestTheGeneratedCodesAreTheOnesTheRustShowcaseSeeds(t *testing.T) {
	want := map[string]string{
		"Mario Rossi":    "RSSMRA85D12F205O",
		"Giulia Bianchi": "BNCGLI90P63F839R",
		"Luca Verdi":     "VRDLCU78T01L219R",
	}

	if len(profiles) != len(want) {
		t.Fatalf("%d profiles, want %d", len(profiles), len(want))
	}
	for _, profile := range profiles {
		code, err := profile.code()
		if err != nil {
			t.Fatal(err)
		}
		if name := profile.first + " " + profile.last; code.String() != want[name] {
			t.Errorf("%s: generated %s, want %s", name, code, want[name])
		}
	}
}
