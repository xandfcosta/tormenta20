package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// AS POSTURAS.
//
// Entrar em Fúria não é uma escrita: a irmã do grupo cai, o PM sai, o pagamento é registrado, os condicionais da
// postura sobem e as CONCESSÕES dela (a reserva de PV temporários da Alma de Bronze, p41) se aplicam. O registro
// do pagamento existe para SAIR não devolver PM — é para isso que a tabela `character_stances` serve.
//
// TUDO NUMA DECISÃO SÓ, com a vez cobrada na mesma transação: o que falha no meio desfaz a entrada inteira — a
// concessão que falha leva junto o PM e a postura —, porque uma ação é um commit (ver "O diário" em
// docs/infra.md). Houve uma regra contrária, a da concessão aplicada depois do commit para não derrubar a postura
// paga; ela valia enquanto cada escrita tinha a sua transação, e caiu com o gesto único.

// EnterStance entra numa postura com os degraus escolhidos, e cobra da vez a ação que ela pede: livre na Fúria
// (p40), padrão na Inspiração (p44), movimento nas Posturas de Combate (p54).
//
//	err := cmds.EnterStance(ctx, who, 7, "class.barbaro.furia", 1)
func (cmds Commands) EnterStance(ctx context.Context, who app.Caller, characterID int64, powerID string, steps int) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "entrar na postura "+powerID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.costsTheTurn(ctx, characterID, stanceActionCost(powerID, *dto), func() error {
				return enterStance(d, dto, powerID, steps)
			})
		})
}

