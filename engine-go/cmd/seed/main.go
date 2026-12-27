// Command seed regenera o `engine-go/seed.sql` — um despejo em SQL puro do
// conjunto de desenvolvimento (3 contas, o elenco variado de teste, crônicas de
// demonstração) que se aplica na hora com `sqlite3 data/t20-dev.db < seed.sql`,
// sem servidor nenhum.
//
// Ele monta o dado chamando as REGRAS do app num banco migrado descartável — os
// hashes de bcrypt, os vitais computados pelo motor e o leque normalizado vêm do
// mesmo código que o servidor roda, nunca mantidos à mão — e despeja o banco em
// SQL. O elenco mora no `seed-data.json` embutido, que é a fonte legível.
//
// Ele pede o que precisa pela `api.Seeder`, a porta declarada logo abaixo. Pedir
// por CAMINHO EM STRING já fez este gerador parar de rodar sem que nada
// acusasse, no dia em que as rotas que ele dirigia foram apagadas por não terem
// consumidor.
//
// Regenerar depois de mudar elenco, regra ou crônica:
//
//	go run ./cmd/seed            # escreve ./seed.sql (a partir de engine-go/)
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/config"
	"t20engine/infra/db"
	"t20engine/serve/api"
)

//go:embed seed-data.json
var seedData []byte

type seedFile struct {
	Password string     `json:"password"`
	Users    []seedUser `json:"users"`
}

type seedUser struct {
	Email      string          `json:"email"`
	Name       string          `json:"name"`
	Characters []seedCharacter `json:"characters"`
}

type seedCharacter struct {
	Create   json.RawMessage `json:"create"`
	Spells   []seedSpell     `json:"spells"`
	Enchants []seedEnchant   `json:"enchants"`
	// OversizedWeapons são os `catalogId` das armas de categoria maior.
	OversizedWeapons []string `json:"oversizedWeapons"`
	// MadeByOwner são os `catalogId` das armas marcadas "feita por mim" (o Ferreiro e o Cano Raiado, p69).
	MadeByOwner []string      `json:"madeByOwner"`
	Overlays    []seedOverlay `json:"overlays"`
	// RaceVariants é a variante das habilidades de raça — a origem elemental do golem (p27) —, que a criação
	// não leva.
	RaceVariants []string       `json:"raceVariants"`
	Trainings    []seedTraining `json:"trainings"`
	// ItemGods é o deus de um símbolo sagrado do elenco (p157), pelo mesmo gesto da Mochila.
	ItemGods []seedItemGod `json:"itemGods"`
	// ImprovementSpells é a magia do Harmonizado de um esotérico do elenco (p165), depois dos `overlays`.
	ImprovementSpells []seedImprovementSpell `json:"improvementSpells"`
	// ImprovementAbilities é a habilidade da arma Harmonizada do elenco (p165), depois dos `overlays`.
	ImprovementAbilities []seedImprovementAbility `json:"improvementAbilities"`
	// Doses são os itens carregados na Injeção alquímica, depois dos `overlays`.
	Doses       []seedDose `json:"doses"`
	Simple      bool       `json:"simple"`
	SceneEffect bool       `json:"sceneEffect"`
	HpFraction  *float64   `json:"hpFraction"`
}

type seedSpell struct {
	ID       string `json:"id"`
	Prepared bool   `json:"prepared"`
}

// seedEnchant é o conjunto de encantos que UM item do personagem recebe.
//
// LISTA e não mapa de `catalogId` para encantos: a ordem de um mapa em Go é
// aleatória, e o despejo é comparado byte a byte — duas armas encantadas
// trocariam de lugar no `character_item_enchants` a cada regeneração.
type seedEnchant struct {
	Item     string   `json:"item"`
	Enchants []string `json:"enchants"`
	// Choices é a escolha que um encanto pede, por encanto: o tipo de criatura da Anticriatura (p335).
	Choices map[string]string `json:"choices,omitempty"`
}

// seedItemGod é o deus escolhido num símbolo sagrado do elenco: sem ele, o +1 em resistência não vale (p157).
type seedItemGod struct {
	Item string `json:"item"`
	God  string `json:"god"`
}

type seedImprovementAbility struct {
	Item        string `json:"item"`
	Improvement string `json:"improvement"`
	Ability     string `json:"ability"`
}

type seedImprovementSpell struct {
	Item        string `json:"item"`
	Improvement string `json:"improvement"`
	Spell       string `json:"spell"`
}

