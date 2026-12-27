package sheetui

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// swapChoice é o gesto de trocar a escolha de um nível: o poder novo, e a opção dele quando ele
// pede uma. Treino e proficiência acompanham, como quando se escolhe.
func swapChoice(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	rowID, err := strconv.ParseInt(chi.URLParam(r, "escolha"), 10, 64)
	if err != nil {
		return fmt.Errorf("escolha %q não é um número", chi.URLParam(r, "escolha"))
	}
	return s.commands.SwapChoice(r.Context(), s.caller(r), row.ID, rowID, chi.URLParam(r, "poder"), pathParam(r, "opcao"))
}

// freeChoice libera a escolha que impede o atributo de baixar (`sheet.Decision.FreeChoice`).
func freeChoice(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	rowID, err := strconv.ParseInt(chi.URLParam(r, "escolha"), 10, 64)
	if err != nil {
		return fmt.Errorf("escolha %q não é um número", chi.URLParam(r, "escolha"))
	}
	return s.commands.FreeChoice(r.Context(), s.caller(r), row.ID, rowID)
}

// byLevelView é a vista "Por nível" da aba Poderes: os níveis, as escolhas que a raça, a origem ou o deus deram, e a
// troca aberta.
type byLevelView struct {
	ByLevel        bool
	LevelHistory   []sheet.LevelEntry
	OutsideChoices []sheet.LevelLine
	SwapDialog     *swapDialogView
	// Training é o cartão do próximo nível, nulo no 20º.
	Training *trainingView
}

// byLevelViewOf só faz a conta com a vista aberta: a ficha inteira se redesenha em todo gesto.
func byLevelViewOf(dto sheet.CharacterDTO, signals Signals) byLevelView {
	if !signals.ByLevel {
		return byLevelView{}
	}
	return byLevelView{
		ByLevel: true, LevelHistory: sheet.LevelHistory(dto), OutsideChoices: sheet.ChoicesOutsideTheLevels(dto),
		SwapDialog: swapDialogOf(dto, signals.SwapRow), Training: trainingViewOf(dto, signals.Train),
	}
}

// swapDialogView é o diálogo de trocar uma escolha.
type swapDialogView struct {
	RowID int64
	// Level é zero na escolha que não é de nível nenhum.
	Level   int64
	Current string
	Options []swapOption
}

type swapOption struct {
	Label  string
	Target string
}

// swapDialogOf monta o diálogo do que se pediu para trocar. As opções são desenhadas só aqui, sob
// pedido, porque cada escolha tem dezenas de candidatas e a ficha tem até dezenove escolhas.
func swapDialogOf(dto sheet.CharacterDTO, rowID int64) *swapDialogView {
	if rowID == 0 {
		return nil
	}
	for _, line := range sheet.ChoicesOutsideTheLevels(dto) {
		if line.RowID == rowID {
			return &swapDialogView{RowID: rowID, Current: line.Name + ", " + line.Detail, Options: outsideSwapOptionsOf(dto, rowOf(dto, rowID))}
		}
	}
	for _, entry := range sheet.LevelHistory(dto) {
		for _, line := range entry.Lines {
			if line.RowID != rowID {
				continue
			}
			view := &swapDialogView{RowID: rowID, Level: entry.Level, Current: line.Name}
			row := rowOf(dto, rowID)
			if row.Kind == sheet.LevelKindPick {
				view.Current += ", " + line.Detail
			}
			view.Options = swapOptionsOf(dto, row, entry.ClassName)
			return view
		}
	}
	return nil
}

func rowOf(dto sheet.CharacterDTO, id int64) sheet.LevelChoiceDTO {
	for _, row := range dto.LevelChoices {
		if row.ID == id {
			return row
		}
	}
	return sheet.LevelChoiceDTO{}
}

// outsideSwapOptionsOf são as candidatas da escolha que não veio de vaga: só as do mesmo poder, ou os poderes que o
// benefício de origem deixa escolher.
func outsideSwapOptionsOf(dto sheet.CharacterDTO, row sheet.LevelChoiceDTO) []swapOption {
	candidates := []powerOption{}
	if power, chooses := book.PowerWithChoice(row.Ref); chooses {
		candidates = optionsOf(power, sheet.PowerPicks(dto.PowerChoices), ownedOptionsOf(dto))
	}
	for _, option := range sheet.OriginPickOptions(row.Ref) {
		candidates = append(candidates, powerOption{Value: option.ID, Label: option.Name})
	}
	out := []swapOption{}
	for _, option := range candidates {
		if option.Value != row.Pick {
			out = append(out, swapOption{Label: option.Label, Target: row.Ref + "/" + url.PathEscape(option.Value)})
		}
	}
	return out
}

// swapOptionsOf são as candidatas. A escolha que não ocupa vaga, como o animal do Totem, só troca
// de opção dentro do mesmo poder; a que ocupa troca por qualquer poder daquele nível.
func swapOptionsOf(dto sheet.CharacterDTO, row sheet.LevelChoiceDTO, class string) []swapOption {
	out := []swapOption{}
	power, chooses := book.PowerWithChoice(row.Ref)
	if row.Kind == sheet.LevelKindPick && chooses && !power.Choice.Repeatable {
		for _, option := range optionsOf(power, sheet.PowerPicks(dto.PowerChoices), ownedOptionsOf(dto)) {
			if option.Value != row.Pick {
				out = append(out, swapOption{
					Label: power.Name + ", " + option.Label, Target: row.Ref + "/" + url.PathEscape(option.Value),
				})
			}
		}
		return out
	}
	return slotCandidatesOf(dto, class, row)
}

// slotCandidatesOf são os poderes que cabem numa vaga da classe `class`, menos a escolha `except`, que já está nela.
func slotCandidatesOf(dto sheet.CharacterDTO, class string, except sheet.LevelChoiceDTO) []swapOption {
	chosen := sheet.UnmarshalStrings(dto.ClassPowers)
	out := []swapOption{}
	for _, candidate := range thatChoosePowers(dto, class, chosen, sheet.PowerPicks(dto.PowerChoices), ownedOptionsOf(dto), "") {
		if len(candidate.Options) == 0 {
			if !candidate.Chosen {
				out = append(out, swapOption{Label: candidate.Name, Target: candidate.ID})
			}
			continue
		}
		for _, option := range candidate.Options {
			if candidate.ID == except.Ref && option.Value == except.Pick {
				continue
			}
			out = append(out, swapOption{
				Label: candidate.Name + ", " + option.Label, Target: candidate.ID + "/" + url.PathEscape(option.Value),
			})
		}
	}
	return out
}

// swapGet abre o diálogo pedindo a cena de novo, e não a página: dentro da Mesa o gesto não pode
// sair dela. O diálogo da vez anterior sai antes, porque o `data-init` só roda em elemento novo.
func swapGet(v View, rowID int64) string {
	return fmt.Sprintf("document.getElementById('swap-dialog-host')?.remove(); @get('%s&trocar=%d')", commandRoute(v, ""), rowID)
}

func swapPost(v View, rowID int64, target string) string {
	return sheetPost(v, fmt.Sprintf("/escolhas/%d/troca/%s", rowID, target))
}

func freePost(v View, rowID int64) string {
	return sheetPost(v, fmt.Sprintf("/escolhas/%d/libera", rowID))
}

// byLevelGet troca entre as duas vistas da aba.
func byLevelGet(v View, byLevel bool) string {
	v.ByLevel = byLevel
	return fmt.Sprintf("@get('%s')", commandRoute(v, ""))
}
