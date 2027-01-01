package main

import (
	"context"

	"t20engine/domain/sheet"
)

// casaDaSeed é o que este gerador pede do app.
//
// Declarada AQUI e não no `api`, como as portas das cenas: quem escolhe o que
// atravessa a fronteira é o consumidor. O `api.Seeder` a cumpre, e é na linha
// que monta (`srv.Seeder()`) que o compilador cobra quando ela deixa de ser
// cumprida.
type casaDaSeed interface {
	CreateAccount(ctx context.Context, email, name, password string) error
	CreateCharacter(ctx context.Context, ownerID int64, body sheet.CreateBody) (int64, error)
	Character(ctx context.Context, id int64) (sheet.CharacterDTO, error)
	LearnSpell(ctx context.Context, id int64, catalog string, prepared bool) error
	// SetPicture põe a imagem do personagem, pelo mesmo comando do diálogo da ficha.
	SetPicture(ctx context.Context, id int64, content []byte) error
	// SetPiecePicture põe a imagem só da peça dele, em pé quando há altura.
	SetPiecePicture(ctx context.Context, id int64, content []byte, height *float64) error
	// KeepPicture guarda uma imagem na conta, pelo mesmo comando do cartão do mapa de fundo.
	KeepPicture(ctx context.Context, userID int64, file string, content []byte) (string, error)
	// StandPicture põe em pé, sem borda, as peças que mostram a imagem da conta.
	StandPicture(ctx context.Context, userID int64, pictureID string, height float64) error
	SetHp(ctx context.Context, id, current int64) error
	ConsumeItem(ctx context.Context, id, itemID int64) error
	// EnchantItem escreve os encantos de um item, pela MESMA regra do mestre —
	// é ele quem encanta no app (ALE-416), e a seed não ganha um caminho
	// próprio que não recuse o que o livro recusa.
	EnchantItem(ctx context.Context, itemID int64, enchants []string, choices map[string]string) error
	// ToggleOversizedWeapon marca a arma de categoria maior, pela mesma regra da Mochila.
	ToggleOversizedWeapon(ctx context.Context, itemID int64) error
	// ToggleItemMadeByOwner marca a arma "feita por mim", pelo mesmo gesto da folha do item.
	ToggleItemMadeByOwner(ctx context.Context, itemID int64) error
	// SaveItemOverlays escreve melhoria e MATERIAL, pelo mesmo caso de uso do
	// jogador: o material é o que anda o dado da arma (p166), e o elenco
	// precisa dele para a mecânica existir na tela.
	SaveItemOverlays(ctx context.Context, itemID int64, improvements []string, material string) error
	// LoadDose carrega a Injeção alquímica, pelo mesmo gesto da Mochila.
	LoadDose(ctx context.Context, characterID, doseItemID, weaponItemID int64) error
	// ChooseRaceVariants grava a variante das habilidades de raça, pelo mesmo gesto das escolhas da ficha.
	ChooseRaceVariants(ctx context.Context, id int64, variants []string) error
	// ReceiveTraining dá um benefício do próximo nível, pelo mesmo gesto do "Por nível".
	ReceiveTraining(ctx context.Context, id int64, ask sheet.TrainingAsk) error
	// ChooseItemGod grava o deus do símbolo sagrado, pelo mesmo gesto da Mochila.
	ChooseItemGod(ctx context.Context, itemID int64, god string) error
	// ChooseImprovementSpell grava a magia do Harmonizado, pelo mesmo gesto da Mochila.
	ChooseImprovementSpell(ctx context.Context, itemID int64, improvement, spell string) error
	// ChooseImprovementAbility grava a habilidade da arma Harmonizada, pelo mesmo gesto da Mochila.
	ChooseImprovementAbility(ctx context.Context, itemID int64, improvement, ability string) error
	// RecordMissingGeneses grava a gênese de toda ficha e de toda campanha sem linha do tempo, pelo MESMO caso de
	// uso do boot.
	RecordMissingGeneses(ctx context.Context) error
}
