package character

import (
	"context"
	"fmt"

	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// LevelClass é A REGRA do degrau de nível, e ela é UMA.
//
// O nível de um personagem é a SOMA dos níveis de classe — *"seu nível de
// personagem é a soma dos níveis de todas as suas classes"* (**p35**) —, e uma
// segunda cópia dessa conta é como duas telas passam a discordar de quanto vale
// o Guerreiro 3 / Ladino 2.
//
// As três garantias que ela carrega, e que a tela não pode reescrever:
//
//   - a classe TEM de ser do personagem — subir "Bardo" em quem não é bardo
//     criaria um nível que não existe em lugar nenhum;
//   - o TOTAL para em 20, que é onde a Tabela 1-4 termina (p35). A SOMA é a
//     conta que decide, não o campo;
//   - os POÇOS acompanham, porque PV e PM máximos derivam dos níveis de classe.
//     Gravar o nível sem sincronizar deixa a ficha com o número novo e a vida
//     velha, que é o defeito que ninguém liga ao botão que o causou.
//
// O acompanhamento dos poços não é passo nenhum: com o máximo derivado e o DANO
// gravado, gravar o nível JÁ move o teto, e um herói que apanhou sobe de nível
// ganhando os PV novos sem ganhar a cura — o que ele deve continua sendo o que
// ele deve (ALE-355).
func (p Plays) LevelClass(
	ctx context.Context, row sqlcgen.Character, class string, level int64,
) error {
	dto, err := sheet.Load(ctx, p.gestureTx.Queries(ctx), p.catalogs, row)
	if err != nil {
		return err
	}
	found := false
	var total, currentLevel int64
	for i := range dto.Classes {
		if dto.Classes[i].ClassName == class {
			currentLevel = dto.Classes[i].Level
			dto.Classes[i].Level = level
			found = true
		}
		total += dto.Classes[i].Level
	}
	if !found {
		return fmt.Errorf("%s não é uma classe deste personagem", class)
	}
	if total > 20 {
		return fmt.Errorf("as classes somariam o nível %d, e o 20º é o último (p35)", total)
	}
	return p.inTx(ctx, "mudar o nível de "+class, func(ctx context.Context, q *sqlcgen.Queries) error {
		for ; currentLevel < level; currentLevel++ {
			if err := q.AddClassLevel(ctx, sqlcgen.AddClassLevelParams{Characterid: row.ID, Ref: class}); err != nil {
				return fmt.Errorf("gravar um nível de %s: %w", class, err)
			}
		}
		for ; currentLevel > level; currentLevel-- {
			if err := q.DeleteLastClassLevel(ctx, sqlcgen.DeleteLastClassLevelParams{Characterid: row.ID, Ref: class}); err != nil {
				return fmt.Errorf("tirar um nível de %s: %w", class, err)
			}
		}
		if err := q.SetCharacterLevel(ctx, sqlcgen.SetCharacterLevelParams{
			Level: total, UpdatedAt: dbvalue.NowISO(), ID: row.ID,
		}); err != nil {
			return fmt.Errorf("gravar o nível %d da ficha %d: %w", total, row.ID, err)
		}
		return syncLevelChoices(ctx, q, p.catalogs, row)
	})
}