// enterStance decide a entrada. O teto de degraus sai do nível NA CLASSE, e a irmã a derrubar sai das posturas
// em pé da ficha.
func enterStance(d *sheet.Decision, dto *sheet.CharacterDTO, powerID string, steps int) error {
	spec := stanceActivation(powerID)
	if spec == nil {
		return fmt.Errorf("%q não é uma postura do livro", powerID)
	}
	// SÓ ASSUME A POSTURA QUEM A TEM. O teto de degraus já se lia do nível NA
	// CLASSE (p40) e dá ZERO para quem não tem o poder, então um bárbaro entrava
	// na Inspiração do bardo (p44) com `steps: 0`: 2 PM cobrados, linha gravada,
	// e a aba Efeitos oferecendo encerrar. A tela nunca ofereceu o gesto — e é
	// por isso que a recusa mora aqui, porque travar na UI é UX (ALE-423).
	if !sheet.OwnsActivation(*dto, *spec) {
		return fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
	}
	cost, err := decidedPrice(*dto, *spec, book.Use{Steps: steps})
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
	if err := writeStanceDegrees(d, *spec, powerID, steps, func(id string) bool { return sheet.OwnsPower(*dto, id) }); err != nil {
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
	d *sheet.Decision, spec book.Activation, powerID string, steps int, owns func(powerID string) bool,
) error {
	mods := book.StanceDegreeModifiers(powerID, steps, owns)
	if len(mods) == 0 {
		return nil
	}
	if err := d.ApplyEffect(sheet.EffectLine{
		Source: "power", CatalogID: spec.ID, Scope: "scene",
		Modifiers: sheet.ModifiersColumn(mods),
	}); err != nil {
		return fmt.Errorf("gravar os %d degraus de %q: %w", steps, spec.ID, err)
	}
	return nil
}

// UsePower gasta um uso de um poder instantâneo: cobra o PM e soma o contador.
//
// Os `steps` são os degraus A MAIS que o jogador pagou, no poder que os vende —
// a Marca da Presa (p50) troca o dado pela linha seguinte da tabela a cada um.
// Zero no poder que não vende degrau.
//
// As duas escritas são de coisas diferentes — o PM é da ficha, o contador é do
// estado de jogo — e a ordem importa: o PM primeiro, porque é ele que pode
// faltar. Somar o uso antes deixaria um uso gasto por um poder que não saiu.
//
// O que volta é o custo em PV rolado, para a faixa da mesa o informar (`rollTheHPCost`); nil quando o uso não
// custa PV.
func (p Plays) UsePower(
	ctx context.Context, row sqlcgen.Character, dto sheet.CharacterDTO, powerID string, choice UseChoice,
) (*SpellCast, error) {
	steps := choice.Steps
	spec := book.ActivationOf(powerID, "")
	if spec == nil {
		return nil, fmt.Errorf("o poder %q não tem ativação no catálogo", powerID)
	}
	if spec.Kind != "instant" {
		return nil, fmt.Errorf("%q não é um poder de usar", spec.Name)
	}
	// SÓ USA O PODER QUEM O TEM. A decisão abaixo pergunta o PM, os usos e as
	// flags — nenhuma delas é sobre o dono —, então um bárbaro gastava 1 PM no
	// En Garde do bucaneiro (p48) e queimava o "1/cena" dele. Irmão da recusa
	// de postura (ALE-423), e pela mesma razão: a tela não oferece o gesto, e a
	// fronteira é o servidor.
	if !sheet.OwnsActivation(dto, *spec) {
		return nil, fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
	}
	if flag := book.DeclaredFlag(*spec); flag != "" {
		return nil, p.declare(ctx, dto, spec.Name, flag)
	}
	// A DECISÃO INTEIRA, pelo mesmo portão da tela: flag, limite, teto de degraus e o PM para o preço deste uso,
	// com o alvo que o gesto diz (a Caridade, p83).
	cost, err := decidedPrice(dto, *spec, book.Use{Steps: steps, OnAlly: choice.OnAlly})
	if err != nil {
		return nil, err
	}
	riders := RidersOf(dto, *spec)
	if choice.Doubled && !book.RidersDouble(*spec, riders) {
		return nil, fmt.Errorf("%s: nenhum poder da ficha dobra este uso (o Inimigo de (Criatura), p51)", spec.Name)
	}
	hpPaid, err := p.rollTheHPCost(*spec, choice.HPTold)
	if err != nil {
		return nil, err
	}
	mods := book.GrantModifiersWithRiders(*spec, steps, riders, choice.Doubled)
	scope := book.ChargedScope(*spec)
	if scope == "" && spec.Grant == nil && hpPaid == nil {
		// Sem limite COBRADO, sem concessão e sem PV não há contador nem efeito, e sobra
		// uma escrita só: a transação seria um bloqueio que ninguém pediu.
		return nil, chargeMp(ctx, p.gestureTx.Queries(ctx), p.catalogs, row, cost)
	}
	if err := p.inTx(ctx, "usar o poder "+spec.ID, func(ctx context.Context, q *sqlcgen.Queries) error {
		if err := chargeMp(ctx, q, p.catalogs, row, cost); err != nil {
			return err
		}
		if hpPaid != nil {
			if err := p.loseHitPoints(ctx, q, row, hpPaid.Parts[0].Total); err != nil {
				return err
			}
		}
		if scope != "" {
			if err := sheet.UsePower(ctx, q, row.ID, spec.ID, scope); err != nil {
				return fmt.Errorf("somar o uso de %q: %w", spec.ID, err)
			}
		}
		return writeGrantedEffect(ctx, q, row.ID, *spec, mods)
	}); err != nil {
		return nil, err
	}
	return hpPaid, nil
}

// writeGrantedEffect grava o que o poder CONCEDE, num efeito ativo com a chave
// dele.
//
// DENTRO DA TRANSAÇÃO, ao contrário da concessão da postura: lá a reserva que
// falha não pode derrubar uma postura já paga; aqui o efeito É o que o PM
// comprou. Um commit que cobrasse o 1 PM da Armadura de Allihanna (p21) e
// perdesse os +2 na Defesa é o defeito que esta função existe para consertar.
//
// Chave igual à do PODER, que é o que faz usar de novo REESCREVER a mesma linha
// em vez de abrir uma segunda — o `active_effects` é único em (personagem,
// catálogo, escopo), e o livro não empilha a mesma fonte consigo.
func writeGrantedEffect(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, spec book.Activation, mods []engine.Modifier,
) error {
	// QUE LINHA SE GRAVA é do livro, pela espécie da concessão (`book.Activation.EffectLine`).
	written, writes := spec.EffectLine(mods)
	if !writes {
		return nil
	}
	if _, err := sheet.ApplyEffect(ctx, q, characterID, sheet.EffectLine{
		Source: "power", CatalogID: spec.ID, Scope: spec.Grant.Scope,
		Modifiers: sheet.ModifiersColumn(written),
	}); err != nil {
		return fmt.Errorf("gravar a concessão de %q: %w", spec.ID, err)
	}
	return nil
}

// chargeMp tira o PM da ficha, sem deixar o saldo abaixo de zero.
//
// O piso é do funil e vale para todo gesto, mas a razão dele é desta cobrança: a
// decisão que autorizou o gasto foi tomada com o saldo LIDO antes, e cobrar até
// o fundo é melhor que gravar um PM negativo, que a tela desenharia como barra
// para trás. A cobrança FICA dentro da transação — o `_txlock=immediate`
// serializa a escrita, mas a leitura que autorizou o gasto aconteceu fora dela.
func chargeMp(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs,
	row sqlcgen.Character, howMuch int,
) error {
	if howMuch <= 0 {
		return nil
	}
	// PELO FUNIL DE GASTO, que drena a poça temporária antes do poço (p106).
	// Com `MpCurrent -= n` direto, o bardo com a poça do Golpe Mágico cheia
	// pagaria a postura com o mana de verdade e ficaria com a poça intocada.
	_, err := sheet.SpendMana(ctx, q, cat, row, howMuch)
	return err
}

// inTx roda o corpo na transação do gesto, com o contexto e o caderno dela, e o `which` entra na mensagem de
// falha: um "abrir a transação" sem o gesto não diz qual dos três estourou. O corpo recebe o contexto DO GESTO
// porque o de fora não o carrega: o fato da ficha gravado por ele sairia fora da transação.
func (p Plays) inTx(ctx context.Context, which string, body func(context.Context, *sqlcgen.Queries) error) error {
	return p.gestureTx.Do(ctx, which, func(ctx context.Context) error { return body(ctx, p.gestureTx.Queries(ctx)) })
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
func applyStanceGrants(d *sheet.Decision, dto sheet.CharacterDTO, powerID string) error {
	for _, spec := range book.FlagGrants(powerID) {
		if spec.Grant.Kind != book.GrantTempHP || !sheet.OwnsActivation(dto, spec) {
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
		if err := d.ApplyEffect(sheet.EffectLine{
			Source: "power", CatalogID: spec.ID, Scope: spec.Grant.Scope,
			Modifiers: sheet.TempPoolColumn(sheet.TempHpTarget, howMuch, "PV temporários"),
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
func dropsTheOtherStances(d *sheet.Decision, dto sheet.CharacterDTO, entering book.Activation) error {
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

// OpenTheGuard grava a penalidade na Defesa que a investida CONFIRMADA deixa em
// quem investiu: –2, ou –5 na Imprudente, "até o seu próximo turno" (p235,
// p42, ALE-499). Quem a expira é a virada da vez dele, ou o fim da cena.
//
// Chave única por ficha (`engine.ChargeEffectID`): investir de novo reescreve
// a linha, e duas guardas abertas não somam — é a mesma guarda.
func (p Plays) OpenTheGuard(ctx context.Context, characterID int64, charge string) error {
	mods := engine.ChargeGuardModifiers(charge)
	if len(mods) == 0 {
		return nil
	}
	return p.writeTheGuard(ctx, characterID, engine.ChargeEffectID, mods)
}

// OpenTheImpulsiveGuard grava o –5 na Defesa que o Golpe Imprudente confirmado deixa "até o início de seu
// próximo turno" (p77, ALE-651), pelo mesmo caminho da guarda da investida e com a chave dele: as duas são
// guardas diferentes, e o livro não diz que uma cobre a outra.
func (p Plays) OpenTheImpulsiveGuard(ctx context.Context, characterID int64) error {
	return p.writeTheGuard(ctx, characterID, engine.ImpulsiveStrikeEffectID, engine.ImpulsiveStrikeGuardModifiers())
}

// writeTheGuard grava uma guarda aberta, que a volta da vez de quem a abriu expira.
func (p Plays) writeTheGuard(ctx context.Context, characterID int64, effectID string, mods []engine.Modifier) error {
	if _, err := sheet.ApplyEffect(ctx, p.gestureTx.Queries(ctx), characterID, sheet.EffectLine{
		Source: "rule", CatalogID: effectID, Scope: engine.OwnTurnScope(),
		Modifiers: sheet.ModifiersColumn(mods),
	}); err != nil {
		return fmt.Errorf("gravar a guarda aberta do personagem %d: %w", characterID, err)
	}
	return nil
}
