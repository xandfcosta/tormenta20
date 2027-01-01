package sheet

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/engine"
)

// A FICHA COMO ELA ESTÁ: o que o personagem tem gravado, antes de qualquer conta. Dela o `Assemble` monta o agregado
// que a tela desenha, e sobre ela o decisor decide.
//
// Ela tem dois produtores, e é essa a costura: as tabelas, que a tela lê (`character.Reads`), e a linha do tempo, que o
// comando refaz fato a fato (`ApplyCharacterFact`). A montagem é uma só para os dois, e por isso a pergunta "o comando
// decide sobre a mesma ficha que a tela desenha?" tem resposta por construção, e não por cuidado.
//
// Ela não conhece tabela nem coluna. Quem a leva às linhas do banco e a traz de volta é o `character/sheet_tables.go`,
// e o que pende de um item ou de um efeito mora DENTRO dele: tirar o item leva os encantos dele porque não há onde
// eles ficarem.

// CharacterState é a ficha como ela está. Cada lista está sempre na ordem em que a ficha a desenha (`Arrange`).
//
// AS LISTAS NUNCA MUDAM NO LUGAR: o fato troca a lista por outra. É o que deixa a decisão copiar a ficha com uma
// atribuição, e o que deixa uma regra guardar os efeitos de antes de uma perda para o recibo dela
// (`LoseHitPointsKeepingReceipt`).
type CharacterState struct {
	CharacterRecord
	LevelChoices  []LevelChoiceDTO
	Races         []CharacterRace
	GrantedPowers []GrantedPower
	Expertises    []TrainedExpertise
	Items         []CarriedItem
	Effects       []ActiveEffect
	Spells        []SpellDTO
	// Conditionals são os situacionais ligados, e Conditions, as condições do livro postas na ficha.
	Conditionals []string
	Conditions   []string
	PowerUses    []PowerUseDTO
	Stances      []StanceDTO
	// Riding é a montaria em que o personagem está, ou nulo a pé.
	Riding *Mounted
	// Loans são os parceiros que o personagem passou a outros (p260).
	Loans []engine.PartnerLoan
	// WildShape é a forma selvagem em que o druida está, ou nulo fora dela.
	WildShape *WildShapeTaken
	// Training é o que ele já treinou do próximo nível (p277), ou nulo sem treino.
	Training *engine.Training
	// Picture é o id da imagem do personagem (`picture.Picture`), ou nulo com o monograma.
	Picture *string
	// PiecePicture é a imagem só da peça dele no mapa, ou nula com a da ficha.
	PiecePicture *PiecePicture
	// Damage é o que o personagem perdeu; o zero é a ficha intacta.
	Damage DamageSet
}

// CharacterRecord são os campos do personagem que não são lista: quem ele é, de quem, e as escolhas que se guardam
// como texto.
type CharacterRecord struct {
	ID      int64
	OwnerID int64
	Name    string
	Origin  string
	God     *string
	Tibar   float64
	Level   int64
	// Attributes não é embutido: a ficha herdaria os métodos do fato, e passaria por um.
	Attributes           AttributesSet
	Size                 string
	Displacement         int64
	Proficiencies        string
	RaceAbilityChoices   string
	RaceAttributeChoices string
	SecondaryRaceChoices string
	OriginChoices        string
	ClassChoices         string
	CreatedAt            string
	// UpdatedAt é a VERSÃO da ficha, pela qual a Mesa e a ficha aberta se relêem: o carimbo do último fato.
	UpdatedAt string
	// SourceCharacterID é a ficha de que esta é cópia, e CampaignID, a campanha em que ela joga; nulos no elenco.
	SourceCharacterID *int64
	CampaignID        *int64
}

// CharacterRace é uma raça da ficha.
type CharacterRace struct {
	ID   int64
	Race string
}

// TrainedExpertise é uma perícia da ficha, a do livro ou a inventada (`Custom`).
type TrainedExpertise struct {
	ID        int64
	Name      string
	Attribute string
	Trained   bool
	Custom    bool
}

