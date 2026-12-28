package convention

import (
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TODA ESCRITA DE PV E PM PASSA PELO FUNIL, e o funil é o `domain/sheet/pools.go`.
//
// # O mecanismo, que é o que faz disto guarda e não parágrafo
//
// Desde que o máximo virou DERIVADO (ALE-355), o que o banco guarda é o DANO —
// quanto o personagem apanhou — e o atual sai de `máximo derivado − dano`. Um
// gesto que escreva `hpCurrent` direto não quebra nada na hora: ele grava um
// número plausível, a tela o mostra, e a próxima leitura do agregado o DESCARTA
// e desenha o atual derivado de um dano que ninguém atualizou. O dano some sem
// erro em lugar nenhum, que é a assinatura desta família.
//
// Sete sítios computavam o atual novo por conta própria, e três deles liam o
// máximo da linha — a coluna que deixou de ser verdade e depois deixou de
// existir. O funil dá a todos o mesmo material e guarda para si a única escrita.
//
// # O que ele procura
//
// Quem DECIDE o dano: a escrita nas tabelas é a mudança de linha do fato `damage-set` (`sheet.DamageSet`), que
// grava qualquer tabela da ficha sem saber de regra nenhuma. O que fica para conferir é que esse fato só nasce no
// funil — um `DamageSet` montado em outro arquivo seria o atual de uma regra gravado por fora dele.
func TestEveryVitalWriteGoesThroughTheFunnel(t *testing.T) {
	t.Parallel()
	const funnelFile = "domain/sheet/pools.go"

	funnelBuilds := sweepForTheFactBuilders(t, map[string]bool{"DamageSet": true}, funnelFile,
		func(at, fact string) {
			t.Errorf("%s monta um %s fora do funil.\n"+
				"O que o banco guarda é o DANO, e quem o decide é o %s, a partir do atual que a\n"+
				"regra do seu gesto devolve: use o `sheet.Decision.ApplyToPools`, e o funil decide\n"+
				"o fato.", at, fact, funnelFile)
		})

	// O DENOMINADOR, nas duas pontas: uma varredura que não abriu arquivo nenhum
	// e um funil que deixou de decidir se parecem com "nada reprovou".
	if funnelBuilds < 1 {
		t.Fatalf("o funil não monta mais o DamageSet — se ele parou de gravar, " +
			"este guarda estaria verde sobre um repositório que não persiste PV")
	}
}

// O CONTROLE do guarda acima: uma query nova em `query.sql` que escreva o dano
// passaria por cima do fato, e o guarda acima, que procura quem monta o fato,
// não a veria.
//
// Aqui a pergunta é ao SQL: nenhuma query escreve o estado vital, porque a única
// escrita dele é a mudança de linha do `damage-set`.
func TestNoQueryWritesTheVitalStateBesideItsFact(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "infra", "db", "query.sql"))
	if err != nil {
		t.Fatalf("ler o query.sql: %v", err)
	}

	blocks := strings.Split(string(raw), "-- name: ")[1:]
	for _, block := range blocks {
		name, _, _ := strings.Cut(block, " ")
		body := strings.ToLower(block)
		writes := strings.Contains(body, "update ") ||
			strings.Contains(body, "insert ") || strings.Contains(body, "delete ")
		if writes && touchesVitalState(body) {
			t.Errorf("a query %q escreve no estado vital, e o dano só se grava pelo fato `damage-set`, que o "+
				"funil (`domain/sheet/pools.go`) decide: tire a query e passe pelo `sheet.Decision.ApplyToPools`.", name)
		}
	}
	// O denominador: o formato do arquivo que muda e para de ser lido se parece com "nenhuma escreve".
	if len(blocks) < 100 {
		t.Fatalf("o guarda leu só %d queries no query.sql — o formato do arquivo mudou e ele parou de ler", len(blocks))
	}
}

// touchesVitalState procura o estado vital, e a TABELA entra junto com os
// campos: um DELETE da tabela do dano apaga a linha inteira e não nomeia campo
// nenhum — procurar só por nome de coluna o deixaria de fora, que é a forma de
// um guarda subcontar em silêncio.
//
// Os quatro campos de `characters` continuam na lista mesmo tendo saído na
// 00015: é o que faz uma coluna vital RESSUSCITADA cair aqui.
func touchesVitalState(lowercaseBody string) bool {
	if strings.Contains(lowercaseBody, "character_damage") {
		return true
	}
	for _, field := range []string{"hpcurrent", "hpmax", "mpcurrent", "mpmax", "hpdamage", "mpspent"} {
		if strings.Contains(lowercaseBody, field) {
			return true
		}
	}
	return false
}

// sweepForTheFactBuilders acusa, por `outside`, quem monta um dos fatos fora do funil, e devolve quantos o funil monta.
func sweepForTheFactBuilders(
	t *testing.T, facts map[string]bool, funnelFile string, outside func(at, fact string),
) (funnelBuilds int) {
	t.Helper()
	for _, source := range goSources(t) {
		// O registro dos fatos os monta vazios para decodificar, e os guardas daqui os citam.
		if source.path == "domain/sheet/character_facts.go" || strings.HasPrefix(source.path, "convention/") {
			continue
		}
		ast.Inspect(source.file, func(n ast.Node) bool {
			literal, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			var name string
			switch typ := literal.Type.(type) {
			case *ast.Ident:
				name = typ.Name
			case *ast.SelectorExpr:
				name = typ.Sel.Name
			}
			switch {
			case !facts[name]:
			case source.path == funnelFile:
				funnelBuilds++
			default:
				outside(source.at(literal), name)
			}
			return true
		})
	}
	return funnelBuilds
}
