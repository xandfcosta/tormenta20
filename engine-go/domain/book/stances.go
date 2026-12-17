package book

import (
	"sync"

	"t20engine/domain/engine"
)

// AS POSTURAS DO CATÁLOGO, ligadas à flag que cada uma acende.

// Stance é uma postura do livro vista de fora: a flag que ela acende, o nome, o
// custo e a página.
type Stance struct {
	Flag string
	Name string
	PM   int
	Page int
	// ID é o do poder que a concede, para quem precisa perguntar a posse.
	ID string
	// Group é o conjunto de mutuamente exclusivas — ver `Activation.StanceGroup`.
	Group string
	// Action é o que ASSUMI-LA custa do turno: livre na Fúria, padrão na
	// Inspiração, movimento nas Posturas de Combate (p54).
	Action string
}

var (
	stancesOnce   sync.Once
	stancesByFlag map[string]Stance
)

// StancesFromCatalog liga as ativações de `kind: "stance"` à flag que elas
// acendem.
//
// Ela morava na cena da ficha e subiu na ALE-351, pela mesma razão do
// `activation_rules.go`: quem decide entrar numa postura é o caso de uso, e ele
// não alcança o `serve/web`.
//
// A FLAG DECLARADA VENCE, e a derivada é o recuo. De onde quer que venha, a
// flag de uma postura É o ID do poder que a concede, e o
// `TestEveryStanceFlagIsItsPowerID` cobra: ela fica gravada no recibo, no
// situacional, no silêncio do mestre e nos fatos, e um nome à parte do ID
// podia mudar calado e deixá-los órfãos.
//
// A derivação lê o `condition.flag` dos modificadores do poder de mesmo id, e
// ela existe porque a flag do catálogo e a que os modificadores usam têm de ser
// a MESMA. Ela continua atendendo a Fúria e a Inspiração, que não declaram
// nada — e o que a obrigou a ganhar companhia foram as Posturas de Combate
// (p54): três das seis não têm modificador nenhum, então não há de onde
// derivar. Ver o campo `Flag` da `Activation`.
//
// Havia um TERCEIRO recuo, que procurava a flag num poder de id SUFIXADO
// (`inspiracao-1`, `-2`, …): o catálogo punha os modificadores da Inspiração
// nos degraus numerados e deixava o id base sem nenhum. Os degraus numerados
// eram a divergência que a ALE-423 consertou — eles concediam por NÍVEL o bônus
// que o livro VENDE —, e com eles fora as duas posturas carregam o bônus no
// poder de id exato. O recuo deixou de ter o que achar.
func StancesFromCatalog() map[string]Stance {
	stancesOnce.Do(func() {
		stancesByFlag = map[string]Stance{}
		flags := ClassPowerFlags()
		for _, a := range Activations() {
			if a.Kind != "stance" {
				continue
			}
			flag := a.Flag
			if flag == "" {
				flag = flags[a.ID]
			}
			if flag == "" {
				continue
			}
			stancesByFlag[flag] = Stance{
				Flag: flag, Name: a.Name, PM: ActivationPm(a), Page: a.BookPage,
				Group: a.StanceGroup, Action: a.Action, ID: a.ID,
			}
		}
	})
	return stancesByFlag
}

// StanceSiblings são as OUTRAS posturas do mesmo grupo — as que esta derruba ao
// ser assumida (p54).
//
// Grupo vazio não tem irmã nenhuma: a Fúria não derruba a Inspiração.
func StanceSiblings(group, flag string) []Stance {
	if group == "" {
		return nil
	}
	outside := []Stance{}
	for _, s := range StancesFromCatalog() {
		if s.Group == group && s.Flag != flag {
			outside = append(outside, s)
		}
	}
	return outside
}

