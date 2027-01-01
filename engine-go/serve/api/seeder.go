package api

import (
	"context"
	"fmt"
	"slices"
	"t20engine/app/session"

	"t20engine/app"
	"t20engine/app/accounts"
	"t20engine/app/campaign"
	"t20engine/app/character"
	"t20engine/domain/account"
	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O QUE O GERADOR DA SEED PEDE DA CASA.
//
// O `cmd/seed` monta o conjunto de desenvolvimento — três contas, o elenco de
// teste, as crônicas — e despeja tudo em `seed.sql`. A promessa dele é a razão
// de ele existir: os hashes de bcrypt, os vitais computados pelo motor e o leque
// normalizado vêm **do mesmo código que o app roda**, nunca mantidos à mão.
//
// # Por que não pelas cenas
//
// A resposta óbvia seria apontá-lo para o roteador das cenas, e ela não serve:
// a forja cria personagem de NÍVEL 1 com kit inicial, e o elenco da seed tem
// heróis de nível 8 a 10 com atributos, itens e magias escolhidos — uma ficha
// inteira escrita de uma vez.
//
// Então o gerador é mais um CONSUMIDOR com porta declarada, como as cenas: ele
// diz o que precisa, e o hospedeiro cumpre. Cada método aqui é um invólucro
// sobre a regra que já existe — nenhuma linha de regra mora neste arquivo, e é
// isso que mantém a promessa acima de pé.
type Seeder struct {
	accounts accounts.Commands
	// births é o MESMO caso de uso que a forja usa — e é por isso que este
	// gerador não monta uma requisição falsa para chamar a criação: ele é o
	// segundo chamador que a porta da forja nomeava antes de haver camada.
	births character.Births
	// commands são os comandos da ficha que a Mochila usa: o gerador pede como o dono da ficha.
	commands character.Commands
	// cast são os gestos que só o gerador faz no elenco: cravar o PV e encantar sem mestre.
	cast      character.SeedCommands
	boot      character.Boot
	campaigns campaign.Commands
	sheet     sheetRules
	gestureTx journal.GestureTx
}

func (s *Server) Seeder() Seeder {
	return Seeder{
		accounts: s.accountCommands(), births: s.characterBirths(), commands: s.characterCommands(),
		cast: character.NewSeedCommands(s.characterCommands()), boot: s.characterBoot(),
		campaigns: s.campaignCommands(), sheet: s.sheetRules(), gestureTx: s.gestureTx,
	}
}

// CreateAccount faz nascer a conta, com o bcrypt da casa.
//
// O e-mail da seed entra em `ADMIN_EMAILS` para dispensar convite: a primeira
// conta de um banco vazio não tem quem a tivesse convidado, e o gerador é o
// próprio admin dele. Nada do papel chega ao `seed.sql` — ele é derivado do
// ambiente a cada requisição e não tem coluna.
func (sd Seeder) CreateAccount(ctx context.Context, email, name, password string) error {
	_, err := sd.accounts.Register(ctx, account.RegisterBody{
		Email: email, Password: password, Name: &name,
	})
	return err
}

// CreateCharacter escreve a ficha INTEIRA, e o poço vem de graça.
//
// A ordem importa só para o nível total e as proficiências, que saem das CLASSES
// antes da escrita. Os vitais não entram: o poço é derivado do catálogo a cada
// leitura, e um personagem sem dano nasce cheio por construção (ALE-355).
//
// É por isso que o gerador manda 9999 nos quatro vitais: um valor que a cura só
// pode aparar para baixo. Barra danificada é escrita DEPOIS, pelo `SetHp`.
func (sd Seeder) CreateCharacter(
	ctx context.Context, ownerID int64, body sheet.CreateBody,
) (int64, error) {
	var totalLevel int64
	classes := make([]string, len(body.Classes))
	for i, c := range body.Classes {
		totalLevel += c.Level
		classes[i] = c.ClassName
	}
	// O poder Proficiência (p129) grava a escolhida na coluna, como a classe
	// (ALE-510): a ficha da semente nasce como nasceria pelo gesto.
	//
	// Só a primeira classe, como no gesto: a nova não dá as proficiências dela (p35).
	proficiencies := book.GrantedProficiencies(classes[:min(1, len(classes))], body.Races)
	if body.PowerChoices != nil {
		for _, key := range sheet.PowerProficiencies(string(*body.PowerChoices)) {
			if !slices.Contains(proficiencies, key) {
				proficiencies = append(proficiencies, key)
			}
		}
	}
	id, err := sd.births.Create(ctx, ownerID, body.Name, body, totalLevel,
		proficiencies, sheet.ToStringSet(body.TrainedExpertises))
	if err != nil {
		return 0, err
	}
	return id, nil
}

// Character devolve a ficha carregada, para o gerador ler o PV máximo que o
// motor calculou e os itens que a criação materializou.
func (sd Seeder) Character(ctx context.Context, id int64) (sheet.CharacterDTO, error) {
	row, err := sd.gestureTx.Queries(ctx).GetCharacter(ctx, id)
	if err != nil {
		return sheet.CharacterDTO{}, err
	}
	return sd.sheet.LoadCharacter(ctx, row)
}

// LearnSpell põe a magia no grimório da ficha, preparada ou não.
func (sd Seeder) LearnSpell(ctx context.Context, id int64, catalog string, prepared bool) error {
	preparedAt := int64(0)
	if prepared {
		preparedAt = 1
	}
	_, err := sd.gestureTx.QueriesOutsideCommand(ctx).CreateSpell(ctx, sqlcgen.CreateSpellParams{
		Characterid: id, Catalogspellid: catalog,
		Prepared: preparedAt, Learnedat: dbvalue.NowISO(),
	})
	return err
}

// SetHp deixa a barra danificada, para o elenco de teste ter ficha machucada. O gesto é do dono da ficha, como
// na produção: o fato do dano diz quem o fez.
func (sd Seeder) SetHp(ctx context.Context, id, current int64) error {
	owner, err := sd.ownerOf(ctx, id)
	if err != nil {
		return err
	}
	return sd.cast.SetHpTo(journal.WithActor(ctx, owner.ID), owner, id, current)
}

// EnchantItem encanta um item do elenco pela porta do gerador (`character.SeedCommands.EnchantItem`): a recusa do livro
// (arma, teto de peso, pré-requisito) vale para a seed também, e a do mestre não, porque a ficha do elenco é
// solta e não tem mestre.
func (sd Seeder) EnchantItem(ctx context.Context, itemID int64, enchants []string, choices map[string]string) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.cast.EnchantItem(ctx, owner, characterID, itemID, enchants, choices)
}

