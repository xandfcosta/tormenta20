package sheet

import (
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// UseGate é a DECISÃO DE USAR desta ficha, com as entradas juntadas UMA vez: o PM, as regras de custo, as flags
// acesas e os usos já gastos. A tela, o gesto de usar e a entrada na postura perguntam a ele, e por isso
// respondem a mesma coisa — antes eram três montagens, duas fontes de flag e uma entrada na postura que pulava as
// recusas de flag e de limite. A regra em si é a `book.UseDecision`; o portão só a alimenta.
//
//	gate := UseGateOf(dto)
//	price, refusal := gate.Decide(spec, book.Use{Steps: 1, OnAlly: true})
type UseGate struct {
	dto   CharacterDTO
	rules engine.AbilityCostRules
	flags map[string]bool
	uses  map[string]PowerUse
	// maxSteps guarda o teto de cada habilidade já perguntada: ele pode pedir a ficha computada (o teto pelo
	// atributo), e a tela e a decisão o leem na mesma linha.
	maxSteps map[string]int
}

// UseGateOf monta o portão de uma ficha.
func UseGateOf(dto CharacterDTO) UseGate {
	gate := UseGate{dto: dto, flags: map[string]bool{}, uses: PowerUses(dto), maxSteps: map[string]int{}}
	effects, _, err := CharacterEffects(dto)
	if err != nil {
		return gate
	}
	gate.rules = effects.AbilityCostRules()
	// AS FLAGS SÃO OS CONDICIONAIS LIGADOS (decisão do dono): as mesmas que o motor aplica nos números. A postura
	// paga acende a dela ali, então o gesto que lia as posturas e a tela que lia os condicionais concordavam — por
	// coincidência, e não por construção.
	//
	// E a flag não está no banco: o banco guarda os condicionais ligados, e é o motor quem diz que flag cada um
	// acende — a pergunta "a Fúria está em pé?" é uma junção dos dois. Sem regras montáveis o mapa sai vazio, e
	// o poder de gatilho não é oferecido, que é o lado seguro.
	on := ToStringSet(dto.Conditionals)
	for _, conditional := range effects.Conditional {
		if conditional.Flag != "" && on[engine.FlagGroupID(conditional.Flag)] {
			gate.flags[conditional.Flag] = true
		}
	}
	return gate
}

// Decide é o preço do uso e a recusa, vazia quando pode (ver `book.UseDecision`).
func (g UseGate) Decide(spec book.Activation, use book.Use) (int, string) {
	used := g.Used(spec)
	price, refusal := book.UseDecision(spec, book.UseContext{
		CurrentPM: int(g.dto.ManaAvailable()), Cost: g.rules, MaxSteps: g.MaxSteps(spec),
		UsedThisScene: used.Scene, UsedToday: used.Day, Flags: g.flags,
	}, use)
	if refusal == "" && spec.CallsPartner() {
		refusal = g.partnerCallRefusal(spec)
	}
	return price, refusal
}

// partnerCallRefusal é por que o Usar não chama o parceiro da habilidade, ou vazio quando chama: sem o tipo
// escolhido o poder não dá parceiro nenhum, e o que a regra da mesa mantém já está lá. Cobrar nos dois casos seria
// o gesto mentindo.
func (g UseGate) partnerCallRefusal(spec book.Activation) string {
	partners, err := partnersOnSheet(g.dto, "chamar o parceiro")
	if err != nil {
		return err.Error()
	}
	partner, called := engine.PartnerCalledBy(partners, spec.ID)
	switch {
	case !called:
		return "escolha antes o tipo do parceiro, em Escolher, na aba Poderes"
	case partner.KeptBy != "":
		return "o parceiro já está sempre presente, pela regra da mesa " + partner.KeptBy + ": não é preciso chamá-lo"
	}
	return ""
}

// MaxSteps é o teto de degraus da habilidade (ver `PowerMaxSteps`): o MESMO que a decisão confere, para a tela
// não oferecer um contador que o gesto recusa.
func (g UseGate) MaxSteps(spec book.Activation) int {
	if max, known := g.maxSteps[spec.ID]; known {
		return max
	}
	max := PowerMaxSteps(g.dto, spec)
	g.maxSteps[spec.ID] = max
	return max
}

// Used são os usos já gastos da habilidade, os que a decisão confere contra o limite.
func (g UseGate) Used(spec book.Activation) PowerUse {
	return g.uses[spec.ID]
}

// CostRules são as regras de custo da ficha, para quem escreve o preço sem decidir (o rótulo, a prévia).
func (g UseGate) CostRules() engine.AbilityCostRules {
	return g.rules
}

// DecidedPrice é o preço do uso, ou a recusa como erro com o nome da habilidade.
func DecidedPrice(dto CharacterDTO, spec book.Activation, use book.Use) (int, error) {
	price, refusal := UseGateOf(dto).Decide(spec, use)
	if refusal != "" {
		return 0, fmt.Errorf("%s: %s", spec.Name, refusal)
	}
	return price, nil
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

// UseAsked é o uso de um poder pedido e já conferido contra o livro: o verbete, a escolha de quem usa, o PM que o
// uso custa, os poderes que o acompanham e, no poder que é declaração, a flag que ele liga. Sai do `UseAskedOf`;
// o `app/` rola o PV que o uso custa, e a decisão o grava pelo `Decision.SpendTheUse`.
type UseAsked struct {
	Spec        book.Activation
	Choice      UseChoice
	Price       int
	Riders      []book.Activation
	Declaration string
}

// UseAskedOf confere o uso de `powerID` contra o livro, sem escrever nada: o poder de usar, a posse, e a decisão
// de usar inteira (flag, limite, teto de degraus e PM), com o dobro que só um poder da ficha autoriza.
//
//	asked, err := sheet.UseAskedOf(dto, book.ActivationOf(id, ""), id, sheet.UseChoice{Steps: 1})
func UseAskedOf(dto CharacterDTO, spec *book.Activation, powerID string, choice UseChoice) (UseAsked, error) {
	if spec == nil {
		return UseAsked{}, fmt.Errorf("o poder %q não tem ativação no catálogo", powerID)
	}
	if spec.Kind != "instant" {
		return UseAsked{}, fmt.Errorf("%q não é um poder de usar", spec.Name)
	}
	// SÓ USA O PODER QUEM O TEM. A decisão abaixo pergunta o PM, os usos e as
	// flags — nenhuma delas é sobre o dono —, então um bárbaro gastava 1 PM no
	// En Garde do bucaneiro (p48) e queimava o "1/cena" dele. Irmão da recusa
	// de postura (`Decision.AssumeStance`), e pela mesma razão: a tela não oferece o gesto, e a
	// fronteira é o servidor.
	if !OwnsActivation(dto, *spec) {
		return UseAsked{}, fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
	}
	if flag := book.DeclaredFlag(*spec); flag != "" {
		return UseAsked{Spec: *spec, Choice: choice, Declaration: flag}, nil
	}
	// A DECISÃO INTEIRA, pelo mesmo portão da tela: flag, limite, teto de degraus e o PM para o preço deste uso,
	// com o alvo que o gesto diz (a Caridade, p83).
	cost, err := DecidedPrice(dto, *spec, book.Use{Steps: choice.Steps, OnAlly: choice.OnAlly})
	if err != nil {
		return UseAsked{}, err
	}
	riders := RidersOf(dto, *spec)
	if choice.Doubled && !book.RidersDouble(*spec, riders) {
		return UseAsked{}, fmt.Errorf("%s: nenhum poder da ficha dobra este uso (o Inimigo de (Criatura), p51)", spec.Name)
	}
	return UseAsked{Spec: *spec, Choice: choice, Price: cost, Riders: riders}, nil
}

// SpendTheUse grava o uso conferido pelo `UseAskedOf`, com o PV que ele custou (`hpLost`, nil no que não custa PV):
// o PM antes do contador, porque é ele que pode faltar — somar o uso antes deixaria um uso gasto por um poder que
// não saiu —, o PV pela poça temporária, o uso contado e o que o poder concede. A declaração só liga a flag dela.
//
//	err := d.SpendTheUse(&dto, asked, nil)
func (d *Decision) SpendTheUse(dto *CharacterDTO, asked UseAsked, hpLost *int) error {
	if asked.Declaration != "" {
		return d.Declare(*dto, asked.Spec.Name, asked.Declaration)
	}
	if _, _, err := d.SpendMana(dto, asked.Price); err != nil {
		return err
	}
	if hpLost != nil {
		if err := d.DamageHitPoints(dto, *hpLost); err != nil {
			return err
		}
	}
	if scope := book.ChargedScope(asked.Spec); scope != "" {
		if err := d.UsePower(asked.Spec.ID, scope); err != nil {
			return fmt.Errorf("somar o uso de %q: %w", asked.Spec.ID, err)
		}
	}
	mods := book.GrantModifiersWithRiders(asked.Spec, asked.Choice.Steps, asked.Riders, asked.Choice.Doubled)
	if len(mods) > 0 {
		world, ch, err := EngineSheetOf(*dto, "conceder "+asked.Spec.Name)
		if err != nil {
			return err
		}
		mods = world.GrownByTormenta(ch, mods)
	}
	return d.GrantTheEffect(asked.Spec, mods)
}
