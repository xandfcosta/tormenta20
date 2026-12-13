package engine

import "testing"

// O ZUMBIFICAR (Tenebra, p136) é poder concedido, e não de classe: o cadáver reanimado é um parceiro iniciante do
// tipo escolhido entre combatente, fortão e guardião, por um dia (decisão do dono: o tipo é a escolha do poder, como
// no Amigos no Porto, e o Usar o chama).
const zombieUse = "deus.tenebra.zumbificar"

func devoteOfTenebra(level int, choices string) Character {
	god := "tenebra"
	return Character{
		Level: level, God: &god, GodPowers: []string{"zumbificar"}, PowerChoices: choices,
		Classes: []CharacterClass{{ClassName: "Guerreiro", Level: level}},
	}
}

// O cadáver só existe depois do Usar; reanimado, ele é o fortão iniciante escolhido, e soma.
func TestZumbificarRaisesTheChosenPartnerForADay(t *testing.T) {
	world := BookRuleset(primeBook(t))
	devote := devoteOfTenebra(3, `{"zumbificar":["fortao"]}`)
	if p := onlyPartner(t, world, devote); !p.Absent || p.InLimit || p.CalledBy != zombieUse {
		t.Errorf("o cadáver antes do Zumbificar saiu ausente %v, soma %v, chamado por %q; ele só existe depois de reanimado (p136)", p.Absent, p.InLimit, p.CalledBy)
	}
	p := onlyPartner(t, world, summoned(devote, zombieUse, "day"))
	if p.Label() != "fortão iniciante" || p.Absent || !p.InLimit {
		t.Errorf("o cadáver reanimado saiu %q (ausente %v, soma %v); o livro dá um parceiro iniciante do tipo escolhido (p136)", p.Label(), p.Absent, p.InLimit)
	}
}

// Sem o tipo escolhido o poder não dá parceiro nenhum, nem ausente: é o mesmo portão dos outros parceiros chamados.
func TestZumbificarWithoutTheTypeGivesNoPartner(t *testing.T) {
	world := BookRuleset(primeBook(t))
	if partners, _ := world.PartnersOf(devoteOfTenebra(3, `{}`)); len(partners) != 0 {
		t.Errorf("o Zumbificar sem o tipo deu %+v; sem a escolha ele não dá parceiro", partners)
	}
}
