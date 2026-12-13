package sheetui

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"t20engine/domain/engine"

	"github.com/a-h/templ"
)

// O "OU ROLEI" DA FICHA: o total que a mesa rolou na mão, de primeira classe como o dado do app (decisão do dono).
// O campo é o `tableDieField`, um só para a perícia, a magia, o disparo do encanto e o Usar que custa PV.

// tableDie é o total que chega do campo. Ele vem como TEXTO — "14", ou "" quando ninguém digitou —, porque só o
// sinal de texto deixa o campo numérico vazio no Datastar (ver docs/datastar.md), e por isso o `<body>` da ficha
// declara os sinais do "ou rolei" como texto vazio; o número também se lê. Zero é
// "ninguém digitou", e não é ambíguo: nenhum dado tira zero.
type tableDie int

// UnmarshalJSON lê o total como texto ou como número; nulo e texto vazio são zero.
func (d *tableDie) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		var number int
		if err := json.Unmarshal(raw, &number); err != nil {
			return fmt.Errorf("o total da mesa veio %s, e ele é um número inteiro ou o texto de um", raw)
		}
		*d = tableDie(number)
		return nil
	}
	text = strings.TrimSpace(text)
	if text == "" {
		*d = 0
		return nil
	}
	number, err := strconv.Atoi(text)
	if err != nil {
		return fmt.Errorf("o total da mesa veio %q, e ele é um número inteiro", text)
	}
	*d = tableDie(number)
	return nil
}

// theDieFromTheTable é o total que o caso de uso recebe: nil quando ninguém digitou, e aí o app rola.
func theDieFromTheTable(d tableDie) *int {
	if d == 0 {
		return nil
	}
	told := int(d)
	return &told
}

// tableDieInput é um campo "ou rolei": o sinal, a notação que dá o intervalo ("1d6"; vazia quando o dado muda com
// a escolha, como o da magia com o aprimoramento), o exemplo que o campo vazio mostra e o rótulo acessível.
type tableDieInput struct {
	Signal string
	Dice   string
	Hint   string
	Label  string
}

// bounds é o intervalo do campo, pela notação: 6d6 vai de 6 a 36. Sem notação legível, só o piso de 1, que
// nenhum dado deixa de tirar. Quem recusa o total fora do intervalo é o caso de uso; o campo só não oferece o
// que os dados não tiram.
func (f tableDieInput) bounds() templ.Attributes {
	low, high, err := engine.DiceRange(f.Dice)
	if err != nil {
		return templ.Attributes{"min": "1"}
	}
	return templ.Attributes{"min": strconv.Itoa(low), "max": strconv.Itoa(high)}
}