// ToggleItemMadeByOwner marca a arma "feita por mim" (p69), pelo comando da folha do item.
func (sd Seeder) ToggleItemMadeByOwner(ctx context.Context, itemID int64) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.commands.ToggleItemMadeByOwner(ctx, owner, characterID, itemID)
}

// ToggleOversizedWeapon marca a arma de categoria maior, pela mesma regra da Mochila.
func (sd Seeder) ToggleOversizedWeapon(ctx context.Context, itemID int64) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.commands.ToggleOversizedWeapon(ctx, owner, characterID, itemID)
}

// ChooseRaceVariants grava a variante das habilidades de raça — a origem elemental do golem (p27) —, uma por vez,
// pelo comando das escolhas da ficha.
func (sd Seeder) ChooseRaceVariants(ctx context.Context, id int64, variants []string) error {
	owner, err := sd.ownerOf(ctx, id)
	if err != nil {
		return err
	}
	for _, variant := range variants {
		if err := sd.commands.PickRaceVariant(ctx, owner, id, variant); err != nil {
			return fmt.Errorf("escolher a variante %q da ficha %d: %w", variant, id, err)
		}
	}
	return nil
}

// ChooseItemGod grava o deus do símbolo sagrado, pelo comando da folha do item.
func (sd Seeder) ChooseItemGod(ctx context.Context, itemID int64, god string) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.commands.ChooseItemGod(ctx, owner, characterID, itemID, god)
}

// ChooseImprovementSpell grava a magia que a melhoria pede (o Harmonizado, p165), pelo comando da folha do item.
func (sd Seeder) ChooseImprovementSpell(ctx context.Context, itemID int64, improvement, spell string) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.commands.ChooseImprovementSpell(ctx, owner, characterID, itemID, improvement, spell)
}

// ChooseImprovementAbility grava a habilidade que a arma Harmonizada corta (p165), pelo comando da folha do item.
func (sd Seeder) ChooseImprovementAbility(ctx context.Context, itemID int64, improvement, ability string) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.commands.ChooseImprovementAbility(ctx, owner, characterID, itemID, improvement, ability)
}