// seedDose é um item carregado na Injeção alquímica de uma arma do elenco.
type seedDose struct {
	Weapon string `json:"weapon"`
	Item   string `json:"item"`
}

// seedOverlay são as SOBREPOSIÇÕES de um item do elenco — melhorias e material.
//
// Separada do `seedEnchant` porque o livro as conta em separado (p334) e a
// escrita é por caso de uso diferente, o mesmo que a Mochila usa.
type seedOverlay struct {
	Item         string   `json:"item"`
	Improvements []string `json:"improvements"`
	Material     string   `json:"material"`
}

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

// standardTrained são as perícias que todo personagem não-simples treina, para a
// lista de perícias ter totais de verdade. Personagem simples não treina nenhuma.
var standardTrained = []string{
	"Luta", "Atletismo", "Pontaria", "Reflexos", "Fortitude",
	"Vontade", "Percepção", "Intimidação", "Investigação", "Misticismo",
}

// sceneConsumable é o item cujo efeito de cena um personagem `sceneEffect` leva.
const sceneConsumable = "cosmetico"

func main() {
	out := "seed.sql"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	var sf seedFile
	if err := json.Unmarshal(seedData, &sf); err != nil {
		log.Fatalf("seed-data.json: %v", err)
	}
	// ANTES DE O SERVIDOR SUBIR: nenhuma linha vai para o banco com referência
	// quebrada. Um id de catálogo errado não quebra nada — ele produz um
	// personagem QUASE certo, e o e2e roda contra a seed.
	if err := validateCatalogRefs(sf); err != nil {
		log.Fatalf("%v", err)
	}
	square, pools, cleanup := freshServer(seedEmails(sf))
	database := pools.Writes
	defer cleanup()
	total, seeded := 0, 0
	for _, u := range sf.Users {
		total += len(u.Characters)
		seeded += seedUserCharacters(square, database, sf.Password, u)
	}
	// O DENOMINADOR DO ELENCO, e ele não é zelo: o laço acima LOGA o personagem
	// que falhou e segue, então o despejo era escrito com um personagem a menos
	// e a única marca era uma linha de log no meio das vinte e uma da migração.
	// Semear menos do que o elenco pede é o seed MENTINDO — a forma que o
	// `validateCatalogRefs` existe para recusar, pela porta de trás.
	if seeded != total {
		log.Fatalf("o gerador semeou %d dos %d personagens do elenco: o %s NÃO foi escrito — "+
			"a causa está na linha de log acima", seeded, total, out)
	}
	if err := seedChronicles(database); err != nil {
		log.Fatalf("chronicles: %v", err)
	}
	if err := seedCampaignCopy(pools); err != nil {
		log.Fatalf("copy: %v", err)
	}
	if err := recordSeedGeneses(square, database); err != nil {
		log.Fatalf("gênese da semente: %v", err)
	}
	script, err := dump(database)
	if err != nil {
		log.Fatalf("dump: %v", err)
	}
	if err := os.WriteFile(out, []byte(script), 0o644); err != nil {
		log.Fatalf("write %s: %v", out, err)
	}
	log.Printf("wrote %s — %d/%d characters across %d users", out, seeded, total, len(sf.Users))
}

// seedEmails são as contas que esta rodada cria. Elas entram como ADMIN_EMAILS
// para o registro funcionar: o registro exige convite, e a primeira conta de um
// banco vazio não tem quem a tivesse convidado — o gerador é o próprio admin dele.
// Nada do papel chega ao seed.sql: ele sai do ambiente na hora do pedido e não
// tem coluna.
func seedEmails(sf seedFile) []string {
	emails := make([]string, 0, len(sf.Users))
	for _, u := range sf.Users {
		emails = append(emails, u.Email)
	}
	return emails
}

// freshServer sobe o app de verdade sobre um SQLite migrado descartável e
// devolve a PORTA dele mais os pools do banco (o de escrita, para as crônicas e para o despejo).
func freshServer(adminEmails []string) (casaDaSeed, db.Pools, func()) {
	dir, err := os.MkdirTemp("", "seedgen")
	if err != nil {
		log.Fatalf("tempdir: %v", err)
	}
	dbPath := filepath.Join(dir, "seed.db")
	pools, err := db.OpenPools(dbPath)
	if err != nil {
		log.Fatalf("db.OpenPools: %v", err)
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	cfg.DatabasePath = dbPath
	cfg.AdminEmails = adminEmails
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "seedgen"
	}
	catalogs, err := book.EngineCatalogs()
	if err != nil {
		log.Fatalf("prime catalogs: %v", err)
	}
	srv := api.NewServer(cfg, pools, catalogs)
	cleanup := func() {
		_ = pools.Close()
		_ = os.RemoveAll(dir)
	}
	return srv.Seeder(), pools, cleanup
}

