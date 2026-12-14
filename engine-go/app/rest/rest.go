// Package rest são os gestos do painel de RECUPERAÇÃO, e os dois não fazem a
// mesma coisa.
//
// O glossário já brigou com essa confusão e ganhou (ALE-233): **`rest` é o
// PAINEL**, e dentro dele mora UMA ação de descanso — o **descanso de dia**, que
// é a palavra do livro (T20 p106) e devolve PV e PM. A outra, **expirar efeitos
// de cena**, não devolve ponto nenhum: ela encerra a duração "cena". Os nomes
// daqui seguem essa divisão, e nenhum chama a primeira de descanso.
//
// # Por que um caso de uso, e não um método de adaptador
//
// Os três gestos por ficha têm DOIS chamadores, que é o sinal que paga a camada:
// a mesa inteira (o mestre descansando o grupo) e a própria ficha (o jogador
// encerrando a cena dele, pela aba Efeitos). Enquanto viviam no `serve/api`, o
// segundo chamador só os alcançava porque estava no mesmo pacote.
//
// # A CONTA não está aqui
//
// A recuperação por nível e acomodação é regra do livro e mora pura em
// `domain/sheet` (`AfterNightRest`), com o exemplo trabalhado do Helior a
// prendê-la. O que este pacote faz é autorizar, chamar a conta, gravar e
// espelhar.
package rest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Access é a porta de entrada de UM personagem: o dono passa, o mestre de uma
// campanha dele passa, o administrador passa, e mais ninguém.
//
// O admin entra pela mesma porta do dono e do mestre: uma mesa que ele
// administra inclui as fichas que estão nela (ALE-120).
type Access struct {
	queries *sqlcgen.Queries
}

func NewAccess(q *sqlcgen.Queries) Access { return Access{queries: q} }

// Character carrega a ficha e cobra a trava.
func (a Access) Character(ctx context.Context, who app.Caller, id int64) (sqlcgen.Character, error) {
	row, err := journal.QueriesOf(ctx, a.queries).GetCharacter(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return row, fmt.Errorf("o personagem %d não existe: %w", id, app.ErrNotFound)
	}
	if err != nil {
		return row, fmt.Errorf("carregar o personagem %d: %w", id, err)
	}
	if row.Ownerid == who.ID || who.IsAdmin {
		return row, nil
	}
	gm, err := journal.QueriesOf(ctx, a.queries).IsCampaignGmForCharacter(ctx, sqlcgen.IsCampaignGmForCharacterParams{
		Characterid: id, Ownerid: who.ID,
	})
	if err != nil {
		return row, fmt.Errorf("conferir se %d mestra o personagem %d: %w", who.ID, id, err)
	}
	if !gm {
		return row, fmt.Errorf("o personagem %d é de outra pessoa: %w", id, app.ErrForbidden)
	}
	return row, nil
}

// Scopes são os gestos por FICHA: o que acaba quando a cena ou o dia acaba.
type Scopes struct {
	queries  *sqlcgen.Queries
	catalogs *engine.Catalogs
	access   Access
}

func NewScopes(q *sqlcgen.Queries, catalogs *engine.Catalogs) Scopes {
	return Scopes{queries: q, catalogs: catalogs, access: NewAccess(q)}
}

// Access é a trava deste pacote, exposta para quem precisa só dela.
func (s Scopes) Access() Access { return s.access }

// EndScene expira a duração "cena" da ficha: os efeitos de escopo `scene`, os
// usos "1/cena" e as posturas.
//
// Os três juntos, e é isso que a ALE-220 consertou: o encerrar da SESSÃO não
// limpava efeito nenhum, e a bênção de duração "cena" sobrevivia à cena. Hoje
// existe um caminho só, e o da sessão chega aqui uma ficha por vez.
func (s Scopes) EndScene(ctx context.Context, who app.Caller, characterID int64) error {
	if _, err := s.access.Character(ctx, who, characterID); err != nil {
		return err
	}
	if err := journal.QueriesOf(ctx, s.queries).DeleteEffectsByScope(ctx, sqlcgen.DeleteEffectsByScopeParams{
		Characterid: characterID, Scope: "scene",
	}); err != nil {
		return fmt.Errorf("expirar os efeitos de cena do personagem %d: %w", characterID, err)
	}
	return s.clearScenePlay(ctx, characterID)
}

