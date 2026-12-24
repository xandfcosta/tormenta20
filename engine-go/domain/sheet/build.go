package sheet

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A CONSTRUÇÃO da ficha.
//
// `Assemble` monta o agregado das linhas já lidas; `Compute` passa esse agregado
// pelo motor. Quem lê as linhas é o caso de uso (`character.LoadSheet`,
// `character.DecideOnSheet`): aqui nada vai ao banco.

// CampaignContext é o que o agregado lê da CAMPANHA, e não da linha do tempo da ficha: as regras opcionais
// desligadas e o mundo. A decisão o guarda, para remontar a ficha que segue os fatos sem voltar ao banco.
type CampaignContext struct {
	Ignored engine.IgnoredRules
	Ruleset *engine.Ruleset
}

// Assemble monta o agregado das linhas da ficha com o que a campanha dela diz, sem ler nada, em ordem estável:
// raças, classes, itens e efeitos por id, perícias por nome, magias por `learnedAt`.
func Assemble(rows RowSet, campaign CampaignContext) (CharacterDTO, error) {
	c := rows.Character
	dto := CharacterScalarsFrom(c)
	dto = WithLevelChoices(dto, LevelChoicesFrom(rows.LevelChoices))
	for _, race := range rows.Races {
		dto.Races = append(dto.Races, RaceDTO{Race: race})
	}
	if rows.GrantedPowers != nil {
		dto.GodPowers = rows.GrantedPowers
	}
	dto.Classes = ClassesFrom(rows.LevelChoices)
	for _, e := range rows.Expertises {
		dto.Expertises = append(dto.Expertises, ExpertiseDTO{
			Name: e.Name, Attribute: e.Attribute, Trained: e.Trained != 0, Custom: e.Custom != 0,
		})
	}

	// EM LOTE, e não uma consulta por arma: a mochila é desenhada inteira, e
	// perguntar por item seria N+1 num laço que já existe.
	enchants, choices := map[int64][]string{}, OverlayChoices{}
	for _, row := range rows.Enchants {
		enchants[row.Itemid] = append(enchants[row.Itemid], row.Enchantid)
		choices.Add(row.Itemid, row.Enchantid, row.Choice)
	}
	choiceOf := map[int64]string{}
	for _, row := range rows.ItemChoices {
		choiceOf[row.Itemid] = row.Choice
	}
	madeByOwner := map[int64]bool{}
	for _, id := range rows.MadeByOwner {
		madeByOwner[id] = true
	}
	improvementChoices := OverlayChoices{}
	for _, row := range rows.ImprovementChoices {
		improvementChoices.Add(row.Itemid, row.Improvementid, sql.NullString{String: row.Choice, Valid: true})
	}
	dosesByItem := map[int64][]string{}
	for _, dose := range rows.Doses {
		dosesByItem[dose.Itemid] = append(dosesByItem[dose.Itemid], dose.Catalogid)
	}
	for _, it := range rows.Items {
		dto.Items = append(dto.Items, ItemDTO{
			ID: it.ID, CatalogID: dbvalue.NullToPtr(it.Catalogid), Name: it.Name,
			Quantity: it.Quantity, Slots: it.Slots, Equipped: dbvalue.NullToPtr(it.Equipped),
			Improvements: it.Improvements, Material: dbvalue.NullToPtr(it.Material),
			Enchants: enchants[it.ID], EnchantChoices: choices[it.ID], Choice: choiceOf[it.ID],
			ImprovementChoices: improvementChoices[it.ID], MadeByOwner: madeByOwner[it.ID],
			Oversized: slices.Contains(rows.Oversized, it.ID), Doses: dosesByItem[it.ID],
		})
	}

	var err error
	if dto.ActiveEffects, err = effectsFrom(rows.Effects, rows.CastAugments, rows.Charges); err != nil {
		return dto, err
	}
	for _, sp := range rows.Spells {
		dto.Spells = append(dto.Spells, SpellDTO{
			ID: sp.ID, CatalogSpellID: sp.Catalogspellid, Prepared: sp.Prepared != 0, LearnedAt: sp.Learnedat,
		})
	}

	dto.IgnoredRules = campaign.Ignored
	dto.Ruleset = campaign.Ruleset

	// O estado de JOGO vem junto e não por rota própria: separado, a ficha abriria
	// com a Fúria desligada e a ligaria um instante depois, piscando os números
	// que ela muda.
	withPlayState(rows, &dto)

	// OS POÇOS SÃO DERIVADOS, e é o último passo de propósito: eles dependem do
	// agregado inteiro — classes, raça, poderes, e os atributos já somados pelos
	// itens que as linhas acima carregaram.
	if err := withDerivedPools(&dto, rows.Damage); err != nil {
		return dto, err
	}
	return dto, nil
}

