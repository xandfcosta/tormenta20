package sheetui

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/serve/web/ui"
)

// A PRÉVIA DO DADO DA MAGIA NA FOLHA (ver GLOSSARY, **dado da magia**): uma linha por parcela, com o campo do total
// rolado na mão. Quem faz a conta é o servidor, a mesma `sheet.CastAsked.Dice` que a conjuração rola: a folha nasce com o
// dado sem aprimoramento, e a cada toque numa escolha a resposta reescreve as linhas (decisão do dono, no lugar de uma
// segunda conta em expressão, que não via os poderes). A resposta vem em SINAL, e não em HTML, pela razão da conta das
// melhorias: a ficha se redesenha com a folha aberta quando o mestre mexe nela, e o redesenho traria o dado sem as escolhas.

// spellHandFields é o máximo de parcelas de uma conjuração, e de campos "ou rolei": as quatro esferas da Barragem
// Elemental e a do catalisador.
const spellHandFields = 5

// spellRollPreview é o que a folha diz do dado: as parcelas, e o que vale além delas.
type spellRollPreview struct {
	Parts []spellRollPart
	// Maximized diz que as parcelas não rolam: saem no máximo (p62), e a folha não oferece o campo da mão.
	Maximized bool
	// Help é o que se diz embaixo: a parcela de cada poder, o dado que não sai na conjuração, ou o que falta escolher.
	Help string
}

// spellRollPart é uma parcela escrita ("6d6 de fogo") e a condição do texto dela.
type spellRollPart struct {
	Written string
	Note    string
}

// spellRollPreviewOf escreve o dado que a conjuração rolaria com estas escolhas. A escolha que falta vira a frase dela.
//
//	spellRollPreviewOf(dto, powers, onSheet, picks).Parts[0].Written // "8d6 de fogo"
func spellRollPreviewOf(dto sheet.CharacterDTO, powers sheet.SpellRollPowers, onSheet sheet.SpellOnTheSheet, picks sheet.CastPicks) spellRollPreview {
	dice, catalyst, err := sheet.DiceBeforeTheCast(dto, powers, onSheet, picks)
	if err != nil {
		return spellRollPreview{Help: capitalized(err.Error())}
	}
	if dice.Charges > 0 {
		return spellRollPreview{Help: fmt.Sprintf("Conjurar cria %d × %s. O dado se rola depois, em cada um, na aba Ações.",
			dice.Charges, onSheet.Actions(picks.Augments).Options[0].Name)}
	}
	if dice.ByText {
		return spellRollPreview{Help: "Um aprimoramento mudou o dado para um que não sai na conjuração: role pelo texto dele."}
	}
	preview := spellRollPreview{Maximized: dice.Maximize}
	for i, part := range dice.Parts {
		written := spellRollPart{Written: writtenSpellPart(part), Note: part.Note}
		if dice.Maximize {
			written = maximizedPart(part)
		}
		// O DADO A MAIS do catalisador é a última parcela, e leva a marca para não se ler como um dano da magia.
		if catalyst != nil && catalyst.Effect.Adds != nil && i == len(dice.Parts)-1 && part == *catalyst.Effect.Adds {
			written.Written += " a mais"
		}
		preview.Parts = append(preview.Parts, written)
	}
	preview.Help = writtenBonuses(dice)
	return preview
}

// maximizedPart é a parcela que não rola: "18 de cura", e a conta de onde ele saiu.
func maximizedPart(part book.SpellRoll) spellRollPart {
	dice, err := engine.ParseDiceSum(part.Dice)
	if err != nil {
		return spellRollPart{Written: writtenSpellPart(part), Note: part.Note}
	}
	_, highest := dice.Range()
	note := "o máximo de " + part.Dice
	if part.Note != "" {
		note += " · " + part.Note
	}
	return spellRollPart{Written: writtenSpellPart(book.SpellRoll{Dice: strconv.Itoa(highest), Kind: part.Kind}), Note: note}
}

// writtenBonuses é o que os poderes somam ao dado, nas palavras da faixa da mesa: "+4 · Arcano de Batalha".
func writtenBonuses(dice sheet.CastDice) string {
	var said []string
	for _, bonus := range dice.Bonuses {
		amount := book.WithSign(bonus.Amount)
		if bonus.Kind != "" {
			amount += " de " + bonus.Kind
		}
		said = append(said, amount+" · "+bonus.Name)
	}
	if dice.VitalShare {
		said = append(said, "outra criatura em alcance curto recupera metade da cura · Comunhão Vital")
	}
	if len(said) == 0 {
		return ""
	}
	return "E mais " + strings.Join(said, "; ")
}

// spellRollSheet é a prévia na folha de uma magia: o dado sem escolha nenhuma, e as linhas que a resposta reescreve.
type spellRollSheet struct {
	Spell string
	Name  string
	Bare  spellRollPreview
	// Asks diz que há escolha que muda o dado, e a folha pergunta a cada toque. Sem ela, só as linhas do dado de sempre.
	Asks bool
}

