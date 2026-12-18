package campaign

import (
	"bytes"
	"encoding/json"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/journal"
)

// OS FATOS DA CAMPANHA dizem o que o mestre fez nela — renomeou, cunhou o convite, pôs um NPC no elenco, ligou uma
// regra da mesa —, e as tabelas da campanha são a projeção deles, como as da ficha são a dos fatos dela (ver "O
// diário" em docs/infra.md). O comando decide o fato com o resultado já resolvido (o id da linha nova, o token
// sorteado), e aplicar só atribui.
//
// Cada fato diz UMA VEZ o que muda nas linhas (`rowChanges`), e as duas aplicações leem a mesma lista: a projeção
// (`db.CampaignRows.Write`) e a campanha refeita (`ApplyCampaignFact`). O `updatedAt` e o `createdAt` de cada
// linha são o carimbo do ENVELOPE do fato (`recordedAt`), e não um campo dele.

// campaignFact é um fato da campanha depois da gênese: ele sabe o que muda nas linhas da campanha `id`, gravado em
// `at`.
type campaignFact interface {
	journal.Fact
	rowChanges(id int64, at string) []db.RowChange
}

// CampaignGenesis é a campanha como estava quando a linha do tempo dela começou: todas as linhas das tabelas da
// campanha. É a da campanha que nasceu antes do diário, gravada pelo boot.
type CampaignGenesis struct {
	Rows []db.Row `json:"rows"`
}

func (CampaignGenesis) FactKind() string { return "campaign-genesis" }

// CampaignOpened é a campanha que acabou de abrir, inteira e já com o convite, lida de volta no comando que a abriu.
// No replay, é gênese.
type CampaignOpened struct {
	Rows []db.Row `json:"rows"`
}

func (CampaignOpened) FactKind() string { return "campaign-opened" }

// CampaignPortrait é a campanha inteira, gravada no MEIO da linha do tempo para refazer não ler desde o começo.
type CampaignPortrait struct {
	Rows []db.Row `json:"rows"`
}

func (CampaignPortrait) FactKind() string { return "campaign-portrait" }

// CampaignRenamed é o nome e a descrição novos; a descrição nula é a campanha sem descrição.
type CampaignRenamed struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (CampaignRenamed) FactKind() string { return "campaign-renamed" }

func (f CampaignRenamed) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaigns", map[string]any{"id": id},
		map[string]any{"name": f.Name, "description": textOrNil(f.Description), "updatedAt": at})}
}

// InviteRotated é o convite novo da campanha, com o token: o anterior deixa de abrir a porta. O token mora no fato
// porque é ele que o `Seat` confere, e a campanha refeita tem de saber qual vale.
type InviteRotated struct {
	Token string `json:"token"`
}

func (InviteRotated) FactKind() string { return "invite-rotated" }

func (f InviteRotated) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaigns", map[string]any{"id": id},
		map[string]any{"inviteToken": f.Token, "updatedAt": at})}
}

// CampaignHandedOver é a campanha passando a outro dono: o administrador que apagou a conta de quem a mestrava.
type CampaignHandedOver struct {
	OwnerID int64 `json:"ownerId"`
}

func (CampaignHandedOver) FactKind() string { return "campaign-handed-over" }

func (f CampaignHandedOver) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaigns", map[string]any{"id": id},
		map[string]any{"ownerId": f.OwnerID, "updatedAt": at})}
}

// NPCAdded é o NPC que entrou no elenco, com o id que o comando lhe deu e o bloco já validado e normalizado.
type NPCAdded struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Block json.RawMessage `json:"block"`
}

func (NPCAdded) FactKind() string { return "npc-added" }

func (f NPCAdded) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PutRow("campaign_creatures", map[string]any{"id": f.ID, "campaignId": id,
		"name": f.Name, "block": jsonText(f.Block), "createdAt": at, "updatedAt": at}, "id")}
}

// NPCRewritten é o NPC do elenco com o nome e o bloco novos.
type NPCRewritten struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Block json.RawMessage `json:"block"`
}

