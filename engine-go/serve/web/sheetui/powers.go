package sheetui

import (
	"sort"
	"strings"

	"t20engine/app/character"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/search"
	"t20engine/domain/sheet"
)

// A aba PODERES como dado.
//
// UMA lista, a da mesa, e nenhum modo de edição: escolher poder acontece uma vez
// por nível e mora num DIÁLOGO. O que fica na tela é o que a mesa usa.
//
// AÇÕES são o que se ativa: instantâneos e posturas. Elas vêm ordenadas com a
// postura ATIVA primeiro — é a que a pessoa vai querer encerrar — e depois por
// PM crescente, com o custo variável por último.
//
// PASSIVAS ficam recolhidas atrás de "mostrar (N)": elas já entram nos números
// da ficha, então na mesa são referência e não ação. A exceção que aparece com o
// bloco fechado é a passiva de GATILHO com o gatilho no ar — ela está fazendo
// efeito AGORA e sumir seria mentir.

// powersPanel é a aba Poderes pronta para desenhar.
type powersPanel struct {
	Actions  []powerRow
	Passives []powerRow
	// LiveTriggers são as passivas de gatilho com o gatilho ATIVO, para a linha
	// que aparece com o bloco recolhido.
	LiveTriggers []powerRow
	// Results é a busca plana por nome; vazia quando ninguém digitou nada.
	Results []powerRow
	Search  string
	// Total é quantos poderes o personagem tem, antes de qualquer filtro.
	Total int
	// IsCaster decide a frase de "nenhuma ação": quem conjura é mandado para a
	// aba Magias, e quem não conjura não é — mandá-lo a uma aba vazia seria pior
	// que não dizer nada.
	IsCaster bool
}

// powerRow é um poder na tela.
type powerRow struct {
	// Ally é o uso com um aliado como alvo, ao lado do comum (a Caridade, p83); nulo quando não há.
	Ally   *allyUse
	ID     string
	Name   string
	Source string
	Detail string
	// Requires é o pré-requisito por extenso, vazio quando não há.
	Requires string
	Page     int
	// Kind é `instant`, `stance`, `passive`, `triggered-passive` ou "" para o
	// poder que não tem entrada no registro de ativações.
	Kind  string
	Glyph string
	// Cost é "LIVRE · 1 PM" — a ação que o uso consome e o que ele custa.
	Cost string
	// Action é a chave CRUA do catálogo (`padrao`, `livre`, `reacao`…), e ela
	// existe para quem AGRUPA: a superfície de Ações põe cada linha no custo que
	// ela paga, e ler isso do `Cost` já escrito seria um analisador de texto de
	// tela — o rótulo muda, o grupo muda junto, e em silêncio.
	Action string
	// SortPM é o custo para ORDENAR as Ações, lido do verbete pela mesma razão do
	// `Action`: desmontar o `Cost` lia o "2+" da Fúria como zero.
	SortPM int
	// Limit é o crachá do limite: "1/cena", "1/dia" ou "1/rodada". Cobrado só
	// nos dois primeiros; ver `book.ChargedScope`.
	Limit string
	// Spent é "usado 1/1 cena", e só existe para o limite que a ficha cobra.
	Spent string
	// Can e Why são a decisão de usar AGORA e a razão da recusa.
	Can bool
	Why string
	// Stance é o estado da postura, quando a linha é uma.
	Stance *stanceState
	// Degrees são os degraus de USO do instantâneo que os vende (a Marca da
	// Presa), e InEffect o que a concessão dele dá agora ("+1d12"), quando em
	// curso. Ver `powers_degrees.go`.
	Degrees  *useDegrees
	InEffect string
	Command  string
	// Notes são os avisos do que muda este poder sem mudar número, com o nome de quem muda: o item empunhado
	// ("alcance dobrado (Tambor das Profundezas)", `book.ActivationHeld`), o acréscimo que a ficha tem ("alcance
	// curto e 2d6+1 PV por PM (Virtude Paladinesca: Compaixão)", `book.ActivationRidden`) e a arma que a
	// declaração pede (`declarationWarning`).
	Notes []string
	// Declares é a flag que usar este poder liga, quando ele é uma declaração (o Estilo de Duas Armas), e
	// Declared diz se ela está em curso. Ver `powers_declarations.go`.
	Declares string
	Declared bool
	// Partners são os parceiros que o poder dá — ver `powers_partners.go`.
	Partners []partnerLine
	// HPCost é o dado do custo em PV do Usar ("1d6", a forma guardiã do Homúnculo, p69), vazio quando não há: o
	// gesto rola, ou leva o total que a mesa rolou na mão.
	HPCost string
	// Income é a renda que o gesto Receber soma ao dinheiro (o Título, p55 e p80), já com o nível na classe; zero
	// quando o poder não tem. Balance é o saldo da ficha, escrito ("280" ou "35,4"), que a folha diz junto da renda
	// para o toque se ver na hora: não há contador, e um segundo toque por engano se nota pelo número.
	Income  int
	Balance string
}