// EndDay expira a cena E o dia. É o descanso do livro, e por isso leva os dois
// escopos: dormir encerra a cena em curso junto.
func (s Scopes) EndDay(ctx context.Context, who app.Caller, characterID int64) error {
	if _, err := s.access.Character(ctx, who, characterID); err != nil {
		return err
	}
	if err := journal.QueriesOf(ctx, s.queries).DeleteSceneAndDayEffects(ctx, characterID); err != nil {
		return fmt.Errorf("expirar os efeitos de dia do personagem %d: %w", characterID, err)
	}
	if err := s.clearScenePlay(ctx, characterID); err != nil {
		return err
	}
	if err := journal.QueriesOf(ctx, s.queries).ClearCharacterPowerUsesByScope(ctx, sqlcgen.ClearCharacterPowerUsesByScopeParams{
		Characterid: characterID, Scope: "day",
	}); err != nil {
		return fmt.Errorf("zerar os usos de dia do personagem %d: %w", characterID, err)
	}
	return nil
}

// clearScenePlay leva os usos "1/cena", as posturas e o que durava UMA VEZ.
//
// A duração de turno entra aqui porque o fim da cena é a outra ponta dela: o
// giro da vez a expira enquanto o combate corre (p233), e uma cena encerrada
// logo depois de uma reação nunca gira. Sem isto o "1 turno" sobreviveria à
// própria cena, que é o defeito que a ALE-220 já consertou para a duração
// "cena".
func (s Scopes) clearScenePlay(ctx context.Context, characterID int64) error {
	if err := journal.QueriesOf(ctx, s.queries).DeleteEffectsByScope(ctx, sqlcgen.DeleteEffectsByScopeParams{
		Characterid: characterID, Scope: engine.TurnScope(),
	}); err != nil {
		return fmt.Errorf("expirar os efeitos de turno do personagem %d: %w", characterID, err)
	}
	// E O QUE DURAVA ATÉ A PRÓXIMA VEZ (a guarda aberta da investida, p235):
	// fora de combate não há próxima vez, e a cena é a rede embaixo dela.
	if err := journal.QueriesOf(ctx, s.queries).DeleteEffectsByScope(ctx, sqlcgen.DeleteEffectsByScopeParams{
		Characterid: characterID, Scope: engine.OwnTurnScope(),
	}); err != nil {
		return fmt.Errorf("expirar os efeitos até a próxima vez do personagem %d: %w", characterID, err)
	}
	// Os interruptores que dependem da vez têm a mesma rede: fora de combate não há vez que os desligue.
	for _, end := range []string{engine.SwitchEndsTurn, engine.SwitchEndsOwnTurn} {
		for _, key := range s.catalogs.SwitchesEndingAt(end) {
			if err := journal.QueriesOf(ctx, s.queries).RemoveCharacterConditional(ctx, sqlcgen.RemoveCharacterConditionalParams{
				Characterid: characterID, Conditionalid: key,
			}); err != nil {
				return fmt.Errorf("desligar %s do personagem %d: %w", key, characterID, err)
			}
		}
	}
	if err := journal.QueriesOf(ctx, s.queries).ClearCharacterPowerUsesByScope(ctx, sqlcgen.ClearCharacterPowerUsesByScopeParams{
		Characterid: characterID, Scope: "scene",
	}); err != nil {
		return fmt.Errorf("zerar os usos de cena do personagem %d: %w", characterID, err)
	}
	return s.dropStancesAndTheirSwitches(ctx, characterID)
}

