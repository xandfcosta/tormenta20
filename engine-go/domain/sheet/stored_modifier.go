package sheet

import (
	"encoding/json"
	"strconv"

	"t20engine/domain/engine"
)

// StoredModifier é um modificador como a coluna `modifiers` dos efeitos ativos o guarda: o do motor, mais
// o que só a ficha lê.
//
// Gained é quanto o bônus cumulativo já GANHOU na cena (p42). Ele anda separado do `Amount` porque a poça
// temporária gasta o valor e não a contagem, e o teto do livro é sobre o que se ganhou. O motor nunca o lê,
// e é por isso que ele não mora no `engine.Modifier`.
//
// Quem grava e quem relê a coluna usam ESTE tipo, para a reescrita de uma poça devolver o que leu. A
// alternativa era guardar o modificador como mapa cru, e ela deixava cada chamador montar as chaves à mão.
type StoredModifier struct {
	engine.Modifier
	Gained int
}

// MarshalJSON escreve o modificador do motor e acrescenta o `gained`.
//
// Os dois métodos existem porque o `engine.Modifier` tem os dele (a conversão de unidade do deslocamento), e
// um método embutido seria promovido: sem estes, o `Gained` nunca chegaria ao JSON.
func (m StoredModifier) MarshalJSON() ([]byte, error) {
	blob, err := json.Marshal(m.Modifier)
	if err != nil || m.Gained == 0 {
		return blob, err
	}
	// O objeto do motor sempre fecha em `}`, e o campo entra antes dele.
	gained := `,"gained":` + strconv.Itoa(m.Gained) + `}`
	return append(blob[:len(blob)-1], gained...), nil
}

// UnmarshalJSON lê o modificador pelo motor, com a conversão de unidade dele, e o `gained` à parte.
func (m *StoredModifier) UnmarshalJSON(blob []byte) error {
	if err := json.Unmarshal(blob, &m.Modifier); err != nil {
		return err
	}
	var count struct {
		Gained int `json:"gained"`
	}
	if err := json.Unmarshal(blob, &count); err != nil {
		return err
	}
	m.Gained = count.Gained
	return nil
}

// ParseStoredModifiers lê a coluna `modifiers` de uma linha de efeito ativo.
func ParseStoredModifiers(column string) ([]StoredModifier, error) {
	var mods []StoredModifier
	err := json.Unmarshal([]byte(column), &mods)
	return mods, err
}

// StoredModifiersOf lê a coluna `modifiers` de uma linha de efeito ativo, e a
// coluna ilegível vale como nenhum modificador — como sempre valeu para o
// motor e para a aba Efeitos. Quem precisa saber que a linha veio torta
// (para recusar em vez de seguir) usa o `ParseStoredModifiers`.
func StoredModifiersOf(column string) []StoredModifier {
	mods, err := ParseStoredModifiers(column)
	if err != nil {
		return nil
	}
	return mods
}

// StoredModifiersJSON escreve a coluna `modifiers`. Um modificador do motor sempre se serializa, então o
// erro não tem como acontecer.
func StoredModifiersJSON(mods []StoredModifier) string {
	blob, err := json.Marshal(mods)
	if err != nil {
		panic("um modificador gravado não se serializou: " + err.Error())
	}
	return string(blob)
}

// ModifiersColumn escreve a coluna `modifiers` de uma linha sem o que só a ficha lê — a magia aplicada, o
// consumível, a postura, a guarda aberta —, e a lista vazia vira `[]`. O que vem do livro chega convertido
// pelo `engine.ModifiersFromBook`: a coluna se grava numa forma só, a que o motor relê.
func ModifiersColumn(mods []engine.Modifier) string {
	stored := make([]StoredModifier, len(mods))
	for i, m := range mods {
		stored[i] = StoredModifier{Modifier: m}
	}
	return StoredModifiersJSON(stored)
}

// EngineModifiers são os modificadores do motor de uma linha, sem o que só a ficha lê.
func EngineModifiers(mods []StoredModifier) []engine.Modifier {
	out := make([]engine.Modifier, len(mods))
	for i, m := range mods {
		out[i] = m.Modifier
	}
	return out
}

// TempPoolColumn é a coluna `modifiers` de uma poça só, a que o poder, a magia ou a mão do jogador liga.
//
//	Modifiers: sheet.TempPoolColumn(sheet.TempHpTarget, 5, "PV temporários")
func TempPoolColumn(target string, amount int, note string) string {
	return StoredModifiersJSON([]StoredModifier{TempPoolModifier(target, amount, note)})
}

// TempPoolModifier é o modificador de uma poça temporária: só o valor, sem tipo de bônus, porque PV e PM
// temporários de fontes diferentes SOMAM (p106).
func TempPoolModifier(target string, amount int, note string) StoredModifier {
	return StoredModifier{Modifier: engine.Modifier{
		Target: engine.ModifierTarget{K: target}, Amount: amount, BonusType: "untyped", Note: note,
	}}
}