func (NPCRewritten) FactKind() string { return "npc-rewritten" }

func (f NPCRewritten) rowChanges(_ int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaign_creatures", map[string]any{"id": f.ID},
		map[string]any{"name": f.Name, "block": jsonText(f.Block), "updatedAt": at})}
}

// NPCErased é o NPC que saiu do elenco.
type NPCErased struct {
	ID int64 `json:"id"`
}

func (NPCErased) FactKind() string { return "npc-erased" }

func (f NPCErased) rowChanges(int64, string) []db.RowChange {
	return []db.RowChange{db.DeleteRow("campaign_creatures", map[string]any{"id": f.ID})}
}

// OptionalRulesSet é o conjunto INTEIRO das regras opcionais desligadas, como o mestre o deixou.
type OptionalRulesSet struct {
	Ignored []string `json:"ignored"`
}

func (OptionalRulesSet) FactKind() string { return "optional-rules-set" }

func (f OptionalRulesSet) rowChanges(id int64, at string) []db.RowChange {
	changes := []db.RowChange{db.DeleteRowsWhere("campaign_ignored_rules", map[string]any{"campaignId": id})}
	for _, rule := range f.Ignored {
		changes = append(changes, db.PutRow("campaign_ignored_rules",
			map[string]any{"campaignId": id, "rule": rule, "updatedAt": at}, "campaignId", "rule"))
	}
	return changes
}

// TableRuleAdded é a regra da mesa nova, que nasce desligada, com o id que o comando lhe deu.
type TableRuleAdded struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	CharacterID *int64          `json:"characterId"`
	Conditions  json.RawMessage `json:"conditions"`
	Effect      json.RawMessage `json:"effect"`
}

func (TableRuleAdded) FactKind() string { return "table-rule-added" }

func (f TableRuleAdded) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PutRow("campaign_rules", map[string]any{"id": f.ID, "campaignId": id,
		"characterId": idOrNil(f.CharacterID), "name": f.Name, "enabled": 0, "conditions": jsonText(f.Conditions),
		"effect": jsonText(f.Effect), "updatedAt": at}, "id")}
}

// TableRuleRewritten é a regra da mesa reescrita; ligada ou desligada, ela fica como estava.
type TableRuleRewritten struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	CharacterID *int64          `json:"characterId"`
	Conditions  json.RawMessage `json:"conditions"`
	Effect      json.RawMessage `json:"effect"`
}

func (TableRuleRewritten) FactKind() string { return "table-rule-rewritten" }

func (f TableRuleRewritten) rowChanges(_ int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaign_rules", map[string]any{"id": f.ID}, map[string]any{
		"characterId": idOrNil(f.CharacterID), "name": f.Name, "conditions": jsonText(f.Conditions),
		"effect": jsonText(f.Effect), "updatedAt": at})}
}

// TableRuleFlipped é a regra da mesa ligada ou desligada. Leva como ficou, e não "inverta": refazer não depende de
// saber como estava.
type TableRuleFlipped struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

func (TableRuleFlipped) FactKind() string { return "table-rule-flipped" }

func (f TableRuleFlipped) rowChanges(_ int64, at string) []db.RowChange {
	enabled := 0
	if f.Enabled {
		enabled = 1
	}
	return []db.RowChange{db.PatchRow("campaign_rules", map[string]any{"id": f.ID},
		map[string]any{"enabled": enabled, "updatedAt": at})}
}

// TableRuleRemoved é a regra da mesa apagada.
type TableRuleRemoved struct {
	ID string `json:"id"`
}

func (TableRuleRemoved) FactKind() string { return "table-rule-removed" }

func (f TableRuleRemoved) rowChanges(int64, string) []db.RowChange {
	return []db.RowChange{db.DeleteRow("campaign_rules", map[string]any{"id": f.ID})}
}