// CarriedItem é um item da mochila, com tudo o que pende dele.
type CarriedItem struct {
	ID        int64
	CatalogID *string
	Name      string
	Quantity  int64
	Slots     float64
	Equipped  *string
	// Improvements é a lista das melhorias em JSON, como a ficha a guarda (`UnmarshalStrings`).
	Improvements string
	Material     *string
	CreatedAt    string
	Enchants     []ItemEnchant
	// Choice é a escolha que o item pede, e nula na de quem ainda não escolheu.
	Choice *string
	// ImprovementChoices é a escolha de cada melhoria que pede uma.
	ImprovementChoices []ImprovementChoice
	Doses              []WeaponDose
	Oversized          bool
	MadeByOwner        bool
}

// ItemEnchant é um encanto do item, com a escolha que ele pede ao mestre, quando pede.
type ItemEnchant struct {
	EnchantID string
	Choice    *string
}

// ImprovementChoice é a escolha que uma melhoria do item pede.
type ImprovementChoice struct {
	ImprovementID string
	Choice        string
}

// WeaponDose é uma dose carregada na Injeção Alquímica (p165).
type WeaponDose struct {
	ID        int64
	CatalogID string
}

// ActiveEffect é um efeito em curso na ficha. Augments são os aprimoramentos da conjuração, em JSON, e nulos no efeito
// que não se conjurou aqui; Catalyst é o id do catalisador que ela gastou, nulo sem ele; Charges são as cargas que a
// magia ainda tem, e nulas na que não as conta;
// Partners são os parceiros que ela trouxe, por posição.
type ActiveEffect struct {
	EffectRow
	Augments *string
	Catalyst *string
	Charges  *int64
	Partners []engine.EffectPartner
}