// ── semeando pelas REGRAS ──────────────────────────────────────────────────────

func seedUserCharacters(square casaDaSeed, database *sql.DB, password string, u seedUser) int {
	ctx := context.Background()
	if err := square.CreateAccount(ctx, u.Email, u.Name, password); err != nil {
		log.Printf("conta %s: %v", u.Email, err)
		return 0
	}
	ownerID, err := userID(database, u.Email)
	if err != nil {
		log.Printf("conta %s: %v", u.Email, err)
		return 0
	}
	seeded := 0
	for _, ch := range u.Characters {
		if err := seedCharacterRow(ctx, square, ownerID, ch); err != nil {
			log.Printf("%s: %v", u.Email, err)
			continue
		}
		seeded++
	}
	return seeded
}

func seedCharacterRow(ctx context.Context, square casaDaSeed, ownerID int64, ch seedCharacter) error {
	raw, err := enrichCreate(ch)
	if err != nil {
		return err
	}
	var body sheet.CreateBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return fmt.Errorf("corpo de criação: %w", err)
	}
	id, err := square.CreateCharacter(ctx, ownerID, body)
	if err != nil {
		return err
	}
	if len(ch.RaceVariants) > 0 {
		if err := square.ChooseRaceVariants(ctx, id, ch.RaceVariants); err != nil {
			return fmt.Errorf("variantes de raça: %w", err)
		}
	}
	if err := receiveTrainings(ctx, square, id, ch.Trainings); err != nil {
		return err
	}
	for _, sp := range ch.Spells {
		if err := square.LearnSpell(ctx, id, sp.ID, sp.Prepared); err != nil {
			log.Printf("personagem %d, magia %q: %v", id, sp.ID, err)
		}
	}
	if ch.HpFraction == nil && !ch.SceneEffect && len(ch.Enchants) == 0 && len(ch.Overlays) == 0 && len(ch.OversizedWeapons) == 0 && len(ch.MadeByOwner) == 0 && len(ch.Doses) == 0 {
		return nil
	}
	return enrichLiveState(ctx, square, id, ch)
}

// enrichCreate completa o corpo de criação com o que sai do catálogo e das
// marcas do elenco: os vitais que o motor vai curar, as perícias treinadas
// padrão (não-simples) e o nome e o custo de espaço de cada item.
func enrichCreate(ch seedCharacter) (json.RawMessage, error) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(ch.Create, &obj); err != nil {
		return nil, fmt.Errorf("create body: %w", err)
	}
	// Aqui moravam quatro vitais escritos com 9999, para uma cura que os aparava
	// para baixo. Os dois sumiram: o poço é derivado do catálogo a cada leitura e
	// o corpo de criação nem tem mais esses campos. Barra danificada vem depois,
	// pelo `HpFraction` (ALE-355).
	if !ch.Simple {
		if _, ok := obj["trainedExpertises"]; !ok {
			trained, _ := json.Marshal(standardTrained)
			obj["trainedExpertises"] = trained
		}
	}
	if err := resolveItemMetadata(obj); err != nil {
		return nil, err
	}
	return json.Marshal(obj)
}

// resolveItemMetadata completa nome e espaços de cada item a partir do catálogo,
// para o elenco referenciar item só por catalogId, quantidade e equipado.
func resolveItemMetadata(obj map[string]json.RawMessage) error {
	raw, ok := obj["items"]
	if !ok {
		return nil
	}
	// Mapa de JSON cru, e não struct: o item do elenco leva campos que este passo
	// não lê (quantidade, equipado, encantos), e eles atravessam como vieram.
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("items: %w", err)
	}
	for _, it := range items {
		var id string
		if err := json.Unmarshal(it["catalogId"], &id); err != nil {
			return fmt.Errorf("item com catalogId %s: esperava o id em texto (%w)", it["catalogId"], err)
		}
		meta := book.ItemByID(id)
		if meta == nil {
			return fmt.Errorf("unknown catalog item %q", id)
		}
		name, err := json.Marshal(meta.Name)
		if err != nil {
			return err
		}
		slots, err := json.Marshal(meta.Slots)
		if err != nil {
			return err
		}
		it["name"], it["slots"] = name, slots
	}
	enriched, err := json.Marshal(items)
	if err != nil {
		return err
	}
	obj["items"] = enriched
	return nil
}