// TableImprovementAdded é a melhoria da mesa nova, com o id que o comando lhe deu.
type TableImprovementAdded struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	CharacterID *int64          `json:"characterId"`
	Family      string          `json:"family"`
	Effect      json.RawMessage `json:"effect"`
}

func (TableImprovementAdded) FactKind() string { return "table-improvement-added" }

func (f TableImprovementAdded) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PutRow("campaign_improvements", map[string]any{"id": f.ID, "campaignId": id,
		"characterId": idOrNil(f.CharacterID), "name": f.Name, "family": f.Family, "effect": jsonText(f.Effect),
		"updatedAt": at}, "id")}
}

// TableImprovementRewritten é a melhoria da mesa reescrita.
type TableImprovementRewritten struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	CharacterID *int64          `json:"characterId"`
	Family      string          `json:"family"`
	Effect      json.RawMessage `json:"effect"`
}

func (TableImprovementRewritten) FactKind() string { return "table-improvement-rewritten" }

func (f TableImprovementRewritten) rowChanges(_ int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaign_improvements", map[string]any{"id": f.ID}, map[string]any{
		"characterId": idOrNil(f.CharacterID), "name": f.Name, "family": f.Family, "effect": jsonText(f.Effect),
		"updatedAt": at})}
}

// TableImprovementRemoved é a melhoria da mesa apagada. Tirá-la dos itens é fato de cada ficha, gravado no mesmo
// comando.
type TableImprovementRemoved struct {
	ID string `json:"id"`
}

func (TableImprovementRemoved) FactKind() string { return "table-improvement-removed" }

func (f TableImprovementRemoved) rowChanges(int64, string) []db.RowChange {
	return []db.RowChange{db.DeleteRow("campaign_improvements", map[string]any{"id": f.ID})}
}

// CharacterSeated é a cópia do personagem que entrou na campanha, como membro `ID`. A cópia é fato da ficha dela
// (`sheet.CharacterCopied`); aqui está o lugar na mesa.
type CharacterSeated struct {
	ID          int64 `json:"id"`
	CharacterID int64 `json:"characterId"`
}

func (CharacterSeated) FactKind() string { return "character-seated" }

func (f CharacterSeated) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PutRow("campaign_members",
		map[string]any{"id": f.ID, "campaignId": id, "characterId": f.CharacterID, "addedAt": at}, "id")}
}

// PlaceCreated é o lugar novo do acervo, com a cena guardada nele.
type PlaceCreated struct {
	ID    int64           `json:"id"`
	Name  string          `json:"name"`
	Scene json.RawMessage `json:"scene"`
}

func (PlaceCreated) FactKind() string { return "place-created" }

func (f PlaceCreated) rowChanges(id int64, at string) []db.RowChange {
	return []db.RowChange{db.PutRow("campaign_places", map[string]any{"id": f.ID, "campaignId": id,
		"name": f.Name, "state": jsonText(f.Scene), "createdAt": at, "updatedAt": at}, "id")}
}

// PlaceSceneSaved é a cena nova de um lugar que o acervo já tem.
type PlaceSceneSaved struct {
	ID    int64           `json:"id"`
	Scene json.RawMessage `json:"scene"`
}

func (PlaceSceneSaved) FactKind() string { return "place-scene-saved" }

func (f PlaceSceneSaved) rowChanges(_ int64, at string) []db.RowChange {
	return []db.RowChange{db.PatchRow("campaign_places", map[string]any{"id": f.ID},
		map[string]any{"state": jsonText(f.Scene), "updatedAt": at})}
}

// PlaceRemoved é o lugar que saiu do acervo.
type PlaceRemoved struct {
	ID int64 `json:"id"`
}

func (PlaceRemoved) FactKind() string { return "place-removed" }

func (f PlaceRemoved) rowChanges(int64, string) []db.RowChange {
	return []db.RowChange{db.DeleteRow("campaign_places", map[string]any{"id": f.ID})}
}

