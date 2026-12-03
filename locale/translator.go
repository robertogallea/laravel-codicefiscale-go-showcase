package locale

import (
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
	"sync"

	"app/resources"
)

var (
	catalogues     map[Locale]map[string]string
	catalogueError error
	loadOnce       sync.Once
)

// load reads each locale's language file: one flat JSON object keyed by the PHP
// showcase's `messages.*` keys flattened with dots, so the copy ports directly.
func load() {
	catalogues = map[Locale]map[string]string{}
	for _, locale := range All {
		text, err := resources.Lang.ReadFile("lang/" + string(locale) + ".json")
		if err != nil {
			catalogueError = err
			return
		}
		messages := map[string]string{}
		if err := json.Unmarshal(text, &messages); err != nil {
			catalogueError = err
			return
		}
		catalogues[locale] = messages
	}
}

// Translate returns the message for key in locale, with each `:name` of
// replacements (name, value, name, value...) replaced by its value. A key the
// locale lacks is returned as it is, so a missing translation shows up on the
// page instead of hiding.
func Translate(locale Locale, key string, replacements ...any) string {
	loadOnce.Do(load)
	if catalogueError != nil {
		panic(catalogueError)
	}
	message, ok := catalogues[locale][key]
	if !ok {
		return key
	}

	values := map[string]string{}
	for i := 0; i+1 < len(replacements); i += 2 {
		values[toString(replacements[i])] = toString(replacements[i+1])
	}

	var out strings.Builder
	rest := message
	for {
		at := strings.IndexByte(rest, ':')
		if at < 0 {
			break
		}
		out.WriteString(rest[:at])
		after := rest[at+1:]
		end := 0
		for end < len(after) && isNameByte(after[end]) {
			end++
		}
		if value, ok := values[after[:end]]; ok && end > 0 {
			out.WriteString(value)
			rest = after[end:]
		} else {
			out.WriteByte(':')
			rest = after
		}
	}
	out.WriteString(rest)

	return out.String()
}

// FormatDate is a date as the locale writes it in the footer: `15 Jan 2026`,
// `15 gen 2026`.
func FormatDate(locale Locale, year, month, day int) string {
	return Translate(locale, "messages.date.format",
		"day", day,
		"month", Translate(locale, "messages.date.month."+fmt.Sprint(month)),
		"year", year,
	)
}

func isNameByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

// escaper writes the five characters the Rust showcase's template engine
// escapes, the way it writes them (`&#039;` and `&quot;`; html/template writes
// `&#39;` and `&#34;`). A message is escaped by `t`, which returns it as
// template.HTML so html/template does not escape it a second time.
var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// Escape is text escaped the way the Rust showcase's template engine escapes
// it, as template.HTML so that html/template does not escape it again. A value
// that comes from data (a name, a place, a message) goes to the views through
// it, so an apostrophe is `&#039;` as on the Rust pages.
func Escape(text string) template.HTML {
	return template.HTML(escaper.Replace(text))
}

// Funcs returns the view functions of the translator: `t`, as in
// `{{t "messages.nav.prev"}}` or `{{t "messages.nav.quadro" "code" .Code}}`.
func Funcs(locale func() Locale) template.FuncMap {
	return template.FuncMap{
		"t": func(key string, replacements ...any) template.HTML {
			return Escape(Translate(locale(), key, replacements...))
		},
	}
}

func toString(value any) string {
	return fmt.Sprint(value)
}