// withDerivedPools troca os poços GRAVADOS pelos derivados, e o atual pelo que
// sobra do dano.
//
// # Por que o máximo não pode vir da coluna
//
// Ele vinha, e era recomputado só em gesto de ESCRITA — nascer, passo de
// atributo, degrau de nível. Um catálogo que mudasse o poço de uma classe não
// alcançava ninguém até o próximo desses gestos, e a própria semente tinha um
// bardo com 31 PM gravados contra 33 derivados: o Carisma total dele subiu de 3
// para 5, e o poder "Magias (1º círculo)" soma o Carisma no total (p44).
//
// Decisão do dono: se o catálogo mudou, as regras do mundo mudaram, logo os
// personagens acompanham (ALE-355).
//
// # E o ATUAL sai de uma subtração, e não de outra coluna
//
// `pvAtual = máximo derivado − dano`. Guardar o atual seria guardar um valor que
// depende de um número derivado; o que é ESTADO é quanto o personagem apanhou.
//
// O que isso compra vem de graça: subir de nível entrega os PV novos já
// preenchidos, e um máximo que ENCOLHE leva o atual junto — as duas regras que o
// `ShiftedByNewMax` e o `ClampedToNewMax` implementavam à mão, e que precisavam
// do máximo ANTIGO para diferenciar.
//
// # O catálogo é obrigatório, e isso é a decisão do arranque
//
// Sem ele não há poço para derivar, e as saídas seriam servir zero PV ou cair na
// coluna velha — a segunda verdade que esta mudança existe para apagar. O
// `cmd/api` já se recusa a subir sem catálogo; aqui a recusa é a mesma, dita
// para quem montar um agregado sem ele.
func withDerivedPools(dto *CharacterDTO, damage sqlcgen.CharacterDamage) error {
	if dto.Ruleset == nil {
		return fmt.Errorf("sem o mundo resolvido não há poço a derivar para a ficha %d", dto.ID)
	}
	ec, err := EngineCharacterFrom(*dto)
	if err != nil {
		return fmt.Errorf("montar o personagem do motor (%d): %w", dto.ID, err)
	}
	pools := dto.Ruleset.VitalsForCharacter(ec)

	dto.HpMax, dto.MpMax = int64(pools.PvMax), int64(pools.PmMax)
	// O `WithinHitPoints` e não uma conta própria: `máximo − dano` preso entre o
	// limiar da morte e o teto é a MESMA regra que o funil aplica ao gravar. O
	// piso importa nos dois pela mesma razão — dano que sobreviveu a um máximo
	// que ENCOLHEU: com 60 de dano num poço que virou 50 o PV é –10, e passar
	// disso é passar do limiar (p236).
	dto.HpCurrent = WithinHitPoints(dto.HpMax-damage.Hpdamage, dto.HpMax)
	dto.MpCurrent = WithinPool(dto.MpMax-damage.Mpspent, dto.MpMax)
	return nil
}

// engineCharacterFrom leva o agregado até o `engine.Character` por JSON: os dois
// têm a mesma forma, então a ida e volta não perde nada.
func EngineCharacterFrom(dto CharacterDTO) (engine.Character, error) {
	var ec engine.Character
	b, err := json.Marshal(dto)
	if err != nil {
		return ec, err
	}
	return ec, json.Unmarshal(b, &ec)
}

// Compute computa a ficha de um agregado JÁ CARREGADO.
//
// Separado do `computeSheet` para a cena de personagens, que precisa da ficha de
// TODOS de uma vez: ela já tem os agregados na mão, e passar por `computeSheet`
// faria cada personagem ser lido do banco DUAS vezes — uma na lista e outra
// dentro dele.
// # OS CONDICIONAIS DO JOGADOR ENTRAM, e é o agregado que os traz
//
// Aqui passava-se `map[string]bool{}` — um conjunto vazio inventado por quem
// computa. O `dto.Conditionals` é o opt-in que o jogador LIGOU e que já vem
// carregado pelo `character.LoadSheet`; ignorá-lo fazia a mesma ficha ter dois números.
//
// Medido: o crachá do topo da ficha dizia Defesa 12 e a aba Combate, 17 — a aba
// passa os condicionais de verdade (`sheetui.sheetForPanels`) e o crachá vinha
// por aqui. Nos oráculos, a Lenda de nível 20 erra por DEZ pontos de Defesa
// (ALE-357).
//
// São sete chamadores pelo `character.LoadAndCompute`, e entre eles a Defesa do cartão do
// Grupo na Mesa — que é a tela que o cabeçalho do `sheetForPanels` citava como
// aquela de quem a ficha não podia discordar.
func Compute(dto CharacterDTO) (engine.ComputedSheet, error) {
	if dto.Ruleset == nil {
		return engine.ComputedSheet{}, fmt.Errorf(
			"a ficha %d chegou sem o mundo dela; quem a montou não passou pelo `sheet.Load`", dto.ID)
	}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		return engine.ComputedSheet{}, err
	}
	return dto.Ruleset.ComputeSheet(ec, ToStringSet(dto.Conditionals)), nil
}

