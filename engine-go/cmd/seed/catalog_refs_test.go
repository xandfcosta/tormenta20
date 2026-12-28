package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// brokenSeedRef é uma referência errada posta no seed de verdade. `field` é o campo do `create` que ela suja, e vazio
// para o que mora fora dele. `spoil` troca o valor e diz se o personagem tinha o que trocar.
type brokenSeedRef struct {
	field, wrong, catalog string
	spoil                 func(ch *seedCharacter, create map[string]any, wrong string) bool
}

// brokenSeedRefs é TODA referência do seed ao catálogo, com um caso para cada. O `TestEveryCreateFieldOfTheSeedIsClassified`
// lê esta tabela: campo do `create` que aponta para o catálogo e não tem caso aqui reprova lá.
var brokenSeedRefs = map[string]brokenSeedRef{
	"raça":                {"races", "Anãoo", "raças", spoilFirst("races")},
	"origem":              {"origin", "Acóito", "origens", spoilText("origin")},
	"tamanho":             {"size", "Médioo", "tamanhos", spoilText("size")},
	"deus":                {"god", "Alihanna", "deuses", spoilText("god")},
	"poder concedido":     {"godPowers", "Benção do Mana", "poderes concedidos", spoilFirst("godPowers")},
	"classe":              {"classes", "Arcanistaa", "classes", spoilFirstEntry("classes", "className")},
	"item":                {"items", "machado-de-batalha", "itens", spoilFirstEntry("items", "catalogId")},
	"poder de classe":     {"classPowers", "class.guerreiro.ataque-especiall", "poderes", spoilFirst("classPowers")},
	"benefício de origem": {"originChoices", "acolito-curaa", "benefícios de origem", spoilFirst("originChoices")},
	"perícia treinada":    {"trainedExpertises", "Atletismoo", "perícias", spoilFirst("trainedExpertises")},
	// A referência é a CHAVE do objeto, e por isso não se parece com uma.
	"classe da escolha": {"classChoices", "Arcanistaa", "classes",
		func(_ *seedCharacter, create map[string]any, wrong string) bool {
			choices, _ := create["classChoices"].(map[string]any)
			if len(choices) == 0 {
				return false
			}
			create["classChoices"] = map[string]any{wrong: map[string]any{}}
			return true
		}},
	"arma do poder": {"powerChoices", "espada-curtaa", "opções de Especialização em Arma",
		spoilPick("powerChoices", "class.guerreiro.especializacao-em-arma")},
	// A opção do Especialista é perícia TREINADA da própria ficha.
	"perícia do Especialista": {"powerChoices", "Diplomacia", "opções de Especialista",
		spoilPick("powerChoices", "class.ladino.especialista")},
	// A escolha em PAR aponta um companheiro que a ficha tem (p62), e um tipo que ele ainda não é.
	"companheiro que a ficha não tem": {"powerChoices", "montaria:fortao", "opções de Companheiro Animal Aprimorado",
		spoilPick("powerChoices", "class.druida.companheiro-animal-aprimorado")},
	"companheiro do mesmo tipo": {"powerChoices", "guardiao:guardiao", "opções de Companheiro Animal Aprimorado",
		spoilPick("powerChoices", "class.druida.companheiro-animal-aprimorado")},
	"habilidade de raça": {"raceAttributeChoices", "Atuaçao", "opções de Deformidade",
		func(_ *seedCharacter, create map[string]any, wrong string) bool {
			choices, _ := create["raceAttributeChoices"].(map[string]any)
			return spoilPick("abilityPicks", "lefou-deformidade")(nil, choices, wrong)
		}},
	"magia": {"", "bola-de-fog", "magias", func(ch *seedCharacter, _ map[string]any, wrong string) bool {
		if len(ch.Spells) == 0 {
			return false
		}
		ch.Spells[0].ID = wrong
		return true
	}},
	"encanto": {"", "flamejantee", "itens", func(ch *seedCharacter, _ map[string]any, wrong string) bool {
		if len(ch.Enchants) == 0 {
			return false
		}
		ch.Enchants[0].Enchants[0] = wrong
		return true
	}},
	"arma encantada": {"", "espada-longaa", "itens", func(ch *seedCharacter, _ map[string]any, wrong string) bool {
		if len(ch.Enchants) == 0 {
			return false
		}
		ch.Enchants[0].Item = wrong
		return true
	}},
	"melhoria": {"", "certeiraa", "itens", func(ch *seedCharacter, _ map[string]any, wrong string) bool {
		if len(ch.Overlays) == 0 || len(ch.Overlays[0].Improvements) == 0 {
			return false
		}
		ch.Overlays[0].Improvements[0] = wrong
		return true
	}},
	"material": {"", "adamantee", "itens", func(ch *seedCharacter, _ map[string]any, wrong string) bool {
		if len(ch.Overlays) == 0 {
			return false
		}
		ch.Overlays[0].Material = wrong
		return true
	}},
}

