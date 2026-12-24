package combat

import (
	"context"
	"encoding/json"
	"fmt"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/domain/book"
	"t20engine/domain/creature"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// Roster traduz uma linha da fila no combatente que a regra precisa.
//
// São TRÊS procedências e a linha diz qual: a FICHA de um personagem, o
// VERBETE do livro, ou o BLOCO que o mestre escreveu. As três respondem as
// mesmas quatro perguntas, e é por isso que o gesto de atacar conhece só o
// `Combatant` — juntar as três aqui é o que impede o `if` de procedência de
// aparecer espalhado por quem usa.
type Roster struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
}

func NewRoster(gestureTx journal.GestureTx, catalogs *engine.Catalogs) Roster {
	return Roster{gestureTx: gestureTx, catalogs: catalogs}
}

// A CAMPANHA entra porque o bloco de criatura é DELA, e o id do bloco veio do
// CLIENTE: o `initiative.npcEntry` grava o que mandarem, de propósito — um id
// desconhecido vira "sem bloco" na tela em vez de derrubar a adição no meio do
// combate —, e diz por escrito que "quem confere o dono do bloco é a rota que o
// serve". Esta é uma rota que serve, e ela não conferia (ALE-377).
func (r Roster) Of(ctx context.Context, campaignID int64, e live.InitiativeEntry) (Combatant, error) {
	switch {
	case e.CharacterID != nil:
		return r.fromSheet(ctx, e)
	case e.CreatureID != nil:
		return r.fromBlock(ctx, campaignID, e)
	case e.MonsterID != nil:
		return r.fromBestiary(e)
	}
	// LINHA DIGITADA À MÃO não tem Defesa em lugar nenhum: o mestre escreveu um
	// nome e uma iniciativa, e nada mais. Recusar com o nome dele é melhor que
	// medir contra Defesa 0, que daria acerto em tudo.
	return Combatant{}, fmt.Errorf(
		"%s é uma linha sem ficha nem bloco: não há Defesa para medir o ataque", e.Label)
}

// fromSheet: a ficha COMPUTADA manda, com os condicionais ligados juntos —
// a Fúria muda o ataque e a Defesa, e medir sem ela seria medir outro herói.
func (r Roster) fromSheet(ctx context.Context, e live.InitiativeEntry) (Combatant, error) {
	if r.catalogs == nil {
		return Combatant{}, fmt.Errorf("o catálogo de regras não está carregado")
	}
	row, err := r.gestureTx.Queries(ctx).GetCharacter(ctx, *e.CharacterID)
	if err != nil {
		return Combatant{}, fmt.Errorf("carregar o personagem %d: %w", *e.CharacterID, err)
	}
	dto, err := character.LoadRebuiltSheet(ctx, r.gestureTx.Queries(ctx), r.catalogs, row.ID)
	if err != nil {
		return Combatant{}, fmt.Errorf("montar a ficha de %s: %w", e.Label, err)
	}
	computed, err := sheet.Compute(dto)
	if err != nil {
		return Combatant{}, fmt.Errorf("computar a ficha de %s: %w", e.Label, err)
	}
	effects, ec, err := sheet.CharacterEffects(dto)
	if err != nil {
		return Combatant{}, err
	}
	return Combatant{
		EntryID: e.ID, Label: e.Label,
		Weapons:               dto.Ruleset.ComputeWeaponCards(ec, sheet.ToStringSet(dto.Conditionals)),
		Defense:               computed.Defense.Total,
		DamageReduction:       computed.DamageReduction.Total,
		DamageReductionByType: reducaoPorTipo(computed.DamageReduction),
		CritExtraIgnoreChance: computed.CritExtraIgnoreChance.Total,
		Melee:                 meleeOf(computed),
		ManeuverOffense:       maneuverBonuses(effects, engine.ManeuverOffense),
		ManeuverDefense:       maneuverBonuses(effects, engine.ManeuverDefense),
		Boost: func(choice engine.BoostChoice) ([]engine.WeaponCard, error) {
			return dto.Ruleset.BoostedWeaponCards(ec, sheet.ToStringSet(dto.Conditionals), choice)
		},
		BoostHitPointCost: func(choice engine.BoostChoice) string {
			return dto.Ruleset.BoostHitPointCost(choice.PowerID)
		},
		BoostAgainst: func(choice engine.BoostChoice) string {
			for _, offer := range dto.Ruleset.BoostOffers(ec) {
				if offer.PowerID == choice.PowerID {
					return offer.Against
				}
			}
			return ""
		},
		// O PERSONAGEM tem a raça e o tipo dela (o osteon é morto-vivo, ALE-650).
		Nature:      book.CharacterNature(primaryRace(dto), int(row.Intelligence)),
		DamageTaken: engine.DamageTakenFrom(effects),
		WrittenDose: func(catalogID string) (string, string) {
			return sheet.WrittenDose(catalogID, dto.Level, computed)
		},
		ManaAvailable:      int(dto.ManaAvailable()),
		ChargesRecklessly:  sheet.OwnsPower(dto, engine.RecklessChargePowerID),
		StrikesImpulsively: sheet.OwnsPower(dto, engine.ImpulsiveStrikePowerID),
		UntilHit:           sheet.OwnsPower(dto, engine.UntilHitPowerID),
		FollowUps:          dto.Ruleset.FollowUpManeuvers(ec, sheet.ToStringSet(dto.Conditionals)),
		Stances:            stanceIDsOf(dto),
	}, nil
}

