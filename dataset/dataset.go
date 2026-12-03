// Package dataset is the freshness of the birthplace data shown in the footer.
package dataset

import "context"

// LatestSourceDate is the most recent source date of the loaded birthplace
// dataset, formatted as the visitor's locale writes it (`2 Dec 2026`), or "" when
// no dataset is loaded.
//
// PLACEHOLDER (ticket 03): the Go showcase has no birthplace dataset yet, because
// it needs the codice fiscale library that is still being written. With no
// dataset the footer shows nothing, as it does in the Rust showcase when its
// dataset file is missing.
func LatestSourceDate(ctx context.Context) string {
	return ""
}
