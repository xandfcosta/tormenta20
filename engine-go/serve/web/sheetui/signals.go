package sheetui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"t20engine/domain/book"
	"t20engine/domain/sheet"

	"github.com/starfederation/datastar-go/datastar"
)

// OS SINAIS DA FICHA, lidos UMA VEZ por requisição.
//
// UMA struct e UMA leitura porque o `datastar.ReadSignals` CONSOME O CORPO num
// `POST`: duas chamadas na mesma requisição deixam a segunda sem nada — e sem
// erro, porque corpo vazio é JSON ausente e não JSON inválido. Quem rodasse por
// último receberia vazio, e a lista voltaria sem filtro como se a pessoa
// tivesse apagado a busca.
//
// A biblioteca ainda exige a ORDEM: `ReadSignals` ANTES do `NewSSE`, senão ela
// devolve "are you sure you created the SSE ***AFTER*** the ReadSignals?". Num
// `GET` os sinais vêm na consulta e a ordem não morde — o que faria o defeito
// nascer no dia em que um gesto virasse `POST`.

// Signals é o que o cliente manda junto de qualquer gesto da ficha.
//
// Os campos são PONTEIROS para separar "não veio" de "veio vazio". Apagar a
// busca é gesto legítimo, e tratá-lo como ausência ressuscitaria o termo
// anterior — é a mesma decisão do `finderTerm`.
type Signals struct {
	// ByLevel e SwapRow vêm da query: a vista "Por nível" da aba Poderes e a escolha que se
	// está trocando. São estado de endereço, e não sinal do navegador.
	ByLevel bool  `json:"-"`
	SwapRow int64 `json:"-"`
	// Train vem da query como eles: o diálogo de treinamento aberto.
	Train  *trainingAsked `json:"-"`
	Search *string        `json:"search"`
	// NewExpertise e NovoAtributo são os dois campos do diálogo de ofício novo.
	NewExpertise *string `json:"new_expertise"`
	NewAttribute *string `json:"new_attribute"`
	// Status é a CHAVE do condicional que o gesto quer alternar. Ela vem por
	// sinal e não pelo caminho porque é um encadeado com `::` e texto livre do
	// catálogo dentro — um `PathEscape` daquilo funciona e é ilegível no log.
	Status *string `json:"conditional"`
	// ConditionalDegrees são os DEGRAUS pagos do situacional que o gesto liga
	// — o Baluarte de um cavaleiro vale +2 ou até +10, e quem escolhe é quem
	// gastou o PM (p53). Ausente quer dizer zero: o situacional comum não vende
	// degrau nenhum.
	ConditionalDegrees *int `json:"conditional_degrees"`
	// Aprimoramentos são as pilhas escolhidas no diálogo de conjurar, uma por
	// índice. Seis porque é o máximo do catálogo (Conjurar Monstro).
	Aug0 *int `json:"augment0"`
	Aug1 *int `json:"augment1"`
	Aug2 *int `json:"augment2"`
	Aug3 *int `json:"augment3"`
	Aug4 *int `json:"augment4"`
	Aug5 *int `json:"augment5"`
	// PowerAugmentStacks são as pilhas dos poderes que são aprimoramento (p131), pelo id do poder. Os sinais
	// vêm da tabela `powerAugmentSignals`, e quem os lê é o `UnmarshalJSON`: um campo por poder seria a
	// segunda lista que esquece o poder novo.
	PowerAugmentStacks map[string]*int `json:"-"`
	// HolyEnergy é "luz" ou "trevas", a escolha da Magia Sagrada/Profana de quem segue deus de energia qualquer
	// (p58). O sinal nasce do `data-bind` do seletor, que só aparece para essa ficha.
	HolyEnergy string `json:"augment_holy_energy"`
	// SpellVariety é a variedade que quem conjura escolhe (o elemento do elemental), e SpellPartnerSlots os PARCEIROS que a conjuração traz, um por
	// campo da folha (`spellPartnerSlot`). Os sinais deles vêm da tabela `partnerSlotFields`, e quem os lê é o
	// `UnmarshalJSON`, pela mesma razão dos poderes.
	SpellVariety      string                                `json:"spell_variety"`
	SpellPartnerSlots [spellPartnerSlots]partnerSlotSignals `json:"-"`
	// ArcaneBoltElement é o tipo que o Raio Elemental escolheu no diálogo do Raio Arcano, vazio na essência (p39).
	// O sinal nasce do `data-bind` do seletor, que só aparece para quem tem o poder.
	ArcaneBoltElement string `json:"arcane_bolt_element"`
	// SpellHand são os totais do dado da magia rolados na mão, um por parcela, na ordem da conjuração (ver
	// GLOSSARY, **dado da magia**). Zero é "não informado" (`tableDie`). Cinco porque é o máximo: as
	// quatro esferas da Barragem Elemental e a parcela do catalisador.
	SpellHand1 tableDie `json:"spell_hand_1"`
	SpellHand2 tableDie `json:"spell_hand_2"`
	SpellHand3 tableDie `json:"spell_hand_3"`
	SpellHand4 tableDie `json:"spell_hand_4"`
	SpellHand5 tableDie `json:"spell_hand_5"`
	// SpellCatalyst é a linha da mochila com o catalisador que esta conjuração gasta, como texto; vazio sem ele.
	SpellCatalyst string `json:"spell_catalyst"`
	// SheetDialog é o diálogo PESADO aberto agora (`spell-learn`, `item-add`, `power-choices`), ou vazio:
	// o corpo dele só se desenha com ele aberto. Ver `lazyBody`.
	SheetDialog string `json:"sheet_dialog"`
	// Os filtros do catálogo de magias.
	SpellSearch string `json:"spell_search"`
	SpellCircle string `json:"spell_circle"`
	SpellSchool string `json:"spell_school"`
	// A busca do grimório na aba Magias da ficha, que filtra o que a
	// ficha SABE; a de cima filtra o catálogo do Aprender.
	GrimoireSearch string `json:"grimoire_search"`
	// O círculo escolhido no filtro da mesma aba ("2º"); vazio é todos.
	GrimoireCircle string `json:"grimoire_circle"`
	// As buscas dos escolhedores da aba Efeitos, e o círculo do de
	// magia ("2º"; vazio é todos).
	ConditionSearch string `json:"condition_search"`
	BuffSearch      string `json:"buff_search"`
	BuffCircle      string `json:"buff_circle"`
	// A versão marcada na magia que pede uma ("mental"); vazia é a primeira dela.
	BuffChoice string `json:"buff_choice"`
	// Os filtros da Mochila: a busca da grade e o chip de categoria.
	ItemSearch   string `json:"item_search"`
	ItemCategory string `json:"item_category"`
	// O diálogo do dinheiro: o modo (receber, gastar, corrigir) e o valor.
	TibarMode  string   `json:"tibar_mode"`
	TibarValue *float64 `json:"tibar_value"`
	// Os filtros do diálogo de adicionar do catálogo.
	CatalogSearch   string `json:"catalog_search"`
	CatalogCategory string `json:"catalog_category"`
	// A busca da magia do Harmonizado, na folha do item (p165).
	ImprovementSpellSearch string `json:"improvement_spell_search"`
	// Os campos de um item: quantidade, nome e espaços, do item caseiro e da
	// edição. O catálogo não os lê: ele põe um item por gesto.
	ItemQtd   *int64   `json:"item_qty"`
	ItemName  *string  `json:"item_name"`
	ItemSlots *float64 `json:"item_slots"`
	// O que a MESA rolou ao usar um consumível. Para ESTE gesto a ficha continua
	// não rolando: quem decide quanto um bálsamo cura é quem rolou o dado.
	ItemHPRoll *int64 `json:"item_roll_hp"`
	ItemMPRoll *int64 `json:"item_roll_mp"`
	// ExpertiseD20 é o d20 que a mesa rolou num TESTE DE PERÍCIA, e ele é
	// OPCIONAL: nulo quer dizer "role por mim" (ALE-423, decisão do dono). É o
	// único lugar em que a ficha rola, e a faixa da mesa diz de onde veio o
	// número — sem a marca ninguém sabe se confia no app ou no dado.
	ExpertiseD20 tableDie `json:"expertise_d20"`
	// BlastTotal é o total que a mesa rolou na mão para o que o encanto dispara em vez do golpe (os 6d6 da
	// bola de fogo da Flamejante, p335). Zero é "não informado" (`tableDie`).
	BlastTotal tableDie `json:"blast_total"`
	// PowerHPTotal é o total que a mesa rolou na mão para o custo em PV do Usar (a forma guardiã do Homúnculo,
	// p69); zero, o app rola.
	PowerHPTotal tableDie `json:"power_hp_total"`
	// ItemEnchants são os encantos escolhidos no diálogo do MESTRE, e ItemEnchantAgainst o tipo de criatura
	// da Anticriatura (p335). Só o gesto do mestre os lê (`enchantsTheItem`); o diálogo de melhorias, que é
	// do jogador, não.
	ItemEnchants       []string `json:"item_enchants"`
	ItemEnchantAgainst string   `json:"item_enchant_against"`
	// ExpertiseSpends são os gastos de PM marcados no diálogo do teste
	// (ALE-489), pela chave de cada um (`book.SpendKey`) e o PM pedido. CRU de
	// propósito: um valor que não seja número tem de virar "não pedido", e não
	// derrubar a leitura de TODOS os sinais — que é o defeito da ALE-499. Ver
	// `spendChoicesFrom`.
	ExpertiseSpends json.RawMessage `json:"expertise_spends"`
	// As melhorias escolhidas no diálogo, e o material. Lista e não par de
	// ids: são até quatro melhorias no mesmo item.
	ItemImprovements []string `json:"item_improvements"`
	ItemMaterial     string   `json:"item_material"`
	// Os degraus escolhidos ao entrar numa postura que escala com o nível, e a
	// busca da lista de poderes.
	PowerSteps *int64 `json:"stance_degrees"`
	// A caixa do Inimigo de (Criatura) no diálogo da Marca da Presa: a presa
	// é do tipo escolhido, e o uso dobra (p51, ALE-509).
	PreyFavored *bool `json:"prey_favored"`
	// O alvo do uso é um aliado: a Caridade corta 1 PM nas habilidades de paladino que podem tê-lo (p83, ALE-647).
	PowerOnAlly *bool `json:"power_on_ally"`
	// A escolha do diálogo da Forma Selvagem: a forma, o nível, o dano da arma natural e, na Veloz, o
	// deslocamento (p63).
	WildForm   string `json:"wild_form"`
	WildTier   string `json:"wild_tier"`
	WildDamage string `json:"wild_damage"`
	WildMove   string `json:"wild_move"`
	// A Forma Primal (p62): a segunda forma, e de qual das duas vêm a arma natural e o tamanho.
	WildSecond     string `json:"wild_second"`
	WildWeaponFrom string `json:"wild_weapon_from"`
	WildSizeFrom   string `json:"wild_size_from"`
	// O impulso de PM escolhido na linha de ataque — ver `attack_boost.go`. A
	// arma vem junto porque a escolha é DAQUELA linha: o impulso ligado na
	// espada não viaja no golpe do arco.
	BoostWeapon *int64 `json:"boost_weapon"`
	BoostPower  string `json:"boost_power"`
	BoostSteps  int64  `json:"boost_steps"`
	BoostSplit  string `json:"boost_split"`
	// BoostAddOn é o acréscimo pago escolhido junto do impulso (o Romper Resistências, p66), ou vazio.
	BoostAddOn string `json:"boost_addon"`
	// A dose escolhida na linha de ataque, quando a arma guarda duas diferentes. A arma
	// vem junto pela mesma razão do impulso.
	DoseWeapon *int64 `json:"dose_weapon"`
	DoseChoice string `json:"dose_choice"`
	// ImpulsiveStrike é o Golpe Imprudente ligado na folha do Golpe Relâmpago (p77, ALE-651).
	ImpulsiveStrike bool   `json:"impulsive_strike"`
	PowerSearch     string `json:"power_search"`
	// ChoiceSearch é a busca do Escolher, e não a da aba Poderes: com um sinal só,
	// digitar no Escolher deixava a aba de trás filtrada.
	ChoiceSearch string `json:"choice_search"`
	// Os atributos que a raça distribui, escolhidos no diálogo.
	RaceAttributes []string `json:"race_attributes"`
	// PictureData é a imagem recortada, como endereço de dados. Ela só vem no pedido que a guarda (`keepsPicture`).
	PictureData string `json:"picture_data"`
	// PieceBorderless e PieceHeight são a borda e a altura da imagem da peça, no mesmo pedido.
	PieceBorderless bool    `json:"piece_borderless"`
	PieceHeight     float64 `json:"piece_height"`
	// TurnTarget é o ALVO DA VEZ, e ele é o único sinal desta cena DECLARADO
	// POR OUTRA: quem o escreve é a barra da Mesa, porque quem muda a lista de
	// alvos é a fila. Vazio fora de uma sessão — e aí nenhum gesto que o pede
	// chega a ser desenhado.
	TurnTarget string `json:"turn_target"`
}

