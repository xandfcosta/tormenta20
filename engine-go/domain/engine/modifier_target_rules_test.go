package engine

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// O CATÁLOGO SÓ USA ALVO QUE O MOTOR APLICA (ALE-418).
//
// # O defeito que ele repõe, e ele apareceu três vezes
//
// O `critRange`, o `critMult` e o `damage` de escopo `this` estavam no catálogo,
// apareciam na aba Efeitos e NÃO entravam em conta nenhuma (ALE-411). Cada um
// custou uma medição própria para ser achado, e a forma dos três é a mesma:
// metade do caminho funciona — o rótulo — e a outra metade não existe.
//
// **O rótulo não conta como leitor.** Ele é exatamente a metade que já funciona
// no defeito, e tratá-lo como prova faria este guarda aprovar o que veio medir.
//
// # As três listas, e por que elas são de PERMITIDOS
//
// Uma lista de proibidos subconta em silêncio. Aqui as três juntas têm de
// cobrir EXATAMENTE os alvos que o `targetKey` nomeia — alvo novo sem entrada
// em nenhuma delas reprova pelo nome, e alvo que sai do `targetKey` sem sair da
// lista também.
//
// A de inertes e a dos que esperam leitor são linha de base, e elas **só podem encolher**.

// targetReader é quem aplica um alvo: o arquivo que o lê, a partir deste pacote, e o que muda na ficha.
type targetReader struct{ file, effect string }

var targetsTheEngineApplies = map[string]targetReader{
	"attribute":               {"breakdowns.go", "a soma de cada atributo"},
	"expertise":               {"breakdowns.go", "o total da perícia"},
	"expertiseAll":            {"breakdowns.go", "toda perícia"},
	"expertiseByAttribute":    {"breakdowns.go", "as perícias do atributo"},
	"trained":                 {"breakdowns.go", "o treino da perícia, o benefício de perícia da origem"},
	"defense":                 {"defense.go", "a Defesa"},
	"attack":                  {"weapons.go", "o ataque da carta"},
	"damage":                  {"weapons.go", "o dano da carta"},
	"critRange":               {"weapons.go", "a margem de ameaça"},
	"critMult":                {"weapons.go", "o multiplicador"},
	"nonLethalDamage":         {"item_card.go", "a carta que causa dano não letal"},
	"ignoresDamageReduction":  {"ignored_reduction.go", "o que a RD do alvo deixa de absorver (o Punhos de Adamante, o Romper Resistências)"},
	"rerollsLowWeaponDice":    {"destroyer.go", "rolar de novo os 1 e 2 do dano (o Destruidor, p41, p65)"},
	"ignoresSituation":        {"special_situations.go", "a linha da Tabela 5-3 que a arma não sofre (a Caçadora, p335)"},
	"shootsIntoMelee":         {"special_situations.go", "o –5 de atirar em corpo a corpo que sai da carta (o Grudar o Cano, p48)"},
	"damageReduction":         {"breakdowns_magic.go", "a RD"},
	"damageTakenPerDie":       {"damage_taken.go", "o dano sofrido por dado"},
	"damageImmunity":          {"damage_taken.go", "a imunidade a um tipo de dano"},
	"magicDamageHeals":        {"damage_taken.go", "o dano mágico que cura"},
	"unarmedDamage":           {"unarmed.go", "o dado do ataque desarmado (a Briga, p75-77)"},
	"announcedCondition":      {"resolve_ecs_riders.go", "a condição que o livro reserva ao golpe: informação, nunca aplicação (p335-336)"},
	"announcedEffect":         {"resolve_ecs_riders.go", "o efeito que não é condição, com a fórmula escrita e sem rolar (p335)"},
	"critExtraIgnoreChance":   {"derive_sheet.go", "a chance INFORMADA de ignorar o extra do crítico (p166)"},
	"damageStep":              {"weapons.go", "o DADO da carta, que anda pela Tabela 3-2 (p143)"},
	"armorPenalty":            {"breakdowns.go", "a penalidade de armadura"},
	"armorPenaltyExempt":      {"breakdowns.go", "a perícia que não sofre a penalidade do item que a isenta (p338)"},
	"armorPenaltyWidened":     {"breakdowns.go", "a penalidade nas dez perícias de Força e Destreza, de quem não sabe usar a peça (p152)"},
	"defenseAttribute":        {"defense.go", "a licença de um atributo na Defesa NO LUGAR da Destreza (p69, p79)"},
	"expertiseAttribute":      {"expertise_attribute.go", "a licença de um atributo no lugar do da perícia (p28, p129)"},
	"weaponAttribute":         {"weapon_attribute.go", "a licença de outro atributo no ataque ou no dano da arma empunhada"},
	"scaleAttribute":          {"attribute_sum.go", "a licença de outro atributo na escala de um verbete"},
	"alchemicalSaveAttribute": {"breakdowns_magic.go", "a licença do atributo na CD do item alquímico"},
	"displacement":            {"breakdowns.go", "o deslocamento"},
	"flySpeed":                {"breakdowns_magic.go", "o voo"},
	"climbSpeed":              {"breakdowns_magic.go", "a escalada"},
	"swimSpeed":               {"breakdowns_magic.go", "a natação"},
	"alchemicalDamage":        {"breakdowns_magic.go", "o dano do preparado alquímico"},
	"poisonDc":                {"breakdowns_magic.go", "a CD do veneno"},
	"mundaneHealing":          {"breakdowns_magic.go", "a cura do bálsamo"},
	"maxPv":                   {"vitals_catalog.go", "os PV máximos"},
	"maxPm":                   {"vitals_catalog.go", "os PM máximos"},
	"tempHp":                  {"../sheet/temp_pools.go", "a reserva que o dano gasta antes do PV"},
	"pmLimit":                 {"breakdowns_magic.go", "o limite de PM por magia"},
	"pmCost":                  {"breakdowns_magic.go", "o custo da magia"},
	"abilityPmCost":           {"ability_pm_cost.go", "o custo de toda habilidade"},
	"allyTargetCost":          {"ability_pm_cost.go", "o corte no uso com aliado como alvo (a Caridade)"},
	"boostCost":               {"attack_boost.go", "o custo do impulso na carta da arma Harmonizada (p165)"},
	"boostCostHalved":         {"boost_changes.go", "o custo do impulso pela metade na forma do Vingador Sagrado (p84)"},
	"boostExtraDice":          {"boost_changes.go", "os dados a mais do impulso na forma do Vingador Sagrado (p84)"},
	"spellDC":                 {"breakdowns_magic.go", "a CD das magias"},
	"inventorySlots":          {"breakdowns_magic.go", "os espaços da mochila"},
	"resistance":              {"breakdowns.go", "as três perícias de resistência"},
	"maneuver":                {"maneuver.go", "o teste oposto da p234"},
	"flag":                    {"resolve_ecs_flag.go", "o interruptor"},
	"flagExempt":              {"resolve_ecs_flag.go", "a bandeira que ela apaga: a Cota élfica desfaz a da cota de malha (p340)"},
	"source":                  {"itemeffects.go", "o fator que multiplica a PARCELA daquela fonte"},
}