func spoilText(field string) func(*seedCharacter, map[string]any, string) bool {
	return func(_ *seedCharacter, create map[string]any, wrong string) bool {
		if text, _ := create[field].(string); text == "" {
			return false
		}
		create[field] = wrong
		return true
	}
}

func spoilFirst(field string) func(*seedCharacter, map[string]any, string) bool {
	return func(_ *seedCharacter, create map[string]any, wrong string) bool {
		list, _ := create[field].([]any)
		if len(list) == 0 {
			return false
		}
		list[0] = wrong
		return true
	}
}

func spoilFirstEntry(field, key string) func(*seedCharacter, map[string]any, string) bool {
	return func(_ *seedCharacter, create map[string]any, wrong string) bool {
		list, _ := create[field].([]any)
		if len(list) == 0 {
			return false
		}
		list[0].(map[string]any)[key] = wrong
		return true
	}
}

func spoilPick(field, owner string) func(*seedCharacter, map[string]any, string) bool {
	return func(_ *seedCharacter, create map[string]any, wrong string) bool {
		picks, _ := create[field].(map[string]any)
		return spoilFirst(owner)(nil, picks, wrong)
	}
}

func realSeed(t *testing.T) seedFile {
	t.Helper()
	var sf seedFile
	if err := json.Unmarshal(seedData, &sf); err != nil {
		t.Fatalf("seed-data.json: %v", err)
	}
	return sf
}

// spoiledSeed devolve o seed de verdade com UM valor trocado por um errado. Do seed de verdade, e não de um montado à
// mão, que teria a forma que se imagina e não a que o arquivo tem.
func spoiledSeed(t *testing.T, ref brokenSeedRef) seedFile {
	t.Helper()
	sf := realSeed(t)
	for _, user := range sf.Users {
		for i := range user.Characters {
			ch := &user.Characters[i]
			var create map[string]any
			if err := json.Unmarshal(ch.Create, &create); err != nil {
				t.Fatalf("create do personagem %d de %s: %v", i+1, user.Email, err)
			}
			if !ref.spoil(ch, create, ref.wrong) {
				continue
			}
			raw, err := json.Marshal(create)
			if err != nil {
				t.Fatalf("remontar o create: %v", err)
			}
			ch.Create = raw
			return sf
		}
	}
	t.Fatalf("nenhum personagem do seed tem onde pôr %q: o caso mediria um seed que não existe", ref.wrong)
	return sf
}

// O SEED QUE MENTE É RECUSADO, e a mensagem diz o valor e o catálogo. Sem isto o personagem nasce SEM a arma ou o
// poder, a ficha abre normal, e o e2e passa a medir a semente e não o app.
func TestTheSeedRefusesEveryUnknownCatalogReference(t *testing.T) {
	for name, ref := range brokenSeedRefs {
		t.Run(name, func(t *testing.T) {
			err := validateCatalogRefs(spoiledSeed(t, ref))
			if err == nil {
				t.Fatalf("%q passou em silêncio: o personagem nasceria sem isso e a ficha abriria normal", ref.wrong)
			}
			if want := fmt.Sprintf("%q não existe no catálogo de %s", ref.wrong, ref.catalog); !strings.Contains(err.Error(), want) {
				t.Errorf("a recusa não diz %q: %v", want, err)
			}
		})
	}
}

// A RECUSA SUGERE O VIZINHO: errar id é erro de digitação, e sem a sugestão quem lê procura o certo na mão.
func TestTheRefusalSuggestsTheNeighbourWhenThereIsOne(t *testing.T) {
	err := validateCatalogRefs(spoiledSeed(t, brokenSeedRefs["item"]))
	if err == nil || !strings.Contains(err.Error(), `você quis dizer "machado-batalha"?`) {
		t.Errorf("a recusa não sugere o vizinho óbvio: %v", err)
	}
}

// O SEED DE VERDADE PASSA: sem isto, um validador que recusa tudo passaria nos casos acima.
func TestTheRealSeedHasNoUnknownCatalogReference(t *testing.T) {
	sf := realSeed(t)
	if len(sf.Users) == 0 {
		t.Fatal("o seed veio sem usuários: não há o que medir")
	}
	if err := validateCatalogRefs(sf); err != nil {
		t.Errorf("o seed do repositório tem referência quebrada: %v", err)
	}
}
