package engine

// O TAMANHO DA CRIATURA NA FICHA (p106–107, Tab. 1-21).
//
// A tabela tem três colunas que a ficha lê: o modificador de Furtividade, o de
// manobras — o mesmo número com o sinal trocado — e, do texto da p106, o passo
// da arma que a criatura usa ("Minúsculas usam armas reduzidas, que causam um
// passo a menos de dano"; Grandes e Enormes, um a mais; Colossais, dois).
//
// O tamanho vem da RAÇA PRIMÁRIA, como o deslocamento (ALE-383), e não da
// coluna `size` da ficha: a coluna é um espelho escrito no nascimento, e foi um
// espelho assim que fez dois anões andarem 9m.
//
// O espaço ocupado é a quarta coluna, e a conta em quadrados é do TABULEIRO
// (`FootprintForSize`); daqui sai só o tamanho que a decide (`SizeOnTheMap`).

// sizeRow é uma linha da Tab. 1-21 vista pela ficha.
type sizeRow struct {
	stealth, maneuver, weaponSteps int
}

// sizesOnTheSheet, pela forma normalizada do nome (`normalizeSizeKey`). O
// Médio não tem linha porque não tem modificador nenhum (p106).
var sizesOnTheSheet = map[string]sizeRow{
	"minusculo": {stealth: 5, maneuver: -5, weaponSteps: -1},
	"pequeno":   {stealth: 2, maneuver: -2},
	"grande":    {stealth: -2, maneuver: 2, weaponSteps: 1},
	"enorme":    {stealth: -5, maneuver: 5, weaponSteps: 1},
	"colossal":  {stealth: -10, maneuver: 10, weaponSteps: 2},
}

// SizeOnTheMap é o tamanho que decide o espaço do personagem no mapa (p107), escrito: montado, o da montaria (p261); na Forma
// Selvagem que muda o tamanho, o da forma; senão, o da raça.
//
//	world.SizeOnTheMap(knight) // "Grande" no cavalo, "Médio" a pé
func (r *Ruleset) SizeOnTheMap(ch Character) string {
	if riding, mounted := r.RidingOf(ch); mounted {
		return riding.Size
	}
	if stats, shaped := activeWildShape(ch); shaped && stats.Size != "" {
		return sizeLabels[stats.Size]
	}
	return sizeLabels[r.riderSizeKey(ch)]
}

// sizedRace é a raça que dá o tamanho: a primária, ou a emprestada. Nula para a que o catálogo não conhece,
// que conta como Média.
func (r *Ruleset) sizedRace(ch Character) *RaceAttributeEntry {
	if len(ch.Races) == 0 {
		return nil
	}
	sized := ch.Races[0].Race
	if borrowed := r.borrowedSizeRace(ch); borrowed != "" {
		sized = borrowed
	}
	return r.raceEntryByID(sized)
}

// raceSizeKey é o tamanho na forma normalizada, ou "" para a raça desconhecida.
func (r *Ruleset) raceSizeKey(ch Character) string {
	race := r.sizedRace(ch)
	if race == nil {
		return ""
	}
	return normalizeSizeKey(race.Size)
}

// oversizedStep são os passos de dano a mais da arma feita para uma categoria acima de quem a usa, sobre o
// passo do tamanho que a ficha já soma. O passo é da categoria da ARMA: a do Médio é a normal do Pequeno
// (p142), e a do Enorme é a aumentada do Grande (p106). O Goblin paga o -5 e rola o mesmo dado.
func oversizedStep(sizeKey string) int {
	switch sizeKey {
	case "pequeno", "grande":
		return 0
	}
	return 1
}

// raceSizeItem é o tamanho da raça primária como fonte de modificador, ou nil
// para o Médio e para a raça que o catálogo não conhece.
//
//	r.raceSizeItem(goblin) // Tamanho: Pequeno — Furtividade +2, manobras –2
func (r *Ruleset) raceSizeItem(ch Character) *ActiveItem {
	race := r.sizedRace(ch)
	// O tamanho da Forma Selvagem substitui o da raça, e entra pela forma (`wildShapeAsAnItem`).
	if race == nil || formSizeReplacesTheRace(ch) {
		return nil
	}
	row, differs := sizesOnTheSheet[normalizeSizeKey(race.Size)]
	if !differs {
		return nil
	}
	mods := []Modifier{{
		Target: ModifierTarget{K: "expertise", Name: "Furtividade"}, Amount: row.stealth, BonusType: "untyped",
	}}
	// As cinco manobras, dos DOIS lados do teste oposto: quem é pequeno derruba
	// pior e resiste pior a ser derrubado (p234).
	for _, maneuver := range ManeuversOfTheBook() {
		for _, role := range []ManeuverRole{ManeuverOffense, ManeuverDefense} {
			mods = append(mods, Modifier{
				Target: ModifierTarget{K: "maneuver", Name: maneuver, Scope: string(role)},
				Amount: row.maneuver, BonusType: "untyped",
			})
		}
	}
	if row.weaponSteps != 0 {
		mods = append(mods, Modifier{
			Target: ModifierTarget{K: "damageStep", Scope: "all"}, Amount: row.weaponSteps, BonusType: "untyped",
		})
	}
	return &ActiveItem{
		SourceID: "tamanho-" + normalizeSizeKey(race.Size), Source: "Tamanho: " + race.Size,
		Equipped: &vestedWear, Modifiers: mods,
	}
}
