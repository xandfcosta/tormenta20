package transcript

type SpellSchool struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	BookPage    int    `json:"bookPage"`
	// Abbreviation é a forma curta que o livro imprime nas tabelas ("Abjur"). Ilusão não tem — o livro não deu —, e
	// vazio aqui é ausência e não dado.
	Abbreviation string `json:"abrev,omitempty"`
	UID          string `json:"uid"`
}
