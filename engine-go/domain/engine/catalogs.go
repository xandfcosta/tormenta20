package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// A camada de leitura de catálogo de que o motor depende: a FORMA de cada
// catálogo (itens, raças, origens, poderes de classe e gerais, ids de poder da
// Tormenta) mais as consultas sobre eles.
//
// O dado é primado UMA vez pelo `PrimeEngineCatalogs` e entregue pelo receptor
// `Catalogs` — nunca lido de um cache no nível do pacote, para um teste poder
// primar o próprio sem tocar em estado global.

// ─── O formato que o catálogo traz ───────────────────────────────────────────

// CatalogItem é a entrada de item: só os campos que esta camada lê são
// tipados.
type CatalogItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	// Equip, Slots e AppliesTo alimentam os validadores de mutação da API (eixo
	// de equipar, carga, compatibilidade de sobreposição); a derivação os
	// ignora.
	Equip     string       `json:"equip"`
	Slots     float64      `json:"slots"`
	AppliesTo []string     `json:"appliesTo,omitempty"`
	Weapon    *WeaponStats `json:"weapon,omitempty"`
	Modifiers []Modifier   `json:"modifiers"`
	// ComposedOf é o que o VERBETE já traz aplicado — o item específico da
	// Tabela 8-9 e da 8-11 (p337, p340). Quem o resolve é a primagem, e o
	// porquê está no `composition.go`.
	ComposedOf *Composition `json:"composedOf,omitempty"`
	// SkillTies são as perícias a que o item está ligado sem somar número: ele tira uma penalidade (p158-159).
	SkillTies []SkillTie `json:"skillTies,omitempty"`
	// Boost é o gasto de PM no golpe que o encanto oferece (p335-336) — ver `enchant_boost.go`.
	Boost *ItemBoost `json:"boost,omitempty"`
	// Esoteric é o esotérico (p159-160), que a Magia Natural deixa na mão da forma — ver `HeldInTheShape`.
	Esoteric bool `json:"esoteric,omitempty"`
}

// Item devolve o item do catálogo pelo id, ou nulo quando ele não existe — é o
// acessor que os validadores de mutação de item usam.
func (c *Catalogs) Item(id string) *CatalogItem { return c.itemsByID[id] }

type WeaponStats struct {
	Purpose string `json:"purpose"` // 'melee' | 'thrown' | 'ranged'
	Hand    string `json:"hand"`    // 'light' | 'one' | 'two' (finesse gating — ALE-31)
	// Range é o alcance da Tabela 3-3, vazio na arma sem alcance. Numa arma corpo a
	// corpo é ele que decide se arremessar custa −5: ver `otherUseOf`.
	Range string `json:"range"`
	// MeleeWithPenalty é a arma de arremesso que também bate, com −5: a azagaia (p146).
	MeleeWithPenalty bool     `json:"meleeWithPenalty"`
	Traits           []string `json:"traits"`
	Damage           string   `json:"damage"` // dice, e.g. "1d8" (weapon-card display)
	// Type é o tipo do dano da ARMA — "corte", "perfuracao", "impacto". Ele
	// chegou com a RD por tipo (ALE-410): sem ele, uma redução de corte não
	// alcança os dados da espada, que são justamente o corte.
	Type      string `json:"type"`
	CritRange int    `json:"critRange"` // lowest natural roll that threatens
	CritMult  int    `json:"critMult"`
	Finesse   bool   `json:"finesse"` // inherent Des-on-attack (Adaga) — ALE-31
}

// RaceDefinition é a raça do catálogo de habilidades, distinta da `Raca` de
// atributos mais abaixo.
type RaceDefinition struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	AttributeBonuses map[string]int `json:"attributeBonuses"`
	Abilities        []RaceAbility  `json:"abilities"`
}