// stanceState é o que a tela precisa saber de uma postura.
type stanceState struct {
	Flag string
	// Active diz se ela está EM CURSO — o que troca o botão de Ativar para
	// Encerrar.
	Active bool
	// MaxSteps são os degraus que o nível na classe concede. Zero quer dizer
	// custo fixo, e aí a ativação é de um toque só, sem diálogo.
	MaxSteps int
	BasePm   int
	StepPm   int
	// Prices é o custo de entrar com cada contagem de degraus, de zero ao teto, pelas regras de custo da ficha: a
	// prévia do diálogo lê daqui, e não refaz a conta no navegador.
	Prices []int
	// StepLabel é o que cada degrau compra ("+1 no bônus de Fúria").
	StepLabel string
	// BaseBonus é o bônus do degrau ZERO — o +2 da Fúria, o +1 da Inspiração —,
	// e é com ele que o contador fala a língua do livro. Zero na postura que não
	// move número; ver `book.StanceBaseBonus`.
	BaseBonus int
	// Bonus é o que a postura está dando AGORA: a base mais os degraus pagos.
	// Só faz sentido com ela em curso, e é o número pelo qual a mesa a chama.
	Bonus int
	// BonusNote avisa que um poder vai MULTIPLICAR este bônus depois da conta —
	// hoje só a Fúria Titânica (p42). Vazio para quem não tem; ver
	// `stanceBonusNote`.
	BonusNote string
}

// powersPanelOf monta a aba.
func (s Scene) powersPanelOf(dto sheet.CharacterDTO, query string) powersPanel {
	panel := powersPanel{Search: query, IsCaster: len(casterClassesOf(dto)) > 0}
	rows := s.powerRowsOf(dto)
	panel.Total = len(rows)
	// AS LISTAS SÃO SEMPRE AS INTEIRAS, com ou sem busca: a postura e a declaração em
	// vigor tiram delas o texto do poder, e as Ações as leem. A busca só ACRESCENTA o
	// resultado, que a aba Poderes desenha no lugar das listas.
	panel.Actions, panel.Passives = separadasPorUso(rows)
	panel.LiveTriggers = airTriggers(panel.Passives)
	if term := search.Fold(strings.TrimSpace(query)); term != "" {
		panel.Results = filtradasPorNome(rows, term)
	}
	return panel
}

// powerRowsOf traduz o acervo em linhas de tela, resolvendo a ativação de cada
// poder e o estado de jogo dele.
func (s Scene) powerRowsOf(dto sheet.CharacterDTO) []powerRow {
	gate := character.UseGateOf(dto)
	stances := paidStances(dto)
	partners := partnerLinesByHome(partnersOf(dto))
	rows := []powerRow{}
	for _, power := range ownedPowersOf(dto) {
		row := powerRowFor(dto, power, gate, stances)
		row.Partners = partners[power.ID]
		rows = append(rows, row)
	}
	return stanceRepeatedSem(rows)
}

