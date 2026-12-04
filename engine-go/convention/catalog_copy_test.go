package convention

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// QUEM LÊ O CATÁLOGO PELO JSON NÃO PERDE CAMPO CALADO.
//
// O `book`, o motor e o `catalog` recebem o livro transcrito como JSON (`catalog.Resource`, o `EnginePayload`) e o
// decodificam em structs próprias. Um campo que o `transcript` tem e a struct de quem lê não tem some na
// decodificação, sem erro: os objetivos opcionais da masmorra (p264) sumiram assim, e o `grantsSpellAttribute`
// chegou a ser relido por uma struct anônima. O guarda casa cada struct desses três pacotes com a de MESMO NOME no
// `transcript`, e pede uma de três coisas:
//
//   - a CÓPIA IDÊNTICA (as mesmas chaves, os mesmos nomes e tipos, sem JSON próprio) é repasse, e vira o alias
//     `type X = transcript.X`; alias de outro pacote não ganha método, então o método dela vira função — ou vai
//     para o tipo do `transcript`, quando implementa uma interface (o `Covers` do `engine.RollRange`);
//   - a PROJEÇÃO, que lê de propósito só uma parte, declara cada chave que deixa de fora em `droppedOnPurpose`,
//     com o porquê — campo novo no `transcript` reprova até alguém decidir se quem lê precisa dele;
//   - a EXTENSÃO, que embute o `transcript.X` e só acrescenta o que é derivado (as classes que treinam a perícia),
//     lê tudo o que ele tem por construção, e passa;
//   - o HOMÔNIMO, que só divide o nome, se declara em `notACopy`.
//
// O que ele NÃO pega: a cópia de NOME diferente. Não há como casá-la sem uma lista à mão, e a lista seria o
// parágrafo que este guarda existe para não ser.
func TestNoCatalogReaderDropsAFieldSilently(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	source := catalogStructsIn(t, filepath.Join(root, "domain/catalog/transcript"))
	if len(source.structs) < 50 {
		t.Fatalf("o guarda leu só %d structs no `transcript` — ele está medindo o diretório errado", len(source.structs))
	}
	declared := map[string]bool{}
	for _, reader := range []string{"book", "engine", "catalog"} {
		copies := catalogStructsIn(t, filepath.Join(root, "domain", reader))
		for name, fields := range copies.structs {
			original, shared := source.structs[name]
			if !shared {
				continue
			}
			where := reader + "." + name
			if _, ok := notACopy[where]; ok {
				declared[where] = true
				continue
			}
			if copies.passThrough(name, source) {
				t.Errorf("%s é cópia idêntica de transcript.%s: troque por `type %s = transcript.%s` "+
					"(o método dela vira função, ou vai para o tipo do transcript se implementa uma interface)", where, name, name, name)
				continue
			}
			kept := map[string]bool{}
			extends := false
			for _, f := range fields {
				kept[strings.ToLower(f.key)] = true
				extends = extends || (f.name == f.typ && f.typ == "transcript."+name)
			}
			if extends {
				continue
			}
			dropped := droppedOnPurpose[where]
			for _, f := range original {
				key := f.key
				if key == "-" || key == "uid" || key == "powerUid" || kept[strings.ToLower(key)] {
					continue
				}
				if _, ok := dropped[key]; ok {
					declared[where+"."+key] = true
					continue
				}
				t.Errorf("%s não lê %q, que o transcript.%s tem: o campo some na decodificação. Leia-o, ou ponha "+
					"%q em droppedOnPurpose[%q] dizendo por que quem lê não precisa dele", where, key, name, key, where)
			}
		}
	}
	// A lista só encolhe: a chave que passou a ser lida, ou o tipo que virou alias, sai dela.
	for where, drop := range droppedOnPurpose {
		for key, why := range drop {
			if why == "" {
				t.Errorf("droppedOnPurpose[%q][%q] não diz por que quem lê deixa a chave de fora", where, key)
			}
			if !declared[where+"."+key] {
				t.Errorf("droppedOnPurpose[%q] lista %q, que ele já lê ou que não existe mais: tire da lista", where, key)
			}
		}
	}
	for where, why := range notACopy {
		if why == "" {
			t.Errorf("notACopy lista %s sem dizer o que ele é, e o que é o tipo de mesmo nome no transcript", where)
		}
		if !declared[where] {
			t.Errorf("notACopy lista %s, que não divide mais o nome com um tipo do transcript: tire da lista", where)
		}
	}
}

// O `uid` e o `powerUid` são a identidade estável que o `cmd/mintuids` cunha para os scripts do catálogo; nenhum
// leitor de JSON os usa, e listá-los em cada projeção só esconderia as chaves que importam.

// notACopy são os tipos que dividem o nome com um do `transcript` sem copiá-lo.
var notACopy = map[string]string{
	"book.Entry": "a criatura do bestiário; o transcript.Entry é um par chave-valor",
}

