package book

import "t20engine/domain/catalog/transcript"

// WordedEffect é o que o verbete dá e que não é número — ver GLOSSARY, **efeito em texto**.
type WordedEffect = transcript.WordedEffect

// BuffChoice é uma das versões que quem conjura escolhe: a proteção mental ou a física da Invulnerabilidade (p195).
type BuffChoice = transcript.BuffChoice

// As categorias que a ficha junta no bloco de sentidos e imunidades.
const (
	WordedSense    = transcript.WordedSense
	WordedImmunity = transcript.WordedImmunity
	WordedPhobia   = transcript.WordedPhobia
)