// FlagGrants são as ativações de gatilho daquela flag que CONCEDEM algo.
//
// Ela diz o que a FLAG concede, e não o que ESTA ficha tem: a concessão é um
// poder à parte da postura, e pode ser eletivo. A premissa escrita aqui era que
// filtrar seria folga — *"quem chega aqui já entrou na postura, e a postura é de
// uma classe"* —, e ela vale para a POSTURA e é falsa para a CONCESSÃO: a Alma
// de Bronze (p41) é poder de bárbaro de vaga, e quem não a escolheu entrava em
// fúria com a reserva de PV dela (ALE-423).
//
// Quem APLICA pergunta a posse (`applyStanceGrants`); quem APAGA, no fim da
// postura, continua querendo a lista inteira.
func FlagGrants(flag string) []Activation {
	outside := []Activation{}
	for _, spec := range Activations() {
		if spec.RequiresFlag == flag && spec.Grant != nil {
			outside = append(outside, spec)
		}
	}
	return outside
}

// StanceBase são os modificadores que esta postura liga no degrau ZERO, lidos
// do PODER que a concede.
//
// Eles saem do catálogo e não de uma lista escrita à mão: a Fúria mexe em
// ataque e dano, a Inspiração em perícia, a Muralha em Defesa e Reflexos, e
// três das Posturas de Combate não mexem em nada. Uma lista fixa acertava as
// duas primeiras posturas que existiram e erraria calada em todas as outras.
func StanceBase(flag string) []engine.Modifier {
	out := []engine.Modifier{}
	for _, p := range ClassPowersWithModifiers() {
		for _, m := range p.Modifiers {
			// O FATOR NÃO É BÔNUS da postura: ele multiplica, e o degrau não o sobrescreve. A metade do Artista
			// Completo liga com a mesma flag da Inspiração (p45), e entrava aqui como um "+0" da postura.
			if m.Factor != nil {
				continue
			}
			if m.Condition != nil && m.Condition.C == "flagOn" && m.Condition.Flag == flag {
				out = append(out, m)
			}
		}
	}
	return out
}

// StanceBaseBonus é o BÔNUS da postura no degrau zero: o +2 da Fúria (p41), o
// +1 da Inspiração (p44).
//
// Ele existe para a tela poder dizer o que o degrau COMPRA no vocabulário de
// quem joga. O livro nomeia a postura pelo bônus — a Tabela 1-6 escreve "Fúria
// +3" no 6º nível —, e um contador que mostra "1" obriga quem está escolhendo a
// somar de cabeça o que o app existe para somar.
//
// ZERO quando a postura não move número nenhum (a Torre Inabalável e o Foco de
// Batalha, p54-55) e também quando os alvos dela DISCORDAM do valor. Discordar
// não acontece hoje — a Fúria dá +2 no ataque e +2 no dano, e a Inspiração +1 em
// todas as perícias —, e é por isso que um número só pode representar o bônus.
// No dia em que uma postura der +2 num alvo e +1 noutro, "o bônus dela" deixa de
// ser uma coisa: devolver zero faz a tela cair no degrau cru, que é feio e
// verdadeiro, em vez de escolher um dos dois e mentir.
func StanceBaseBonus(flag string) int {
	base := StanceBase(flag)
	if len(base) == 0 {
		return 0
	}
	amount := base[0].Amount
	for _, m := range base[1:] {
		if m.Amount != amount {
			return 0
		}
	}
	return amount
}

// StanceBonusInEffect é o bônus que a postura está DANDO agora: a base mais os
// degraus pagos.
//
// É o número pelo qual a mesa chama a postura em curso — "estou em Fúria +3" —,
// e ele é o mesmo que o contador oferece ao entrar. Zero quando a postura não
// tem um bônus só (ver `StanceBaseBonus`), e aí a tela não escreve número
// nenhum: a Torre Inabalável (p55) está em pé ou não está, e não há "+N" que a
// descreva.
func StanceBonusInEffect(flag string, steps int) int {
	base := StanceBaseBonus(flag)
	if base == 0 {
		return 0
	}
	return base + steps
}