type RaceAbility struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	Modifiers []Modifier           `json:"modifiers"`
	Variants  []RaceAbilityVariant `json:"variants"`
	// Choice é a escolha da habilidade (a Deformidade, o Vanguardista, a
	// Memória Póstuma). O que vale é o `abilityPicks`; daqui o motor só lê se a
	// escolha é a TROCA por poder da Tormenta, que não custa Carisma (p24).
	Choice *RaceAbilityChoice `json:"choice"`
	// Ancestry: a habilidade só vale na ascendência escolhida (p31, ALE-505).
	Ancestry      string         `json:"ancestry"`
	NaturalWeapon *NaturalWeapon `json:"naturalWeapon"`
	// ProficientWith é a proficiência que a habilidade dá: "para você, [estas armas] são armas simples"
	// (a Tradição de Heredrimm, p20). Ver `ProficiencyOf`.
	ProficientWith []ProficiencyReach `json:"proficientWith,omitempty"`
}

// RaceAbilityChoice é o que o motor lê da escolha de uma habilidade de raça.
type RaceAbilityChoice struct {
	SwapFor string `json:"swapFor"`
}

// isTormentaSwap diz se a escolha é a troca da Deformidade (p24).
func (a RaceAbility) isTormentaSwap() bool {
	return a.Choice != nil && a.Choice.SwapFor == "tormenta-power"
}

type RaceAbilityVariant struct {
	ID        string     `json:"id"`
	Modifiers []Modifier `json:"modifiers"`
}

// OriginDefinition é a origem do catálogo de habilidades.
type OriginDefinition struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Benefits    []OriginBenefit `json:"benefits"`
	UniquePower OriginBenefit   `json:"poderUnico"`
}

type OriginBenefit struct {
	ID string `json:"id"`
	// PowerUid APONTA para o poder geral que este benefício concede, em vez de
	// repetir a regra dele (ALE-401). A origem descreve a ORIGEM; o poder mora
	// no `general-powers.json`, e o `uid` é a identidade que não muda.
	//
	// Quando ele está presente, `Modifiers` fica vazio: são as duas formas de
	// dizer a mesma coisa, e ter as duas foi o que deixou dezenove poderes com
	// duas regras diferentes.
	PowerUid  string     `json:"powerUid,omitempty"`
	Modifiers []Modifier `json:"modifiers"`
	PowerPick string     `json:"powerPick,omitempty"` // 'combate' | 'tormenta'
	// Expertise é a perícia que o benefício de perícia TREINA (p85: "você se
	// torna treinado na perícia escolhida"). Ela vira um modificador `trained`
	// no `originModifiers`, gerado daqui e não transcrito: o catálogo já diz a
	// perícia uma vez, e um `modifiers` ao lado seria a segunda grafia.
	Expertise string `json:"expertise,omitempty"`
}

// resolveClassPowerPointers dá a cada entrada que APONTA a regra do verbete
// apontado (ALE-491).
//
// Sem isto, as 31 entradas de classe que apontam — o Aumento de Atributo, a
// Evasão, o Ímpeto — chegavam ao coletor sem modificador nenhum, e qualquer
// regra escrita no verbete genérico ficava fora da ficha. A tela já seguia o
// ponteiro (`book.classPowersResolved`); o motor não.
func resolveClassPowerPointers(powers []*ClassPower) {
	byUid := map[string]*ClassPower{}
	for _, p := range powers {
		if p.Uid != "" {
			byUid[p.Uid] = p
		}
	}
	for _, p := range powers {
		target, points := byUid[p.PowerUid]
		if !points {
			continue
		}
		// O NOME também: a concessão que aponta não o escreve, e é ele que a
		// ficha mostra como fonte do número ("Valentão +2").
		if p.Name == "" {
			p.Name = target.Name
		}
		if len(p.Modifiers) == 0 {
			p.Modifiers = target.Modifiers
		}
	}
}

