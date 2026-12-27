package character

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// O NÍVEL DA FICHA, como casos de uso (ADR 0017): a regra de cada degrau — a classe tem de ser do personagem, o
// total para no 20º e os poços acompanham — é da decisão (`sheet.Decision.ChangeLevel`, `sheet.Decision.EnterClass`),
// e o comando confere quem pede e a classe do livro antes da transação.

// ChangeLevel sobe ou desce UMA classe em `step` níveis. Descer só tira o ÚLTIMO nível, e o que foi escolhido nele
// sai junto; descer do 1º tira a classe.
//
//	err := commands.ChangeLevel(ctx, who, 7, "Guerreiro", +1)
func (cmds Commands) ChangeLevel(ctx context.Context, who app.Caller, characterID int64, class string, step int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "mudar o nível de "+class,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.ChangeLevel(dto, class, step)
		})
}

// EnterClass dá ao personagem o 1º nível numa classe nova (multiclasse, p35).
//
// Grava só a linha do nível, e é isso que a regra pede: PV e PM derivam dos níveis de classe, e "não ganha as
// perícias treinadas ou proficiências da nova classe". O PV a mais pode levantar quem estava caído (p236), pela
// mesma regra da queda de nível.
func (cmds Commands) EnterClass(ctx context.Context, who app.Caller, characterID int64, class string) error {
	_, classes, _ := book.CharacterCatalogs()
	if !slices.ContainsFunc(classes, func(c book.Class) bool { return c.Name == class }) {
		return fmt.Errorf("%s não é uma classe do livro", class)
	}
	return cmds.decideOnSheet(ctx, who, characterID, "entrar em "+class,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.EnterClass(dto, class)
		})
}

// ReceiveTraining dá ao personagem um benefício do próximo nível (p277). Ver `sheet.Decision.ReceiveTraining`.
//
//	err := commands.ReceiveTraining(ctx, who, 7, sheet.TrainingAsk{Class: "Guerreiro", Benefit: sheet.TrainedHitPoints})
func (cmds Commands) ReceiveTraining(ctx context.Context, who app.Caller, characterID int64, ask sheet.TrainingAsk) error {
	return cmds.decideOnSheet(ctx, who, characterID, "treinar para o próximo nível de "+ask.Class,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.ReceiveTraining(ask) })
}

// UndoTraining desfaz um benefício treinado. Ver `sheet.Decision.UndoTraining`.
func (cmds Commands) UndoTraining(ctx context.Context, who app.Caller, characterID int64, benefit string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "desfazer o treino",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.UndoTraining(benefit) })
}