func powerRowFor(
	dto sheet.CharacterDTO, power ownedPower, gate character.UseGate, stances map[string]int,
) powerRow {
	row := powerRow{
		ID: power.ID, Name: power.Name, Source: shortSource(power.Source),
		Detail: power.Detail, Requires: book.PowerRequirements(power.ID), Page: power.Page, Glyph: "BookOpen", Command: power.ID,
	}
	spec := book.ActivationOf(power.ID, power.Name)
	if spec == nil {
		return row
	}
	// O PODER COMO ELE FICA NA MÃO DE QUEM O USA: o item empunhado muda a ação (o Alaúde Élfico) ou deixa um
	// aviso na linha (o Tambor das Profundezas), p158.
	held, notes := book.ActivationHeld(*spec, dto.WieldedCatalogIDs())
	// E COMO OS ACRÉSCIMOS QUE A FICHA TEM O DEIXAM: a Compaixão troca o que o degrau da Cura pelas Mãos compra
	// e avisa o alcance curto (p83).
	ridden, riderNotes := book.ActivationRidden(held, character.RidersOf(dto, held))
	spec, row.Notes = &ridden, append(notes, riderNotes...)
	row.ID, row.Command = spec.ID, spec.ID
	row.Kind, row.Glyph = spec.Kind, activationGlyph(spec.Kind)
	// O NOME DA AÇÃO é o da ATIVAÇÃO, e não o da linha do catálogo.
	//
	// "Inspiração +1" a "+5" são cinco linhas de classe e UMA postura na mesa: o
	// número no fim é o degrau, e ele é justamente o que se escolhe ao entrar.
	// Manter o sufixo daria um botão "Ativar Inspiração +1" que ativa qualquer
	// degrau — a tela prometeria uma escolha que o gesto não faz.
	if spec.Kind == "stance" || spec.Kind == "instant" {
		row.Name = spec.Name
	}
	// A PÁGINA É A DO PODER DA FICHA, e a da ativação só a substitui quando ele não tem (o benefício de origem): uma
	// ativação serve a mais de um poder — a Esquiva Sobrenatural do bárbaro, p42, e a do ladino, p74.
	if row.Page == 0 {
		row.Page = spec.BookPage
	}
	if flag := book.DeclaredFlag(*spec); flag != "" && !declarationOf(&row, dto, flag) {
		return row
	}
	row.Limit = limitBadge(*spec)
	// A POSTURA É RESOLVIDA ANTES DO PREÇO, e a ordem é a correção: o `+` do
	// "2+ PM" é sobre ESTE personagem, e quem sabe se ele tem degrau a comprar é
	// o estado da postura.
	if spec.Kind == "stance" {
		row.Stance = stanceStateFor(dto, *spec, stances, gate)
	}
	row.Degrees = useDegreesFor(dto, *spec, gate)
	row.Ally = allyUseFor(*spec, gate)
	if spec.HPCost != nil {
		row.HPCost = spec.HPCost.Dice
	}
	if row.Income = character.IncomeOf(dto, *spec); row.Income > 0 {
		row.Balance = sheet.WithComma(dto.Tibar)
	}
	row.InEffect = grantInEffect(dto, *spec)
	row.Cost, row.Action = writtenCost(*spec, row.Stance, gate.CostRules()), spec.Action
	row.SortPM = sortCost(*spec)
	if scope := book.ChargedScope(*spec); scope != "" {
		row.Spent = writtenSpent(scope, gate.Used(*spec))
	}
	_, row.Why = gate.Decide(*spec, book.Use{})
	row.Can = row.Why == ""
	return row
}

// stanceStateFor resolve a flag, os degraus do nível e se ela está em curso.
func stanceStateFor(
	dto sheet.CharacterDTO, spec book.Activation, stances map[string]int, gate character.UseGate,
) *stanceState {
	flag := stanceFlag(spec)
	if flag == "" {
		return nil
	}
	steps, active := stances[flag]
	state := &stanceState{
		Flag: flag, Active: active, Bonus: book.StanceBonusInEffect(flag, steps),
		BasePm: book.UsePrice(spec, gate.CostRules(), book.Use{}), BaseBonus: book.StanceBaseBonus(flag),
		BonusNote: stanceBonusNote(dto, spec.ID),
	}
	if spec.Scaling != nil {
		state.StepPm = spec.Scaling.StepPm
		state.StepLabel = spec.Scaling.StepLabel
		state.MaxSteps = gate.MaxSteps(spec)
	}
	state.Prices = book.UsePrices(spec, gate.CostRules(), state.MaxSteps, false)
	return state
}

