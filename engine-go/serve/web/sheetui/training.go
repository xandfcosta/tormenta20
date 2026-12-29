package sheetui

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// O TREINAMENTO NA TELA (p277): o cartão do próximo nível no topo do "Por nível", o diálogo de treinar, e o que o `+` do
// nível diz do que já foi treinado. A ficha mostra a conta dos três testes; quem rola e diz se passou é a mesa.

// trainsBenefit anota o benefício que o treino deu.
func trainsBenefit(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ReceiveTraining(r.Context(), s.caller(r), row.ID, sheet.TrainingAsk{
		Class: pathParam(r, "classe"), Benefit: chi.URLParam(r, "beneficio"), Power: pathParam(r, "poder"), Option: pathParam(r, "opcao"),
	})
}

// undoesTraining desfaz um benefício treinado.
func undoesTraining(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.UndoTraining(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "beneficio"))
}

// trainingAsked é o que o endereço pede do diálogo: a classe, ou nenhuma quando falta escolhê-la, e a lista de poderes.
type trainingAsked struct {
	Class  string
	Powers bool
}

func trainingAskedIn(query url.Values) *trainingAsked {
	if !query.Has("treinar") {
		return nil
	}
	return &trainingAsked{Class: query.Get("treinar"), Powers: query.Get("poderes") == "1"}
}

// trainingView é o cartão do próximo nível.
type trainingView struct {
	Title string
	// Class é a classe do treino, vazia enquanto a ficha de mais de uma classe não a escolheu.
	Class   string
	Trained []sheet.TrainedBenefit
	// Left são os benefícios que ainda dá para treinar.
	Left  []string
	Level int64
	// ToChoose são os benefícios que vieram do nível anterior e esperam a escolha.
	ToChoose int64
	Dialog   *trainingDialogView
}

// trainingDialogView é o diálogo de treinar, numa de três formas: a escolha da classe, os benefícios, ou os poderes.
type trainingDialogView struct {
	Level      int64
	Classes    []string
	Difficulty int64
	Class      string
	Benefits   []trainingRow
	Powers     []swapOption
	// ToChoose diz que o benefício veio do nível anterior, e não pede os testes. RaisesLevel, que ele é o quarto, e sobe o nível.
	ToChoose    bool
	RaisesLevel bool
}

// trainingRow é um benefício do diálogo. Target é o caminho do gesto; vazio, o benefício se escolhe na lista de poderes.
type trainingRow struct {
	Name    string
	Account string
	Target  string
	Trained bool
}

// inText é o nome no meio de uma frase: só o da vaga de poder é palavra comum, e desce a inicial.
func (row trainingRow) inText() string {
	if row.Target == "" {
		return strings.ToLower(row.Name)
	}
	return row.Name
}

// trainingViewOf é o cartão do próximo nível, nulo no 20º, que é o último.
func trainingViewOf(dto sheet.CharacterDTO, asked *trainingAsked) *trainingView {
	if len(dto.Classes) == 0 {
		return nil
	}
	class := dto.Classes[0].ClassName
	chosen := len(dto.Classes) == 1
	if dto.Training != nil {
		class, chosen = dto.Training.ClassName, true
	}
	offer, err := sheet.TrainingOfferOf(dto, class)
	if err != nil {
		return nil
	}
	view := &trainingView{Level: offer.Level, Title: fmt.Sprintf("Nível %d", offer.Level), Trained: sheet.TrainedBenefitsOf(dto)}
	if chosen {
		view.Class = class
		view.Title += fmt.Sprintf(" · %s %d", class, offer.ClassLevel)
	}
	view.Left = benefitsLeft(dto, offer)
	if dto.Training != nil {
		view.ToChoose = dto.Training.ToChoose
	}
	if asked != nil {
		view.Dialog = trainingDialogOf(dto, offer.Level, *asked)
	}
	return view
}

func trainingDialogOf(dto sheet.CharacterDTO, level int64, asked trainingAsked) *trainingDialogView {
	dialog := &trainingDialogView{
		Level: level, Class: asked.Class, ToChoose: dto.Training != nil && dto.Training.ToChoose > 0,
		RaisesLevel: sheet.NextBenefitRaisesTheLevel(dto),
	}
	if asked.Class == "" {
		for _, class := range dto.Classes {
			dialog.Classes = append(dialog.Classes, class.ClassName)
		}
		return dialog
	}
	offer, err := sheet.TrainingOfferOf(dto, asked.Class)
	if err != nil {
		return nil
	}
	if asked.Powers {
		dialog.Powers = slotCandidatesOf(dto, asked.Class, sheet.LevelChoiceDTO{})
		return dialog
	}
	dialog.Difficulty, dialog.Benefits = offer.Difficulty, trainingRowsOf(dto, offer)
	return dialog
}