// augments traduz os seis sinais no que a validação espera.
//
// Zero e nulo saem da lista: "não escolhi" não é "escolhi zero pilhas", e um
// `stacks: 0` é recusado pelo servidor de propósito.
func (s Signals) augments() []sheet.AugmentPick {
	picks := []sheet.AugmentPick{}
	for i, value := range []*int{s.Aug0, s.Aug1, s.Aug2, s.Aug3, s.Aug4, s.Aug5} {
		if value == nil || *value <= 0 {
			continue
		}
		picks = append(picks, sheet.AugmentPick{AugmentIndex: i, Stacks: *value})
	}
	return picks
}

// powerAugments traduz os sinais dos poderes, com a mesma regra do zero e do nulo, na ordem da tabela.
func (s Signals) powerAugments() []sheet.PowerAugmentPick {
	picks := []sheet.PowerAugmentPick{}
	for _, signal := range powerAugmentSignals {
		if value := s.PowerAugmentStacks[signal.power]; value != nil && *value > 0 {
			pick := sheet.PowerAugmentPick{PowerID: signal.power, Stacks: *value}
			if signal.power == book.HolySpellPower {
				pick.Energy = s.HolyEnergy
			}
			picks = append(picks, pick)
		}
	}
	return picks
}

// catalystItem é o id da linha do catalisador escolhido, zero sem escolha.
func (s Signals) catalystItem() (int64, error) {
	if s.SpellCatalyst == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(s.SpellCatalyst, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("o catalisador %q não é o número de uma linha da mochila", s.SpellCatalyst)
	}
	return id, nil
}