// As razões que se repetem na lista.
const (
	whyCoverage = "o porquê do verbete: o `cmd/audit/coverage` o lê do transcript, e nenhuma tela o mostra"
	whyEffect   = "efeito: o motor o lê pelo catálogo dele (`EnginePayload`)"
	whyProse    = "texto e página: o motor não lê prosa; a tela os lê pelo `book`"
	whySheet    = "a ficha o lê pelo `book`, que é quem valida a escolha e escreve a tela"
	whyCatalog  = "o `catalog` lê só o recorte do consumo e da semente"
	whyUnread   = "SEM LEITOR: nenhuma struct o decodifica, e nenhuma tela o mostra — o dono decide se vira tela"
	whyAudit    = "dado do livro que o `cmd/audit/origins` lê do transcript para conferir contra a página; o motor treina o Ofício, não a especialização"
)

// droppedOnPurpose são as chaves que cada projeção deixa de fora, e por quê.
var droppedOnPurpose = map[string]map[string]string{
	"book.ClassPower": {
		"modeled": whyCoverage, "unmodeled": whyCoverage,
		"modifiers":      "o `book.ClassPowersWithModifiers` os lê, e o motor, pelo catálogo dele",
		"degrees":        "os graus têm leitura própria, a do `book.DegreesByFlag`",
		"proficientWith": whyEffect, "partner": whyEffect, "extraStrike": whyEffect, "boostAddOn": whyEffect,
		"favoredWeaponDie": whyEffect, "followUp": whyEffect, "unarmedDamageVariant": whyEffect,
	},
	"book.Consumable":   {"modifiers": "o consumo lê o frasco pelo `catalog.Consumable`", "oncePerDay": "o consumo lê o frasco pelo `catalog.Consumable`"},
	"book.GeneralPower": {"modifiers": "o `book.GeneralPowersWithModifiers` os lê, e o motor, pelo catálogo dele", "partner": whyEffect},
	"book.Item":         {"modeled": whyCoverage, "unmodeled": whyCoverage, "esoteric": whyEffect, "priceByItem": whyUnread},
	"book.Origin":       {"gmDriven": whyUnread},
	"book.OriginBenefit": {
		"kind":      "SEM LEITOR: nenhuma das duas cópias o decodifica — o dono decide se a tela precisa dele",
		"expertise": whyEffect,
		"specialty": whyAudit,
	},
	"book.RaceAbility": {
		"modeled": whyCoverage, "unmodeled": whyCoverage, "facts": whyUnread, "proficientWith": whyEffect,
		"raceId": "a habilidade se lê DENTRO da raça, que já diz de quem ela é",
	},
	"book.SpellBuff":          {"facts": whyUnread},
	"book.Spell":              {"components": whyUnread},
	"catalog.ActivationGrant": {"attributeOnly": whyCatalog},
	"catalog.Activation": {
		"name": whyCatalog, "kind": whyCatalog, "action": whyCatalog, "pmCost": whyCatalog, "uses": whyCatalog,
		"requiresFlag": whyCatalog, "bookPage": whyCatalog, "cumulative": whyCatalog, "recovers": whyCatalog,
		"flag": whyCatalog, "stanceGroup": whyCatalog, "scaling": whyCatalog, "skillSpend": whyCatalog,
		"rider": whyCatalog, "allyTarget": whyCatalog, "givesMovement": whyCatalog,
	},
	"catalog.Consumable": {"dose": whyCatalog, "poison": whyCatalog, "mundaneCure": whyCatalog},
	"catalog.Item": {
		"category": whyCatalog, "price": whyCatalog, "equip": whyCatalog, "hands": whyCatalog, "weapon": whyCatalog,
		"modifiers": whyCatalog, "bookPage": whyCatalog, "armor": whyCatalog, "shield": whyCatalog,
		"appliesTo": whyCatalog, "priceByItem": whyCatalog, "description": whyCatalog, "modeled": whyCatalog,
		"unmodeled": whyCatalog, "rollMin": whyCatalog, "rollMax": whyCatalog, "countsAs": whyCatalog,
		"requires": whyCatalog, "composedOf": whyCatalog, "artifact": whyCatalog, "esoteric": whyCatalog,
		"skillTies": whyCatalog, "powerChanges": whyCatalog, "boost": whyCatalog,
	},
	"engine.ClassPower": {
		"modeled": whyCoverage, "unmodeled": whyCoverage, "description": whyProse, "prerequisites": whyProse,
		"degrees": "os graus têm leitura própria, a do `book.DegreesByFlag`", "spellAugment": whySheet,
	},
	"engine.GeneralPower": {
		"kind": whyProse, "description": whyProse, "prerequisites": whyProse, "bookPage": whyProse,
		"minLevel": whySheet, "choice": whySheet, "spellAugment": whySheet,
	},
	"engine.GrantedPower":       {"gods": whySheet, "action": whyProse, "pmCost": whyProse, "uses": whyProse, "description": whyProse, "bookPage": whyProse},
	"engine.OriginBenefit":      {"kind": whyProse, "description": whyProse, "specialty": whyAudit},
	"engine.RaceAbilityVariant": {"name": whyProse, "description": whyProse},
	"engine.RaceAbility": {
		"modeled": whyCoverage, "unmodeled": whyCoverage, "description": whyProse, "bookPage": whyProse,
		"facts": whyUnread, "grantsProficiency": whySheet,
		"raceId": "a habilidade se lê DENTRO da raça, que já diz de quem ela é",
	},
	"engine.RaceDefinition": {"tipo": whySheet, "grantsTormentaPowers": whyUnread},
}