// trainingRowsOf são os benefícios que o próximo nível dá, na ordem do livro. A habilidade é uma só: treinada uma, as
// outras saem da lista.
func trainingRowsOf(dto sheet.CharacterDTO, offer sheet.TrainingOffer) []trainingRow {
	trained := map[string]sheet.TrainedBenefit{}
	for _, benefit := range sheet.TrainedBenefitsOf(dto) {
		trained[benefit.Benefit] = benefit
	}
	row := func(benefit, name, account string) trainingRow {
		_, done := trained[benefit]
		return trainingRow{Name: name, Account: account, Target: benefit, Trained: done}
	}
	rows := []trainingRow{
		row(sheet.TrainedHitPoints, fmt.Sprintf("%d PV", offer.HitPoints.Total), vitalLevelAccount(offer.HitPoints)),
		row(sheet.TrainedManaPoints, fmt.Sprintf("%d PM", offer.ManaPoints.Total), vitalLevelAccount(offer.ManaPoints)),
	}
	if ability, done := trained[sheet.TrainedAbility]; done {
		rows = append(rows, row(sheet.TrainedAbility, ability.Name, ability.Detail))
	} else {
		rows = append(rows, abilityRowsOf(offer)...)
	}
	if offer.GivesExpertises {
		rows = append(rows, row(sheet.TrainedExpertises, "+1 em todas as perícias", fmt.Sprintf("O nível %d é par", offer.Level)))
	}
	return rows
}

// benefitsLeft são os benefícios que ainda dá para treinar, como se escrevem numa frase.
func benefitsLeft(dto sheet.CharacterDTO, offer sheet.TrainingOffer) []string {
	left := []string{}
	for _, row := range trainingRowsOf(dto, offer) {
		if !row.Trained {
			left = append(left, row.inText())
		}
	}
	return left
}

func abilityRowsOf(offer sheet.TrainingOffer) []trainingRow {
	rows, names := []trainingRow{}, []string{}
	for _, ability := range offer.Abilities {
		names = append(names, ability.Name)
		rows = append(rows, trainingRow{
			Name: ability.Name, Account: fmt.Sprintf("Habilidade do %s %d", offer.ClassName, offer.ClassLevel),
			Target: sheet.TrainedAbility + "/" + ability.ID,
		})
	}
	if !offer.GivesPower {
		return rows
	}
	account := "De " + offer.ClassName + " ou geral"
	if len(names) > 0 {
		account += ", no lugar de " + writtenOr(names)
	}
	return append(rows, trainingRow{Name: "Um poder", Account: account})
}

// writtenOr junta os nomes com "ou".
//
//	writtenOr([]string{"3 PM", "Ataque Extra", "um poder"}) // "3 PM, Ataque Extra ou um poder"
func writtenOr(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " ou " + names[len(names)-1]
}

// trainedKeeps diz onde o benefício treinado já conta.
func trainedKeeps(benefit sheet.TrainedBenefit) string {
	switch benefit.Benefit {
	case sheet.TrainedHitPoints, sheet.TrainedManaPoints:
		return "Já somados ao máximo"
	case sheet.TrainedExpertises:
		return "Já somado às perícias"
	}
	return benefit.Detail
}

func trainingLeftTitle(t trainingView) string {
	if t.ToChoose == 1 {
		return "1 benefício a escolher"
	}
	if t.ToChoose > 1 {
		return fmt.Sprintf("%d benefícios a escolher", t.ToChoose)
	}
	if len(t.Trained) == 0 {
		return "Nenhum benefício ainda"
	}
	return "Ainda dá para treinar"
}

func trainingLeftText(t trainingView) string {
	if t.ToChoose > 0 {
		return "Do treino para o nível anterior: " + writtenOr(t.Left)
	}
	if len(t.Trained) == 0 {
		return fmt.Sprintf("Treinando entre as aventuras, um pedaço do nível %d chega antes (p277)", t.Level)
	}
	return writtenOr(t.Left)
}

func trainingLeftButton(t trainingView) string {
	if t.ToChoose > 0 {
		return "Escolher"
	}
	return "Treinar"
}