// LoadDose carrega a Injeção alquímica, pelo mesmo comando da Mochila.
func (sd Seeder) LoadDose(ctx context.Context, characterID, doseItemID, weaponItemID int64) error {
	owner, err := sd.ownerOf(ctx, characterID)
	if err != nil {
		return err
	}
	return sd.commands.LoadDose(ctx, owner, characterID, doseItemID, weaponItemID)
}

// SaveItemOverlays forja melhoria e material num item do elenco, pelo mesmo comando do jogador.
func (sd Seeder) SaveItemOverlays(ctx context.Context, itemID int64, improvements []string, material string) error {
	characterID, owner, err := sd.itemSheet(ctx, itemID)
	if err != nil {
		return err
	}
	return sd.commands.ImproveItem(ctx, owner, characterID, itemID, improvements, material)
}

// RecordMissingGeneses grava a gênese de toda ficha, campanha e sessão sem linha do tempo, pelo caso de uso do
// boot.
func (sd Seeder) RecordMissingGeneses(ctx context.Context) error {
	if err := sd.boot.RecordMissingGeneses(ctx); err != nil {
		return err
	}
	if err := sd.campaigns.RecordMissingGeneses(ctx); err != nil {
		return err
	}
	return session.NewBoot(sd.gestureTx).RecordMissingGeneses(ctx)
}

// ConsumeItem gasta uma unidade do item, para o elenco ter efeito de cena ligado.
func (sd Seeder) ConsumeItem(ctx context.Context, id, itemID int64) error {
	owner, err := sd.ownerOf(ctx, id)
	if err != nil {
		return err
	}
	return sd.commands.UseItem(ctx, owner, id, itemID, nil, nil)
}

// ownerOf é o dono da ficha, que é quem o gerador diz ser ao pedir pelo comando dela.
func (sd Seeder) ownerOf(ctx context.Context, characterID int64) (app.Caller, error) {
	row, err := sd.gestureTx.Queries(ctx).GetCharacter(ctx, characterID)
	if err != nil {
		return app.Caller{}, fmt.Errorf("ler a ficha %d: %w", characterID, err)
	}
	return app.Caller{ID: row.Ownerid}, nil
}

// itemSheet é a ficha do item e o dono dela: o gerador pede pelo item, e o comando da ficha pede a ficha e
// quem é.
func (sd Seeder) itemSheet(ctx context.Context, itemID int64) (int64, app.Caller, error) {
	item, err := sd.gestureTx.Queries(ctx).GetItem(ctx, itemID)
	if err != nil {
		return 0, app.Caller{}, fmt.Errorf("ler o item %d: %w", itemID, err)
	}
	owner, err := sd.ownerOf(ctx, item.Characterid)
	return item.Characterid, owner, err
}

// SetPicture põe a imagem do personagem, pelo comando do diálogo da ficha.
func (sd Seeder) SetPicture(ctx context.Context, id int64, content []byte) error {
	owner, err := sd.ownerOf(ctx, id)
	if err != nil {
		return err
	}
	return sd.commands.SetPicture(ctx, owner, id, content)
}

// SetPiecePicture põe a imagem só da peça do personagem, pelo comando do diálogo da ficha.
func (sd Seeder) SetPiecePicture(ctx context.Context, id int64, content []byte, height *float64) error {
	owner, err := sd.ownerOf(ctx, id)
	if err != nil {
		return err
	}
	return sd.commands.SetPiecePicture(ctx, owner, id, content, height)
}

// StandPicture põe em pé as peças que mostram a imagem da conta, pela regra do diálogo da Biblioteca.
func (sd Seeder) StandPicture(ctx context.Context, userID int64, pictureID string, height float64) error {
	return sd.accounts.StandPicture(ctx, userID, pictureID, &height)
}

// KeepPicture guarda uma imagem na conta, pelo comando do cartão do mapa de fundo.
func (sd Seeder) KeepPicture(ctx context.Context, userID int64, file string, content []byte) (string, error) {
	return sd.accounts.KeepPicture(ctx, userID, file, content)
}

// ReceiveTraining dá ao personagem um benefício do próximo nível (p277), pelo comando do "Por nível".
func (sd Seeder) ReceiveTraining(ctx context.Context, id int64, ask sheet.TrainingAsk) error {
	owner, err := sd.ownerOf(ctx, id)
	if err != nil {
		return err
	}
	return sd.commands.ReceiveTraining(ctx, owner, id, ask)
}