// targetsDeclaredInert são os alvos que o motor conhece e não aplica por DECISÃO escrita no código.
var targetsDeclaredInert = map[string]string{
	"tempMp": "DELIBERADO, e escrito no `withTempPool`: o livro tem PM temporário " +
		"(p106) e este app não o modela — nada os gasta, e desenhar um número " +
		"que nada consome seria pior que não desenhá-lo",
}

// targetsNobodyAppliesYet são DEFEITO aberto, e não decisão: o catálogo os escreve, a ficha mostra o rótulo, e
// nenhuma conta os lê. O dia em que um ganhar leitor reprova aqui, e ele passa para a lista dos aplicados.
var targetsNobodyAppliesYet = map[string]string{
	"catalyst": "o catalisador empunhado melhora a magia ao ser lançada (p160-161): uns cortam 1 PM, outros " +
		"aumentam dano, cura ou CD. Usá-lo só o tira da mochila, e a conjuração não olha o efeito que ele deixa",
}

func TestTheCatalogOnlyUsesTargetsTheEngineApplies(t *testing.T) {
	named := targetsTheTargetKeyNames(t)
	declared := map[string]bool{}
	declare := func(target string) {
		if declared[target] {
			t.Errorf("%q está em mais de uma lista: ou o motor o aplica, ou não", target)
		}
		declared[target] = true
	}
	for target := range targetsTheEngineApplies {
		declare(target)
	}
	for target := range targetsDeclaredInert {
		declare(target)
	}
	for target := range targetsNobodyAppliesYet {
		declare(target)
	}

	for _, target := range named {
		if !declared[target] {
			t.Errorf("o `targetKey` nomeia %q e nenhuma das listas o declara.\n"+
				"Alvo novo entra JUNTO: em `targetsTheEngineApplies` com o arquivo que o "+
				"lê, ou em `targetsDeclaredInert` com o motivo. Sem isso ele nasce "+
				"podendo ser escrito no catálogo e ignorado pela conta.", target)
		}
	}
	for target := range declared {
		if !slices.Contains(named, target) {
			t.Errorf("%q está declarado e o `targetKey` não o nomeia mais — "+
				"a lista ficou para trás de um corte", target)
		}
	}

	// O CATÁLOGO, e é aqui que as listas viram consequência.
	for target, uses := range alvosQueOCatalogoUsa(t) {
		if !declared[target] {
			t.Errorf("o catálogo usa o alvo %q em %d modificadores e ele não está em lista nenhuma", target, uses)
		}
	}
}