// dropStancesAndTheirSwitches baixa as posturas E desliga a chave de grupo de
// cada uma.
//
// AS DUAS JUNTAS, porque entrar numa postura escreve nos dois lugares: a linha
// de `character_stances`, que é o que a tela LÊ, e a chave do grupo em
// `character_conditionals`, que é o que o motor OBEDECE. Baixar só a primeira
// produz o pior estado possível — a aba Efeitos não mostra postura nenhuma e o
// ataque continua com o bônus dela, sem nada na tela para desligar (ALE-423).
//
// A chave sai POR POSTURA e não por um `DELETE … LIKE 'flag:%'`: a mesma tabela
// guarda os situacionais que o jogador ligou à mão, e uma varredura por prefixo
// apagaria o que ela não veio apagar no dia em que um condicional de flag não
// vier de postura.
func (s Scopes) dropStancesAndTheirSwitches(ctx context.Context, characterID int64) error {
	stances, err := journal.QueriesOf(ctx, s.queries).ListCharacterStances(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler as posturas do personagem %d: %w", characterID, err)
	}
	if err := journal.QueriesOf(ctx, s.queries).ClearCharacterStances(ctx, characterID); err != nil {
		return fmt.Errorf("baixar as posturas do personagem %d: %w", characterID, err)
	}
	for _, stance := range stances {
		if err := journal.QueriesOf(ctx, s.queries).RemoveCharacterConditional(ctx, sqlcgen.RemoveCharacterConditionalParams{
			Characterid: characterID, Conditionalid: engine.FlagGroupID(stance.Flag),
		}); err != nil {
			return fmt.Errorf("desligar a postura %q do personagem %d: %w",
				stance.Flag, characterID, err)
		}
	}
	return nil
}

// NightRest aplica a recuperação de uma noite e GRAVA. Devolve os vitais novos
// para quem chama espelhá-los no rastreador.
//
// A conta é do livro e mora pura no `domain/sheet`: aqui só se autoriza, chama e
// grava.
func (s Scopes) NightRest(
	ctx context.Context, who app.Caller, characterID int64, condition string,
) (sheet.RestedVitals, error) {
	row, err := s.access.Character(ctx, who, characterID)
	if err != nil {
		return sheet.RestedVitals{}, err
	}
	traits, err := s.restTraitsOf(ctx, row)
	if err != nil {
		return sheet.RestedVitals{}, err
	}
	// A conta do livro recebe o poço DERIVADO e não a coluna: o descanso devolve
	// uma fração do máximo, e com o máximo velho um personagem que subiu de nível
	// recuperaria pelo teto de ontem.
	var after sheet.RestedVitals
	if _, err := sheet.ApplyToPools(ctx, journal.QueriesOf(ctx, s.queries), s.catalogs, row,
		func(pools sheet.Pools) (sheet.Pools, error) {
			after = sheet.AfterNightRest(row.Level, condition, traits,
				sheet.RestedVitals{HpCurrent: pools.HpCurrent, MpCurrent: pools.MpCurrent},
				pools.HpMax, pools.MpMax)
			pools.HpCurrent, pools.MpCurrent = after.HpCurrent, after.MpCurrent
			return pools, nil
		}); err != nil {
		return sheet.RestedVitals{}, fmt.Errorf("gravar os vitais do personagem %d: %w", characterID, err)
	}
	return after, nil
}

// restTraitsOf são as características de descanso da ficha — Estoico, Rato das
// Ruas, golem… (p106, ALE-488) —, lidas das flags que o catálogo levanta.
//
// O ERRO SOBE: sem a ficha computada não dá para saber se o goblin recupera o
// nível inteiro, e descansar assim mesmo é afirmar que ele não tem nada.
func (s Scopes) restTraitsOf(ctx context.Context, row sqlcgen.Character) (sheet.RestTraits, error) {
	dto, err := sheet.Load(ctx, journal.QueriesOf(ctx, s.queries), s.catalogs, row)
	if err != nil {
		return sheet.RestTraits{}, fmt.Errorf("montar a ficha %d para o descanso: %w", row.ID, err)
	}
	effects, _, err := sheet.CharacterEffects(dto)
	if errors.Is(err, sheet.ErrSheetWithoutRules) {
		return sheet.RestTraits{}, nil
	}
	if err != nil {
		return sheet.RestTraits{}, fmt.Errorf("converter a ficha %d para o descanso: %w", row.ID, err)
	}
	return sheet.RestTraitsOf(effects.Flags), nil
}
