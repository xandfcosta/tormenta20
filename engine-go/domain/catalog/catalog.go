// Package catalog serve o dado de referência transcrito do livro: magias,
// bestiário, itens, raças, origens, poderes.
//
// O livro em si mora no `transcript`, como código Go compilado no binário: o
// servidor carrega o livro consigo e um deploy é um arquivo só. Este pacote o
// serve em JSON aos guardas que o varrem chave a chave, e dá à semente as
// listas de criação. Quem lê o livro dentro do servidor lê o `transcript` em
// Go, pelo `book` ou pelo motor.
package catalog

import (
	"fmt"
	"slices"
	"sort"
	"sync"

	"t20engine/domain/catalog/transcript"
)

// resourceJSON é um recurso do livro transcrito (`transcript`), na forma JSON
// que os guardas varrem.
func resourceJSON(name string) ([]byte, error) {
	raw, ok := transcript.ResourceJSON(name)
	if !ok {
		return nil, fmt.Errorf("catalog: o livro transcrito não tem o recurso %q (os nomes estão em transcript.Resources)", name)
	}
	return raw, nil
}

// resources é o registro ORDENADO de recursos — a lista que os guardas varrem.
//
// Alguns são ESCRITOS AQUI em vez de despejados: eram as últimas tabelas do
// livro que um cliente importava em tempo de BUILD, e servi-las é o que encerrou
// essa dependência — o ponto era cortá-la, não os 8 KB. A forma delas é presa
// pelo `rules_tables_test.go`, a validação de schema que substitui teste de
// transcrição campo a campo.
var resources = []string{
	"spells", "bestiary", "items", "conditions", "gods", "races", "origins",
	"race-defs", "class-powers", "general-powers", "granted-powers",
	"tormenta-powers", "activations",
	"class-expertises", "devotee-terms", "gm-tables", "dungeon-design", "partner-types",
	// `classes` tem três campos — id, nome e página do livro. As classes existiam
	// só como uma lista de NOMES dentro de `options.json`, e sem lugar para a
	// página não havia botão para o livro. Ver `cmd/bookpages`.
	"classes",
	// `effect-types` existe pelo mesmo motivo de `classes`: a condição CITA o tipo
	// ("Abalado … Medo.") e não havia para onde o elo apontar. As definições saem
	// do texto da p228, extraídas pelo `cmd/bookpages`.
	"effect-types",
	// `spell-schools`, idem: a magia CITA a escola e não havia para onde o elo
	// apontar — o nome dela nem aparecia no cartão. As oito definições saem do
	// texto da p172.
	"spell-schools",
	// `expertises` existiam como lista de nome e atributo dentro do `options.json`,
	// sem página e sem as duas regras que o livro imprime ao lado de cada uma — só
	// treinada e penalidade de armadura, da Tabela 2-1.
	"expertises",
	// `threat-stats` é a Tabela 7-2 (p323) e os pacotes de atributos dos patamares (p322): o editor do bloco do
	// NPC preenche Defesa, PV e ataques pelo ND, e o resto mostra como guia (ver GLOSSARY, **estatísticas pelo ND**).
	"threat-stats",
	// `hazards` são os perigos do Capítulo 7 (p317-321), consultáveis na aba Perigos do Catálogos do mestre (ver
	// GLOSSARY, **perigo**).
	"hazards",
}

var valid = func() map[string]bool {
	m := make(map[string]bool, len(resources))
	for _, r := range resources {
		m[r] = true
	}
	return m
}()

// Resources returns the accepted resource names (the /catalog index payload).
func Resources() []string { return resources }

// Resource returns the raw JSON for a resource, or (nil, false) if unknown.
func Resource(name string) ([]byte, bool) {
	if !valid[name] {
		return nil, false
	}
	b, err := resourceJSON(name)
	if err != nil {
		return nil, false
	}
	return b, true
}

// Options returns the character-creation option lists JSON (/personagens/options).
func Options() ([]byte, error) {
	return resourceJSON("options")
}

// OptionList devolve os valores aceitos de uma lista de criação — `races`,
// `classes`, `origins`, `gods`, `sizes` —, ou `nil` para uma lista que não
// existe.
//
// Ela existe porque um deus inventado, uma raça fora do livro ou uma origem com
// erro de digitação não tinham contra o que ser conferidos, e o seed os escrevia
// no banco em silêncio.
//
// São o que a FICHA GRAVA. Raça, origem e deus são o id do verbete (`humano`,
// `acolito`, `khalmyr`), tirado do próprio catálogo: uma lista à parte seria
// mais uma cópia para divergir. Classe e tamanho seguem pelo nome das listas de
// criação, porque é assim que a ficha os grava.
func OptionList(kind string) []string {
	return optionLists()[kind]
}

var optionLists = sync.OnceValue(func() map[string][]string {
	races := idsOf(transcript.Races, func(r transcript.Race) string { return r.ID })
	// As raças são um mapa por id no JSON que o seed conferia, e a lista saía em ordem alfabética.
	sort.Strings(races)
	return map[string][]string{
		"races":   races,
		"classes": slices.Clone(transcript.CreationOptions.Classes),
		"origins": idsOf(transcript.Origins, func(o transcript.Origin) string { return o.ID }),
		"gods":    idsOf(transcript.Gods, func(g transcript.God) string { return g.ID }),
		"sizes":   slices.Clone(transcript.CreationOptions.Sizes),
	}
})

// idsOf é o id de cada verbete, na ordem do livro.
func idsOf[T any](rows []T, id func(T) string) []string {
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = id(row)
	}
	return ids
}

// GrantedPowerNames devolve o nome de cada poder concedido pelos deuses — a
// forma como a ficha os grava, "Bênção do Mana" e não um id.
func GrantedPowerNames() []string {
	names := make([]string, len(transcript.GrantedPowers))
	for i, p := range transcript.GrantedPowers {
		names[i] = p.Name
	}
	return names
}
