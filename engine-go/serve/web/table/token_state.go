package table

import (
	"fmt"
	"slices"
	"strings"

	"github.com/a-h/templ"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/serve/web/ui"
)

// O QUE AS MARCAS DA PEÇA DIZEM (ver GLOSSARY, **marca da peça**): quem caiu, quem morre, que condições tem, que objeto está
// danificado. A cor da peça não entra: ela é da espécie, e uma cor que mudasse com o estado diria duas coisas.

// tokenState é o estado de uma peça como quem olha pode vê-lo.
type tokenState struct {
	// Vital é o estado de quem está a 0 PV ou menos, vazio em quem está de pé e em quem não tem ficha com o PV à vista.
	Vital engine.VitalState
	// Lying deita o desenho: quem caiu, por condição ou por PV.
	Lying bool
	// Hurt rasga o desenho: o PV está no degrau crítico da escada, para quem vê o PV.
	Hurt bool
	// Broken parte o objeto destruído em dois.
	Broken bool
	// Conditions são os nomes, para quem ouve a tela; Tags são as etiquetas, uma por família de condição.
	Conditions []string
	Tags       []conditionTag
}

// conditionTag é uma família de condições na peça: o ícone, e a chave que o CSS pinta.
type conditionTag struct {
	Kind, Icon string
}

// A etiqueta é por FAMÍLIA e não por condição: são mais de trinta, e abalado e apavorado dizem a mesma coisa de longe. Qual das
// duas, o nome da peça e a fila respondem.
var (
	tagOfFamily = map[string]conditionTag{
		"medo":        {"fear", "Ghost"},
		"mental":      {"mental", "Brain"},
		"movimento":   {"movement", "Footprints"},
		"sentidos":    {"senses", "Ear"},
		"cansaco":     {"tiredness", "BatteryLow"},
		"metabolismo": {"body", "HeartPulse"},
		"veneno":      {"poison", "Biohazard"},
		"metamorfose": {"stone", "Gem"},
	}
	// Estas têm cara própria, e a família não a daria.
	tagOfCondition = map[string]conditionTag{
		"em-chamas":                 {"fire", "Flame"},
		engine.ConditionBleeding:    {"blood", "Droplet"},
		engine.ConditionUnconscious: {"asleep", "Moon"},
	}
	otherConditionTag = conditionTag{"other", "TriangleAlert"}
)

// conditionProne é a condição que deita a peça.
const conditionProne = "caido"