// ClassPower é o poder de classe, nos campos que esta camada lê.
type ClassPower struct {
	ID string `json:"id"`
	// Uid e PowerUid são o APONTAMENTO: a entrada da classe que só diz "este
	// poder, neste nível" aponta para o verbete que carrega a regra — o
	// Aumento de Atributo das catorze classes aponta para um verbete só. O
	// motor segue o ponteiro na carga (`resolveClassPowerPointers`).
	Uid             string           `json:"uid"`
	PowerUid        string           `json:"powerUid,omitempty"`
	ClassName       string           `json:"className"`
	Name            string           `json:"name"`
	GrantedAtLevel  *int             `json:"grantedAtLevel"`
	GrantedByChoice *GrantedByChoice `json:"grantedByChoice"`
	Partner         *PartnerGrant    `json:"partner,omitempty"` // o parceiro que o poder dá — ver `PartnersOf`
	// MinLevel é o "Pré-requisito: Nº nível de <classe>" de um poder escolhido.
	// Ele vale DEPOIS da escolha também: quem desce de nível perde o poder até
	// voltar a ele (Especialização em Armadura, p54/p65).
	MinLevel  int        `json:"minLevel,omitempty"`
	Modifiers []Modifier `json:"modifiers"`
	// Boost é o que o poder vende NO ATAQUE, por PM — fora dos `Modifiers`
	// porque ele não vale na ficha: só no golpe em que o jogador o paga (ver
	// `BoostedWeaponCards`).
	Boost *ClassPowerBoost `json:"boost,omitempty"`
	// ExtraStrike é o ataque pago que não gasta a vez (o Ataque Extra, o Golpe Relâmpago) — ver
	// `PaidExtraStrike`.
	ExtraStrike *ClassPowerExtraStrike `json:"extraStrike,omitempty"`
	// BoostAddOn é o acréscimo pago que este poder põe num impulso de outro (o Romper Resistências no Ataque
	// Especial) — ver `ClassPowerBoostAddOn`.
	BoostAddOn *ClassPowerBoostAddOn `json:"boostAddOn,omitempty"`
	// FavoredWeaponDie é o dado que o poder põe num impulso com a arma preferida (a Arma Sagrada, p82).
	FavoredWeaponDie *ClassPowerFavoredWeaponDie `json:"favoredWeaponDie,omitempty"`
	// FollowUp é a manobra livre que o poder dá depois de outro gesto declarado (o Lutador de Chão, a Mão na
	// Boca) — ver `FollowUpManeuver`.
	FollowUp *ClassPowerFollowUp `json:"followUp,omitempty"`
	// UnarmedDamageVariant é a linha do dano desarmado que o poder dá numa situação — ver `DamageVariant`.
	UnarmedDamageVariant *ClassPowerUnarmedDamageVariant `json:"unarmedDamageVariant,omitempty"`
	// BookPage é a página do verbete, que a linha do dano cita.
	BookPage int `json:"bookPage,omitempty"`
	// ProficientWith é a proficiência que o poder dá: a categoria inteira (o Pistoleiro, p48) ou parte dela
	// (o Armeiro, "armas marciais corpo a corpo", p68). Ver `ProficiencyOf`.
	ProficientWith []ProficiencyReach `json:"proficientWith,omitempty"`
	// Choice traz os NOMES das opções, para o rótulo do interruptor que a
	// escolha cria ("no terreno: Floresta", ALE-503).
	Choice *ClassPowerChoice `json:"choice,omitempty"`
}