func benefitsTitle(d trainingDialogView) string {
	if d.ToChoose {
		return "O benefício"
	}
	return "Passou? O benefício"
}

// receiveLabel é o botão que recebe o benefício: o quarto também sobe o nível, e diz isso antes do toque.
func receiveLabel(d trainingDialogView) string {
	if d.RaisesLevel {
		return "Receber e subir"
	}
	return "Receber"
}

func receiveAria(d trainingDialogView, row trainingRow) string {
	if d.RaisesLevel {
		return "Receber " + row.Name + " e subir de nível"
	}
	return "Receber " + row.Name
}

// levelUpTraining é o que o `+` do nível diz de um treino em curso.
type levelUpTraining struct {
	Class string
	Level int64
	// Carries diz que os benefícios passam para o nível seguinte, na mesa em que o treino não acaba ao subir.
	Carries bool
	// Account é o que a classe do treino já recebeu, e o que o nível ainda dá.
	Account string
}

func levelUpTrainingOf(dto sheet.CharacterDTO) *levelUpTraining {
	if dto.Training == nil {
		return nil
	}
	offer, err := sheet.TrainingOfferOf(dto, dto.Training.ClassName)
	if err != nil {
		return nil
	}
	received := []string{}
	for _, benefit := range sheet.TrainedBenefitsOf(dto) {
		received = append(received, benefit.Name)
	}
	left := append(benefitsLeft(dto, offer), restOfTheAbilities(dto, offer)...)
	account := ""
	if len(received) > 0 {
		account = "Já treinado: " + strings.Join(received, ", ") + ". "
	}
	if len(left) > 0 {
		account += "Falta receber: " + strings.Join(left, ", ")
	}
	return &levelUpTraining{
		Class: offer.ClassName, Level: offer.Level, Carries: sheet.TrainingCarriesOver(dto), Account: strings.TrimSpace(account),
	}
}

// restOfTheAbilities são as habilidades do nível que o treino de UMA não deu: elas chegam com o nível.
func restOfTheAbilities(dto sheet.CharacterDTO, offer sheet.TrainingOffer) []string {
	if dto.Training.Ability == "" {
		return nil
	}
	left, fixed := []string{}, false
	for _, ability := range offer.Abilities {
		if ability.ID == dto.Training.Ability {
			fixed = true
			continue
		}
		left = append(left, ability.Name)
	}
	if fixed && offer.GivesPower {
		left = append(left, "um poder")
	}
	return left
}

// trainingLoss é o aviso da classe que não é a do treino, vazio quando não há treino a perder.
func trainingLoss(training *levelUpTraining, class string) string {
	if training == nil || training.Class == class {
		return ""
	}
	return "O treino era de " + training.Class + ", e se perde"
}

func levelUpText(training *levelUpTraining) string {
	if training == nil {
		return "O nível do personagem é a soma dos níveis de classe, então o nível é sempre de UMA delas."
	}
	if training.Carries {
		return fmt.Sprintf("O nível %d dá só o que faltava, e o treino passa para o %d.", training.Level, training.Level+1)
	}
	return fmt.Sprintf("O treino para o nível %d acaba ao subir: o nível dá só o que faltava.", training.Level)
}

// trainGet abre o diálogo pedindo a cena, como o da troca (`swapGet`).
func trainGet(v View, class string, powers bool) string {
	route := commandRoute(v, "") + "&treinar=" + url.QueryEscape(class)
	if powers {
		route += "&poderes=1"
	}
	return fmt.Sprintf("document.getElementById('train-dialog-host')?.remove(); @get('%s')", route)
}

func trainPost(v View, class, target string) string {
	return "document.getElementById('train-next-level').close(); " +
		sheetPost(v, "/treinamento/"+url.PathEscape(class)+"/"+target)
}

func undoTrainingPost(v View, benefit string) string {
	return sheetPost(v, "/treinamento/desfaz/"+benefit)
}

// lastLevelOf é o que o `−` tira. Nulo quando não há o que descer: a primeira classe não sai do 1º
// nível.
func lastLevelOf(dto sheet.CharacterDTO) *sheet.LastLevelLoss {
	loss, known := sheet.LastLevelOf(dto)
	if !known || loss.Level <= 1 {
		return nil
	}
	// O treinamento era para o nível seguinte ao que sai.
	for _, benefit := range sheet.TrainedBenefitsOf(dto) {
		loss.Lines = append(loss.Lines, "Treinamento: "+benefit.Name)
	}
	return &loss
}
