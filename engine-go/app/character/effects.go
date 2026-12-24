package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// A TROCA DA LISTA DE CONDIÇÕES E O SITUACIONAL. Os outros gestos da aba Efeitos moram no `effect_commands.go`.

// ReplaceConditions troca a lista inteira das condições da ficha: a porta da API, que a bancada do e2e usa para
// limpar a ficha. Ver `sheet.Decision.ReplaceConditions`.
//
// A recusa sai embrulhada em `app.ErrRefused`, ao contrário dos outros comandos da ficha: quem a recebe é a API,
// que responde por número, e não a tela, que mostra a frase crua.
//
//	err := commands.ReplaceConditions(ctx, who, 7, []string{}) // limpa a ficha
func (cmds Commands) ReplaceConditions(
	ctx context.Context, who app.Caller, characterID int64, conditions []string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "trocar as condições",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if err := decision.ReplaceConditions(dto, conditions); err != nil {
				return fmt.Errorf("%w: %w", err, app.ErrRefused)
			}
			return nil
		})
}

// ToggleSituational liga ou desliga um condicional de contexto.
//
// # A CHAVE É CONFERIDA CONTRA O QUE A FICHA OFERECE
//
// Ela vem crua de um sinal do cliente, e a tela esconder um interruptor não é
// garantia nenhuma — a fronteira é o servidor. Sem esta conferência um jogador
// entrava na Fúria postando a chave da postura: +3 em ataque e dano, PM intacto,
// nenhuma linha de postura. Jogador não muda REGRA; ele liga o que a ficha dele
// já oferece.
//
// O conjunto é de PERMITIDOS, e não uma lista de proibidos com as posturas
// dentro: uma lista de proibidos subconta em silêncio, e a primeira espécie de
// chave que alguém inventasse passaria por ela.
//
// # E O DEGRAU VIAJA COM ELE
//
// Um situacional cujo poder VENDE degrau (p53) carrega quantos foram pagos: o
// Baluarte de um cavaleiro de 20º vale +2 ou até +10, e quem escolhe é quem
// gastou o PM. Ligar com N degraus grava o bônus total num efeito ativo com a
// chave do poder; desligar leva o efeito junto. O interruptor é a DURAÇÃO —
// "até o início do seu próximo turno" não tem relógio neste app, e não ter
// relógio é o mesmo de "com torcida a seu favor".
func (cmds Commands) ToggleSituational(
	ctx context.Context, who app.Caller, characterID int64, key string, steps int,
) error {
	if key == "" {
		return fmt.Errorf("o gesto não disse qual efeito situacional alternar")
	}
	return cmds.decideOnSheet(ctx, who, characterID, "alternar o situacional "+key,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.ToggleSituational(dto, key, steps)
		})
}

// SetSituationalDegrees liga o situacional com os degraus escolhidos, sem
// alternar.
//
// Separada do `ToggleSituational` porque o gesto é outro: o interruptor diz
// "estou nisto ou não", e o seletor diz "paguei tantos PM". Escolher um degrau
// num Baluarte já ligado tem de mudar o número, e não apagá-lo.
func (cmds Commands) SetSituationalDegrees(
	ctx context.Context, who app.Caller, characterID int64, key string, steps int,
) error {
	if key == "" {
		return fmt.Errorf("o gesto não disse de qual situacional são os degraus")
	}
	return cmds.decideOnSheet(ctx, who, characterID, "pagar os degraus de "+key,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.SetSituationalDegrees(dto, key, steps)
		})
}
