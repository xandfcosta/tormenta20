package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// AssumeStance decide a entrada na postura `powerID` com os degraus `steps` pagos. O teto de degraus sai do nível
// NA CLASSE, e a irmã a derrubar sai das posturas em pé da ficha.
//
//	err := d.AssumeStance(&dto, "class.barbaro.furia", 1)
func (d *Decision) AssumeStance(dto *CharacterDTO, powerID string, steps int) error {
	spec := stanceActivation(powerID)
	if spec == nil {
		return fmt.Errorf("%q não é uma postura do livro", powerID)
	}
	// SÓ ASSUME A POSTURA QUEM A TEM. O teto de degraus já se lia do nível NA
	// CLASSE (p40) e dá ZERO para quem não tem o poder, então um bárbaro entrava
	// na Inspiração do bardo (p44) com `steps: 0`: 2 PM cobrados, linha gravada,
	// e a aba Efeitos oferecendo encerrar. A tela nunca ofereceu o gesto — e é
	// por isso que a recusa mora aqui, porque travar na UI é UX (ALE-423).
	if !OwnsActivation(*dto, *spec) {
		return fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
	}
	cost, err := DecidedPrice(*dto, *spec, book.Use{Steps: steps})
	if err != nil {
		return err
	}
	// UMA POSTURA POR VEZ, no grupo dela — *"você só pode manter uma postura
	// por vez"* (p54).
	//
	// A anterior cai ANTES de a nova subir, no mesmo gesto: a ordem inversa
	// deixaria as duas em pé no intervalo, e é exatamente esse intervalo que a
	// regra proíbe.
	//
	// SEM COBRAR NADA pela saída: o livro cobra para ASSUMIR, e trocar de
	// postura é um gesto só.
	if err := dropsTheOtherStances(d, *dto, *spec); err != nil {
		return err
	}
	// UMA CHAVE, a do GRUPO, que o fato da postura liga junto com ela. A Fúria mexe em ataque, dano, Defesa e testes de
	// Vontade, e metade ligada é uma ficha que soma metade de uma regra do
	// livro — aqui isso deixou de ser possível de representar.
	//
	// Antes eram N linhas, uma por condicional, calculadas pela coleta no
	// instante de entrar. Isso tinha um segundo defeito além do tamanho: sair
	// recalculava o conjunto, então uma ficha que subisse de nível DENTRO da
	// postura deixava condicional ligado para trás.
	if err := d.EnterStance(dto, powerID, steps, cost); err != nil {
		return fmt.Errorf("entrar na postura %q: %w", powerID, err)
	}
	if err := writeStanceDegrees(d, *spec, powerID, steps, func(id string) bool { return OwnsPower(*dto, id) }); err != nil {
		return err
	}
	return applyStanceGrants(d, *dto, powerID)
}

// writeStanceDegrees grava o que os degraus PAGOS valem, num efeito ativo com a
// chave do poder da postura.
//
// # POR QUE UM EFEITO ATIVO, e não uma coluna
//
// O `character_stances` já guarda `steps`, e durante três fatias ele foi o
// único lugar onde o degrau existia: cobrado, gravado, e lido por NINGUÉM. O
// número vinha de poderes que o catálogo concedia por nível, então pagar o
// degrau e não pagar davam o mesmo bônus (ALE-423).
//
// Fazer o motor ler a coluna seria dar a ele um segundo caminho de entrada só
// para isto. O efeito ativo é o caminho que JÁ existe para "estado de jogo que
// vira modificador" — é por ele que passam o bônus cumulativo e a reserva de PV
// temporários —, e ele vem com o escopo de cena, a aba Efeitos e a expiração de
// graça.
//
// NO MESMO GESTO que a cobrança: o degrau é exatamente o que
// o PM extra comprou. Um commit que cobrasse o PM e perdesse o bônus é o defeito
// que esta função existe para consertar.
//
// ESCOPO CENA porque a postura é de cena: o `EndScene` apaga os efeitos de cena
// e baixa as posturas no mesmo gesto, então os dois morrem juntos sem ninguém
// precisar lembrar.
func writeStanceDegrees(
	d *Decision, spec book.Activation, powerID string, steps int, owns func(powerID string) bool,
) error {
	mods := book.StanceDegreeModifiers(powerID, steps, owns)
	if len(mods) == 0 {
		return nil
	}
	if err := d.ApplyEffect(EffectLine{
		Source: "power", CatalogID: spec.ID, Scope: "scene",
		Modifiers: ModifiersColumn(mods),
	}); err != nil {
		return fmt.Errorf("gravar os %d degraus de %q: %w", steps, spec.ID, err)
	}
	return nil
}

