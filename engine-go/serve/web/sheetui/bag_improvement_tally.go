package sheetui

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/serve/web/ui"
)

// A CONTA do diálogo de melhorias: as vagas (p164) e o preço a mais. Ela é feita só AQUI, e o diálogo a recebe em SINAL: ao
// abrir, no gesto que abre; a cada escolha, pela rota da conta. Em sinal, e não em HTML, porque a ficha se redesenha com o
// diálogo aberto quando o mestre mexe nela, e o redesenho traria a conta do que está gravado, e não a do que se escolheu.

type improvementTally struct {
	Slots string
	Price string
	// Full diz que as quatro vagas estão tomadas, e trava o que passaria delas. A recusa é da decisão
	// (`book.FitsImprovementCount`); isto é a tela não oferecer o que ela recusaria.
	Full bool
}

// tallyOf é a conta do item com estas melhorias e este material.
//
// O preço das melhorias é pelo número delas (Tabela 3-7, p164), e o material conta como uma e ainda soma o seu (p166). O que o
// verbete já traz está no preço dele e só empurra a conta para a linha seguinte da tabela. A melhoria da mesa ocupa vaga e não
// entra no preço: quem diz quanto ela custa é o mestre.
func tallyOf(sheet itemSheet, improvements []string, material string) improvementTally {
	taken, priced, tibar := sheet.BuiltInSlots, sheet.BuiltInSlots, 0
	for _, id := range improvements {
		taken++
		if !strings.HasPrefix(id, engine.TableImprovementPrefix) {
			priced++
		}
	}
	if material != "" {
		taken++
		priced++
	}
	for _, choice := range sheet.Materials {
		if choice.ID == material {
			tibar = choice.Tibar
		}
	}
	tibar += book.ImprovementsPrice(priced) - book.ImprovementsPrice(sheet.BuiltInSlots)
	return improvementTally{
		Slots: strconv.Itoa(taken) + improvementsOfMax(sheet),
		Price: "Preço a mais no item: T$ " + strconv.Itoa(tibar),
		Full:  taken >= book.MaxItemImprovements,
	}
}

// savedTally é a conta do que o item tem gravado.
func savedTally(sheet itemSheet) improvementTally {
	return tallyOf(sheet, activeImprovements(sheet), chosenMaterial(sheet))
}

// sheetImprovementTally responde a conta do que está escolhido no diálogo agora. Não grava nada.
func (s Scene) sheetImprovementTally(w http.ResponseWriter, r *http.Request) {
	id, ok := uRLCharacter(w, r)
	if !ok {
		return
	}
	signals := s.sheetSignals(r)
	view, status, err := s.Load(r.Context(), s.deps.CurrentUserID(r), id, "bag", signals.term(), signals)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	for _, sheet := range view.Bag.Sheets {
		if sheet.Command != chi.URLParam(r, "item") {
			continue
		}
		tally := tallyOf(sheet, signals.ItemImprovements, signals.ItemMaterial)
		_ = datastar.NewSSE(w, r).MarshalAndPatchSignals(ui.SignalPatch{}.
			Text("improvement_slots", tally.Slots).Text("improvement_price", tally.Price).Flag("improvement_full", tally.Full))
		return
	}
	http.Error(w, "o item não está nesta ficha", http.StatusNotFound)
}
