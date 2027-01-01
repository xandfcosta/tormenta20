package sheet

import (
	"encoding/json"
	"t20engine/domain/engine"
)

// CharacterDTO é o agregado do personagem que a fronteira JSON entrega: os nomes em camelCase são o contrato dela, e
// quem o monta da ficha guardada é o `Assemble`.
type CharacterDTO struct {
	ID                   int64    `json:"id"`
	OwnerID              int64    `json:"ownerId"`
	Name                 string   `json:"name"`
	Origin               string   `json:"origin"`
	God                  *string  `json:"god"`
	GodPowers            []string `json:"godPowers"`
	Tibar                float64  `json:"tibar"`
	Level                int64    `json:"level"`
	HpMax                int64    `json:"hpMax"`
	HpCurrent            int64    `json:"hpCurrent"`
	MpMax                int64    `json:"mpMax"`
	MpCurrent            int64    `json:"mpCurrent"`
	Strength             int64    `json:"strength"`
	Dexterity            int64    `json:"dexterity"`
	Constitution         int64    `json:"constitution"`
	Intelligence         int64    `json:"intelligence"`
	Wisdom               int64    `json:"wisdom"`
	Charisma             int64    `json:"charisma"`
	Size                 string   `json:"size"`
	Displacement         int64    `json:"displacement"`
	Proficiencies        string   `json:"proficiencies"`
	RaceAbilityChoices   string   `json:"raceAbilityChoices"`
	RaceAttributeChoices string   `json:"raceAttributeChoices"`
	SecondaryRaceChoices string   `json:"secondaryRaceChoices"`
	OriginChoices        string   `json:"originChoices"`
	ClassPowers          string   `json:"classPowers"`
	ClassChoices         string   `json:"classChoices"`
	PowerChoices         string   `json:"powerChoices"`
	ActiveConditions     []string `json:"activeConditions"`
	CreatedAt            string   `json:"createdAt"`
	UpdatedAt            string   `json:"updatedAt"`
	// IgnoredRules são as regras opcionais desligadas para ESTA ficha. Não é
	// campo do personagem: é a mesa dele, resolvida em `loadCharacter` e
	// carimbada aqui para atravessar até o motor pelo `engineCharacterFrom`,
	// que é um round-trip de JSON — e assim as duas pontas calculam com as
	// mesmas regras sem nenhuma assinatura mudar.
	IgnoredRules engine.IgnoredRules `json:"ignoredRules"`
	// Ruleset é o MUNDO em que esta ficha foi carregada: o livro sob as emendas
	// da campanha dela (ALE-387). Ele é resolvido UMA vez, pelo `character.Reads.Sheet`, e viaja
	// até quem computa.
	//
	// `json:"-"` não é detalhe: o mundo NÃO atravessa para o `engine.Character`.
	// Se atravessasse, campanha-inteira e personagem-específico chegariam ao
	// motor já misturados e o ESCOPO deixaria de ser representável — que é o
	// desenho que esta fatia trocou.
	Ruleset *engine.Ruleset `json:"-"`
	// CampaignID é a campanha da ficha, e é ela que DIZ qual mundo vale: o molde
	// do elenco a tem nula e vê o livro puro. Ela também não atravessa
	// para o motor — o mundo já chega resolvido.
	CampaignID    *int64         `json:"-"`
	Races         []RaceDTO      `json:"races"`
	Classes       []ClassDTO     `json:"classes"`
	Expertises    []ExpertiseDTO `json:"expertises"`
	Items         []ItemDTO      `json:"items"`
	ActiveEffects []EffectDTO    `json:"activeEffects"`
	Spells        []SpellDTO     `json:"spells"`
	// LevelChoices é de onde saem `ClassPowers` e `PowerChoices`, com o nível de cada
	// escolha. Não atravessa para o motor, que pergunta só o que o personagem tem.
	LevelChoices []LevelChoiceDTO `json:"-"`
	// O estado de JOGO da ficha — situacionais ligados, usos gastos e o preço
	// pago pelas posturas. Viaja com a ficha porque a tela precisa dos três
	// para desenhar o primeiro quadro.
	Conditionals []string      `json:"conditionals"`
	PowerUses    []PowerUseDTO `json:"powerUses"`
	Stances      []StanceDTO   `json:"stances"`
	// WildShape é a Forma Selvagem em que o druida está, e WildShapePaid, o PM que ela custou (p62).
	WildShape     *engine.WildShape `json:"wildShape,omitempty"`
	WildShapePaid int64             `json:"wildShapePaid,omitempty"`
	// Training é o que o personagem já treinou do próximo nível (p277), ou nulo.
	Training *engine.Training `json:"training,omitempty"`
	// Picture é o id da imagem do personagem, ou vazio com o monograma.
	Picture string `json:"picture,omitempty"`
	// PiecePicture é a imagem só da peça dele no mapa, ou nula com a da ficha.
	PiecePicture *PiecePicture `json:"piecePicture,omitempty"`
	// Mount é a montaria em que o personagem está, pela chave do parceiro (`engine.Partner.Key`), ou vazio a pé
	// (p261).
	Mount string `json:"mount,omitempty"`
	// LentPartners são os parceiros que o personagem passou a outros, e BorrowedPartners os que outros lhe passaram, lidos
	// da ficha deles (p260). Companions é a quem ele pode passar um.
	LentPartners     []engine.PartnerLoan `json:"lentPartners,omitempty"`
	BorrowedPartners []engine.PartnerLoan `json:"borrowedPartners,omitempty"`
	Companions       []Companion          `json:"-"`
}

