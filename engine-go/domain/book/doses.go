package book

import "t20engine/domain/catalog/transcript"

// DoseEffect é o efeito de uma dose; a frase com o dano e a CD quem escreve é a `sheet.WrittenDose`.
type DoseEffect = transcript.DoseEffect

// DoseDamage é o dado e o tipo do dano de uma dose: "2d4" de "ácido".
type DoseDamage = transcript.DoseDamage
