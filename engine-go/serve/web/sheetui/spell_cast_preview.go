package sheetui

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/serve/web/ui"
)

// A PRÉVIA DA CONJURAÇÃO NA FOLHA: o dado que ela rola (ver GLOSSARY, **dado da magia**) e o PM que ela cobra. Quem faz as
// contas é o servidor, as mesmas da conjuração: a folha nasce com a magia sem aprimoramento, e a cada toque numa escolha a
// resposta reescreve o que ela diz (decisão do dono, no lugar de uma segunda conta em expressão, que não via os poderes). A
// resposta vem em SINAL, e não em HTML, pela razão da conta das melhorias: a ficha se redesenha com a folha aberta quando o
// mestre mexe nela, e o redesenho traria a magia sem as escolhas.

// castPreview é o que a folha anuncia de uma conjuração.
type castPreview struct {
	Roll spellRollPreview
	// Cost é o PM que o servidor cobraria, já com os cortes da ficha, vazio na escolha que ele recusaria.
	Cost string
	// Help é o que se diz do dado, ou por que a escolha não vale.
	Help string
}

// castPreviewOf é a prévia da conjuração com estas escolhas. A combinação que o livro não aceita não tem preço: a folha diz
// a recusa e põe um traço no custo, em vez de sugerir um número para o que não se pode conjurar (decisão do dono).
func castPreviewOf(dto sheet.CharacterDTO, powers sheet.SpellRollPowers, effects engine.ItemEffects, onSheet sheet.SpellOnTheSheet, picks sheet.CastPicks) castPreview {
	preview := castPreview{Roll: spellRollPreviewOf(dto, powers, onSheet, picks)}
	preview.Help = preview.Roll.Help
	pm, err := sheet.PmBeforeTheCast(dto, effects, onSheet, picks)
	if err != nil {
		preview.Help = capitalized(err.Error())
		return preview
	}
	preview.Cost = strconv.Itoa(pm)
	return preview
}

// castPreviewSheet é a prévia na folha de uma magia: a de antes de qualquer escolha, e as linhas que a resposta reescreve.
type castPreviewSheet struct {
	Spell string
	Name  string
	Bare  castPreview
	// Rolls diz que a magia rola ao ser conjurada: só ela tem as linhas do dado.
	Rolls bool
	// Asks diz que há escolha que muda a conjuração, e a folha pergunta a cada toque.
	Asks bool
}

func castPreviewSheetOf(dto sheet.CharacterDTO, powers sheet.SpellRollPowers, effects engine.ItemEffects, onSheet sheet.SpellOnTheSheet, catalysts []catalystChoice) castPreviewSheet {
	return castPreviewSheet{
		Spell: onSheet.Spell.ID, Name: onSheet.Spell.Name,
		Bare:  castPreviewOf(dto, powers, effects, onSheet, sheet.CastPicks{}),
		Rolls: len(onSheet.Spell.Rolls) > 0,
		Asks:  len(onSheet.Spell.Augments)+len(onSheet.PowerAugments)+len(spendable(catalysts)) > 0,
	}
}

// Rows são as posições que a folha desenha: todas quando ela pergunta, porque a resposta pode trazer mais parcelas.
func (s castPreviewSheet) Rows() []int {
	count := len(s.Bare.Roll.Parts)
	if s.Rolls && s.Asks {
		count = spellHandFields
	}
	rows := make([]int, count)
	for i := range rows {
		rows[i] = i + 1
	}
	return rows
}

func (s castPreviewSheet) part(row int) spellRollPart {
	if row > len(s.Bare.Roll.Parts) {
		return spellRollPart{}
	}
	return s.Bare.Roll.Parts[row-1]
}

// answered é a expressão "a resposta à vista é desta magia". O `$spell_preview_asked` é da folha aberta, e o fechar o apaga:
// a resposta que chega depois de fechar não aparece na próxima abertura.
func (s castPreviewSheet) answered() string {
	return fmt.Sprintf("($spell_preview_asked && $spell_preview_for == %q)", s.Spell)
}

// text é a expressão de um texto da folha: o da resposta, ou o de antes de qualquer escolha.
func (s castPreviewSheet) text(signal, bare string) string {
	return fmt.Sprintf("%s ? $%s : %q", s.answered(), signal, bare)
}

// shown mostra o nó enquanto o texto dele não for vazio.
func (s castPreviewSheet) shown(signal, bare string) templ.Attributes {
	return ui.ShownWhen("("+s.text(signal, bare)+") != ''", ui.ShownStart(bare != ""))
}