// ClassPowerChoice é o que o motor lê da escolha de um poder de classe.
type ClassPowerChoice struct {
	Options []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"options"`
}

// choiceNames são os nomes das opções, pelo id.
func (p ClassPower) choiceNames() map[string]string {
	names := map[string]string{}
	if p.Choice != nil {
		for _, o := range p.Choice.Options {
			names[o.ID] = o.Name
		}
	}
	return names
}

type GrantedByChoice struct {
	Field string `json:"field"` // 'caminho'
	Value string `json:"value"`
}

// GeneralPower é o poder geral ou de combate.
type GeneralPower struct {
	ID string `json:"id"`
	// Uid é a identidade estável — ver o guia. Ela entrou quando a origem
	// passou a APONTAR para o poder em vez de copiá-lo (ALE-402).
	Uid       string     `json:"uid"`
	Name      string     `json:"name"`
	Modifiers []Modifier `json:"modifiers"`
}

// GrantedPower é o poder concedido do deus — só o nome e os modificadores são
// lidos (Bênção do Mana → maxPm). Indexado por NOME porque é o nome que o
// `Character.godPowers` guarda.
type GrantedPower struct {
	// ID já existia no catálogo e ninguém o lia. Ele entrou quando a devoção
	// virou fonte do coletor (ALE-397): toda fonte precisa de um `SourceID`
	// estável, e derivá-lo do nome criaria uma segunda grafia do mesmo id.
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Modifiers     []Modifier     `json:"modifiers"`
	NaturalWeapon *NaturalWeapon `json:"naturalWeapon"`
}

// RaceAttributeEntry é a entrada de raça do `races.json` — o MESMO arquivo que o
// forge lê para montar a carta de raça.
//
// `Size` e `Speed` entraram na ALE-383, e o que importa é de ONDE: eles já
// chegavam no payload e ninguém os lia. Transcrevê-los para o `race-defs.json`
// teria criado uma TERCEIRA cópia do mesmo número do livro — que é exatamente
// como `characters.displacement` passou a discordar do catálogo.
type RaceAttributeEntry struct {
	Name         string       `json:"name"`
	AttributeMod AttributeMod `json:"atributoMod"`
	// Size é categórico ("Médio", "Pequeno", "Minúsculo") e NÃO determina o
	// deslocamento: o goblin é Pequeno e anda 9m. São dois fatos do verbete.
	Size  string `json:"tamanho"`
	Speed int    `json:"deslocamento"`
}

// AttributeMod é a união de modificadores de raça, achatada por `kind`. `Mods` e
// `Variants` usam `orderedInts` porque um modificador sai por entrada NA ORDEM
// em que o catálogo as traz — um mapa comum embaralharia.
type AttributeMod struct {
	Kind     string                 `json:"kind"` // fixed | floating | subraca-gated
	Mods     orderedInts            `json:"mods"`
	Count    int                    `json:"count"`
	Value    int                    `json:"value"`
	Exclude  string                 `json:"exclude"`
	Penalty  *AttributePenalty      `json:"penalty"`
	Variants map[string]orderedInts `json:"variants"`
}

type AttributePenalty struct {
	Attribute string `json:"attribute"`
	Value     int    `json:"value"`
}

// attrDelta é um par atributo→quantidade, guardado em fatia ordenada.
type attrDelta struct {
	attr   string
	amount int
}

// orderedInts é um objeto JSON de inteiros que PRESERVA a ordem das chaves na
// decodificação — mapa de Go não preserva. Usado nos `mods`/`variants` do
// `atributoMod`, para os modificadores derivados saírem na ordem do catálogo.
type orderedInts struct {
	pairs []attrDelta
}

func (o *orderedInts) UnmarshalJSON(b []byte) error {
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	if _, err := dec.Token(); err != nil { // opening '{'
		return err
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var v int
		if err := dec.Decode(&v); err != nil {
			return err
		}
		o.pairs = append(o.pairs, attrDelta{attr: key.(string), amount: v})
	}
	_, err := dec.Token() // closing '}'
	return err
}

// ─── O porta-catálogos e a primagem ──────────────────────────────────────────

// Catalogs guarda todo catálogo primado que esta camada lê. Injetado no
// `ActiveItemsFor` em vez de virar cache no nível do pacote — dependência por
// parâmetro. Estático e primado uma vez, então não precisa de reatividade.
type Catalogs struct {
	itemsByID     map[string]*CatalogItem
	racesByID     map[string]*RaceDefinition
	origins       []*OriginDefinition
	classPowers   []*ClassPower
	generalByID   map[string]*GeneralPower
	generalByUid  map[string]*GeneralPower
	grantedByName map[string]*GrantedPower
	raceAttrsByID map[string]*RaceAttributeEntry
	tormentaIDs   map[string]bool
	// tormentaNaturalWeapons são as armas naturais dos poderes da Tormenta, por id.
	tormentaNaturalWeapons map[string]NaturalWeapon
	// favoredWeapons é a arma preferida de cada divindade, pelo id do item (`catalog.favoredWeapons`).
	favoredWeapons map[string]string
	partnerTypes   map[string]*PartnerType // ver `partnerTypesByID`
}

// enginePayload é a forma JSON que o `catalog.EnginePayload` monta a partir dos
// arquivos embutidos.
type enginePayload struct {
	Items         []CatalogItem      `json:"items"`
	Races         []RaceDefinition   `json:"races"`
	Origins       []OriginDefinition `json:"origins"`
	ClassPowers   []ClassPower       `json:"classPowers"`
	GeneralPowers []GeneralPower     `json:"generalPowers"`
	GrantedPowers []GrantedPower     `json:"grantedPowers"`
	// TormentaNaturalWeapons são as armas naturais dos poderes da Tormenta, por id: dos
	// outros campos deles o motor só lê o id (p137).
	TormentaNaturalWeapons map[string]NaturalWeapon `json:"tormentaNaturalWeapons"`
	// NÃO se chama `Ancestries`: ascendência neste motor é a metade que o
	// suraggel escolhe (`choice.ancestry`), e uma palavra por conceito. Isto é
	// a tabela de atributo POR RAÇA, que o dump guarda sob `racas`.
	RaceAttributes map[string]RaceAttributeEntry `json:"racas"`
	TormentaIDs    []string                      `json:"tormentaPowerIds"`
	FavoredWeapons map[string]string             `json:"favoredWeapons"`
	PartnerTypes   []PartnerType                 `json:"partnerTypes"`
}

// PrimeEngineCatalogs ingere o JSON dos catálogos num `Catalogs` indexado.
// Devolve erro NOMEANDO a forma ofensora em vez de entrar em pânico, para quem
// chama poder mostrá-la.
func PrimeEngineCatalogs(raw []byte) (*Catalogs, error) {
	var p enginePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("PrimeEngineCatalogs: bad catalog JSON: %w", err)
	}
	c := &Catalogs{
		itemsByID:     make(map[string]*CatalogItem, len(p.Items)),
		racesByID:     make(map[string]*RaceDefinition, len(p.Races)),
		generalByID:   make(map[string]*GeneralPower, len(p.GeneralPowers)),
		generalByUid:  make(map[string]*GeneralPower, len(p.GeneralPowers)),
		grantedByName: make(map[string]*GrantedPower, len(p.GrantedPowers)),
		raceAttrsByID: make(map[string]*RaceAttributeEntry, len(p.RaceAttributes)),
		tormentaIDs:   make(map[string]bool, len(p.TormentaIDs)),

		tormentaNaturalWeapons: p.TormentaNaturalWeapons,
		favoredWeapons:         p.FavoredWeapons,
	}
	for i := range p.Items {
		c.itemsByID[p.Items[i].ID] = &p.Items[i]
	}
	if err := c.expandComposedItems(); err != nil {
		return nil, fmt.Errorf("PrimeEngineCatalogs: %w", err)
	}
	for i := range p.Races {
		c.racesByID[p.Races[i].ID] = &p.Races[i]
	}
	for i := range p.Origins {
		c.origins = append(c.origins, &p.Origins[i])
	}
	for i := range p.ClassPowers {
		c.classPowers = append(c.classPowers, &p.ClassPowers[i])
	}
	resolveClassPowerPointers(c.classPowers)
	for i := range p.GeneralPowers {
		c.generalByID[p.GeneralPowers[i].ID] = &p.GeneralPowers[i]
		if uid := p.GeneralPowers[i].Uid; uid != "" {
			c.generalByUid[uid] = &p.GeneralPowers[i]
		}
	}
	for i := range p.GrantedPowers {
		c.grantedByName[p.GrantedPowers[i].Name] = &p.GrantedPowers[i]
	}
	c.partnerTypes = partnerTypesByID(p.PartnerTypes)
	// Pela CHAVE do mapa, que é o id, e não pelo `Name` de dentro (ALE-404).
	// Indexar pelo nome funcionava por coincidência: o id de `race-defs.json`
	// era o rótulo, então a mesma string guardada na ficha achava a raça nos
	// DOIS índices. Slugificar o id desfez a coincidência e a busca por nome
	// passou a devolver nil — sem erro, só o humano perdendo os +1.
	for id := range p.RaceAttributes {
		r := p.RaceAttributes[id]
		c.raceAttrsByID[id] = &r
	}
	for _, id := range p.TormentaIDs {
		c.tormentaIDs[id] = true
	}
	return c, nil
}

// ─── As consultas ────────────────────────────────────────────────────────────

func (c *Catalogs) getRace(id string) *RaceDefinition { return c.racesByID[id] }

func (c *Catalogs) getGeneralPower(id string) *GeneralPower { return c.generalByID[id] }

// generalPowerByUid resolve o apontamento de um benefício de origem. Por UID e
// não por id: o id é o nome em kebab-case e muda quando o nome muda, e um
// apontamento que se quebra num renome não é apontamento.
func (c *Catalogs) generalPowerByUid(uid string) *GeneralPower { return c.generalByUid[uid] }

// grantedPowerByName é o poder concedido do deus indexado pelo nome do livro,
// que é o que o `Character.godPowers` guarda.
func (c *Catalogs) grantedPowerByName(name string) *GrantedPower { return c.grantedByName[name] }

// getOrigin acha uma origem pelo id.
func (c *Catalogs) getOrigin(id string) *OriginDefinition {
	for _, o := range c.origins {
		if o.ID == id {
			return o
		}
	}
	return nil
}

// getOriginBenefit acha um benefício em TODAS as origens, inclusive o poder
// único.
func (c *Catalogs) getOriginBenefit(benefitID string) *OriginBenefit {
	for _, o := range c.origins {
		for i := range o.Benefits {
			if o.Benefits[i].ID == benefitID {
				return &o.Benefits[i]
			}
		}
		if o.UniquePower.ID == benefitID {
			return &o.UniquePower
		}
	}
	return nil
}

// raceEntryByID acha a entrada de atributo de uma raça pelo slug. O mapa é
// montado uma vez, quando os catálogos são primados.
func (c *Catalogs) raceEntryByID(id string) *RaceAttributeEntry { return c.raceAttrsByID[id] }

// isTormentaPower diz se o id é de um poder da Tormenta.
func (c *Catalogs) isTormentaPower(id string) bool { return c.tormentaIDs[id] }

// ownedClassPowers são todos os poderes de classe que o personagem tem para uma
// classe, nível, ids escolhidos e escolhas — em ordem de CATÁLOGO, para a ordem
// dos `ActiveItem` lá na frente ser determinística.
func (c *Catalogs) ownedClassPowers(
	className string,
	classLevel int,
	chosen map[string]bool,
	choice ClassChoiceSelections,
) []*ClassPower {
	out := []*ClassPower{}
	for _, power := range c.classPowers {
		if power.ClassName != className {
			continue
		}
		if ownsClassPower(power, classLevel, chosen, choice) {
			out = append(out, power)
		}
	}
	return out
}