// StanceScales diz se a postura compra bônus com PM extra — a Fúria (p41) e a
// Inspiração (p44), e mais nenhuma das oito do catálogo.
//
// Quem pergunta é a TELA, para saber se o bônus em curso vale a tinta: num
// número ESCOLHIDO ele é o que o jogador comprou e o que encerrar vai desfazer;
// num número constante ele é referência que a ficha já mostra no lugar dele — a
// Muralha Intransponível (p54) dá +1 na Defesa, e a Defesa está escrita na aba
// Combate.
func StanceScales(flag string) bool {
	stance, found := StancesFromCatalog()[flag]
	if !found {
		return false
	}
	spec := ActivationOf(stance.ID, "")
	return spec != nil && spec.Scaling != nil && spec.Scaling.StepPm > 0
}

// StanceTargets são os alvos que a postura move NESTA ficha — o que a tela precisa para dizer QUAIS números um
// chip mexe, sem o resto do modificador. Pela posse, como o degrau (`StanceDegreeModifiers`): a Inspiração só
// mexe no dano de quem tem a Inspiração Marcial (p45).
func StanceTargets(flag string, owns func(powerID string) bool) []engine.ModifierTarget {
	base := stanceBaseOwned(flag, owns)
	out := make([]engine.ModifierTarget, 0, len(base))
	for _, m := range base {
		out = append(out, m.Target)
	}
	return out
}

// stanceBaseOwned são os modificadores da postura dos poderes que a ficha TEM. O `StanceBase` lê o catálogo
// inteiro, porque é dele que sai o NOME do bônus ("Fúria +3"); o que a ficha recebe é só o dos poderes dela.
func stanceBaseOwned(flag string, owns func(powerID string) bool) []engine.Modifier {
	out := []engine.Modifier{}
	for _, p := range ClassPowersWithModifiers() {
		if !owns(p.ID) {
			continue
		}
		for _, m := range p.Modifiers {
			if m.Condition != nil && m.Condition.C == "flagOn" && m.Condition.Flag == flag {
				out = append(out, m)
			}
		}
	}
	return out
}

// StanceDegreeModifiers é o que os DEGRAUS PAGOS valem: o bônus de base com o
// número de degraus somado, uma vez por alvo que a postura move.
//
// # O DEGRAU SUBSTITUI O BÔNUS, e não soma com ele
//
// O livro diz *"pode gastar +1 PM para aumentar os bônus em +1"* (p41): é UM
// bônus que fica maior, e não um segundo bônus ao lado do primeiro. Então o
// degrau sai com o valor TOTAL e com o MESMO `bonusType` da base, e é a regra
// de não-empilhamento (p105) que faz o maior vencer — o +3 entra e o +2 da base
// perde a disputa.
//
// Um modificador de `+degraus` solto daria o mesmo número hoje e erraria no dia
// em que outro bônus do MESMO tipo disputasse o alvo: a Inspiração de +3 compete
// como +3, e não como +1 mais dois avulsos. O `TestEveryStanceDegreeRidesANonStackingBonus`
// é quem mantém essa substituição representável.
//
// SEM A CONDIÇÃO da flag: quem chama grava um efeito ativo que nasce ao entrar
// na postura e morre ao encerrá-la, então a EXISTÊNCIA da linha já é a condição.
// Carregá-la de novo faria o mesmo bônus ser diferido e dobrado de volta pelo
// mesmo interruptor, e a tela mostraria o degrau como uma segunda linha.
//
// PELA POSSE (`owns`), e é ela que faz o papel da condição que saiu: o degrau da
// Inspiração vale no dano só de quem tem a Inspiração Marcial (p45), e sem a posse
// ele chegaria ao dano de todo bardo.
func StanceDegreeModifiers(flag string, steps int, owns func(powerID string) bool) []engine.Modifier {
	if steps <= 0 {
		return nil
	}
	out := []engine.Modifier{}
	for _, m := range stanceBaseOwned(flag, owns) {
		m.Amount += steps
		m.Condition = nil
		out = append(out, m)
	}
	return out
}