// spellRollSheetOf é a prévia da folha de `onSheet`, nil na magia que não rola nada ao ser conjurada.
func spellRollSheetOf(dto sheet.CharacterDTO, powers sheet.SpellRollPowers, onSheet sheet.SpellOnTheSheet, catalysts []catalystChoice) *spellRollSheet {
	if len(onSheet.Spell.Rolls) == 0 {
		return nil
	}
	return &spellRollSheet{
		Spell: onSheet.Spell.ID, Name: onSheet.Spell.Name,
		Bare: spellRollPreviewOf(dto, powers, onSheet, sheet.CastPicks{}),
		Asks: len(onSheet.Spell.Augments)+len(onSheet.PowerAugments)+len(spendable(catalysts)) > 0,
	}
}

// Rows são as posições que a folha desenha: todas quando ela pergunta, porque a resposta pode trazer mais parcelas.
func (s spellRollSheet) Rows() []int {
	count := len(s.Bare.Parts)
	if s.Asks {
		count = spellHandFields
	}
	rows := make([]int, count)
	for i := range rows {
		rows[i] = i + 1
	}
	return rows
}

func (s spellRollSheet) part(row int) spellRollPart {
	if row > len(s.Bare.Parts) {
		return spellRollPart{}
	}
	return s.Bare.Parts[row-1]
}

// answered é a expressão "a resposta à vista é desta magia". O `$spell_roll_asked` é da folha aberta, e o fechar o apaga:
// a resposta que chega depois de fechar não aparece na próxima abertura.
func (s spellRollSheet) answered() string {
	return fmt.Sprintf("($spell_roll_asked && $spell_roll_for == %q)", s.Spell)
}

// text é a expressão de um texto da folha: o da resposta, ou o de antes de qualquer escolha.
func (s spellRollSheet) text(signal, bare string) string {
	return fmt.Sprintf("%s ? $%s : %q", s.answered(), signal, bare)
}

// shown mostra o nó enquanto o texto dele não for vazio.
func (s spellRollSheet) shown(signal, bare string) templ.Attributes {
	return ui.ShownWhen("("+s.text(signal, bare)+") != ''", ui.ShownStart(bare != ""))
}

// maximized é a expressão "as parcelas da resposta não rolam".
func (s spellRollSheet) maximized() string { return "(" + s.answered() + " && $spell_roll_max)" }

func spellRollSignal(row int) string     { return "spell_roll_" + strconv.Itoa(row) }
func spellRollNoteSignal(row int) string { return "spell_roll_note_" + strconv.Itoa(row) }
func spellHandSignal(row int) string     { return "spell_hand_" + strconv.Itoa(row) }

// spellRollReset fecha a prévia da folha: a próxima abre no dado sem escolha.
const spellRollReset = "$spell_roll_asked = false; $spell_roll_for = ''; "

// spellRollDeclared é a declaração dos sinais da prévia no `<body>` da ficha.
func spellRollDeclared() string {
	declared := "spell_roll_asked: false, spell_roll_for: '', spell_roll_max: false, spell_roll_help: ''"
	for row := 1; row <= spellHandFields; row++ {
		declared += ", " + spellRollSignal(row) + ": '', " + spellRollNoteSignal(row) + ": ''"
	}
	return declared
}

// asksTheRoll pergunta o dado das escolhas de agora, com a folha aberta. O fechar zera as escolhas, e não pergunta nada.
func asksTheRoll(v View, s spellRollSheet) string {
	return "el.closest('dialog').open && ($spell_roll_asked = true, " + sheetPost(v, "/magias/previa/"+s.Spell) + ")"
}

// patch é a resposta em sinais. A parcela que a folha esconde leva junto o total da mão dela: o que ficasse no campo
// escondido iria na conjuração, e o servidor a recusaria por uma parcela que ninguém vê.
func (p spellRollPreview) patch(spellID string) ui.SignalPatch {
	patch := ui.SignalPatch{}.Text("spell_roll_for", spellID).Flag("spell_roll_max", p.Maximized).Text("spell_roll_help", p.Help)
	for row := 1; row <= spellHandFields; row++ {
		var part spellRollPart
		if row <= len(p.Parts) {
			part = p.Parts[row-1]
		}
		patch.Text(spellRollSignal(row), part.Written).Text(spellRollNoteSignal(row), part.Note)
		if part.Written == "" || p.Maximized {
			patch.Text(spellHandSignal(row), "")
		}
	}
	return patch
}

// sheetSpellRollPreview responde o dado que a conjuração rolaria com as escolhas da folha. Não conjura nem grava.
func (s Scene) sheetSpellRollPreview(w http.ResponseWriter, r *http.Request) {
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
	preview := spellRollPreviewOf(dto, sheet.SpellRollPowersOf(dto, computed), onSheet, picks)
	_ = datastar.NewSSE(w, r).MarshalAndPatchSignals(preview.patch(spellID))
}
