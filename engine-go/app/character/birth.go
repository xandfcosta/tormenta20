package character

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Births cria heróis e mantém os poços deles de acordo com o motor.
type Births struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
}

func NewBirths(gestureTx journal.GestureTx, catalogs *engine.Catalogs) Births {
	return Births{gestureTx: gestureTx, catalogs: catalogs}
}

// Create escreve a ficha e TODAS as relações dela num gesto só: um erro ao gravar o quinto item desfaz tudo, em
// vez de deixar no banco um personagem sem perícias, que abriria na tela quebrado sem nada acusando.
func (b Births) Create(
	ctx context.Context, ownerID int64, name string, body sheet.CreateBody,
	totalLevel int64, proficiencies []string, trained map[string]bool,
) (int64, error) {
	var id int64
	err := b.gestureTx.Do(ctx, "fazer nascer o personagem", func(ctx context.Context) error {
		q := b.gestureTx.Queries(ctx)
		now := dbvalue.NowISO()

		born, err := q.CreateCharacter(ctx, sqlcgen.CreateCharacterParams{
			OwnerId: ownerID, Name: name, Origin: body.Origin, God: dbvalue.NullString(body.God),
			Tibar: orElseFloat(body.Tibar, 0), Level: totalLevel,
			Strength: body.Strength, Dexterity: body.Dexterity, Constitution: body.Constitution,
			Intelligence: body.Intelligence, Wisdom: body.Wisdom, Charisma: body.Charisma,
			Size: body.Size, Displacement: body.Displacement,
			Proficiencies:        sheet.MarshalStrings(&proficiencies),
			RaceAttributeChoices: compactOr(body.RaceAttributeChoices, "{}"),
			SecondaryRaceChoices: compactOr(body.SecondaryRaceChoices, "[]"),
			OriginChoices:        sheet.MarshalStrings(body.OriginChoices),
			ClassChoices:         compactOr(body.ClassChoices, "{}"),
			CreatedAt:            now, UpdatedAt: now,
		})
		if err != nil {
			return fmt.Errorf("gravar a ficha de %q: %w", name, err)
		}
		id = born
		for _, race := range body.Races {
			if err := q.CreateRace(ctx, sqlcgen.CreateRaceParams{Characterid: id, Race: race}); err != nil {
				return fmt.Errorf("gravar a raça %q: %w", race, err)
			}
		}
		// Os poderes concedidos entram direto, e não pela escrita das escolhas (`sheet.Decision.WriteChoices`): o
		// fato dela começaria a linha do tempo antes do nascimento, que só se grava como o primeiro.
		if body.GodPowers != nil {
			for _, power := range *body.GodPowers {
				if err := q.AddCharacterGrantedPower(ctx, sqlcgen.AddCharacterGrantedPowerParams{
					Characterid: id, Powerid: power,
				}); err != nil {
					return fmt.Errorf("gravar o poder concedido %q: %w", power, err)
				}
			}
		}
		for _, c := range body.Classes {
			for range c.Level {
				if err := q.AddClassLevel(ctx, sqlcgen.AddClassLevelParams{Characterid: id, Ref: c.ClassName}); err != nil {
					return fmt.Errorf("gravar a classe %q: %w", c.ClassName, err)
				}
			}
		}
		// TODA ficha nasce com as vinte e nove perícias do livro, treinadas ou não:
		// a lista é fechada, e uma perícia que só aparecesse quando treinada faria a
		// tela ter de inventar as outras.
		for _, expertise := range sheet.BuiltinExpertises() {
			if _, err := q.CreateExpertise(ctx, sqlcgen.CreateExpertiseParams{
				Characterid: id, Name: expertise.Name, Attribute: expertise.Attribute,
				Trained: oneIfTrue(trained[expertise.Name]), Custom: 0,
			}); err != nil {
				return fmt.Errorf("gravar a perícia %q: %w", expertise.Name, err)
			}
		}
		for _, item := range body.Items {
			if _, err := q.CreateItem(ctx, sqlcgen.CreateItemParams{
				Characterid: id, Catalogid: dbvalue.NullString(item.CatalogID),
				Name: orElse(item.Name, ""), Quantity: live.DerefOr(item.Quantity, 1),
				Slots: orElseFloat(item.Slots, 1), Equipped: dbvalue.NullString(item.Equipped),
				Improvements: "[]", Material: sql.NullString{}, Createdat: now,
			}); err != nil {
				return fmt.Errorf("gravar um item da ficha %d: %w", id, err)
			}
		}
		// A ficha NASCE antes das escolhas de poder: o nascimento é o primeiro fato da linha do tempo, e as
		// escolhas, que gravam o fato delas e o da situação, vêm depois dele no mesmo gesto.
		if err := sheet.RecordBirth(ctx, q, id); err != nil {
			return err
		}
		decision, _, err := sheet.DecideOnSheet(ctx, q, b.catalogs, id)
		if err != nil {
			return err
		}
		classPowers, powerChoices := sheet.MarshalStrings(body.ClassPowers), compactOr(body.PowerChoices, "{}")
		if err := decision.WriteChoices(sheet.ChoiceWrite{ClassPowers: &classPowers, PowerChoices: &powerChoices}); err != nil {
			return err
		}
		return sheet.RecordDecision(ctx, q, decision)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// compactOr reescreve o JSON sem espaço, ou devolve o padrão quando não veio —
// e também quando veio ILEGÍVEL: gravar o texto cru de um JSON quebrado faria a
// leitura seguinte falhar longe daqui, na tela de quem abrisse a ficha.
func compactOr(raw *json.RawMessage, standard string) string {
	if raw == nil {
		return standard
	}
	var anything any
	if json.Unmarshal(*raw, &anything) != nil {
		return standard
	}
	compact, err := json.Marshal(anything)
	if err != nil {
		return standard
	}
	return string(compact)
}

func orElse(p *string, standard string) string {
	if p == nil {
		return standard
	}
	return *p
}

func orElseFloat(p *float64, standard float64) float64 {
	if p == nil {
		return standard
	}
	return *p
}

// oneIfTrue traduz o `bool` do Go no INTEGER do SQLite, e é só isso.
func oneIfTrue(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