// Declarar o leitor não basta: o arquivo citado tem de LER o alvo. Sem isto, a lista aprova o defeito que ela
// existe para pegar, o alvo com rótulo na aba Efeitos e sem conta nenhuma.
func TestEveryAppliedTargetIsReadByTheFileItNames(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listar o pacote: %v", err)
	}
	constants := map[string]string{}
	parsed := map[string]*ast.File{}
	for _, file := range append(files, "../sheet/temp_pools.go") {
		if !strings.HasSuffix(file, "_test.go") {
			parsed[file] = parseWithConstants(t, file, constants)
		}
	}
	for target, reader := range targetsTheEngineApplies {
		tree, ok := parsed[reader.file]
		if !ok {
			t.Errorf("o alvo %q diz ser lido em %s (%s), e esse arquivo não existe", target, reader.file, reader.effect)
			continue
		}
		if !readsTarget(tree, target, constants) {
			t.Errorf("o alvo %q diz ser lido em %s (%s), e nenhuma função de lá o lê.\n"+
				"Se a leitura mudou de arquivo, corrija a lista; se ela sumiu, o alvo virou rótulo sem conta.",
				target, reader.file, reader.effect)
		}
	}
	for target, why := range targetsNobodyAppliesYet {
		for file, tree := range parsed {
			if readsTarget(tree, target, constants) {
				t.Errorf("%s já lê o alvo %q: passe-o para `targetsTheEngineApplies`. Ele esperava leitor porque %s",
					file, target, why)
			}
		}
	}
}

// parseWithConstants lê o arquivo e anota as constantes de texto dele, porque uns alvos são lidos pelo NOME da
// constante (`DamageImmunityTarget`).
func parseWithConstants(t *testing.T, file string, constants map[string]string) *ast.File {
	t.Helper()
	tree, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatalf("ler o %s: %v", file, err)
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, value := range spec.Values {
			if literal, ok := value.(*ast.BasicLit); ok && literal.Kind == token.STRING && i < len(spec.Names) {
				constants[spec.Names[i].Name], _ = strconv.Unquote(literal.Value)
			}
		}
		return true
	})
	return tree
}

// readsTarget diz se alguma FUNÇÃO do arquivo cita o alvo, pelo texto ou pela constante. Não contam o
// `targetKey`, que só o nomeia, nem o `Target:` de um `Modifier` montado ali, que o escreve em vez de ler.
func readsTarget(tree *ast.File, target string, constants map[string]string) bool {
	found := false
	for _, decl := range tree.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name == "targetKey" || fn.Name.Name == "moreTargetKeys" {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.KeyValueExpr:
				if key, ok := node.Key.(*ast.Ident); ok && key.Name == "Target" {
					return false
				}
			case *ast.BasicLit:
				found = found || node.Value == strconv.Quote(target)
			case *ast.Ident:
				found = found || constants[node.Name] == target
			}
			return true
		})
	}
	return found
}

// targetsTheTargetKeyNames lê os `case` do `switch` do `targetKey` e do `moreTargetKeys`, a
// continuação dele em outro arquivo (o do `targetKey` está na linha de base do teto de linhas).
//
// Pela ÁRVORE e não por regex: o `targetKey` tem `case` com dois valores na
// mesma linha e `case` dentro de `if` aninhado, e um regex que erre um deles
// deixa o alvo fora do denominador — que é a forma de este guarda mentir.
func targetsTheTargetKeyNames(t *testing.T) []string {
	t.Helper()
	found := map[string]bool{}
	for file, function := range map[string]string{"itemeffects.go": "targetKey", "target_keys_more.go": "moreTargetKeys"} {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatalf("ler o %s: %v", file, err)
		}
		seen := 0
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != function {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				clause, ok := n.(*ast.CaseClause)
				if !ok {
					return true
				}
				for _, expr := range clause.List {
					lit, ok := expr.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					if value, err := strconv.Unquote(lit.Value); err == nil {
						found[value] = true
						seen++
					}
				}
				return true
			})
		}
		if seen == 0 {
			t.Fatalf("nenhum `case` lido do `%s` em %s — o guarda ficou cego", function, file)
		}
	}
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// alvosQueOCatalogoUsa conta os `target.k` que o catálogo escreve.
//
// Ele varre TODOS os arquivos embutidos, e não só os sete que o motor indexa: as
// magias ficam de fora do `engine.Catalogs`, e os modificadores delas chegam à
// ficha pelo efeito consumido.
func alvosQueOCatalogoUsa(t *testing.T) map[string]int {
	t.Helper()
	arquivos := transcript.Resources
	if len(arquivos) < 10 {
		t.Fatalf("só %d arquivos de catálogo — o guarda mediria quase nada", len(arquivos))
	}

	contagem := map[string]int{}
	var desce func(no any)
	desce = func(no any) {
		switch v := no.(type) {
		case map[string]any:
			if alvo, ok := v["target"].(map[string]any); ok {
				if k, ok := alvo["k"].(string); ok {
					contagem[k]++
				}
			}
			for _, filho := range v {
				desce(filho)
			}
		case []any:
			for _, filho := range v {
				desce(filho)
			}
		}
	}
	for _, caminho := range arquivos {
		bruto := bookResource(t, caminho)
		var qualquer any
		if err := json.Unmarshal(bruto, &qualquer); err != nil {
			t.Fatalf("%s não é JSON: %v", caminho, err)
		}
		desce(qualquer)
	}
	if len(contagem) == 0 {
		t.Fatal("nenhum alvo lido do catálogo — o guarda ficou cego")
	}
	return contagem
}
