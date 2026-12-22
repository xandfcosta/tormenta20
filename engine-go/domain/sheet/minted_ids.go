package sheet

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

// OS IDS QUE A DECISÃO CUNHA. A linha nova da ficha — a escolha de um nível, o efeito, a perícia inventada — tem id,
// e o id só se cunha na gravação: o `NextID` lê o maior id da tabela, e fora da transação dois comandos leriam o
// mesmo. Mas a decisão precisa dele ANTES: a escolha criada pelo nível novo é a mesma que o passo seguinte situa, e
// duas linhas novas sem id seriam uma só na ficha que segue os fatos.
//
// Por isso a decisão dá a cada linha nova um id PROVISÓRIO (`Decision.newID`), e a gravação o troca pelo de verdade
// em todo fato que o carrega ou o cita. O provisório é grande, e não negativo nem zero: a ficha ordena as escolhas
// pelo id para saber qual é a mais nova, e a linha nova tem de continuar sendo a mais nova enquanto se decide.

// provisionalBase é o primeiro id provisório. Nenhuma tabela chega perto dele.
const provisionalBase int64 = 1 << 50

// isProvisional diz se o id foi cunhado pela decisão e ainda não pela gravação.
func isProvisional(id int64) bool { return id >= provisionalBase }

// rowMinter é o fato que carrega ou cita linha nova: ele devolve a si mesmo com cada id trocado por `mint`, que
// recebe a tabela do id. Todo fato que pode citar uma linha criada na mesma decisão o implementa; o que não
// implementasse gravaria o provisório.
type rowMinter interface {
	withIDs(mint func(table string, id int64) int64) characterFact
}

// withMintedIDs troca os ids provisórios dos fatos pelos de verdade, cunhados em sequência por tabela, na ordem em
// que a decisão os deu.
func withMintedIDs(ctx context.Context, characterID int64, facts []characterFact) ([]characterFact, error) {
	provisional := map[string]map[int64]bool{}
	for _, fact := range facts {
		minter, carries := fact.(rowMinter)
		if !carries {
			continue
		}
		minter.withIDs(func(table string, id int64) int64 {
			if isProvisional(id) {
				if provisional[table] == nil {
					provisional[table] = map[int64]bool{}
				}
				provisional[table][id] = true
			}
			return id
		})
	}
	if len(provisional) == 0 {
		return facts, nil
	}
	toReal := map[int64]int64{}
	for _, table := range slices.Sorted(maps.Keys(provisional)) {
		next, err := nextSheetID(ctx, table, fmt.Sprintf("cunhar as linhas novas de %s na ficha %d", table, characterID))
		if err != nil {
			return nil, err
		}
		for i, id := range slices.Sorted(maps.Keys(provisional[table])) {
			toReal[id] = next + int64(i)
		}
	}
	minted := make([]characterFact, len(facts))
	for i, fact := range facts {
		minted[i] = fact
		if minter, carries := fact.(rowMinter); carries {
			minted[i] = minter.withIDs(func(_ string, id int64) int64 {
				if to, found := toReal[id]; found {
					return to
				}
				return id
			})
		}
	}
	return minted, nil
}

const levelChoicesTable = "character_level_choices"

func mintedLevelRows(rows []LevelChoiceRow, mint func(string, int64) int64) []LevelChoiceRow {
	out := slices.Clone(rows)
	for i := range out {
		out[i].ID = mint(levelChoicesTable, out[i].ID)
	}
	return out
}

func mintedLevelIDs(ids []int64, mint func(string, int64) int64) []int64 {
	out := slices.Clone(ids)
	for i := range out {
		out[i] = mint(levelChoicesTable, out[i])
	}
	return out
}

func (f EffectApplied) withIDs(mint func(string, int64) int64) characterFact {
	f.Effect.ID = mint("active_effects", f.Effect.ID)
	return f
}

func (f CustomExpertiseAdded) withIDs(mint func(string, int64) int64) characterFact {
	f.ExpertiseID = mint("character_expertises", f.ExpertiseID)
	return f
}

func (f ClassEntered) withIDs(mint func(string, int64) int64) characterFact {
	f.Row.ID = mint(levelChoicesTable, f.Row.ID)
	return f
}

func (f ClassLeft) withIDs(mint func(string, int64) int64) characterFact {
	f.RowID = mint(levelChoicesTable, f.RowID)
	return f
}

func (f ClassLevelSet) withIDs(mint func(string, int64) int64) characterFact {
	f.Added, f.RemovedIDs = mintedLevelRows(f.Added, mint), mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f LevelLowered) withIDs(mint func(string, int64) int64) characterFact {
	f.RemovedIDs = mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f LevelChoiceSwapped) withIDs(mint func(string, int64) int64) characterFact {
	f.Added, f.RemovedIDs = mintedLevelRows(f.Added, mint), mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f PowerChoicesSet) withIDs(mint func(string, int64) int64) characterFact {
	f.Added, f.RemovedIDs = mintedLevelRows(f.Added, mint), mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f LevelChoicesPlaced) withIDs(mint func(string, int64) int64) characterFact {
	f.Created, f.RemovedIDs = mintedLevelRows(f.Created, mint), mintedLevelIDs(f.RemovedIDs, mint)
	f.Placed = slices.Clone(f.Placed)
	for i := range f.Placed {
		f.Placed[i].ID = mint(levelChoicesTable, f.Placed[i].ID)
	}
	return f
}