// tagsOf são as etiquetas das condições, sem repetir família.
//
// O que o desenho já conta não ganha etiqueta: quem está caído aparece deitado, e quem está a 0 PV tem a marca dele.
func tagsOf(conditions []string, vital engine.VitalState) []conditionTag {
	tags := []conditionTag{}
	for _, id := range conditions {
		if id == conditionProne || impliedBy(vital, id) {
			continue
		}
		if tag := tagFor(id); !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags
}

// impliedBy diz que o estado de quem caiu já conta a condição: quem morre está sangrando e inconsciente.
func impliedBy(vital engine.VitalState, conditionID string) bool {
	return vital != "" && (conditionID == engine.ConditionBleeding || conditionID == engine.ConditionUnconscious)
}

func tagFor(conditionID string) conditionTag {
	if tag, ok := tagOfCondition[conditionID]; ok {
		return tag
	}
	if condition := book.ConditionByID(conditionID); condition != nil {
		for _, family := range condition.Tags {
			if tag, ok := tagOfFamily[family]; ok {
				return tag
			}
		}
	}
	return otherConditionTag
}

// showStates põe em cada peça, e no fantasma da que anda, o estado que quem olha pode ver.
//
// O PV só conta quando a peça o mostra (`boardToken.PV`), e por isso a redação já feita vale aqui sem ser repetida: escondido o
// número, some também o rasgo. O estrago do OBJETO pede `seesObjects`, porque o PV dele não aparece para a mesa; destruído,
// todos veem.
func (v *BoardView) showStates(st *live.SessionRuntimeState, ofSheets map[int64][]string, seesObjects bool) {
	entries := map[string]*live.InitiativeEntry{}
	if st != nil {
		for i := range st.Initiative {
			entries[st.Initiative[i].ID] = &st.Initiative[i]
		}
	}
	for i := range v.Tokens {
		v.Tokens[i].State = stateOfToken(&v.Tokens[i], entries[v.Tokens[i].EntryID], ofSheets, seesObjects)
	}
	if v.Ghost != nil {
		v.Ghost.State = stateOfToken(v.Ghost, entries[v.Ghost.EntryID], ofSheets, seesObjects)
	}
}

func stateOfToken(p *boardToken, entry *live.InitiativeEntry, ofSheets map[int64][]string, seesObjects bool) tokenState {
	if entry == nil {
		return tokenState{Broken: p.Destroyed, Hurt: seesObjects && p.Attackable && isCritical(p.ObjectPct)}
	}
	conditions := entry.Conditions
	if entry.CharacterID != nil {
		conditions = ofSheets[*entry.CharacterID]
	}
	s := tokenState{}
	if p.PV != nil && entry.CharacterID != nil {
		s.Vital = downedState(entry, slices.Contains(conditions, engine.ConditionBleeding))
	}
	s.Lying = s.Vital != "" || slices.Contains(conditions, conditionProne) || slices.Contains(conditions, engine.ConditionUnconscious)
	s.Hurt = s.Vital == "" && p.PV != nil && isCritical(*p.PV)
	s.Tags = tagsOf(conditions, s.Vital)
	for _, id := range conditions {
		if !impliedBy(s.Vital, id) {
			s.Conditions = append(s.Conditions, conditionWritten(id))
		}
	}
	return s
}

// downedState é o estado de quem caiu, e vazio para quem está de pé.
func downedState(entry *live.InitiativeEntry, bleeding bool) engine.VitalState {
	state := engine.VitalStateOf(live.DerefOr(entry.HpCurrent, 0), live.DerefOr(entry.HpMax, 0), bleeding)
	if state == engine.VitalConscious {
		return ""
	}
	return state
}

func isCritical(pct int) bool { return ui.HpTone(pct) == "critical" }

// mostTags é quantas etiquetas cabem na altura da peça sem descer sobre a vizinha.
const mostTags = 3

// tagsThatFit troca pelas reticências as etiquetas que não cabem: a peça diz que há mais, e quais são está na fila e no nome.
func tagsThatFit(tags []conditionTag) []conditionTag {
	if len(tags) <= mostTags {
		return tags
	}
	return append(slices.Clone(tags[:mostTags-1]), conditionTag{"other", "Ellipsis"})
}

// signsOf são as marcas da quina: a gota de quem morre, a cruz de quem estabilizou e o olho da peça escondida. O morto ganha o X
// por cima do desenho.
func signsOf(p boardToken) []conditionTag {
	signs := []conditionTag{}
	switch p.State.Vital {
	case engine.VitalDying:
		signs = append(signs, conditionTag{"dying", "Droplet"})
	case engine.VitalStable:
		signs = append(signs, conditionTag{"stable", "Plus"})
	}
	if p.Hidden {
		signs = append(signs, conditionTag{"hidden", "EyeOff"})
	}
	return signs
}

// stateMarks são os atributos que o CSS lê para deitar, rasgar e partir o disco.
func stateMarks(p boardToken) templ.Attributes {
	return templ.Attributes{"data-lying": p.State.Lying, "data-hurt": p.State.Hurt, "data-broken": p.State.Broken, "data-moving": p.Moving}
}

func swingVerb(p boardToken) string {
	if p.Face.Open {
		return "Fechar"
	}
	return "Abrir"
}

func swingsTo(v BoardView, tokenID, silhouetteID string) string {
	return fmt.Sprintf("@post('%s', {payload: {image: '%s'}}); %s", v.gesture("pecas/"+tokenID+"/imagem"), silhouetteMark+silhouetteID, closeMenuToken)
}

// words são o estado por extenso.
func (s tokenState) words(isObject bool) []string {
	words := []string{}
	if s.Vital != "" {
		words = append(words, ui.VitalWord(s.Vital))
	}
	if s.Broken {
		words = append(words, "destruído")
	}
	if s.Hurt && isObject {
		words = append(words, "danificado")
	} else if s.Hurt {
		words = append(words, "muito ferida")
	}
	return append(words, s.Conditions...)
}

// tokenName é o que o leitor de tela recebe: QUEM, ONDE e em que estado.
//
//	tokenName(p) // "Ogro em 2, 3 — na vez — Caído, Em Chamas"
func tokenName(p boardToken) string {
	name := p.Label + " em " + p.Where
	// A PARADA PROPOSTA na frase, porque a peça está desenhada nela: sem esta
	// linha o leitor de tela ouviria a peça já no destino e concluiria que o
	// movimento aconteceu.
	if p.LeftFrom != "" {
		name += " — parada proposta, saiu de " + p.LeftFrom
	}
	if p.OnTurn {
		name += " — na vez"
	}
	if words := p.State.words(p.IsObject); len(words) > 0 {
		name += " — " + strings.Join(words, ", ")
	}
	if p.Face.Open {
		name += " — aberto"
	}
	if p.Moving {
		name += " — em movimento"
	}
	if p.Hidden {
		name += " — escondida da mesa"
	}
	return name
}
