package sheet

import (
	"fmt"
)

// A DECISÃO DO COMANDO DA FICHA: a ficha refeita sobre a qual ele decide, e os fatos que ele tira dela, sem gravar
// nada. A regra do domínio decide sobre a `Decision` e acrescenta fatos; quem grava é o comando, de uma vez, no fim
// (`character.RecordDecision`), e é isso que deixa o comando refazer, validar e decidir ANTES de abrir a transação, que só
// grava (ADR 0014). A gravação confere que a ficha não andou desde a decisão (ADR 0015).
//
// Os passos de uma decisão decidem sobre o que os anteriores já decidiram: a regra que derruba o PV a zero e a que
// liga a Inconsciente olham a mesma ficha, com o dano já aplicado. Por isso a decisão guarda uma CÓPIA da ficha, que
// segue cada fato acrescentado, e deixa a ficha refeita como foi refeita: é dela que a gravação parte para saber o que
// mudou, e é a posição dela que a gravação confere.
//
// Por que não gravar a cada passo, como os gravadores antigos: gravar é abrir a transação, e a transação aberta no
// primeiro passo seguraria a trava de escrita pelo tempo de todas as decisões seguintes.

// Decision é a decisão de um comando sobre uma ficha refeita: os fatos decididos e a ficha que os segue.
type Decision struct {
	// sheet é a cópia da ficha, que segue os fatos decididos.
	sheet *CharacterState
	facts []characterFact
	// at é a hora da decisão, a de tudo o que ela cria.
	at string
	// campaign é o que a ficha lê da campanha, para remontar o agregado da cópia (`Sheet`).
	campaign CampaignContext
	// minted é quantos ids da decisão ela já deu (`newID`).
	minted int64
	// recorded são os ids que a gravação cunhou, pelo id da decisão que cada um trocou (`RecordedID`).
	recorded map[int64]int64
}

// DecideOn abre a decisão sobre a ficha refeita `state`, que fica como foi refeita até a gravação, com o que a
// campanha dela diz e a hora `at`, a de tudo o que a decisão cria. Quem a refaz e lê a campanha é o caso de uso
// (`character.DecideOnSheet`).
//
//	decision := sheet.DecideOn(state, sheet.CampaignContext{Ruleset: engine.BookRuleset(book)}, now)
func DecideOn(state *CharacterState, campaign CampaignContext, at string) *Decision {
	// A cópia rasa basta: as listas da ficha nunca mudam no lugar (`CharacterState`).
	working := *state
	return &Decision{sheet: &working, campaign: campaign, at: at}
}

// Sheet é o agregado da ficha como ela fica com o que a decisão já decidiu, para o passo seguinte decidir sobre ele.
func (d *Decision) Sheet() (CharacterDTO, error) {
	return Assemble(d.sheet, d.campaign)
}

// FactsToRecord são os fatos da decisão como a gravação os leva, com cada linha nova já no id de verdade. O id só se
// cunha dentro da transação, e por isso quem o dá é quem grava: `nextID` é o próximo id livre daquela espécie.
//
// O parceiro passado que a decisão tirou da ficha volta aqui (`returnTheGone`), e não em cada gesto que o tira: o esquecido
// deixaria o bônus com o aliado.
func (d *Decision) FactsToRecord(nextID func(kind MintedKind) (int64, error)) ([]Fact, error) {
	if err := d.returnTheGone(); err != nil {
		return nil, err
	}
	facts, recorded, err := withMintedIDs(nextID, d.facts)
	if err != nil {
		return nil, fmt.Errorf("cunhar as linhas novas da ficha %d: %w", d.sheet.ID, err)
	}
	d.recorded = recorded
	toRecord := make([]Fact, len(facts))
	for i, fact := range facts {
		toRecord[i] = fact
	}
	return toRecord, nil
}

// Changes diz se a decisão tem o que gravar: a que não decidiu nada não muda a ficha, e quem avisa as telas abertas
// não tem o que avisar.
func (d *Decision) Changes() bool { return len(d.facts) > 0 }

// newID é o id da decisão para a linha nova que ela cria; a gravação o troca pelo da tabela (`withMintedIDs`).
func (d *Decision) newID() int64 {
	d.minted++
	return decisionIDBase + d.minted - 1
}

// add acrescenta os fatos decididos, e a cópia da ficha os segue para o próximo passo decidir sobre ela.
func (d *Decision) add(facts ...characterFact) error {
	for _, fact := range facts {
		if err := ApplyCharacterFact(d.sheet, fact, d.at); err != nil {
			return fmt.Errorf("decidir sobre a ficha %d: %w", d.sheet.ID, err)
		}
	}
	d.facts = append(d.facts, facts...)
	return nil
}

// RecordedID é o id que a gravação deu à linha que a decisão criou com o id da decisão `id`: o comando que cria
// devolve o id (ADR 0016), e o da decisão não vale fora dela. Antes da gravação, ou com um id que não é da
// decisão, devolve o próprio `id`.
//
//	learned, _ := decision.LearnSpell("bola-de-fogo")
//	// … a gravação …
//	spellID := decision.RecordedID(learned)
func (d *Decision) RecordedID(id int64) int64 {
	if real, found := d.recorded[id]; found {
		return real
	}
	return id
}
