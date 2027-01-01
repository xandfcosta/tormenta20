package sheet

import (
	"encoding/json"
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// A CONSTRUÇÃO da ficha.
//
// `Assemble` monta o agregado da ficha como ela está; `Compute` passa esse agregado
// pelo motor. Quem lê a ficha é o caso de uso (`character.Reads`): aqui nada vai ao banco.

// CampaignContext é o que o agregado lê da CAMPANHA, e não da linha do tempo da ficha: as regras opcionais
// desligadas, o mundo e os companheiros. A decisão o guarda, para remontar a ficha que segue os fatos sem voltar ao banco.
type CampaignContext struct {
	Ignored engine.IgnoredRules
	Ruleset *engine.Ruleset
	// Companions são os outros personagens da campanha, e Borrowed os parceiros que eles passaram a este.
	Companions []Companion
	Borrowed   []engine.PartnerLoan
}

// Assemble monta o agregado da ficha com o que a campanha dela diz, sem ler nada, na ordem em que a ficha guarda cada
// lista (`CharacterState.Arrange`).
func Assemble(state *CharacterState, campaign CampaignContext) (CharacterDTO, error) {
	dto := WithLevelChoices(characterScalarsFrom(state.CharacterRecord), slices.Clone(state.LevelChoices))
	dto.LentPartners, dto.BorrowedPartners, dto.Companions = state.Loans, campaign.Borrowed, campaign.Companions
	for _, race := range state.Races {
		dto.Races = append(dto.Races, RaceDTO{Race: race.Race})
	}
	for _, power := range state.GrantedPowers {
		dto.GodPowers = append(dto.GodPowers, power.PowerID)
	}
	if state.Picture != nil {
		dto.Picture = *state.Picture
	}
	dto.PiecePicture = state.PiecePicture
	dto.Classes, dto.Training = ClassesFrom(state.LevelChoices), trainingInForce(state.Training)
	for _, e := range state.Expertises {
		dto.Expertises = append(dto.Expertises, ExpertiseDTO{
			Name: e.Name, Attribute: e.Attribute, Trained: e.Trained, Custom: e.Custom,
		})
	}
	for _, item := range state.Items {
		dto.Items = append(dto.Items, itemFrom(item))
	}
	for _, effect := range state.Effects {
		line, err := effectFrom(effect)
		if err != nil {
			return dto, err
		}
		dto.ActiveEffects = append(dto.ActiveEffects, line)
	}
	dto.Spells = append(dto.Spells, state.Spells...)

	dto.IgnoredRules = campaign.Ignored
	dto.Ruleset = campaign.Ruleset

	// O estado de JOGO vem junto e não por rota própria: separado, a ficha abriria
	// com a Fúria desligada e a ligaria um instante depois, piscando os números
	// que ela muda.
	withPlayState(state, &dto)

	// OS POÇOS SÃO DERIVADOS, e é o último passo de propósito: eles dependem do
	// agregado inteiro — classes, raça, poderes, e os atributos já somados pelos
	// itens que as linhas acima carregaram.
	if err := withDerivedPools(&dto, state.Damage); err != nil {
		return dto, err
	}
	return dto, nil
}

// itemFrom é o item da mochila como a ficha o entrega. A lista e o mapa que o item não tem saem nulos.
func itemFrom(item CarriedItem) ItemDTO {
	dto := ItemDTO{
		ID: item.ID, CatalogID: item.CatalogID, Name: item.Name, Quantity: item.Quantity, Slots: item.Slots,
		Equipped: item.Equipped, Improvements: item.Improvements, Material: item.Material,
		MadeByOwner: item.MadeByOwner, Oversized: item.Oversized,
	}
	if item.Choice != nil {
		dto.Choice = *item.Choice
	}
	for _, chosen := range item.ImprovementChoices {
		if dto.ImprovementChoices == nil {
			dto.ImprovementChoices = map[string]string{}
		}
		dto.ImprovementChoices[chosen.ImprovementID] = chosen.Choice
	}
	for _, enchant := range item.Enchants {
		dto.Enchants = append(dto.Enchants, enchant.EnchantID)
		if enchant.Choice == nil {
			continue
		}
		if dto.EnchantChoices == nil {
			dto.EnchantChoices = map[string]string{}
		}
		dto.EnchantChoices[enchant.EnchantID] = *enchant.Choice
	}
	for _, dose := range item.Doses {
		dto.Doses = append(dto.Doses, dose.CatalogID)
	}
	return dto
}

// effectFrom é o efeito em curso como a ficha o entrega, com a conjuração que o abriu e as cargas que restam.
func effectFrom(effect ActiveEffect) (EffectDTO, error) {
	dto := EffectDTO{
		ID: effect.ID, Source: effect.Source, CatalogID: effect.CatalogID, Scope: effect.Scope,
		Modifiers: StoredModifiersOf(effect.Modifiers), CreatedAt: effect.CreatedAt,
	}
	if effect.Augments != nil {
		dto.CastHere, dto.CastAugments = true, []AugmentPick{}
		if err := json.Unmarshal([]byte(*effect.Augments), &dto.CastAugments); err != nil {
			return dto, fmt.Errorf("ler os aprimoramentos da conjuração do efeito %d: %w", effect.ID, err)
		}
	}
	if effect.Catalyst != nil {
		dto.CastCatalyst = *effect.Catalyst
	}
	if effect.Charges != nil {
		dto.Charges = int(*effect.Charges)
	}
	if len(effect.Partners) > 0 {
		dto.Partners = effect.Partners
		if spell, known := book.SpellByID(effect.CatalogID); known && spell.Partner != nil {
			dto.PartnerSource, dto.PartnerSpell = spell.Name, *spell.Partner
		}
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
func withDerivedPools(dto *CharacterDTO, damage DamageSet) error {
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
	dto.HpCurrent = WithinHitPoints(dto.HpMax-damage.HpDamage, dto.HpMax)
	dto.MpCurrent = WithinPool(dto.MpMax-damage.MpSpent, dto.MpMax)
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
// carregado pelo `character.Reads.Sheet`; ignorá-lo fazia a mesma ficha ter dois números.
//
// Medido: o crachá do topo da ficha dizia Defesa 12 e a aba Combate, 17 — a aba
// passa os condicionais de verdade (`sheetui.sheetForPanels`) e o crachá vinha
// por aqui. Nos oráculos, a Lenda de nível 20 erra por DEZ pontos de Defesa
// (ALE-357).
//
// São sete chamadores pelo `character.Reads.Computed`, e entre eles a Defesa do cartão do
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
func withPlayState(state *CharacterState, dto *CharacterDTO) {
	dto.Conditionals = append(dto.Conditionals, state.Conditionals...)
	dto.ActiveConditions = append(dto.ActiveConditions, state.Conditions...)
	dto.PowerUses = append(dto.PowerUses, state.PowerUses...)
	dto.Stances = append(dto.Stances, state.Stances...)
	if state.Riding != nil {
		dto.Mount = state.Riding.Partner
	}
	if state.WildShape != nil {
		dto.WildShape, dto.WildShapePaid = state.WildShape.engineShape(), state.WildShape.PmPaid
	}
}