type RaceDTO struct {
	Race string `json:"race"`
}

type ClassDTO struct {
	ClassName string `json:"className"`
	Level     int64  `json:"level"`
}

type ExpertiseDTO struct {
	Name      string `json:"name"`
	Attribute string `json:"attribute"`
	Trained   bool   `json:"trained"`
	Custom    bool   `json:"custom"`
}

type ItemDTO struct {
	ID           int64   `json:"id"`
	CatalogID    *string `json:"catalogId"`
	Name         string  `json:"name"`
	Quantity     int64   `json:"quantity"`
	Slots        float64 `json:"slots"`
	Equipped     *string `json:"equipped"`
	Improvements string  `json:"improvements"`
	// Enchants são os encantos da arma, por id do catálogo (p335). Lista e não
	// JSON como as melhorias: eles moram numa TABELA, e o que sai de uma tabela
	// já é lista.
	Enchants []string `json:"enchants"`
	// EnchantChoices é a escolha que o encanto pediu ao mestre, por encanto — ver `engine.CharacterItem`.
	EnchantChoices map[string]string `json:"enchantChoices,omitempty"`
	// Choice é a escolha que o item pede a quem o tem — ver `engine.CharacterItem`.
	Choice string `json:"choice,omitempty"`
	// ImprovementChoices é a escolha que a melhoria pede, por melhoria — ver `engine.CharacterItem`.
	ImprovementChoices map[string]string `json:"improvementChoices,omitempty"`
	// MadeByOwner é a marca "feita por mim" da folha do item — ver `engine.CharacterItem`.
	MadeByOwner bool    `json:"madeByOwner,omitempty"`
	Material    *string `json:"material"`
	// Oversized é a marca de arma de categoria maior — ver `engine.CharacterItem`.
	Oversized bool `json:"oversized,omitempty"`
	// Doses são as da Injeção alquímica (p165) — ver `doses.go`.
	Doses []string `json:"doses,omitempty"`
}

// WieldedCatalogIDs são os itens do livro que a ficha tem nas mãos — o que um poder pergunta quando um
// item empunhado o muda (`book.ActivationHeld`, p158).
//
//	dto.WieldedCatalogIDs() // ["alaude-elfico"]
func (c CharacterDTO) WieldedCatalogIDs() []string {
	ids := []string{}
	for _, item := range c.Items {
		if item.CatalogID != nil && engine.IsWielded(item.Equipped) {
			ids = append(ids, *item.CatalogID)
		}
	}
	return ids
}

type EffectDTO struct {
	ID int64 `json:"id"`
	// Source é de onde a linha veio, como a coluna grava: "spell", "power", "rule", "consumable".
	Source    string           `json:"source,omitempty"`
	CatalogID string           `json:"catalogId"`
	Scope     string           `json:"scope"`
	Modifiers []StoredModifier `json:"modifiers"`
	CreatedAt string           `json:"createdAt"`
	// CastHere diz que o Conjurar DESTA ficha abriu ou tocou a linha, e CastAugments são os aprimoramentos que ele
	// escolheu, que o dado da vez e a ação da magia usam (ver GLOSSARY, **efeito da magia**). A linha só aplicada
	// aqui veio de outro conjurador.
	CastHere     bool          `json:"castHere,omitempty"`
	CastAugments []AugmentPick `json:"castAugments,omitempty"`
	// CastCatalyst é o id do catalisador que a conjuração gastou, vazio sem ele: ele vale em cada rolagem da magia.
	CastCatalyst string `json:"castCatalyst,omitempty"`
	// Charges são as cargas que a magia em vigor ainda tem (os dardos da Lança Ígnea, ver GLOSSARY, **ação da
	// magia**), zero na que não as conta.
	Charges int `json:"charges,omitempty"`
	// Partners são os parceiros que a magia em vigor trouxe, e PartnerSource o nome dela, para o motor escrever de onde
	// eles vêm.
	Partners      []engine.EffectPartner `json:"partners,omitempty"`
	PartnerSource string                 `json:"partnerSource,omitempty"`
	PartnerSpell  engine.SpellPartner    `json:"partnerSpell,omitzero"`
}