// campaignStartingRows são as linhas do fato que traz a campanha inteira, e nada no que não traz.
func campaignStartingRows(fact any) ([]db.Row, bool) {
	switch start := fact.(type) {
	case CampaignGenesis:
		return start.Rows, true
	case CampaignOpened:
		return start.Rows, true
	case CampaignPortrait:
		return start.Rows, true
	}
	return nil, false
}

// wholeCampaignFactKinds são os fatos que trazem a campanha inteira: refazer começa no último deles.
var wholeCampaignFactKinds = []string{
	CampaignGenesis{}.FactKind(), CampaignOpened{}.FactKind(), CampaignPortrait{}.FactKind(),
}

// campaignFactDecoders lê o fato gravado pelo `kind`. Todo `kind` da campanha mora aqui, e o ouro cobra um passo
// de cada um (`TestEveryCampaignFactKindIsInTheGoldenTimeline`).
var campaignFactDecoders = map[string]func(json.RawMessage) (any, error){
	CampaignGenesis{}.FactKind():           decodeFact[CampaignGenesis],
	CampaignOpened{}.FactKind():            decodeFact[CampaignOpened],
	CampaignPortrait{}.FactKind():          decodeFact[CampaignPortrait],
	CampaignRenamed{}.FactKind():           decodeFact[CampaignRenamed],
	InviteRotated{}.FactKind():             decodeFact[InviteRotated],
	CampaignHandedOver{}.FactKind():        decodeFact[CampaignHandedOver],
	NPCAdded{}.FactKind():                  decodeFact[NPCAdded],
	NPCRewritten{}.FactKind():              decodeFact[NPCRewritten],
	NPCErased{}.FactKind():                 decodeFact[NPCErased],
	OptionalRulesSet{}.FactKind():          decodeFact[OptionalRulesSet],
	TableRuleAdded{}.FactKind():            decodeFact[TableRuleAdded],
	TableRuleRewritten{}.FactKind():        decodeFact[TableRuleRewritten],
	TableRuleFlipped{}.FactKind():          decodeFact[TableRuleFlipped],
	TableRuleRemoved{}.FactKind():          decodeFact[TableRuleRemoved],
	TableImprovementAdded{}.FactKind():     decodeFact[TableImprovementAdded],
	TableImprovementRewritten{}.FactKind(): decodeFact[TableImprovementRewritten],
	TableImprovementRemoved{}.FactKind():   decodeFact[TableImprovementRemoved],
	CharacterSeated{}.FactKind():           decodeFact[CharacterSeated],
	PlaceCreated{}.FactKind():              decodeFact[PlaceCreated],
	PlaceSceneSaved{}.FactKind():           decodeFact[PlaceSceneSaved],
	PlaceRemoved{}.FactKind():              decodeFact[PlaceRemoved],
}

func decodeFact[F any](payload json.RawMessage) (any, error) {
	var fact F
	err := json.Unmarshal(payload, &fact)
	return fact, err
}

// DecodeCampaignFact lê um fato da campanha como o diário o guarda.
func DecodeCampaignFact(kind string, payload json.RawMessage) (any, error) {
	decode, known := campaignFactDecoders[kind]
	if !known {
		return nil, fmt.Errorf("o fato %q não é da campanha; os da campanha são os do campaignFactDecoders", kind)
	}
	fact, err := decode(payload)
	if err != nil {
		return nil, fmt.Errorf("ler o fato %s (%s): %w", kind, payload, err)
	}
	return fact, nil
}

// textOrNil é o texto opcional como coluna: nulo quando não há.
func textOrNil(text *string) any {
	if text == nil {
		return nil
	}
	return *text
}

// jsonText é o JSON do fato como o texto da coluna, compacto: o espaço que o payload traz não muda a linha. O que
// não compacta vai como veio, para a coluna guardar o que o fato disse.
func jsonText(raw json.RawMessage) string {
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return string(raw)
	}
	return compact.String()
}

// idOrNil é o id opcional como coluna: nulo quando não há.
func idOrNil(id *int64) any {
	if id == nil {
		return nil
	}
	return *id
}