// stanceFlag acha a flag que a postura acende.
//
// Ela sai do CATÁLOGO — a postura não declara a própria flag, e derivá-la do id
// acertaria as duas de hoje e erraria calado na terceira.
func stanceFlag(spec book.Activation) string {
	for flag, stance := range book.StancesFromCatalog() {
		if stance.Name == spec.Name {
			return flag
		}
	}
	return ""
}

// limitBadge é o que a TELA escreve do limite: "1/cena", "1/dia", "1/rodada", ou "".
//
// Ele ficou na cena quando as regras de ativação subiram para o `domain/book`
// (ALE-351), e a linha entre os dois é a mesma do guia: o `book.ChargedScope`
// decide o que a ficha COBRA, este escreve o que a pessoa LÊ. O "1/rodada" sai
// como crachá e não é cobrado — a mesma entrada, duas respostas.
func limitBadge(spec book.Activation) string {
	if spec.Uses == nil {
		return ""
	}
	switch *spec.Uses {
	case "cena":
		return "1/cena"
	case "dia":
		return "1/dia"
	case "rodada":
		return "1/rodada"
	}
	return ""
}

// paidStances são as posturas com pagamento registrado, e com QUANTOS DEGRAUS
// cada uma pagou.
//
// Os degraus vêm junto porque a tela diz o bônus EM CURSO, e ele é base mais
// degraus: a presença da flag responde "está em pé?", e o valor responde "em
// pé valendo quanto?". Um `map[string]bool` responderia só a primeira.
func paidStances(dto sheet.CharacterDTO) map[string]int {
	outside := map[string]int{}
	for _, p := range dto.Stances {
		outside[p.Flag] = int(p.Steps)
	}
	return outside
}

// stanceRepeatedSem junta os DEGRAUS numa linha só.
//
// "Inspiração +1" até "+5" são cinco linhas do catálogo e UMA postura na mesa —
// mostrar as cinco daria cinco botões de Ativar para a mesma coisa. A
// declaração junta pela FLAG: a Ambidestria do guerreiro e a do caçador são dois
// poderes para o mesmo Usar.
func stanceRepeatedSem(rows []powerRow) []powerRow {
	seen := map[string]bool{}
	outside := []powerRow{}
	for _, row := range rows {
		if row.Kind == "stance" || row.Kind == "instant" {
			key := row.ID
			if row.Declares != "" {
				key = engine.FlagGroupID(row.Declares)
			}
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		outside = append(outside, row)
	}
	return outside
}

// separadasPorUso parte as linhas nas duas seções e ordena as ações.
func separadasPorUso(rows []powerRow) (actions, passives []powerRow) {
	for _, row := range rows {
		if row.Kind == "instant" || row.Kind == "stance" {
			actions = append(actions, row)
			continue
		}
		passives = append(passives, row)
	}
	sort.SliceStable(actions, func(a, b int) bool {
		if activeOne(actions[a]) != activeOne(actions[b]) {
			return activeOne(actions[a])
		}
		return actions[a].SortPM < actions[b].SortPM
	})
	return actions, passives
}

func activeOne(row powerRow) bool {
	return row.Stance != nil && row.Stance.Active
}

// sortCost é o custo do verbete para ordenar: a postura pelo preço de entrada, o resto
// pelo PM da ativação. O custo variável vai para o FIM, e é por isso que ele vira um
// número grande em vez de ganhar um caso próprio.
func sortCost(spec book.Activation) int {
	switch {
	case spec.Kind == "stance":
		return book.ScaledCost(spec, 0)
	case book.CostIsVariable(spec):
		return 999
	default:
		return book.ActivationPm(spec)
	}
}

// airTriggers são as passivas de gatilho que estão fazendo efeito agora.
func airTriggers(passives []powerRow) []powerRow {
	outside := []powerRow{}
	for _, row := range passives {
		if row.Kind == "triggered-passive" && row.Can {
			outside = append(outside, row)
		}
	}
	return outside
}

func filtradasPorNome(rows []powerRow, term string) []powerRow {
	outside := []powerRow{}
	for _, row := range rows {
		if strings.Contains(search.Fold(row.Name), term) {
			outside = append(outside, row)
		}
	}
	return outside
}
