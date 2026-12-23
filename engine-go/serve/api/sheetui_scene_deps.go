package api

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/app/combat"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/serve/web/sheetui"
)

// A CENA DA FICHA, com adaptador próprio: o núcleo mais um `sheetRules`, que é
// onde as regras moram.
type sheetHost struct {
	sceneCore
	rules   sheetRules
	closing <-chan struct{}
	// strike é o caso de uso de ATACAR, e ele entra aqui porque a superfície
	// Ações rola daqui. É o MESMO que a cena da Mesa recebe — dois caminhos de
	// ataque com montagens diferentes divergiriam no dia em que um deles
	// ganhasse uma porta nova.
	strike combat.Strike
	// reads é quem diz se quem pede alcança a ficha: as portas que gravam na mesa conferem por conta própria
	// (ADR 0017), e não confiam na rota que as chamou.
	reads character.Reads
}

func (s *Server) sheetHost() sheetHost {
	return sheetHost{sceneCore: s.sceneCore(), rules: s.sheetRules(), strike: s.combatStrike(), closing: s.liveStreamsClosing,
		reads: s.characterReads()}
}

// O adaptador cumprindo a porta da FICHA (`sheetui.Deps`).
//
// O sinal de que a fronteira está no lugar é nenhum destes métodos desenhar
// nada — e nenhum handler da cena tocar banco fora do `Queries`.

// LoadCharacter e ComputeSheet atravessam pelo adaptador, e não pelo núcleo:
// só a ficha e a Mesa as pedem, e o núcleo é o que quase toda cena pede.
func (h sheetHost) LoadCharacter(ctx context.Context, c sqlcgen.Character) (sheet.CharacterDTO, error) {
	return h.rules.LoadCharacter(ctx, c)
}

func (h sheetHost) LoadRebuilt(ctx context.Context, c sqlcgen.Character) (sheet.CharacterDTO, error) {
	return h.rules.LoadRebuilt(ctx, c)
}

// CharacterChanged avisa a mesa e a ficha solta aberta que esta ficha mexeu.
func (h sheetHost) CharacterChanged(ctx context.Context, characterID int64) {
	h.rules.characterChanged(ctx, characterID)
}

// Bus e LiveStreamsClosing alimentam o fluxo ao vivo da ficha solta.
func (h sheetHost) Bus() *events.Bus                    { return h.rules.bus }
func (h sheetHost) LiveStreamsClosing() <-chan struct{} { return h.closing }

// ActionFitsOnTurn e SpendActionOnTurn levam o gesto da ficha ao turno da mesa
// em que este personagem está.
//
// Achar a mesa é do hospedeiro porque só ele tem o `session.Store`: a ficha
// pergunta por personagem, e a resposta atravessa a porta já decidida.
func (h sheetHost) ActionFitsOnTurn(ctx context.Context, characterID int64, cost engine.ActionCost) error {
	return h.rules.sessions.CharacterActionFits(ctx, characterID, cost)
}

func (h sheetHost) SpendActionOnTurn(ctx context.Context, characterID int64, cost engine.ActionCost) error {
	return h.rules.sessions.SpendCharacterAction(ctx, characterID, cost)
}

func (h sheetHost) MovementFitsOnTurn(ctx context.Context, characterID int64) error {
	return h.rules.sessions.CharacterMovementFits(ctx, characterID)
}

func (h sheetHost) GiveMovementOnTurn(ctx context.Context, characterID int64) error {
	return h.rules.sessions.GiveCharacterMovement(ctx, characterID)
}

func (h sheetHost) SpellActionFitsOnTurn(
	ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string,
) error {
	return h.rules.sessions.CharacterActionOnceFits(ctx, characterID, cost, onceKey, refusal)
}

func (h sheetHost) SpendSpellActionOnTurn(
	ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string,
) error {
	return h.rules.sessions.SpendCharacterActionOnce(ctx, characterID, cost, onceKey, refusal)
}

