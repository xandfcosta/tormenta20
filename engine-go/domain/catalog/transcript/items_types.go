package transcript

type Item struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Category    string           `json:"category"`
	Price       float64          `json:"price,omitempty"`
	Slots       float64          `json:"slots,omitempty"`
	Equip       string           `json:"equip,omitempty"`
	Hands       int              `json:"hands,omitempty"`
	Weapon      *WeaponStats     `json:"weapon,omitempty"`
	Modifiers   []Modifier       `json:"modifiers"`
	BookPage    int              `json:"bookPage,omitempty"`
	UID         string           `json:"uid"`
	Armor       *ArmorStats      `json:"armor,omitempty"`
	Shield      *ArmorStats      `json:"shield,omitempty"`
	Consumable  *Consumable      `json:"consumable,omitempty"`
	AppliesTo   []string         `json:"appliesTo,omitempty"`
	PriceByItem *PriceByItem     `json:"priceByItem,omitempty"`
	Description string           `json:"description,omitempty"`
	Modeled     []string         `json:"modeled,omitempty"`
	Unmodeled   *ItemUnmodeled   `json:"unmodeled,omitempty"`
	RollMin     int              `json:"rollMin,omitempty"`
	RollMax     int              `json:"rollMax,omitempty"`
	CountsAs    int              `json:"countsAs,omitempty"`
	Requires    string           `json:"requires,omitempty"`
	ComposedOf  *ItemComposition `json:"composedOf,omitempty"`
	Artifact    bool             `json:"artifact,omitempty"`
	// Esoteric é o ESOTÉRICO (p159-160): a Magia Natural o deixa na mão do druida em forma (p62).
	Esoteric     bool          `json:"esoteric,omitempty"`
	SkillTies    []SkillTie    `json:"skillTies,omitempty"`
	PowerChanges []PowerChange `json:"powerChanges,omitempty"`
	Boost        *ItemBoost    `json:"boost,omitempty"`
	// Partner é o ANIMAL COMPRADO, que é parceiro iniciante (p162) — ver `engine.PartnersOf`.
	Partner *ItemPartner `json:"partner,omitempty"`
	// FitsOnly são as peças em que a melhoria ou o material cabe, quando a família do `AppliesTo` diz pouco.
	FitsOnly *FitsOnly `json:"fitsOnly,omitempty"`
}

// FitsOnly é a restrição de peça que o livro escreve no verbete: "apenas armas de disparo, exceto fundas" (p166). Cada campo
// preenchido é uma exigência, e o item cumpre todas; o esotérico, quando aceito, passa sem elas. O item específico responde
// pela base dele.
type FitsOnly struct {
	Category string   `json:"category,omitempty"`
	Purpose  string   `json:"purpose,omitempty"`
	Items    []string `json:"items,omitempty"`
	Except   []string `json:"except,omitempty"`
	Esoteric bool     `json:"esoteric,omitempty"`
}

// Copy é a cópia que o leitor guarda, sem dividir as listas com o livro; nil fica nil.
func (f *FitsOnly) Copy() *FitsOnly {
	if f == nil {
		return nil
	}
	out := *f
	out.Items = append([]string(nil), f.Items...)
	out.Except = append([]string(nil), f.Except...)
	return &out
}

// ItemPartner é o parceiro que o animal comprado é: "Animais comprados são parceiros iniciantes" (p162).
type ItemPartner struct {
	// Types são os tipos de parceiro que o animal pode ser, na ordem do livro; com mais de um, ele serve ao que o
	// personagem pode usar, e a escolha do item desempata (o cão de caça, p162).
	Types []ItemPartnerType `json:"types"`
	// Untrained é o animal sem treino de guerra: em combate, Cavalgar CD 20 por rodada para continuar montado
	// (o cavalo e o pônei, p162-163). A ficha só informa.
	Untrained bool `json:"untrained,omitempty"`
}

// Copy é a cópia que o leitor guarda, sem dividir a fatia com o livro; nil fica nil.
func (p *ItemPartner) Copy() *ItemPartner {
	if p == nil {
		return nil
	}
	out := *p
	out.Types = append([]ItemPartnerType(nil), p.Types...)
	return &out
}

// ItemPartnerType é um tipo que o animal pode ser. A espécie de montaria serve a quem é menor que ela (p261); o
// outro tipo, a quem é treinado na perícia de `TrainedIn` (o perseguidor do cão de caça pede Adestramento, p162).
type ItemPartnerType struct {
	Type      string `json:"type"`
	TrainedIn string `json:"trainedIn,omitempty"`
}

