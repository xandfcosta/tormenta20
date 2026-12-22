package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// OS FATOS DAS PERÍCIAS: o treino, o atributo, e a perícia inventada que entra e sai. A perícia é achada pelo nome,
// e o fato leva o id da linha. O decisor lê a linha e decide o que muda — o treino invertido, a recusa de apagar
// uma do livro —; o nome inventado que é o de uma do livro, e o atributo que não existe, quem recusa é quem chama.

// ExpertiseTrainingSet é a perícia treinada, ou destreinada.
type ExpertiseTrainingSet struct {
	ExpertiseID int64 `json:"expertiseId"`
	Trained     bool  `json:"trained"`
}

func (ExpertiseTrainingSet) FactKind() string { return "expertise-training-set" }

func (f ExpertiseTrainingSet) rowChanges(int64) []db.RowChange {
	return []db.RowChange{expertisePatch(f.ExpertiseID, map[string]any{"trained": boolColumn(f.Trained)})}
}

// ExpertiseAttributeSet é o atributo em que a perícia passa a se apoiar.
type ExpertiseAttributeSet struct {
	ExpertiseID int64  `json:"expertiseId"`
	Attribute   string `json:"attribute"`
}

func (ExpertiseAttributeSet) FactKind() string { return "expertise-attribute-set" }

func (f ExpertiseAttributeSet) rowChanges(int64) []db.RowChange {
	return []db.RowChange{expertisePatch(f.ExpertiseID, map[string]any{"attribute": f.Attribute})}
}

// CustomExpertiseAdded é a perícia inventada posta na ficha. Ela nasce treinada: inventar um saber e não tê-lo
// treinado não é um estado que signifique alguma coisa.
type CustomExpertiseAdded struct {
	ExpertiseID int64  `json:"expertiseId"`
	Name        string `json:"name"`
	Attribute   string `json:"attribute"`
}

func (CustomExpertiseAdded) FactKind() string { return "custom-expertise-added" }

func (f CustomExpertiseAdded) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_expertises", map[string]any{
		"id": f.ExpertiseID, "characterId": id, "name": f.Name, "attribute": f.Attribute, "trained": 1, "custom": 1,
	}, "id")}
}

// CustomExpertiseRemoved é a perícia inventada que sai da ficha.
type CustomExpertiseRemoved struct {
	ExpertiseID int64 `json:"expertiseId"`
}

func (CustomExpertiseRemoved) FactKind() string { return "custom-expertise-removed" }

func (f CustomExpertiseRemoved) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.DeleteRow("character_expertises", map[string]any{"id": f.ExpertiseID})}
}

// ToggleExpertiseTraining liga ou desliga o treino da perícia `name`, a partir do que está gravado, dentro da
// transação de quem chama. Ver `Decision.ToggleExpertiseTraining`.
//
//	err := sheet.ToggleExpertiseTraining(ctx, q, characterID, "Iniciativa")
func ToggleExpertiseTraining(ctx context.Context, q *sqlcgen.Queries, characterID int64, name string) error {
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.ToggleExpertiseTraining(name) })
}

// ToggleExpertiseTraining liga ou desliga o treino da perícia `name`, a partir da ficha refeita. Recebe a PERÍCIA e
// não o estado desejado: mandar "treinada" perde para o clique repetido e para a segunda aba aberta na mesma ficha.
func (d *Decision) ToggleExpertiseTraining(name string) error {
	expertise, err := expertiseOf(d.sheet, name)
	if err != nil {
		return err
	}
	return d.add(ExpertiseTrainingSet{ExpertiseID: expertise.ID, Trained: expertise.Trained == 0})
}

// SetExpertiseAttribute repõe a perícia `name` no atributo `attribute`, e recusa o que não é atributo.
func (d *Decision) SetExpertiseAttribute(name, attribute string) error {
	if !engine.IsAttributeKey(attribute) {
		return fmt.Errorf("%q não é um atributo: são %v", attribute, engine.AttributeKeys)
	}
	expertise, err := expertiseOf(d.sheet, name)
	if err != nil {
		return err
	}
	return d.add(ExpertiseAttributeSet{ExpertiseID: expertise.ID, Attribute: attribute})
}

// AddCustomExpertise inventa a perícia `name` — o saber de um ferreiro, a arte de um marinheiro —, que nasce
// treinada. Recusa o nome vazio, o de uma perícia do livro, o que a ficha já tem e o atributo que não existe.
//
// O NOME REPETIDO se confere na ficha refeita, e não mais só na chave única do banco: a gravação confere que a
// ficha não andou desde a decisão (ADR 0015), então não há janela entre a resposta e a escrita. A chave única fica,
// e é o último recurso. Devolve o id da decisão da linha nova (`RecordedID` dá o da tabela).
func (d *Decision) AddCustomExpertise(name, attribute string) (int64, error) {
	switch {
	case name == "":
		return 0, fmt.Errorf("dê um nome ao ofício")
	case IsBuiltinExpertise(name):
		return 0, fmt.Errorf("%q é uma perícia do livro — escolha outro nome", name)
	case !engine.IsAttributeKey(attribute):
		return 0, fmt.Errorf("%q não é um atributo: são %v", attribute, engine.AttributeKeys)
	}
	if _, err := expertiseOf(d.sheet, name); err == nil {
		return 0, fmt.Errorf("esta ficha já tem %q", name)
	}
	id := d.newID()
	return id, d.add(CustomExpertiseAdded{ExpertiseID: id, Name: name, Attribute: attribute})
}

// RemoveCustomExpertise tira da ficha a perícia inventada `name`. As do livro não se apagam, e a recusa é daqui e
// não da tela: travar só na interface deixaria quem montasse o `@post` à mão apagar a Fortitude.
//
// A COLUNA decide, e não a lista das 29: `custom` é o que o banco guarda sobre esta linha, enquanto a lista é uma
// opinião do código sobre o nome. No dia em que uma perícia nova entrar no livro, a coluna continua certa e a lista
// fica velha.
func (d *Decision) RemoveCustomExpertise(name string) error {
	expertise, err := expertiseOf(d.sheet, name)
	if err != nil {
		return err
	}
	if expertise.Custom == 0 {
		return fmt.Errorf("%q é uma perícia do livro e não se remove da ficha", name)
	}
	return d.add(CustomExpertiseRemoved{ExpertiseID: expertise.ID})
}

// expertiseOf é a perícia `name` da ficha refeita; a que não é desta ficha recusa.
func expertiseOf(state *CharacterState, name string) (sqlcgen.CharacterExpertise, error) {
	expertises, err := state.Expertises()
	if err != nil {
		return sqlcgen.CharacterExpertise{}, err
	}
	for _, expertise := range expertises {
		if expertise.Name == name {
			return expertise, nil
		}
	}
	return sqlcgen.CharacterExpertise{}, fmt.Errorf("a perícia %q não é desta ficha (%d)", name, state.ID)
}

func expertisePatch(expertiseID int64, columns map[string]any) db.RowChange {
	return db.PatchRow("character_expertises", map[string]any{"id": expertiseID}, columns)
}
