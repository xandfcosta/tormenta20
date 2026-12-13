package table

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/starfederation/datastar-go/datastar"

	"t20engine/app/character"
	"t20engine/app/initiative"
	"t20engine/domain/book"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// A ENTREGA, na página do Grupo: o mestre põe um item do livro na mochila de um personagem, com as
// melhorias da mesa que cabem nele. A regra e a recusa são do `character.Plays.DeliverItem`; aqui mora
// o diálogo.
//
// # O que é remendado, e o que não é
//
// A BUSCA e o NOME são campos de escrever, e moram FORA das regiões que o servidor redesenha: um campo
// remendado no meio da digitação perderia o que o mestre escreve. O servidor redesenha o que o navegador
// não sabe montar sozinho — a lista de achados, o item escolhido, as melhorias que cabem nele, a prévia
// e a recusa. Por isso o personagem viaja num SINAL (`delivery_character`) e não num endereço escrito
// no HTML: os campos fixos postam para quem o diálogo abriu agora.

// deliveryResultsShown é quantos achados a busca mostra. O catálogo tem centenas de itens, e a lista
// curta pede uma busca melhor em vez de rolar.
const deliveryResultsShown = 12

// deliverySignals são os sinais do diálogo. A lista nunca é nula: o Datastar a leria como `null`.
type deliverySignals struct {
	Search       string   `json:"delivery_search"`
	Item         string   `json:"delivery_item"`
	Name         string   `json:"delivery_name"`
	Improvements []string `json:"delivery_improvements"`
}

func readDeliverySignals(r *http.Request) (deliverySignals, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<16)
	var signals deliverySignals
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return deliverySignals{}, fmt.Errorf("não entendi o pedido da entrega: %v", err)
	}
	if signals.Improvements == nil {
		signals.Improvements = []string{}
	}
	return signals, nil
}

// deliveryGate é a trava dos três caminhos: o mestre desta sessão, e um personagem desta campanha.
func (s Scene) deliveryGate(w http.ResponseWriter, r *http.Request) (commandCtx, *initiative.Combatant, bool) {
	c, ok := s.tableGm(w, r)
	if !ok {
		return commandCtx{}, nil, false
	}
	member, err := castMemberOf(s, c)
	if err != nil {
		s.patchDelivery(w, r, deliveryView{Refusal: err.Error()}, nil)
		return commandCtx{}, nil, false
	}
	return c, member, true
}

// clearedDeliverySignals são os sinais do diálogo em branco, na abertura e depois de um acerto.
func clearedDeliverySignals() ui.SignalPatch {
	return ui.SignalPatch{}.
		Text("delivery_search", "").Text("delivery_item", "").Text("delivery_name", "").
		List("delivery_improvements", nil)
}

// openDelivery abre o diálogo em branco para o personagem do caminho.
func (s Scene) openDelivery(w http.ResponseWriter, r *http.Request) {
	c, member, ok := s.deliveryGate(w, r)
	if !ok {
		return
	}
	blank := deliverySignals{Improvements: []string{}}
	v, err := s.deliveryViewOf(c, member, blank)
	if err != nil {
		failDelivery(w, err)
		return
	}
	signals := clearedDeliverySignals()
	signals.Number("delivery_character", int(member.CharacterID))
	s.patchDelivery(w, r, v, signals)
}