// primaryRace é a primeira raça da ficha, a que a ficha escreve como a dela; vazia na ficha sem raça.
func primaryRace(dto sheet.CharacterDTO) string {
	if len(dto.Races) == 0 {
		return ""
	}
	return dto.Races[0].Race
}

// stanceIDsOf são as posturas em pé do combatente, pelo ID.
func stanceIDsOf(dto sheet.CharacterDTO) []string {
	ids := make([]string, 0, len(dto.Stances))
	for _, stance := range dto.Stances {
		ids = append(ids, stance.PowerID)
	}
	return ids
}

// fromBlock: o NPC que o mestre escreveu. Ele não empunha arma do catálogo — o
// ataque dele é texto no bloco —, então serve de ALVO e não de atacante.
func (r Roster) fromBlock(
	ctx context.Context, campaignID int64, e live.InitiativeEntry,
) (Combatant, error) {
	row, err := r.gestureTx.Queries(ctx).GetCampaignCreature(ctx, *e.CreatureID)
	if err != nil {
		return Combatant{}, fmt.Errorf("carregar o bloco de %s: %w", e.Label, err)
	}
	// O BLOCO É DA CAMPANHA, e MEDIDO: sem esta linha, uma linha da fila com um
	// `CreatureID` de outra campanha devolvia a Defesa dela. Um inteiro só, mas
	// atravessando a fronteira entre duas mesas que não se conhecem.
	if row.Campaignid != campaignID {
		return Combatant{}, fmt.Errorf(
			"o bloco de %s não é desta campanha: %w", e.Label, app.ErrForbidden)
	}
	var block creature.Block
	if err := json.Unmarshal([]byte(row.Block), &block); err != nil {
		return Combatant{}, fmt.Errorf("o bloco de %s está ilegível: %w", e.Label, err)
	}
	// O INT DO BLOCO NUNCA É NULO: o bloco guarda um número, e a cópia do verbete para o bloco converte a nula em
	// ZERO de propósito (ver o `entry_to_block.go`). Então um Zumbi copiado para a campanha continua imune a veneno,
	// pelo TIPO, e deixa de ser imune a medo — a perda conhecida da cópia.
	mind := block.Intelligence
	return Combatant{EntryID: e.ID, Label: e.Label, Defense: block.Defense,
		Nature: book.CreatureNature{Kind: block.Kind, Intelligence: &mind}}, nil
}

// fromBestiary: o bestiário do livro.
func (r Roster) fromBestiary(e live.InitiativeEntry) (Combatant, error) {
	for _, entry := range book.Creatures() {
		if entry.ID == *e.MonsterID {
			// O VERBETE sabe dizer a Inteligência NULA — o travessão do livro, nil aqui.
			return Combatant{EntryID: e.ID, Label: e.Label, Defense: entry.Defense,
				Nature: book.CreatureNature{Kind: entry.Kind, Intelligence: entry.Intelligence}}, nil
		}
	}
	return Combatant{}, fmt.Errorf("o verbete %q não está no bestiário", *e.MonsterID)
}

// meleeOf acha o LUTA na ficha computada. Ele é a perícia que a manobra opõe
// (p234), e a ficha já o traz decomposto — reconstruí-lo aqui seria a segunda
// definição que o oráculo existe para impedir.
func meleeOf(computed engine.ComputedSheet) int {
	for _, pericia := range computed.Expertises {
		if pericia.Name == "Luta" {
			return pericia.Total
		}
	}
	return 0
}

// maneuverBonuses colhe o bônus de cada manobra do livro, de um lado.
//
// As cinco por nome, e não "as que têm modificador": um mapa montado a partir
// do que EXISTE devolveria zero para a manobra sem bônus e para a manobra
// escrita errada do mesmo jeito, e as duas coisas são diferentes.
func maneuverBonuses(effects engine.ItemEffects, lado engine.ManeuverRole) map[string]int {
	fora := map[string]int{}
	for _, manobra := range engine.ManeuversOfTheBook() {
		fora[manobra] = engine.ManeuverBonus(effects, manobra, lado)
	}
	return fora
}

// reducaoPorTipo achata a decomposição em "tipo → quanto", que é a forma que a
// regra de ataque consome. A decomposição guarda as FONTES porque a ficha as
// mostra; o ataque só precisa do número.
func reducaoPorTipo(rd engine.RdBreakdown) map[string]int {
	if len(rd.Typed) == 0 {
		return nil
	}
	out := make(map[string]int, len(rd.Typed))
	for _, entry := range rd.Typed {
		out[entry.Type] = entry.Total
	}
	return out
}