// Arrange põe cada lista na ordem em que a ficha a desenha: raças, poderes, escolhas de nível, itens, efeitos e doses
// pelo id; perícias pelo nome; magias por quando foram aprendidas; o resto pela chave. Quem monta a ficha das linhas do
// banco a chama no fim, porque os fatos contam com a ordem.
func (s *CharacterState) Arrange() {
	slices.SortFunc(s.LevelChoices, levelChoiceOrder)
	slices.SortFunc(s.Races, func(a, b CharacterRace) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(s.GrantedPowers, func(a, b GrantedPower) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(s.Expertises, expertiseOrder)
	slices.SortFunc(s.Items, itemOrder)
	for i := range s.Items {
		slices.SortFunc(s.Items[i].Enchants, enchantOrder)
		slices.SortFunc(s.Items[i].ImprovementChoices, improvementChoiceOrder)
		slices.SortFunc(s.Items[i].Doses, doseOrder)
	}
	slices.SortFunc(s.Effects, effectOrder)
	for i := range s.Effects {
		slices.SortFunc(s.Effects[i].Partners, func(a, b engine.EffectPartner) int { return cmp.Compare(a.Position, b.Position) })
	}
	slices.SortFunc(s.Loans, loanOrder)
	slices.SortFunc(s.Spells, spellOrder)
	slices.Sort(s.Conditionals)
	slices.Sort(s.Conditions)
	slices.SortFunc(s.PowerUses, powerUseOrder)
	slices.SortFunc(s.Stances, stanceOrder)
}

func levelChoiceOrder(a, b LevelChoiceDTO) int { return cmp.Compare(a.ID, b.ID) }
func expertiseOrder(a, b TrainedExpertise) int { return strings.Compare(a.Name, b.Name) }
func itemOrder(a, b CarriedItem) int           { return cmp.Compare(a.ID, b.ID) }
func enchantOrder(a, b ItemEnchant) int        { return strings.Compare(a.EnchantID, b.EnchantID) }
func doseOrder(a, b WeaponDose) int            { return cmp.Compare(a.ID, b.ID) }
func effectOrder(a, b ActiveEffect) int        { return cmp.Compare(a.ID, b.ID) }
func stanceOrder(a, b StanceDTO) int           { return strings.Compare(a.PowerID, b.PowerID) }

func improvementChoiceOrder(a, b ImprovementChoice) int {
	return strings.Compare(a.ImprovementID, b.ImprovementID)
}

func spellOrder(a, b SpellDTO) int {
	return cmp.Or(strings.Compare(a.LearnedAt, b.LearnedAt), cmp.Compare(a.ID, b.ID))
}

func powerUseOrder(a, b PowerUseDTO) int {
	return cmp.Or(strings.Compare(a.PowerID, b.PowerID), strings.Compare(a.Scope, b.Scope))
}

// with é a lista com `row` posta no lugar que `order` lhe dá, por cima da que já ocupava esse lugar. A lista recebida
// não muda (ver `CharacterState`).
func with[Row any](rows []Row, row Row, order func(a, b Row) int) []Row {
	at, found := slices.BinarySearchFunc(rows, row, order)
	next := slices.Clone(rows)
	if found {
		next[at] = row
		return next
	}
	return slices.Insert(next, at, row)
}

// without é a lista sem as linhas que `gone` aponta. A lista recebida não muda.
func without[Row any](rows []Row, gone func(Row) bool) []Row {
	return slices.DeleteFunc(slices.Clone(rows), gone)
}

// changed é a lista com a linha que `is` aponta trocada por `change`, e `false` quando ela não está lá. A lista
// recebida não muda.
func changed[Row any](rows []Row, is func(Row) bool, change func(*Row)) ([]Row, bool) {
	at := slices.IndexFunc(rows, is)
	if at < 0 {
		return rows, false
	}
	next := slices.Clone(rows)
	change(&next[at])
	return next, true
}

// changeItem troca o item `itemID`; o que não está na ficha recusa.
func (s *CharacterState) changeItem(itemID int64, change func(*CarriedItem)) error {
	items, found := changed(s.Items, func(i CarriedItem) bool { return i.ID == itemID }, change)
	if !found {
		return fmt.Errorf("o item %d não está na ficha refeita %d", itemID, s.ID)
	}
	s.Items = items
	return nil
}

// changeEffect troca o efeito `effectID`; o que não está na ficha recusa.
func (s *CharacterState) changeEffect(effectID int64, change func(*ActiveEffect)) error {
	effects, found := changed(s.Effects, func(e ActiveEffect) bool { return e.ID == effectID }, change)
	if !found {
		return fmt.Errorf("o efeito %d não está na ficha refeita %d", effectID, s.ID)
	}
	s.Effects = effects
	return nil
}

// changeExpertise troca a perícia `expertiseID`; a que não está na ficha recusa.
func (s *CharacterState) changeExpertise(expertiseID int64, change func(*TrainedExpertise)) error {
	expertises, found := changed(s.Expertises, func(e TrainedExpertise) bool { return e.ID == expertiseID }, change)
	if !found {
		return fmt.Errorf("a perícia %d não está na ficha refeita %d", expertiseID, s.ID)
	}
	s.Expertises = expertises
	return nil
}

// putEffect põe a linha do efeito, nova ou por cima da que havia. As cargas e os aprimoramentos da que havia ficam:
// quem os muda é o fato que os diz.
func (s *CharacterState) putEffect(row EffectRow) {
	effect := ActiveEffect{EffectRow: row}
	if at := slices.IndexFunc(s.Effects, func(e ActiveEffect) bool { return e.ID == row.ID }); at >= 0 {
		// A linha INTEIRA de antes, só com as colunas do efeito trocadas: copiar campo a campo perdia o que entrasse depois.
		effect = s.Effects[at]
		effect.EffectRow = row
	}
	s.Effects = with(s.Effects, effect, effectOrder)
}

// item é o item `itemID` da ficha; o que não está nela recusa.
func (s *CharacterState) item(itemID int64) (CarriedItem, error) {
	for _, item := range s.Items {
		if item.ID == itemID {
			return item, nil
		}
	}
	return CarriedItem{}, fmt.Errorf("o item %d não está na ficha refeita %d", itemID, s.ID)
}

// standingStances são as posturas em pé, pelo ID do poder.
func (s *CharacterState) standingStances() []string {
	ids := make([]string, len(s.Stances))
	for i, stance := range s.Stances {
		ids[i] = stance.PowerID
	}
	return ids
}

// engineShape é a forma selvagem como o motor a lê. O fato gravado antes da grafia única diz "perfuracao": ele fica como foi
// escrito, na linha do tempo e na tabela, e a troca é só desta leitura.
func (f WildShapeTaken) engineShape() *engine.WildShape {
	damageType := f.DamageType
	if damageType == "perfuracao" {
		damageType = "perfuração"
	}
	return &engine.WildShape{
		Form: engine.WildForm(f.Form), Tier: engine.WildTier(f.Tier), DamageType: damageType,
		Movement: engine.WildMovement(f.Movement), Second: engine.WildForm(f.Second),
		WeaponFrom: engine.WildForm(f.WeaponFrom), SizeFrom: engine.WildForm(f.SizeFrom),
	}
}