// castPicks são as escolhas da folha da magia, as mesmas para a prévia do dado e para conjurar.
func (s Signals) castPicks() (sheet.CastPicks, error) {
	catalyst, err := s.catalystItem()
	if err != nil {
		return sheet.CastPicks{}, err
	}
	return sheet.CastPicks{
		Augments: s.augments(), PowerAugments: s.powerAugments(),
		Variety: s.SpellVariety, Partners: s.spellPartners(), CatalystItem: catalyst,
	}, nil
}

// spellHandTotals são os totais da mão até o último informado, ou nil quando a mesa não rolou nada: aí o app
// rola. Um zero no meio fica, e o caso de uso o recusa dizendo o que os dados tiram.
func (s Signals) spellHandTotals() []int {
	all := []tableDie{s.SpellHand1, s.SpellHand2, s.SpellHand3, s.SpellHand4, s.SpellHand5}
	last := -1
	for i, value := range all {
		if value != 0 {
			last = i
		}
	}
	if last < 0 {
		return nil
	}
	totals := make([]int, 0, last+1)
	for _, value := range all[:last+1] {
		totals = append(totals, int(value))
	}
	return totals
}

// UnmarshalJSON lê os sinais como a struct os declara e, além deles, os das duas tabelas: os poderes que são
// aprimoramento (`powerAugmentSignals`) e os campos do parceiro da magia (`partnerSlotFields`).
func (s *Signals) UnmarshalJSON(body []byte) error {
	type declared Signals
	if err := json.Unmarshal(body, (*declared)(s)); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return err
	}
	for _, signal := range powerAugmentSignals {
		value, sent := raw[signal.name]
		if !sent {
			continue
		}
		var stacks *int
		if err := json.Unmarshal(value, &stacks); err != nil {
			return fmt.Errorf("o sinal %s veio %s, e ele é um número de repetições: %w", signal.name, value, err)
		}
		if s.PowerAugmentStacks == nil {
			s.PowerAugmentStacks = map[string]*int{}
		}
		s.PowerAugmentStacks[signal.power] = stacks
	}
	for slot := range s.SpellPartnerSlots {
		for _, field := range partnerSlotFields {
			name := field.signal + slotSuffix(slot)
			value, sent := raw[name]
			if !sent {
				continue
			}
			if err := json.Unmarshal(value, field.of(&s.SpellPartnerSlots[slot])); err != nil {
				return fmt.Errorf("o sinal %s veio %s, e ele é um texto: %w", name, value, err)
			}
		}
	}
	return nil
}