// ItemBoost é o gasto de PM no golpe que o ENCANTO oferece: "Uma vez por rodada, quando ataca, você pode
// gastar 2 PM. Se fizer isso…" (p335-336). Os Modifiers só valem no golpe pago — o dado a mais, a condição
// ou o efeito que a mesa aplica no acerto (`announcedEffect`, com a fórmula escrita). HitPointCost é o
// dado de PV que o próprio portador perde ao gastar (a Tumular).
type ItemBoost struct {
	PM           int        `json:"pm"`
	Modifiers    []Modifier `json:"modifiers"`
	HitPointCost string     `json:"hitPointCost,omitempty"`
	// AgainstOneOf são as opções da escolha que o mestre faz ao encantar: o gasto só vale contra o tipo de
	// criatura escolhido (a Anticriatura, p335). `raca-humanoide` aceita o id de qualquer raça.
	AgainstOneOf []string `json:"againstOneOf,omitempty"`
	// Instead é o que o gasto faz EM VEZ do golpe: "em vez do ataque normal você dispara uma bola de fogo"
	// (a Flamejante, p335). O motor não o oferece na linha de ataque; é um gesto próprio.
	Instead *BoostInstead `json:"instead,omitempty"`
}

// BoostInstead é o efeito que o gasto dispara no lugar do golpe. SaveAttributes são os atributos que o
// portador escolhe para a CD ("CD For ou Des, à sua escolha"), e o maior vale.
type BoostInstead struct {
	Name           string   `json:"name"`
	Damage         string   `json:"damage"`
	DamageType     string   `json:"damageType"`
	Range          string   `json:"range"`
	Save           string   `json:"save"`
	SaveAttributes []string `json:"saveAttributes"`
	OnSave         string   `json:"onSave"`
}

// PowerChange é o que o item EMPUNHADO muda em poderes de quem o empunha (p158). Powers são ids de
// ativação; Action é a ação que eles passam a custar, e Note o aviso que a linha deles ganha quando a
// mudança não é número que o motor guarde (o alcance).
type PowerChange struct {
	Powers []string `json:"powers"`
	Action string   `json:"action,omitempty"`
	Note   string   `json:"note,omitempty"`
}

// SkillTie é a perícia a que uma ferramenta ou um vestuário está ligado sem somar número: ele tira uma
// penalidade (p158-159). When é a situação em que a penalidade vale, quando o livro a limita.
type SkillTie struct {
	Skill string `json:"skill"`
	When  string `json:"when,omitempty"`
}

type WeaponStats struct {
	// dice, e.g. "1d8" (weapon-card display)
	Damage string `json:"damage"`
	// lowest natural roll that threatens
	CritRange int `json:"critRange"`
	CritMult  int `json:"critMult"`
	// Type é o tipo do dano da ARMA — "corte", "perfuração", "impacto". Ele
	// chegou com a RD por tipo: sem ele, uma redução de corte não
	// alcança os dados da espada, que são justamente o corte.
	Type string `json:"type"`
	// 'light' | 'one' | 'two' (finesse gating
	Hand string `json:"hand"`
	// 'melee' | 'thrown' | 'ranged'
	Purpose string `json:"purpose"`
	// Range é o alcance da Tabela 3-3, vazio na arma sem alcance. Numa arma corpo a
	// corpo é ele que decide se arremessar custa −5: ver `otherUseOf`.
	Range string `json:"range,omitempty"`
	// MeleeWithPenalty é a arma de arremesso que também bate, com −5: a azagaia (p146).
	MeleeWithPenalty bool     `json:"meleeWithPenalty,omitempty"`
	Traits           []string `json:"traits"`
	// inherent Des-on-attack (Adaga)
	Finesse bool `json:"finesse,omitempty"`
}

type ArmorStats struct {
	Defense int  `json:"defense"`
	Penalty int  `json:"penalty"`
	Heavy   bool `json:"heavy"`
}

