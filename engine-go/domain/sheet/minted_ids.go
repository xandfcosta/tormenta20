package sheet

import (
	"maps"
	"slices"
)

// OS IDS QUE A DECISÃO CUNHA. A linha nova da ficha — a escolha de um nível, o efeito, a perícia inventada — tem id,
// e o id só se cunha na gravação: o `NextID` lê o maior id da tabela, e fora da transação dois comandos leriam o
// mesmo. Mas a decisão precisa dele ANTES: a escolha criada pelo nível novo é a mesma que o passo seguinte situa, e
// duas linhas novas sem id seriam uma só na ficha que segue os fatos.
//
// Por isso a decisão dá a cada linha nova um ID DA DECISÃO (`Decision.newID`), e a gravação o troca pelo da tabela
// em todo fato que o carrega ou o cita. O id da decisão é grande, e não negativo nem zero: a ficha ordena as
// escolhas pelo id para saber qual é a mais nova, e a linha nova tem de continuar sendo a mais nova enquanto se
// decide.

// decisionIDBase é o primeiro id da decisão. Nenhuma tabela chega perto dele.
const decisionIDBase int64 = 1 << 50

// MintedKind é a espécie da linha nova que a decisão cria: cada uma tem a própria sequência de ids, e quem grava sabe
// em que tabela ela mora.
type MintedKind string

const (
	MintedEffect       MintedKind = "efeito"
	MintedSpell        MintedKind = "magia"
	MintedExpertise    MintedKind = "perícia"
	MintedLevelChoice  MintedKind = "escolha de nível"
	MintedItem         MintedKind = "item"
	MintedDose         MintedKind = "dose"
	MintedGrantedPower MintedKind = "poder concedido"
	MintedPartnerLoan  MintedKind = "parceiro passado"
)

// isDecisionID diz se o id foi dado pela decisão e ainda não cunhado pela gravação.
func isDecisionID(id int64) bool { return id >= decisionIDBase }

// rowMinter é o fato que carrega ou cita linha nova: ele devolve a si mesmo com cada id trocado por `mint`, que
// recebe a espécie da linha. Todo fato que pode citar uma linha criada na mesma decisão o implementa; o que não
// implementasse gravaria o id da decisão.
type rowMinter interface {
	withIDs(mint func(kind MintedKind, id int64) int64) characterFact
}

// withMintedIDs troca os ids da decisão nos fatos pelos da tabela, cunhados em sequência por espécie, na ordem em
// que a decisão os deu, e devolve também qual id real cada id da decisão ganhou.
func withMintedIDs(
	nextID func(kind MintedKind) (int64, error), facts []characterFact,
) ([]characterFact, map[int64]int64, error) {
	given := map[MintedKind]map[int64]bool{}
	for _, fact := range facts {
		minter, carries := fact.(rowMinter)
		if !carries {
			continue
		}
		minter.withIDs(func(kind MintedKind, id int64) int64 {
			if isDecisionID(id) {
				if given[kind] == nil {
					given[kind] = map[int64]bool{}
				}
				given[kind][id] = true
			}
			return id
		})
	}
	if len(given) == 0 {
		return facts, nil, nil
	}
	toReal := map[int64]int64{}
	for _, kind := range slices.Sorted(maps.Keys(given)) {
		next, err := nextID(kind)
		if err != nil {
			return nil, nil, err
		}
		for i, id := range slices.Sorted(maps.Keys(given[kind])) {
			toReal[id] = next + int64(i)
		}
	}
	minted := make([]characterFact, len(facts))
	for i, fact := range facts {
		minted[i] = fact
		if minter, carries := fact.(rowMinter); carries {
			minted[i] = minter.withIDs(func(_ MintedKind, id int64) int64 {
				if to, found := toReal[id]; found {
					return to
				}
				return id
			})
		}
	}
	return minted, toReal, nil
}

func mintedLevelRows(rows []LevelChoiceRow, mint func(MintedKind, int64) int64) []LevelChoiceRow {
	out := slices.Clone(rows)
	for i := range out {
		out[i].ID = mint(MintedLevelChoice, out[i].ID)
	}
	return out
}

func mintedLevelIDs(ids []int64, mint func(MintedKind, int64) int64) []int64 {
	out := slices.Clone(ids)
	for i := range out {
		out[i] = mint(MintedLevelChoice, out[i])
	}
	return out
}

func (f EffectApplied) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Effect.ID = mint(MintedEffect, f.Effect.ID)
	return f
}

func (f SpellLearned) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.SpellID = mint(MintedSpell, f.SpellID)
	return f
}

func (f CustomExpertiseAdded) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.ExpertiseID = mint(MintedExpertise, f.ExpertiseID)
	return f
}

func (f ClassEntered) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Row.ID = mint(MintedLevelChoice, f.Row.ID)
	return f
}

func (f ClassLeft) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.RowID = mint(MintedLevelChoice, f.RowID)
	return f
}

func (f ClassLevelSet) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Added, f.RemovedIDs = mintedLevelRows(f.Added, mint), mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f LevelLowered) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.RemovedIDs = mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f LevelChoiceSwapped) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Added, f.RemovedIDs = mintedLevelRows(f.Added, mint), mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f PowerChoicesSet) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Added, f.RemovedIDs = mintedLevelRows(f.Added, mint), mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f LevelChoicesPlaced) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Created, f.RemovedIDs = mintedLevelRows(f.Created, mint), mintedLevelIDs(f.RemovedIDs, mint)
	f.Placed = slices.Clone(f.Placed)
	for i := range f.Placed {
		f.Placed[i].ID = mint(MintedLevelChoice, f.Placed[i].ID)
	}
	return f
}

func (f ItemAdded) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Item.ID = mint(MintedItem, f.Item.ID)
	return f
}

func (f DoseLoaded) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.DoseID = mint(MintedDose, f.DoseID)
	return f
}

func (f DoseReturned) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.DoseID = mint(MintedDose, f.DoseID)
	return f
}

func (f GrantedPowersSet) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Powers = slices.Clone(f.Powers)
	for i := range f.Powers {
		f.Powers[i].ID = mint(MintedGrantedPower, f.Powers[i].ID)
	}
	return f
}
