package book

import "testing"

// O BOOK MONTA CADA LEITURA DO LIVRO UMA VEZ. O livro é compilado no binário e não muda, e a ficha pergunta
// estas leituras várias vezes por página — o registro de ativações, os poderes de classe fundidos (relidos uma
// vez por magia na aba Magias) e os poderes concedidos de cada deus. A fusão dos poderes de classe se mede
// direto, e não só pelos leitores que derivam dela: dois deles têm cache próprio por cima, e o
// `FlattenedPowers` e o `DegreesByFlag` não. Remontá-las a cada pergunta custava a maior
// parte do tempo de cada página da ficha.
func TestTheBookBuildsEachReadingOnce(t *testing.T) {
	for name, read := range map[string]func(){
		"Activations":              func() { Activations() },
		"resolvedClassPowers":      func() { resolvedClassPowers() },
		"ClassPowersWithModifiers": func() { ClassPowersWithModifiers() },
		"PowersThatTeachSpells":    func() { PowersThatTeachSpells() },
		"GrantedPowersOf":          func() { GrantedPowersOf("khalmyr") },
	} {
		read()
		if allocs := testing.AllocsPerRun(5, read); allocs > 10 {
			t.Errorf("%s() aloca %.0f vezes por chamada: a leitura está sendo remontada a cada pergunta", name, allocs)
		}
	}
}
