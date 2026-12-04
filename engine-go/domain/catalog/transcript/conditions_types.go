package transcript

type Condition struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	// UpgradesTo é a condição em que esta AGRAVA — "Abalado" vira "Apavorado".
	UpgradesTo string `json:"upgradesTo,omitempty"`
	// BookPage é a página IMPRESSA do verbete, derivada do Índice Remissivo do próprio livro e conferida contra o
	// texto da página (`cmd/bookpages`). ZERO significa "o catálogo não sabe", e a tela não desenha selo nenhum —
	// mentir a página é pior que não mostrá-la.
	BookPage int    `json:"bookPage"`
	UID      string `json:"uid"`
}