// sheetSignals lê o que o cliente mandou, caindo na URL quando não há sinal.
//
// A queda para a query serve a quem abre o endereço à mão — e serve à bancada,
// que precisa poder pedir uma aba filtrada sem montar um corpo de Datastar.
func (s Scene) sheetSignals(r *http.Request) Signals {
	signals := Signals{}
	// O RECUO fica — sem sinal, a cena ainda desenha, com a aba e os filtros da query —, mas não CALADO:
	// um sinal de tipo errado derruba o corpo inteiro, e o `$race_attributes = null` do Escolher viveu
	// anos assim, apagando filtros sem ninguém ver.
	// O CORPO VAZIO é "sem sinais", como o `GET` sem o parâmetro `datastar` é para o próprio SDK: não há o
	// que ler, e não há erro a contar. O log é para o sinal que VEIO e não se leu.
	emptyBody := r.Method != http.MethodGet && r.Method != http.MethodDelete && r.ContentLength == 0
	if err := datastar.ReadSignals(r, &signals); err != nil && !emptyBody {
		s.log.Warn("os sinais do gesto não se leram, e a ficha seguiu sem nenhum deles",
			"path", r.URL.Path, "error", err.Error())
		signals = Signals{}
	}
	signals.ByLevel = r.URL.Query().Get("visao") == "nivel"
	if swap, err := strconv.ParseInt(r.URL.Query().Get("trocar"), 10, 64); err == nil {
		signals.ByLevel, signals.SwapRow = true, swap
	}
	if signals.Train = trainingAskedIn(r.URL.Query()); signals.Train != nil {
		signals.ByLevel = true
	}
	if signals.Search == nil {
		fromURL := r.URL.Query().Get("busca")
		signals.Search = &fromURL
	}
	// Os FILTROS caem para a query pela mesma razão da busca, e com uma a mais:
	// eles são o estado que faz sentido num endereço guardado — "a mochila,
	// filtrada por armas" é um lugar. O sinal do cliente vence quando existe.
	fillsURL(r, "poderbusca", &signals.PowerSearch)
	fillsURL(r, "itembusca", &signals.ItemSearch)
	fillsURL(r, "itemcategoria", &signals.ItemCategory)
	fillsURL(r, "magiabusca", &signals.SpellSearch)
	fillsURL(r, "magiacirculo", &signals.SpellCircle)
	fillsURL(r, "magiaescola", &signals.SpellSchool)
	return signals
}

// fillsURL põe o valor da query no campo quando o sinal veio vazio.
func fillsURL(r *http.Request, key string, field *string) {
	if *field == "" {
		*field = r.URL.Query().Get(key)
	}
}

// term é o termo já resolvido, para quem só quer o texto.
func (s Signals) term() string {
	if s.Search == nil {
		return ""
	}
	return *s.Search
}