// PublishSkillTest leva o teste rolado na ficha para a mesa (p220-221).
//
// O NOME DE QUEM ROLOU sai daqui e não da cena da ficha: a faixa da mesa diz
// "Arwen · Atletismo", e a ficha não tem por que montar a frase que outra tela
// desenha. Quem sabe o nome é o agregado que o hospedeiro já carrega.
func (h sheetHost) PublishSkillTest(
	ctx context.Context, characterID int64, skill string, test engine.SkillTest, byHand bool,
) error {
	row, err := h.rules.gestureTx.Queries(ctx).GetCharacter(ctx, characterID)
	if err != nil {
		return fmt.Errorf("carregar o personagem %d para publicar o teste: %w", characterID, err)
	}
	roll := live.SkillTestRoll{
		Who: row.Name, Skill: skill,
		Roll: test.Roll, Modifier: test.Modifier, Total: test.Total,
		Natural20: test.Natural20, Natural1: test.Natural1,
		ByHand: byHand, UsedSkill: test.UsedSkill, Rolls: test.Rolls,
		// Quem rola é o DONO da ficha — a ficha só aceita gesto dele —, e o
		// rolar de novo é só dele (ALE-507).
		CharacterID: characterID, ByUserID: row.Ownerid,
	}
	for _, spent := range test.Spends {
		roll.Spends = append(roll.Spends, live.SkillTestPaid{Name: spent.Name, Bonus: spent.Bonus, PM: spent.PM})
	}
	return h.publishRoll(ctx, characterID, roll)
}

// PublishSpellCast põe a magia conjurada na mesa onde este personagem está, com o nome de quem conjurou, pela
// razão do `PublishSkillTest`.
func (h sheetHost) PublishSpellCast(ctx context.Context, who app.Caller, characterID int64, cast character.SpellCast) error {
	row, err := h.reads.ReachableSheet(ctx, who, characterID)
	if err != nil {
		return err
	}
	roll := live.SpellCastRoll{
		Who: row.Name, Source: cast.Name, ByText: cast.ByText,
		Save: cast.Save, DC: cast.DC, Range: cast.Range, Lingering: cast.Lingering,
		Kind: cast.Kind, Moment: cast.Moment, Option: cast.Option, Charges: cast.Charges,
		Bonuses: character.LiveBonuses(cast.Bonuses), VitalShare: cast.VitalShare,
		CharacterID: characterID, ByUserID: row.Ownerid,
	}
	for _, part := range cast.Parts {
		roll.Parts = append(roll.Parts, live.SpellCastPart{
			Dice: part.Dice, Kind: part.Kind, Note: part.Note, Rolls: part.Rolls, Total: part.Total, ByHand: part.ByHand,
			Maximized: part.Maximized,
		})
	}
	return h.publishRoll(ctx, characterID, roll)
}

// publishRoll põe a rolagem informada em cada sessão em curso das mesas deste personagem (ver GLOSSARY,
// **rolagem informada**). Sem sessão não faz nada, e não é erro: ver `startedTablesOf`.
func (h sheetHost) publishRoll(ctx context.Context, characterID int64, roll live.InformedRoll) error {
	var sessions []int64
	for _, table := range h.startedTablesOf(ctx, characterID) {
		sessions = append(sessions, table.SessionID)
	}
	return h.rules.sessions.RecordRollAcross(ctx, sessions, roll)
}

// ProposeStrikeOnTable rola o golpe — ou a manobra — da superfície Ações na
// mesa onde este personagem está.
//
// QUEM ATACA É A VEZ, resolvida CONTRA O BANCO, e é a mesma decisão do
// `proposeStrike` da cena da Mesa: o livro diz que quem age é quem está na vez
// (p231), e deixar o cliente dizer quem ataca seria o jogador rolando o ataque
// do companheiro.
//
// QUEM PEDE ALCANÇA A FICHA, e isso se confere aqui, antes de qualquer
// leitura da mesa: o dono ou o mestre da campanha da cópia. É por isso que o
// `OwnsAttacker` sai `true` e o papel sai "player" — quem ataca é o
// personagem da ficha, e o golpe sai em nome do DONO dela.
func (h sheetHost) ProposeStrikeOnTable(
	ctx context.Context, who app.Caller, characterID int64, strike sheetui.ActionStrike,
) error {
	row, err := h.reads.ReachableSheet(ctx, who, characterID)
	if err != nil {
		return err
	}
	for _, table := range h.startedTablesOf(ctx, characterID) {
		onTurn := table.OnTurn
		if onTurn == nil {
			continue
		}
		_, err = h.strike.Propose(ctx, app.Caller{ID: row.Ownerid}, "player", combat.Request{
			CampaignID:      table.CampaignID,
			SessionID:       table.SessionID,
			AttackerEntryID: onTurn.ID,
			TargetEntryID:   strike.TargetEntryID,
			Weapon:          strike.Weapon,
			OtherUse:        strike.OtherUse,
			Maneuver:        strike.Maneuver,
			Boost:           strike.Boost,
			Dose:            strike.Dose,
			Charge:          strike.Charge,
			ExtraStrike:     strike.ExtraStrike,
			ExtraPower:      strike.ExtraPower,
			Impulsive:       strike.Impulsive,
			TakesFollowUp:   strike.TakesFollowUp,
			Hand:            handOf(strike.Hand),
			OwnsAttacker:    true,
		})
		return err
	}
	// NENHUMA MESA COM A VEZ DELE é recusa e não silêncio: o gesto saiu de um
	// botão que só existe dentro de uma sessão, então chegar aqui sem vez quer
	// dizer que o turno virou entre o desenho e o clique. Calar faria o botão
	// parecer quebrado.
	return fmt.Errorf("não é a vez de %s: quem age é quem está na vez (p231)", row.Name)
}