type catalogField struct{ name, key, typ string }

// catalogPackage são as structs de um diretório, os aliases dele e os tipos com JSON próprio.
type catalogPackage struct {
	structs  map[string][]catalogField
	aliases  map[string]bool
	ownsJSON map[string]bool
	named    map[string]bool // todo tipo declarado, struct ou não
}

func catalogStructsIn(t *testing.T, dir string) catalogPackage {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ler %s: %v", dir, err)
	}
	out := catalogPackage{structs: map[string][]catalogField{}, aliases: map[string]bool{}, ownsJSON: map[string]bool{}, named: map[string]bool{}}
	set := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			t.Fatalf("ler %s: %v", e.Name(), err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil {
				if fn.Name.Name == "MarshalJSON" || fn.Name.Name == "UnmarshalJSON" {
					out.ownsJSON[strings.TrimPrefix(catalogTypeText(fn.Recv.List[0].Type), "*")] = true
				}
				continue
			}
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				out.named[ts.Name.Name] = true
				if ts.Assign.IsValid() {
					out.aliases[ts.Name.Name] = true
					continue
				}
				if st, ok := ts.Type.(*ast.StructType); ok {
					out.structs[ts.Name.Name] = catalogFieldsOf(st)
				}
			}
		}
	}
	return out
}

func catalogFieldsOf(st *ast.StructType) []catalogField {
	var out []catalogField
	for _, f := range st.Fields.List {
		key := ""
		if f.Tag != nil {
			key, _, _ = strings.Cut(reflect.StructTag(strings.Trim(f.Tag.Value, "`")).Get("json"), ",")
		}
		typ := catalogTypeText(f.Type)
		if len(f.Names) == 0 {
			out = append(out, catalogField{name: typ, key: key, typ: typ})
		}
		for _, n := range f.Names {
			k := key
			if k == "" {
				k = n.Name
			}
			out = append(out, catalogField{name: n.Name, key: k, typ: typ})
		}
	}
	return out
}

func catalogTypeText(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + catalogTypeText(t.X)
	case *ast.ArrayType:
		return "[]" + catalogTypeText(t.Elt)
	case *ast.MapType:
		return "map[" + catalogTypeText(t.Key) + "]" + catalogTypeText(t.Value)
	case *ast.SelectorExpr:
		return catalogTypeText(t.X) + "." + t.Sel.Name
	}
	return "?"
}

// passThrough diz se a struct é cópia idêntica da do `transcript`: os mesmos campos, com os mesmos nomes, chaves e
// tipos, nenhum dos dois lados com JSON próprio, e todo tipo do pacote que ela cita já sendo alias. A cópia que
// cita uma struct própria (o `engine.Modifier`, que converte a unidade do `amount`) não é repasse.
func (p catalogPackage) passThrough(name string, source catalogPackage) bool {
	mine, theirs := p.structs[name], source.structs[name]
	if len(mine) != len(theirs) || p.ownsJSON[name] || source.ownsJSON[name] {
		return false
	}
	theirByKey := map[string]catalogField{}
	for _, f := range theirs {
		theirByKey[f.key] = f
	}
	for _, f := range mine {
		other, ok := theirByKey[f.key]
		if !ok || other.name != f.name || other.typ != f.typ {
			return false
		}
		base := catalogBaseType(f.typ)
		if p.named[base] && !p.aliases[base] {
			return false
		}
	}
	return true
}

// catalogBaseType é o tipo que o campo guarda, sem ponteiro, lista nem mapa: "map[string][]*HazardAction" é
// "HazardAction". É ele que decide se a cópia cita uma struct própria do pacote.
func catalogBaseType(typ string) string {
	base := strings.TrimLeft(typ, "*[]")
	if !strings.HasPrefix(base, "map[") {
		return base
	}
	_, value, _ := strings.Cut(base, "]")
	return strings.TrimLeft(value, "*[]")
}