// stanceActivation acha a ativação da postura pelo ID dela.
func stanceActivation(powerID string) *book.Activation {
	if _, found := book.StancesFromCatalog()[powerID]; !found {
		return nil
	}
	return book.ActivationOf(powerID, "")
}

// applyStanceGrants liga o que a postura concede A QUEM TEM O PODER, na mesma decisão — ver o cabeçalho do
// arquivo.
//
// A POSSE É PERGUNTADA AQUI, e não na `FlagGrants`: aquela lista o que a FLAG
// concede, e a concessão é um poder à parte da postura. A Alma de Bronze (p41)
// não tem `grantedAtLevel` — é poder de bárbaro ELETIVO, de vaga —, e o bárbaro
// que não a escolheu entrava em fúria com a reserva de PV dela (ALE-423).
//
// Mesma pergunta e mesma forma do bônus cumulativo, três arquivos ao lado
// (`cumulative.go`): sem a posse, todo bárbaro acumularia.
func applyStanceGrants(d *Decision, dto CharacterDTO, powerID string) error {
	for _, spec := range book.FlagGrants(powerID) {
		if spec.Grant.Kind != book.GrantTempHP || !OwnsActivation(dto, spec) {
			continue
		}
		// O ATRIBUTO É O DA FICHA JÁ NA POSTURA, como a reserva valeria lida depois do gesto.
		inStance, err := d.Sheet()
		if err != nil {
			return err
		}
		howMuch, ok := tempHpAmount(inStance, spec.Grant.Attribute)
		if !ok {
			continue
		}
		if err := d.ApplyEffect(EffectLine{
			Source: "power", CatalogID: spec.ID, Scope: spec.Grant.Scope,
			Modifiers: TempPoolColumn(TempHpTarget, howMuch, "PV temporários"),
		}); err != nil {
			return fmt.Errorf("gravar a poça de %d PV temporários de %q: %w", howMuch, spec.ID, err)
		}
	}
	return nil
}

// dropsTheOtherStances encerra as posturas do MESMO GRUPO que estejam em pé.
//
// Ela lê o que está aceso na ficha e não a lista inteira do grupo: encerrar uma
// postura que não está em pé seria trabalho à toa, e o `LeaveStance` não
// reclamaria.
func dropsTheOtherStances(d *Decision, dto CharacterDTO, entering book.Activation) error {
	group := entering.StanceGroup
	if group == "" {
		return nil
	}
	for _, sibling := range book.StanceSiblings(group, entering.ID) {
		if _, standing := dto.StanceOn(sibling.ID); !standing {
			continue
		}
		if err := d.EndStance(sibling.ID); err != nil {
			return fmt.Errorf("trocar de postura: %w", err)
		}
	}
	return nil
}

// WildShapeFits confere a forma contra o quadro da p63 e os poderes do druida, e devolve a forma como se grava e o
// PM que ela custa.
func WildShapeFits(dto CharacterDTO, shape engine.WildShape) (engine.WildShape, int, error) {
	if _, found := engine.WildShapeStatsOf(shape.Form, shape.Tier); !found {
		return shape, 0, fmt.Errorf("a forma %q no nível %q não está no quadro da p63", shape.Form, shape.Tier)
	}
	if err := primalFormFits(dto, shape); err != nil {
		return shape, 0, err
	}
	stats, _ := engine.WildShapeStatsOfShape(shape)
	if powerID := engine.WildTierPowerID(shape.Tier); !OwnsPower(dto, powerID) {
		return shape, 0, fmt.Errorf("a forma %s pede o poder %s, e o personagem não o tem (p62)", shape.Tier, powerName(powerID))
	}
	if !slices.Contains(engine.WildShapeDamageTypes, shape.DamageType) {
		return shape, 0, fmt.Errorf("o dano da arma da forma é corte, impacto ou perfuração (p63), e veio %q", shape.DamageType)
	}
	if _, chosen := stats.Moves[shape.Movement]; stats.Moves != nil && !chosen {
		return shape, 0, fmt.Errorf("a %s pede o deslocamento escolhido (p63), e veio %q", engine.WildFormName(shape.Form), shape.Movement)
	}
	if stats.Moves == nil {
		shape.Movement = ""
	}
	// O custo da forma passa pelas regras de custo da ficha, com a classe do poder dela.
	cost := AbilityCostRules(dto).Price(engine.WildTierPM(shape.Tier), book.ClassOfPower(engine.WildTierPowerID(shape.Tier)))
	return shape, cost, nil
}

