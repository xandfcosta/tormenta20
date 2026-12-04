package catalog_test

import (
	"encoding/json"
	"strings"
	"testing"

	"t20engine/domain/catalog"
	"t20engine/domain/catalog/transcript"
)

// UMA ORIGEM, UM VERBETE. O que o livro imprime (página, itens iniciais, a especialização do Ofício) e os
// benefícios que a ficha aplica moram no mesmo verbete de `transcript.Origins`. Uma segunda lista com a
// transcrição é uma segunda cópia para divergir — e ela divergiu, sem erro em lugar nenhum. O que confere o
// verbete contra a página é o `cmd/audit/origins`, que precisa do PDF.
func TestEveryOriginCarriesWhatTheBookPrintsInItsOnlyEntry(t *testing.T) {
	if _, ok := catalog.Resource("origins-source"); ok {
		t.Error("o recurso `origins-source` voltou: a transcrição da origem mora no verbete de `origins`, e uma " +
			"segunda lista é uma segunda cópia para divergir")
	}
	if len(transcript.Origins) != 35 {
		t.Fatalf("%d origens; o livro tem 35, e o caso não mediria nada", len(transcript.Origins))
	}
	specialties := 0
	for _, origin := range transcript.Origins {
		if origin.BookPage < 85 || origin.BookPage > 95 {
			t.Errorf("%s está na página %d, e as origens moram nas p85-95", origin.ID, origin.BookPage)
		}
		if len(origin.StartingItems) == 0 {
			t.Errorf("%s não traz os itens iniciais: toda origem do livro imprime a linha `Itens.`", origin.ID)
		}
		for _, benefit := range origin.Benefits {
			if benefit.Specialty != "" {
				specialties++
			}
		}
	}
	// O CONTROLE: quatro origens imprimem o Ofício com especialização (Assistente de Laboratório, Fazendeiro,
	// Minerador e Taverneiro), e é só o verbete que a guarda.
	if specialties != 4 {
		t.Errorf("%d benefícios com especialização; o livro imprime quatro Ofícios com ela", specialties)
	}
}

// A ORIGEM SEM PERÍCIA A OFERECER é o Amnésico, e ele é UM.
//
// O livro não dá lista de benefícios a ele: "em vez de dois benefícios de uma
// lista, você recebe uma perícia e um poder escolhidos pelo mestre" (p86). É a
// única origem sem benefício de perícia de propósito, e é por isso que ela é
// nomeada aqui.
//
// A lista é de PERMITIDOS e não de proibidos: o que reprova é uma origem
// DESCONHECIDA aparecer sem perícia, que é a cara de uma transcrição que perdeu a
// linha de benefícios — e, sem este caso, a perda seria silenciosa, porque uma
// lista vazia é um literal perfeitamente válido. Uma lista de proibidos subcontaria
// sem nem ter denominador para denunciar a subcontagem.
func TestOnlyTheAmnesicOriginHasNoExpertiseToOffer(t *testing.T) {
	const withoutExpertise = "amnesico"
	empty := 0
	for _, origin := range transcript.Origins {
		offersExpertise := false
		for _, benefit := range origin.Benefits {
			if benefit.Kind == "pericia" {
				offersExpertise = true
			}
		}
		if offersExpertise {
			continue
		}
		empty++
		if origin.ID != withoutExpertise {
			t.Errorf("%s não oferece perícia nenhuma, e a única origem do livro assim é "+
				"%q. Confira a linha `Benefícios.` na página %d: ou a transcrição "+
				"perdeu as perícias, ou esta origem é uma segunda exceção e o nome "+
				"dela entra neste caso", origin.ID, withoutExpertise, origin.BookPage)
			continue
		}
		if !origin.GMDriven {
			t.Errorf("%q deixou de ser `gmDriven`, e é esse campo que registra que os "+
				"benefícios dele são escolhidos pelo mestre (p86)", withoutExpertise)
		}
	}
	if empty != 1 {
		t.Errorf("%d origens sem perícia, e o esperado é exatamente 1 (%q). Se o "+
			"Amnésico ganhou perícias, tire-o deste caso", empty, withoutExpertise)
	}
}

// O PODER ÚNICO DE CADA ORIGEM ACHA A ATIVAÇÃO DELE, e o elo é o NOME.
//
// O `activations.json` também fala das origens, e é dele que saem a ação, o custo em PM e o limite de usos que
// o cartão da ficha mostra. O `book.ActivationOf` procura
// primeiro pelo id e depois pelo NOME — e o id do poder único (`origin-<slug>-
// unique`) nunca está lá, então quem resolve é sempre o nome.
//
// Isso faz de um renome de poder único um elo que se rompe em SILÊNCIO: a
// entrada continua no arquivo, a busca devolve `nil`, e o cartão perde a ação e
// o custo sem erro nenhum. A ALE-405 achou a entrada `origin.trabalhador.
// atletico` chamada "Atlético" — o nome do poder GERAL que a origem concede, e
// não o do poder exclusivo dela, que é "Esforçado" (p95).
func TestEveryOriginUniquePowerFindsItsActivation(t *testing.T) {
	bruto, ok := catalog.Resource("activations")
	if !ok {
		t.Fatal("catálogo de ativações ausente")
	}
	var ativacoes []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(bruto, &ativacoes); err != nil {
		t.Fatalf("activations: %v", err)
	}
	porNome := make(map[string]string, len(ativacoes))
	for _, ativacao := range ativacoes {
		porNome[ativacao.Name] = ativacao.ID
	}
	resolvidos := 0
	for _, origem := range transcript.Origins {
		slug, nome := origem.ID, origem.UniquePower.Name
		id, achou := porNome[nome]
		if !achou {
			t.Errorf("%s: o poder único %q não acha ativação nenhuma pelo nome, e é "+
				"pelo nome que o `book.ActivationOf` o resolve. O cartão da ficha "+
				"perde a ação e o custo em PM, calado — procure em activations.json a "+
				"entrada `origin.%s.*` e confira o `name` dela", slug, nome, slug)
			continue
		}
		resolvidos++
		// A entrada pode ter QUALQUER nome e ainda assim ser achada; o que a
		// prende a esta origem é o prefixo do id. Sem esta linha, o poder único
		// de uma origem poderia resolver para a ativação de outra.
		if !strings.HasPrefix(id, "origin."+slug+".") {
			t.Errorf("%s: o poder único %q resolve para a ativação %q, que é de outro "+
				"dono — a ficha mostraria a ação e o custo errados", slug, nome, id)
		}
	}
	if resolvidos != len(transcript.Origins) {
		t.Errorf("%d dos %d poderes únicos resolveram", resolvidos, len(transcript.Origins))
	}
}