type SpellDTO struct {
	ID             int64  `json:"id"`
	CatalogSpellID string `json:"catalogSpellId"`
	Prepared       bool   `json:"prepared"`
	LearnedAt      string `json:"learnedAt"`
}

// characterScalarsFrom são os campos do personagem que não são lista; as listas, quem as pendura é o `Assemble`.
func characterScalarsFrom(c CharacterRecord) CharacterDTO {
	return CharacterDTO{
		ID:         c.ID,
		CampaignID: c.CampaignID,
		OwnerID:    c.OwnerID,
		Name:       c.Name,
		Origin:     c.Origin,
		God:        c.God,
		Tibar:      c.Tibar,
		Level:      c.Level,
		// Os quatro vitais NÃO saem daqui: eles são derivados, e o
		// `withDerivedPools` os preenche no fim do `Assemble`. A linha nem os tem
		// mais (migração 00015). Um agregado montado só pelos escalares sai com
		// poço ZERO, e é o certo — quem quer poço passa pelo carregamento
		// inteiro ou pelo `character.Reads.Pools`.
		Strength:             c.Attributes.Strength,
		Dexterity:            c.Attributes.Dexterity,
		Constitution:         c.Attributes.Constitution,
		Intelligence:         c.Attributes.Intelligence,
		Wisdom:               c.Attributes.Wisdom,
		Charisma:             c.Attributes.Charisma,
		Size:                 c.Size,
		Displacement:         c.Displacement,
		Proficiencies:        c.Proficiencies,
		RaceAbilityChoices:   c.RaceAbilityChoices,
		RaceAttributeChoices: c.RaceAttributeChoices,
		SecondaryRaceChoices: c.SecondaryRaceChoices,
		OriginChoices:        c.OriginChoices,
		ClassPowers:          "[]",
		ClassChoices:         c.ClassChoices,
		PowerChoices:         "{}",
		CreatedAt:            c.CreatedAt,
		UpdatedAt:            c.UpdatedAt,
		// Relação nasce em fatia VAZIA, nunca nula.
		Races:         []RaceDTO{},
		Classes:       []ClassDTO{},
		Expertises:    []ExpertiseDTO{},
		Items:         []ItemDTO{},
		ActiveEffects: []EffectDTO{},
		Spells:        []SpellDTO{},
		Conditionals:  []string{},
		// As condições não são campo do personagem: o `withPlayState` as põe na ficha.
		ActiveConditions: []string{},
		GodPowers:        []string{},
		PowerUses:        []PowerUseDTO{},
		Stances:          []StanceDTO{},
	}
}

// MarshalStrings codifica uma lista de strings em JSON, normalizando o NULO
// (ausente, ou `null` no JSON) para `"[]"` em vez do `"null"` do Go.
//
// A normalização é o ponto: a coluna guarda o que o `JSON.stringify` do
// navegador produziria, e `null` ali faria o cliente ler ausência onde há lista
// vazia. Ela mora aqui porque é a forma do DADO — a cena da ficha e o
// hospedeiro gravam a mesma coluna.
func MarshalStrings(p *[]string) string {
	if p == nil {
		return "[]"
	}
	b, err := json.Marshal(*p)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// UnmarshalStrings é o caminho de VOLTA do `MarshalStrings`: a coluna de blob
// virando a lista de ids.
//
// Blob TORTO vira lista vazia, e não erro: essas colunas são `string[]` cru, e a
// ficha inteira não pode deixar de abrir porque uma linha do banco está errada.
// Sem nada escolhido é um estado legítimo — um arcanista de nível 1 chega perto
// disso —, então a degradação é para um estado que a tela sabe desenhar.
func UnmarshalStrings(blob string) []string {
	var ids []string
	if json.Unmarshal([]byte(blob), &ids) != nil {
		return nil
	}
	return ids
}

// AugmentPick é um aprimoramento escolhido ao conjurar, e quantas vezes.
//
// Ele atravessa a fronteira porque a CENA o lê dos sinais do Datastar e o
// HOSPEDEIRO o consome ao cobrar o PM — a mesma forma nos dois lados, e uma
// segunda declaração seria a cópia que diverge.
type AugmentPick struct {
	AugmentIndex int `json:"augmentIndex"`
	Stacks       int `json:"stacks"`
}

// PowerAugmentPick é um PODER que é aprimoramento (p131), escolhido ao conjurar,
// e quantas vezes. Ele não cabe no `AugmentPick` porque o índice daquele aponta
// para a lista da magia, e o poder vale para todas.
type PowerAugmentPick struct {
	PowerID string
	Stacks  int
	// Energy é "luz" ou "trevas", a escolha de quem segue deus de energia qualquer na Magia Sagrada/Profana (p58);
	// vazia no resto.
	Energy string
}