// primalFormFits confere a segunda forma da Forma Primal (p62): ela pede o poder, é OUTRO animal ("dois
// tipos"), e a arma e o tamanho vêm de uma das duas.
func primalFormFits(dto CharacterDTO, shape engine.WildShape) error {
	if shape.Second == "" {
		return nil
	}
	if !OwnsPower(dto, engine.PrimalFormPowerID) {
		return fmt.Errorf("a segunda forma pede o poder Forma Primal (p62), e o personagem não o tem")
	}
	if shape.Second == shape.Form {
		return fmt.Errorf("a Forma Primal são dois tipos de animais (p62), e veio %s duas vezes", engine.WildFormName(shape.Form))
	}
	if _, found := engine.WildShapeStatsOf(shape.Second, shape.Tier); !found {
		return fmt.Errorf("a segunda forma %q no nível %q não está no quadro da p63", shape.Second, shape.Tier)
	}
	for _, from := range []engine.WildForm{shape.WeaponFrom, shape.SizeFrom} {
		if from != "" && from != shape.Form && from != shape.Second {
			return fmt.Errorf("a arma e o tamanho vêm de uma das duas formas (%s ou %s), e veio %q",
				engine.WildFormName(shape.Form), engine.WildFormName(shape.Second), from)
		}
	}
	return nil
}

// powerName é o nome do poder para a recusa, ou o id quando o catálogo não o conhece.
func powerName(id string) string {
	if power, found := book.ClassPowers()[id]; found {
		return power.Name
	}
	return id
}

// tempHpAmount é quanto de PV temporário um poder concede: o NÍVEL do
// personagem mais o total computado do atributo-chave.
//
// Devolve `false` em vez de erro quando não dá para responder — motor ausente,
// ficha que não computa, atributo que o poder cita e a ficha não tem. Quem
// chama trata os três do mesmo jeito: não concede nada. Uma concessão de zero
// gravaria uma linha de efeito que a aba mostraria valendo nada.
func tempHpAmount(dto CharacterDTO, attribute string) (int, bool) {
	if dto.Ruleset == nil {
		return 0, false
	}
	computed, err := Compute(dto)
	if err != nil {
		return 0, false
	}
	attr, found := computed.Attributes[attribute]
	if !found {
		return 0, false
	}
	return int(dto.Level) + attr.Total, true
}

// GrantTheEffect grava o que o poder CONCEDE, num efeito ativo com a chave dele: o efeito É o que o PM comprou, e
// sai na mesma decisão que o cobra. Um commit que cobrasse o 1 PM da Armadura de Allihanna (p21) e perdesse os +2
// na Defesa é o defeito que esta função existe para não deixar acontecer.
//
// Chave igual à do PODER, que é o que faz usar de novo REESCREVER a mesma linha
// em vez de abrir uma segunda — o `active_effects` é único em (personagem,
// catálogo, escopo), e o livro não empilha a mesma fonte consigo.
func (d *Decision) GrantTheEffect(spec book.Activation, mods []engine.Modifier) error {
	// QUE LINHA SE GRAVA é do livro, pela espécie da concessão (`book.Activation.EffectLine`).
	written, writes := spec.EffectLine(mods)
	if !writes {
		return nil
	}
	if err := d.ApplyEffect(EffectLine{
		Source: "power", CatalogID: spec.ID, Scope: spec.Grant.Scope,
		Modifiers: ModifiersColumn(written),
	}); err != nil {
		return fmt.Errorf("gravar a concessão de %q: %w", spec.ID, err)
	}
	return nil
}