// FireBlastOnTable põe na mesa o que o encanto dispara em vez do golpe (a bola de fogo da Flamejante, p335),
// pelo mesmo caminho do golpe: quem dispara é quem está na vez, e a mesa cobra a vez da rodada, a ação e o PM
// numa transação só (`session.Store.FireBlast`).
func (h sheetHost) FireBlastOnTable(
	ctx context.Context, who app.Caller, characterID int64, targetEntryID string, blast character.Blast,
) error {
	row, err := h.reads.ReachableSheet(ctx, who, characterID)
	if err != nil {
		return err
	}
	for _, table := range h.startedTablesOf(ctx, characterID) {
		onTurn := table.OnTurn
		if onTurn == nil {
			continue
		}
		_, err = h.rules.sessions.FireBlast(ctx, table.SessionID, live.BlastRoll{
			Who: row.Name, Weapon: blast.Weapon, Name: blast.Name,
			AttackerEntryID: onTurn.ID, TargetEntryID: targetEntryID,
			Dice: blast.Damage, Rolls: blast.Rolls, Total: blast.Total, ByHand: blast.ByHand,
			DamageType: blast.DamageType, Range: blast.Range, Save: blast.Save, DC: blast.DC, OnSave: blast.OnSave,
			BoostID: blast.ID, PM: blast.PM, CharacterID: characterID, ByUserID: row.Ownerid,
		})
		return err
	}
	return fmt.Errorf("não é a vez de %s: quem age é quem está na vez (p231)", row.Name)
}

// AimOnTable é o gesto de Mirar (p234), pelo mesmo caminho do golpe: quem mira é quem está na vez.
func (h sheetHost) AimOnTable(ctx context.Context, who app.Caller, characterID int64, targetEntryID, alsoSwitches string) error {
	if _, err := h.reads.ReachableSheet(ctx, who, characterID); err != nil {
		return err
	}
	for _, table := range h.startedTablesOf(ctx, characterID) {
		onTurn := table.OnTurn
		if onTurn == nil {
			continue
		}
		_, err := h.rules.sessions.Aim(ctx, table.SessionID, characterID, onTurn.ID, targetEntryID, alsoSwitches)
		return err
	}
	return fmt.Errorf("mirar é na sua vez (p234), e ela não está aberta em mesa nenhuma")
}

// HasAttackInProgress varre as mesas abertas do personagem. Erro ao ler uma delas
// sobe: sem saber, o gesto que depende desta resposta não pode seguir.
func (h sheetHost) HasAttackInProgress(ctx context.Context, characterID int64) (bool, error) {
	for _, table := range h.startedTablesOf(ctx, characterID) {
		state, err := h.rules.sessions.State(ctx, table.SessionID)
		if err != nil {
			return false, err
		}
		if live.HoldsTheCharacter(state, characterID) {
			return true, nil
		}
	}
	return false, nil
}

// startedTablesOf são as mesas do personagem cuja sessão começou (`session.Store.TablesOf`): é para elas que vão
// a rolagem e a proposta.
//
// SEM SESSÃO NÃO É ERRO e nem lista vazia é defeito: a ficha aberta sozinha rola
// e mostra o número a quem está olhando; o que não existe é mesa para onde
// publicar. Pelo mesmo motivo o erro de leitura é ENGOLIDO, com log — uma campanha
// ilegível não pode transformar um teste de perícia numa recusa.
func (h sheetHost) startedTablesOf(ctx context.Context, characterID int64) []session.CharacterTable {
	tables, err := h.rules.sessions.TablesOf(ctx, characterID)
	if err != nil {
		slog.Warn("mesas do personagem não lidas", "character_id", characterID, "err", err)
		return nil
	}
	return slices.DeleteFunc(tables, func(table session.CharacterTable) bool { return !table.Started })
}

// handOf leva a mão da magia da ficha para a manobra da mesa, ou nil.
func handOf(hand *sheetui.SpellHand) *combat.SpellHand {
	if hand == nil {
		return nil
	}
	return &combat.SpellHand{Name: hand.Name, Bonus: hand.Bonus}
}
