package routes

import "testing"

// SÓ CAMINHO DESTE APP PASSA: um link para a nossa porta que terminasse em outro site levaria a pessoa, com a
// confiança já dada, a uma página que pode imitar esta.
func TestOnlyAPathOfThisAppIsFollowed(t *testing.T) {
	for raw, want := range map[string]string{
		"/campanhas/7":                 "/campanhas/7",
		"/mestre/pericias?busca=a%2Fb": "/mestre/pericias?busca=a%2Fb",
		`/mestre/pericias?busca=a\b`:   `/mestre/pericias?busca=a\b`,
		"":                             "/",
		"campanhas/7":                  "/",
		"https://outro.site":           "/",
		"javascript:alert(1)":          "/",
		"//outro.site":                 "/",
		`/\outro.site`:                 "/",
		"/\t/outro.site":               "/",
		"/\n/outro.site":               "/",
		`/./\outro.site`:               "/",
		`/x/../\outro.site`:            "/",
	} {
		if got := LocalPath(raw); got != want {
			t.Errorf("LocalPath(%q) = %q, queria %q", raw, got, want)
		}
	}
}
