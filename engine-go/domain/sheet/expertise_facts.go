package sheet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// OS FATOS DAS PERÍCIAS: o treino, o atributo, e a perícia inventada que entra e sai. A perícia é achada pelo nome,
// e o fato leva o id da linha. A regra — as do livro não se apagam, o nome inventado não é o de uma do livro — fica
// com quem chama.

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

// SetExpertiseTraining grava o treino da perícia `name`.
func SetExpertiseTraining(ctx context.Context, q *sqlcgen.Queries, characterID int64, name string, trained bool) error {
	expertise, err := expertiseOf(ctx, q, characterID, name)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID, ExpertiseTrainingSet{ExpertiseID: expertise.ID, Trained: trained})
}

// SetExpertiseAttribute repõe a perícia `name` no atributo `attribute`.
func SetExpertiseAttribute(ctx context.Context, q *sqlcgen.Queries, characterID int64, name, attribute string) error {
	expertise, err := expertiseOf(ctx, q, characterID, name)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID,
		ExpertiseAttributeSet{ExpertiseID: expertise.ID, Attribute: attribute})
}

// AddCustomExpertise inventa a perícia `name` na ficha. O nome repetido é o banco quem recusa, pela chave única da
// ficha e do nome, na gravação do fato: `db.IsUniqueViolation` o reconhece no erro.
func AddCustomExpertise(ctx context.Context, q *sqlcgen.Queries, characterID int64, name, attribute string) error {
	next, err := nextSheetID(ctx, "character_expertises", fmt.Sprintf("inventar %q na ficha %d", name, characterID))
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID,
		CustomExpertiseAdded{ExpertiseID: next, Name: name, Attribute: attribute})
}

// RemoveCustomExpertise tira da ficha a perícia `name`. Quem chama confere que ela é inventada.
func RemoveCustomExpertise(ctx context.Context, q *sqlcgen.Queries, characterID int64, name string) error {
	expertise, err := expertiseOf(ctx, q, characterID, name)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID, CustomExpertiseRemoved{ExpertiseID: expertise.ID})
}

func expertiseOf(ctx context.Context, q *sqlcgen.Queries, characterID int64, name string) (sqlcgen.GetExpertiseMetaRow, error) {
	expertise, err := q.GetExpertiseMeta(ctx, sqlcgen.GetExpertiseMetaParams{Characterid: characterID, Name: name})
	if errors.Is(err, sql.ErrNoRows) {
		return expertise, fmt.Errorf("a perícia %q não é desta ficha (%d)", name, characterID)
	}
	if err != nil {
		return expertise, fmt.Errorf("ler a perícia %q da ficha %d: %w", name, characterID, err)
	}
	return expertise, nil
}

func expertisePatch(expertiseID int64, columns map[string]any) db.RowChange {
	return db.PatchRow("character_expertises", map[string]any{"id": expertiseID}, columns)
}