type Consumable struct {
	Scope      string           `json:"scope"`
	Instant    *InstantRecovery `json:"instant,omitempty"`
	Modifiers  []Modifier       `json:"modifiers,omitzero"`
	OncePerDay bool             `json:"oncePerDay,omitempty"`
	Spell      string           `json:"spell,omitempty"`
	Kind       string           `json:"kind,omitempty"`
	Augment    string           `json:"augment,omitempty"`
	Dose       *DoseEffect      `json:"dose,omitempty"`
	// Poison é o veneno (p161-162): a inoculação, o efeito, o que passar no teste faz, e o que o
	// próprio veneno soma à CD de quem aplica (a Beladona e o Pó de lich, +5).
	Poison *PoisonEffect `json:"poison,omitempty"`
	// MundaneCure é a cura MUNDANA (o bálsamo, p160): a que o Médico de Campo soma (p89). Marca
	// explícita, e não "cura sem magia": o Macarrão de Yuvalin dá PV temporários (p162), não cura.
	MundaneCure bool `json:"mundaneCure,omitempty"`
	// Catalyst é o que o catalisador faz com a magia em que se gasta (p160-161), nil no resto. Ele não deixa efeito na
	// ficha: vale para uma conjuração, e quem o lê é ela.
	Catalyst *CatalystEffect `json:"catalyst,omitempty"`
}

// CatalystEffect é a melhora de UMA conjuração (p160-161). Cada catalisador faz uma coisa só.
type CatalystEffect struct {
	// School é a escola das magias que ele melhora; vazia no que não olha a escola.
	School string `json:"school,omitempty"`
	// PMCost é o que ele tira do custo, negativo, e soma às outras reduções; DC é o que ele soma à CD.
	PMCost int `json:"pmCost,omitempty"`
	DC     int `json:"dc,omitempty"`
	// Adds é a parcela de dano a mais, no tipo dela.
	Adds *SpellRoll `json:"adds,omitempty"`
	// OneMoreDie é um dado a mais em cada dano da magia, do tipo dele (o Dente-de-dragão).
	OneMoreDie bool `json:"oneMoreDie,omitempty"`
	// RaisesDiceOf é o tipo de dano cujos dados sobem uma categoria, de d4 a d12 (a Essência abissal).
	RaisesDiceOf string `json:"raisesDiceOf,omitempty"`
	// HealingPerDie é o que cada dado de cura cura a mais (o Ramo verdejante).
	HealingPerDie int `json:"healingPerDie,omitempty"`
}

type PoisonEffect struct {
	Inoculation string `json:"inoculation"`
	Effect      string `json:"effect"`
	OnSave      string `json:"onSave,omitempty"`
	DcBonus     int    `json:"dcBonus,omitempty"`
}

// DoseEffect é o que o item faz quando a Injeção alquímica o libera (p165), e a
// presença dele é o que diz que o item carrega. O preparado que não fere (o bálsamo,
// o cosmético) não tem: decisão do dono.
type DoseEffect struct {
	// Damage é o dano da dose, à parte do resto da frase (Effect), para o motor somar nele sem ler
	// texto; nil quando a dose não fere.
	Damage *DoseDamage `json:"damage,omitempty"`
	// Alchemical diz que o item é um PREPARADO alquímico (p160): o dano dele recebe o que o motor dá
	// ao dano de preparado (o Alquimista de Batalha, p68). A água benta fere e não é preparado (p155).
	Alchemical bool   `json:"alchemical,omitempty"`
	Effect     string `json:"effect"`
	// Save é o teste que o item pede, SaveAttribute o atributo da CD (p227) e OnSave o
	// que passar nele faz.
	Save          string `json:"save"`
	SaveAttribute string `json:"saveAttribute"`
	OnSave        string `json:"onSave"`
}

// DoseDamage é o dado e o tipo do dano de uma dose: "2d4" de "ácido".
type DoseDamage struct {
	Dice string `json:"dice"`
	Type string `json:"type"`
}

type InstantRecovery struct {
	HP *RecoveryDice `json:"hp,omitempty"`
	MP *RecoveryDice `json:"mp,omitempty"`
}

type RecoveryDice struct {
	Dice  string `json:"dice"`
	Bonus int    `json:"bonus,omitempty"`
}

type PriceByItem struct {
	Weapon     int `json:"weapon"`
	ArmorLight int `json:"armorLight,omitempty"`
	ArmorHeavy int `json:"armorHeavy,omitempty"`
	Shield     int `json:"shield"`
	Esoteric   int `json:"esoteric"`
}

type ItemComposition struct {
	Base         string   `json:"base"`
	Material     string   `json:"material,omitempty"`
	Enchants     []string `json:"enchants,omitempty"`
	Improvements []string `json:"improvements,omitempty"`
}