// cost é a expressão do PM que a conjuração cobra, só o número.
func (s castPreviewSheet) cost() string { return "(" + s.text("spell_cost", s.Bare.Cost) + ")" }

// priced é a expressão "a escolha tem preço".
func (s castPreviewSheet) priced() string { return s.cost() + " != ''" }

// writtenCost é a expressão do custo como a folha o diz: "5 PM", ou "—" na escolha recusada.
func (s castPreviewSheet) writtenCost() string {
	return s.priced() + " ? " + s.cost() + " + ' PM' : '—'"
}

// castLabel é a expressão do botão: "Conjurar · 5 PM", ou só "Conjurar" na escolha recusada.
func (s castPreviewSheet) castLabel() string {
	return s.priced() + " ? 'Conjurar · ' + " + s.cost() + " + ' PM' : 'Conjurar'"
}

// ritualBill é a expressão da conta do ritual: "T$ 10 por PM gasto" (p131). Ela só aparece, e o app não
// cobra (decisão do dono).
func (s castPreviewSheet) ritualBill() string {
	return "'Como ritual, T$ ' + " + s.cost() + " * 10 + ' em oferendas e 1 hora de execução, ou o dobro (p131)'"
}

// maximized é a expressão "as parcelas da resposta não rolam".
func (s castPreviewSheet) maximized() string { return "(" + s.answered() + " && $spell_roll_max)" }

func spellRollSignal(row int) string     { return "spell_roll_" + strconv.Itoa(row) }
func spellRollNoteSignal(row int) string { return "spell_roll_note_" + strconv.Itoa(row) }
func spellHandSignal(row int) string     { return "spell_hand_" + strconv.Itoa(row) }

// castPreviewReset fecha a prévia da folha: a próxima abre sem escolha.
const castPreviewReset = "$spell_preview_asked = false; $spell_preview_for = ''; "

// castPreviewDeclared é a declaração dos sinais da prévia no `<body>` da ficha.
func castPreviewDeclared() string {
	declared := "spell_preview_asked: false, spell_preview_for: '', spell_preview_help: '', spell_cost: '', spell_roll_max: false"
	for row := 1; row <= spellHandFields; row++ {
		declared += ", " + spellRollSignal(row) + ": '', " + spellRollNoteSignal(row) + ": ''"
	}
	return declared
}

// asksThePreview pergunta a conjuração das escolhas de agora, com a folha aberta. O fechar zera as escolhas, e não pergunta nada.
func asksThePreview(v View, s castPreviewSheet) string {
	return "el.closest('dialog').open && ($spell_preview_asked = true, " + sheetPost(v, "/magias/previa/"+s.Spell) + ")"
}

// patch é a resposta em sinais. A parcela que a folha esconde leva junto o total da mão dela: o que ficasse no campo
// escondido iria na conjuração, e o servidor a recusaria por uma parcela que ninguém vê.
func (p castPreview) patch(spellID string) ui.SignalPatch {
	patch := ui.SignalPatch{}.Text("spell_preview_for", spellID).Text("spell_preview_help", p.Help).
		Text("spell_cost", p.Cost).Flag("spell_roll_max", p.Roll.Maximized)
	for row := 1; row <= spellHandFields; row++ {
		var part spellRollPart
		if row <= len(p.Roll.Parts) {
			part = p.Roll.Parts[row-1]
		}
		patch.Text(spellRollSignal(row), part.Written).Text(spellRollNoteSignal(row), part.Note)
		if part.Written == "" || p.Roll.Maximized {
			patch.Text(spellHandSignal(row), "")
		}
	}
	return patch
}

// sheetCastPreview responde o dado e o custo da conjuração com as escolhas da folha. Não conjura nem grava.
func (s Scene) sheetCastPreview(w http.ResponseWriter, r *http.Request) {
	id, ok := uRLCharacter(w, r)
	if !ok {
		return
	}
	signals := s.sheetSignals(r)
	row, status, err := s.reachableCharacter(r.Context(), id, s.deps.CurrentUserID(r))
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	spellID := chi.URLParam(r, "magia")
	onSheet := sheet.CasterOf(dto).Spell(spellID)
	if !onSheet.Known {
		http.Error(w, fmt.Sprintf("a magia %q não existe no livro", spellID), http.StatusNotFound)
		return
	}
	picks, err := signals.castPicks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	computed, _ := spellSheetOf(dto)
	preview := castPreviewOf(dto, sheet.SpellRollPowersOf(dto, computed), computed.Effects(), onSheet, picks)
	_ = datastar.NewSSE(w, r).MarshalAndPatchSignals(preview.patch(spellID))
}
