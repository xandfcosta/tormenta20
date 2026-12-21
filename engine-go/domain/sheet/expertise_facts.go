package sheet

import (
	"context"
	"fmt"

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

// ToggleExpertiseTraining liga ou desliga o treino da perícia `name`, a partir do que está gravado. Recebe a
// PERÍCIA e não o estado desejado: mandar "treinada" perde para o clique repetido e para a segunda aba aberta na
// mesma ficha.
//
//	err := sheet.ToggleExpertiseTraining(ctx, q, characterID, "Iniciativa")
func ToggleExpertiseTraining(ctx context.Context, q *sqlcgen.Queries, characterID int64, name string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	expertise, err := expertiseOf(state, name)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, state, ExpertiseTrainingSet{ExpertiseID: expertise.ID, Trained: expertise.Trained == 0})
}

// SetExpertiseAttribute repõe a perícia `name` no atributo `attribute`.
func SetExpertiseAttribute(ctx context.Context, q *sqlcgen.Queries, characterID int64, name, attribute string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	expertise, err := expertiseOf(state, name)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, state, ExpertiseAttributeSet{ExpertiseID: expertise.ID, Attribute: attribute})
}

// AddCustomExpertise inventa a perícia `name` na ficha. O nome repetido é o banco quem recusa, pela chave única da
// ficha e do nome, na gravação do fato: `db.IsUniqueViolation` o reconhece no erro.
func AddCustomExpertise(ctx context.Context, q *sqlcgen.Queries, characterID int64, name, attribute string) error {
	next, err := nextSheetID(ctx, "character_expertises", fmt.Sprintf("inventar %q na ficha %d", name, characterID))
	if err != nil {
		return err
	}
	return recordCharacterFactsWithoutReading(ctx, q, characterID,
		CustomExpertiseAdded{ExpertiseID: next, Name: name, Attribute: attribute})
}

// RemoveCustomExpertise tira da ficha a perícia inventada `name`. As do livro não se apagam, e a recusa é daqui e
// não da tela: travar só na interface deixaria quem montasse o `@post` à mão apagar a Fortitude.
//
// A COLUNA decide, e não a lista das 29: `custom` é o que o banco guarda sobre esta linha, enquanto a lista é uma
// opinião do código sobre o nome. No dia em que uma perícia nova entrar no livro, a coluna continua certa e a lista
// fica velha.
func RemoveCustomExpertise(ctx context.Context, q *sqlcgen.Queries, characterID int64, name string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	expertise, err := expertiseOf(state, name)
	if err != nil {
		return err
	}
	if expertise.Custom == 0 {
		return fmt.Errorf("%q é uma perícia do livro e não se remove da ficha", name)
	}
	return recordCharacterFacts(ctx, q, state, CustomExpertiseRemoved{ExpertiseID: expertise.ID})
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