// draftDelivery redesenha o diálogo com o que o mestre mudou. `?melhoria=` liga ou desliga uma melhoria
// — o Datastar não tira um item de uma lista sozinho —, e a melhoria que deixou de caber (o item mudou)
// sai da lista.
func (s Scene) draftDelivery(w http.ResponseWriter, r *http.Request) {
	c, member, ok := s.deliveryGate(w, r)
	if !ok {
		return
	}
	signals, err := readDeliverySignals(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if toggled := r.URL.Query().Get("melhoria"); toggled != "" {
		signals.Improvements = toggledImprovement(signals.Improvements, toggled)
	}
	v, err := s.deliveryViewOf(c, member, signals)
	if err != nil {
		failDelivery(w, err)
		return
	}
	s.patchDelivery(w, r, v, ui.SignalPatch{}.List("delivery_improvements", v.chosenImprovements()))
}

// saveDelivery entrega. A recusa volta DENTRO do diálogo, com o que o mestre escolheu; o acerto o devolve
// em branco, com a frase do que foi para onde — o mestre costuma entregar mais de uma coisa.
func (s Scene) saveDelivery(w http.ResponseWriter, r *http.Request) {
	c, member, ok := s.deliveryGate(w, r)
	if !ok {
		return
	}
	signals, err := readDeliverySignals(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	delivered, err := s.plays.DeliverItem(r.Context(), member.CharacterID, character.Delivery{
		CatalogID: signals.Item, Name: signals.Name, Improvements: signals.Improvements,
	})
	var refusal character.DeliveryRefusal
	if errors.As(err, &refusal) {
		v, viewErr := s.deliveryViewOf(c, member, signals)
		if viewErr != nil {
			failDelivery(w, viewErr)
			return
		}
		v.Refusal = refusal.Reason
		s.patchDelivery(w, r, v, nil)
		return
	}
	if err != nil {
		failDelivery(w, err)
		return
	}
	s.deps.CharacterChanged(r.Context(), member.CharacterID)
	blank := deliverySignals{Improvements: []string{}}
	v, err := s.deliveryViewOf(c, member, blank)
	if err != nil {
		failDelivery(w, err)
		return
	}
	v.Delivered = delivered + " foi para a mochila de " + member.Name + "."
	s.patchDelivery(w, r, v, clearedDeliverySignals())
}

// failDelivery é o erro que não é recusa — o banco. Ele sai como o resto da Mesa sai: um 500 com a causa.
func failDelivery(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func (s Scene) patchDelivery(w http.ResponseWriter, r *http.Request, v deliveryView, signals ui.SignalPatch) {
	sse := datastar.NewSSE(w, r)
	if len(signals) > 0 {
		_ = sse.MarshalAndPatchSignals(signals)
	}
	fragment, err := ui.RenderFragment(r.Context(), deliveryParts(v))
	if err != nil {
		return
	}
	_ = sse.PatchElements(fragment)
}

func toggledImprovement(chosen []string, id string) []string {
	if slices.Contains(chosen, id) {
		return slices.DeleteFunc(slices.Clone(chosen), func(other string) bool { return other == id })
	}
	return append(slices.Clone(chosen), id)
}

// deliveryView é o diálogo desenhado. `Results` só tem linhas enquanto não há item escolhido.
type deliveryView struct {
	Base         string
	Character    string
	Search       string
	Results      []deliveryItemRow
	More         int
	Item         *deliveryItemRow
	Improvements []deliveryImprovement
	// TakesNone diz que o item escolhido não recebe melhoria nenhuma: a poção, o cavalo.
	TakesNone bool
	Preview   string
	Refusal   string
	Delivered string
}

type deliveryItemRow struct {
	ID, Name, Meta string
	// Tag marca o que o jogador não acha na ficha: o mágico e o artefato, que só o mestre entrega.
	Tag string
}

type deliveryImprovement struct {
	ID, Name, Effect string
	Active           bool
}

func (v deliveryView) chosenImprovements() []string {
	ids := []string{}
	for _, improvement := range v.Improvements {
		if improvement.Active {
			ids = append(ids, improvement.ID)
		}
	}
	return ids
}

func (s Scene) deliveryViewOf(c commandCtx, member *initiative.Combatant, signals deliverySignals) (deliveryView, error) {
	v := deliveryView{
		Base:      fmt.Sprintf("%s/elenco/%d/entrega", routes.Session(c.CampaignID, c.SessionID), member.CharacterID),
		Character: member.Name, Search: strings.TrimSpace(signals.Search),
	}
	catalog := book.ItemByID(signals.Item)
	if catalog == nil {
		v.Results, v.More = deliveryResults(v.Search)
		return v, nil
	}
	row := deliveryRowOf(*catalog)
	v.Item = &row
	v.TakesNone = !catalog.TakesImprovements()
	offered, err := s.plays.DeliveryImprovements(c.R.Context(), member.CharacterID, catalog.ID)
	if err != nil {
		return deliveryView{}, err
	}
	written := []string{}
	for _, improvement := range offered {
		active := slices.Contains(signals.Improvements, improvement.ID)
		effect := book.WrittenSum(improvement.Effect)
		v.Improvements = append(v.Improvements, deliveryImprovement{ID: improvement.ID, Name: improvement.Name, Effect: effect, Active: active})
		if active {
			written = append(written, improvement.Name+" ("+effect+")")
		}
	}
	v.Preview = deliveryPreview(*catalog, signals.Name, written)
	return v, nil
}

func deliveryResults(search string) ([]deliveryItemRow, int) {
	if search == "" {
		return nil, 0
	}
	found := book.CarriedItemsMatching(search)
	rows := []deliveryItemRow{}
	for _, entry := range found[:min(len(found), deliveryResultsShown)] {
		rows = append(rows, deliveryRowOf(entry))
	}
	return rows, len(found) - len(rows)
}

func deliveryRowOf(entry book.Item) deliveryItemRow {
	row := deliveryItemRow{ID: entry.ID, Name: entry.Name, Meta: book.CategoryName(entry.Category) + " · p" + strconv.Itoa(entry.BookPage)}
	switch {
	case entry.Artifact:
		row.Tag = "Artefato"
	case entry.MasterOnly():
		row.Tag = "Mágico"
	}
	return row
}

// deliveryPreview é a frase de como o item chega: "Espada do Barão (Espada longa), com Lâmina do Barão
// (+1 em Luta). Chega guardado."
func deliveryPreview(catalog book.Item, asked string, improvements []string) string {
	name := strings.TrimSpace(asked)
	line := catalog.Name
	if name != "" && name != catalog.Name {
		line = name + " (" + catalog.Name + ")"
	}
	if len(improvements) > 0 {
		line += ", com " + strings.Join(improvements, ", ")
	}
	return line + ". Chega guardado: quem o empunha ou veste é o jogador."
}

// deliveryOpens é o presente da linha do Grupo: limpa o que a entrega anterior deixou, abre o diálogo e
// pede o formulário do personagem.
func deliveryOpens(v View, m Member) string {
	return fmt.Sprintf("document.getElementById('delivery-item').replaceChildren(); document.getElementById('delivery-extras').replaceChildren(); "+
		"document.getElementById('delivery-dialog').showModal(); @post('%s/elenco/%d/entrega/editor')", v.SessionBase(), m.CharacterID)
}

// deliveryPost é o gesto dos campos fixos do diálogo: o personagem é o do sinal, o que o diálogo abriu.
func deliveryPost(v View, verb string) string {
	return fmt.Sprintf("@post('%s/elenco/' + $delivery_character + '/entrega/%s')", v.SessionBase(), verb)
}