func enrichLiveState(ctx context.Context, square casaDaSeed, id int64, ch seedCharacter) error {
	sheet, err := square.Character(ctx, id)
	if err != nil {
		return err
	}
	if ch.HpFraction != nil {
		// O PV MÁXIMO é o que o motor calculou, e por isso ele é lido de volta:
		// o corpo de criação manda 9999 nos quatro vitais justamente para a cura
		// aparar para o número certo.
		pv := int64(float64(sheet.HpMax)**ch.HpFraction + 0.5)
		if err := square.SetHp(ctx, id, pv); err != nil {
			return err
		}
	}
	if ch.SceneEffect {
		if err := applySceneEffect(ctx, square, id, sheet.Items); err != nil {
			return err
		}
	}
	if err := applyEnchants(ctx, square, id, sheet.Items, ch.Enchants); err != nil {
		return err
	}
	if err := markItems(ctx, square, id, sheet.Items, ch); err != nil {
		return err
	}
	if err := applyOverlays(ctx, square, id, sheet.Items, ch.Overlays); err != nil {
		return err
	}
	if err := chooseOnItems(ctx, square, id, sheet.Items, ch); err != nil {
		return err
	}
	for _, dose := range ch.Doses {
		item, weapon := lineOfCatalogItem(sheet.Items, dose.Item), lineOfCatalogItem(sheet.Items, dose.Weapon)
		if err := square.LoadDose(ctx, id, item, weapon); err != nil {
			return fmt.Errorf("carregar %q em %q no personagem %d: %w", dose.Item, dose.Weapon, id, err)
		}
	}
	return nil
}

// applyOverlays forja melhoria e material nos itens DEPOIS de o personagem
// nascer, pelo mesmo motivo do `applyEnchants`: o id da LINHA só existe depois
// da criação, e o corpo de criação não carrega sobreposição.
func applyOverlays(ctx context.Context, square casaDaSeed, id int64, items []sheet.ItemDTO, overlays []seedOverlay) error {
	for _, want := range overlays {
		line := lineOfCatalogItem(items, want.Item)
		if line == 0 {
			return fmt.Errorf("o personagem %d não tem o item %q para forjar em %q: "+
				"o `overlays` aponta para um `create.items[].catalogId` que não está lá",
				id, want.Item, want.Material)
		}
		if err := square.SaveItemOverlays(ctx, line, want.Improvements, want.Material); err != nil {
			return fmt.Errorf("forjar o %q do personagem %d: %w", want.Item, id, err)
		}
	}
	return nil
}

// lineOfCatalogItem acha a LINHA do item daquele verbete, ou zero.
func lineOfCatalogItem(items []sheet.ItemDTO, catalogID string) int64 {
	for _, it := range items {
		if it.CatalogID != nil && *it.CatalogID == catalogID {
			return it.ID
		}
	}
	return 0
}

// applyEnchants encanta os itens DEPOIS de o personagem nascer.
//
// Depois, e não no corpo de criação, porque o encanto mora em tabela própria e
// quem o grava é o `EnchantItem` — o mesmo caminho que a Mochila percorre, com
// a conferência do que o livro aceita (p334). O elo é o `catalogId`, porque o
// id da LINHA só existe depois da criação.
//
// Item que o personagem não tem REPROVA o gerador. É a mesma razão do
// `validateCatalogRefs`: um encanto pendurado em nada produz uma arma comum,
// com a ficha abrindo normal e o acervo de poderes sem a linha que o seed
// existia para pôr lá.
func applyEnchants(ctx context.Context, square casaDaSeed, id int64, items []sheet.ItemDTO, enchants []seedEnchant) error {
	for _, want := range enchants {
		line := lineOfCatalogItem(items, want.Item)
		if line == 0 {
			return fmt.Errorf("o personagem %d não tem o item %q para encantar com %v: "+
				"o `enchants` aponta para um `create.items[].catalogId` que não está lá",
				id, want.Item, want.Enchants)
		}
		if err := square.EnchantItem(ctx, line, want.Enchants, want.Choices); err != nil {
			return fmt.Errorf("encantar o %q do personagem %d: %w", want.Item, id, err)
		}
	}
	return nil
}

func applySceneEffect(ctx context.Context, square casaDaSeed, id int64, items []sheet.ItemDTO) error {
	for _, it := range items {
		if it.CatalogID == nil || *it.CatalogID != sceneConsumable {
			continue
		}
		return square.ConsumeItem(ctx, id, it.ID)
	}
	return nil
}