// withPlayState anexa o estado de jogo ao DTO da ficha: as condições do livro, os situacionais, os usos de
// poder, as posturas, a montaria e a forma selvagem.
//
// Vai JUNTO com a ficha em vez de num endpoint próprio porque a tela precisa dele
// inteiro para desenhar o primeiro quadro.
func withPlayState(rows RowSet, dto *CharacterDTO) {
	dto.Conditionals = rows.Conditionals
	if rows.Conditions != nil {
		dto.ActiveConditions = rows.Conditions
	}
	for _, u := range rows.PowerUses {
		dto.PowerUses = append(dto.PowerUses, PowerUseDTO{PowerID: u.Powerid, Scope: u.Scope, Used: u.Used})
	}
	for _, st := range rows.Stances {
		dto.Stances = append(dto.Stances, StanceDTO{PowerID: st.Powerid, Steps: st.Steps, PmPaid: st.Pmpaid})
	}
	for _, partner := range rows.Mount {
		dto.Mount = partner
	}
	for _, shape := range rows.WildShape {
		dto.WildShape = &engine.WildShape{
			Form: engine.WildForm(shape.Form), Tier: engine.WildTier(shape.Tier),
			DamageType: shape.Damagetype, Movement: engine.WildMovement(shape.Movement),
		}
		dto.WildShapePaid = shape.Pmpaid
	}
	if dto.WildShape == nil {
		return
	}
	for _, row := range rows.Primal {
		dto.WildShape.Second = engine.WildForm(row.Secondform)
		dto.WildShape.WeaponFrom, dto.WildShape.SizeFrom = engine.WildForm(row.Weaponfrom), engine.WildForm(row.Sizefrom)
	}
}

// OverlayChoices são as escolhas das sobreposições, por item e por sobreposição: a do encanto (o tipo da
// Anticriatura) e a da melhoria (a magia do Harmonizado). Só a que pede escolha tem linha: o item sem
// nenhuma fica fora do mapa, e a ficha a lê como nula.
type OverlayChoices map[int64]map[string]string

func (c OverlayChoices) Add(itemID int64, enchant string, choice sql.NullString) {
	if !choice.Valid {
		return
	}
	if c[itemID] == nil {
		c[itemID] = map[string]string{}
	}
	c[itemID][enchant] = choice.String
}

// effectsFrom junta a cada efeito a conjuração que o abriu e as cargas que restam.
func effectsFrom(
	effects []sqlcgen.ListActiveEffectsByCharacterRow, castAugments []sqlcgen.EffectCastAugment,
	charges []sqlcgen.EffectCharge,
) ([]EffectDTO, error) {
	picksOf := make(map[int64][]AugmentPick, len(castAugments))
	for _, row := range castAugments {
		picks := []AugmentPick{}
		if err := json.Unmarshal([]byte(row.Augments), &picks); err != nil {
			return nil, fmt.Errorf("ler os aprimoramentos da conjuração do efeito %d: %w", row.Effectid, err)
		}
		picksOf[row.Effectid] = picks
	}
	chargesOf := make(map[int64]int, len(charges))
	for _, row := range charges {
		chargesOf[row.Effectid] = int(row.Remaining)
	}
	var out []EffectDTO
	for _, ef := range effects {
		picks, cast := picksOf[ef.ID]
		out = append(out, EffectDTO{
			ID: ef.ID, Source: ef.Source, CatalogID: ef.Catalogid, Scope: ef.Scope,
			Modifiers: StoredModifiersOf(ef.Modifiers), CreatedAt: ef.Createdat, CastHere: cast, CastAugments: picks,
			Charges: chargesOf[ef.ID],
		})
	}
	return out, nil
}
