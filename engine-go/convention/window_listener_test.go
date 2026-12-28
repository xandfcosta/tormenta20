package convention

import (
	"regexp"
	"strings"
	"testing"
)

// OUVINTE DE JANELA NÃO SE PENDURA DENTRO DE UM LAÇO (ALE-298).
//
// # O defeito, medido
//
// A aba de Perícias servia **trinta** ouvintes de `keydown__window` com Escape.
// Vinte e nove escreviam a MESMA coisa — `$detail = ”` —, porque a moldura de
// diálogo é desenhada por item da lista e cada instância pendurava o próprio.
//
// Um ouvinte de janela não pertence ao nó que o pendura: ele não sabe qual
// diálogo está por cima e roda de qualquer jeito. Vinte e nove cópias fazem o
// mesmo trabalho vinte e nove vezes, e o navegador guarda vinte e nove
// registros para uma tecla que uma linha resolve.
//
// # Ele cobra TECLA, e o ponteiro fica de fora com a razão medida
//
// A varredura pega `keydown__window` e irmãos, não `pointermove__window`. Não é
// recorte de conveniência: **uma tecla não tem alvo**. Ela chega à janela, e um
// ouvinte de tecla pertence à CENA por natureza — foi por isso que mover o da
// ficha para cima resolveu sem mudar comportamento nenhum.
//
// O arrasto é o contrário. A peça do tabuleiro pendura `pointermove__window` e
// `pointerup__window` por peça, e a expressão de cada uma CARREGA a peça: o
// gesto é sobre um elemento específico e o ouvinte é de janela só porque o
// ponteiro sai de cima dele. Juntá-los num só exige descobrir qual peça a partir
// de um sinal, e isso é refatoração com risco de comportamento — está medido na
// ALE-299 em vez de virar exceção declarada aqui.
//
// **A ALE-299 rodou, e a resposta foi que o ponteiro CONTINUA fora — por outro
// motivo.** O que ela achou não foi custo, foi CORREÇÃO: o sinal que separava um
// arrasto do outro guardava um literal compartilhado, e no rascunho pegar uma
// peça movia a primeira do DOM. Consertada a identidade, o custo foi medido com
// nove peças — nove ouvintes de `pointermove`, 10,5ms de handler em 60 quadros,
// 0,175ms por quadro contra um orçamento de 16,7ms. Juntar tudo num ouvinte
// devolveria 0,156ms por quadro no gesto mais medido do app. Não paga.
//
// Quem cobra o gesto por peça agora é o `TestEveryTokenGestureAnswersOnlyForItsOwnToken`,
// no `web/table`: ele não conta ouvintes, ele exige que cada um reconheça a
// PRÓPRIA peça.
//
// # O que este guarda cobra, e o que ele NÃO cobra
//
// Ele lê a FONTE e recusa um COMPONENTE que pendure ouvinte de tecla na janela
// sendo chamado de dentro de um bloco `for`.
// É a forma que produz o defeito, e ela é a única mecanizável: contar ouvintes
// na página servida daria um número diferente por dado semeado, e um piso
// escrito à mão sobre isso envelheceria na primeira criatura nova da seed.
//
// Ele NÃO diz que uma cena só pode ter um ouvinte de janela. Ter um por diálogo
// é o desenho certo — o que não pode é ter um por LINHA de uma lista.
//
// # Por que a fonte e não o HTML
//
// Porque a causa é estrutural e a fonte a mostra. No HTML servido as trinta
// cópias são indistinguíveis de trinta diálogos legítimos, e separar as duas
// coisas exigiria adivinhar quantos itens a lista tinha.
func TestNoWindowListenerIsHungInsideALoop(t *testing.T) {
	t.Parallel()
	window := regexp.MustCompile(`data-on:key[a-z]+__window`)
	declares := regexp.MustCompile(`^templ\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	calls := regexp.MustCompile(`@(?:[a-z]\w*\.)?([A-Za-z_][A-Za-z0-9_]*)\(`)

	// PRIMEIRA PASSADA: quem pendura ouvinte de janela, e quem chama quem.
	withListener := map[string]string{}
	children := map[string][]string{}
	scenes := writtenTexts(t, "*.templ")
	listeners := 0
	for _, scene := range scenes {
		current := ""
		for _, row := range withoutComments(scene.text) {
			if m := declares.FindStringSubmatch(row); m != nil {
				current = m[1]
				continue
			}
			if window.MatchString(row) {
				listeners++
				withListener[current] = scene.path
			}
			for _, called := range calls.FindAllStringSubmatch(row, -1) {
				children[current] = append(children[current], called[1])
			}
		}
	}

	// A HERANÇA: quem chama um componente com ouvinte pendura o ouvinte também, a qualquer distância.
	for changed := true; changed; {
		changed = false
		for parent, called := range children {
			if _, already := withListener[parent]; already {
				continue
			}
			for _, child := range called {
				if where, has := withListener[child]; has {
					withListener[parent] = where + " (via @" + child + ")"
					changed = true
					break
				}
			}
		}
	}

	// SEGUNDA PASSADA: o ouvinte dentro de um `for`, escrito ali ou trazido por um componente.
	for _, scene := range scenes {
		depth := 0
		for i, row := range withoutComments(scene.text) {
			trimmed := strings.TrimSpace(row)
			if depth == 0 {
				if strings.HasPrefix(trimmed, "for ") && strings.HasSuffix(trimmed, "{") {
					depth = 1
				}
				continue
			}
			depth = max(0, depth+strings.Count(row, "{")-strings.Count(row, "}"))
			var hung []string
			if window.MatchString(row) {
				hung = append(hung, "o ouvinte escrito aqui")
			}
			for _, called := range calls.FindAllStringSubmatch(row, -1) {
				if where, has := withListener[called[1]]; has {
					hung = append(hung, "o do `@"+called[1]+"`, de "+where)
				}
			}
			for _, listener := range hung {
				t.Errorf("%s:%d — um ouvinte de JANELA dentro de um `for`: %s.\n"+
					"    Ele será registrado uma vez POR ITEM, e um ouvinte de janela roda de qualquer jeito —\n"+
					"    a aba de Perícias chegou a servir trinta deles para uma tecla. Pendure-o na CENA.",
					scene.path, i+1, listener)
			}
		}
	}

	if listeners < 5 {
		t.Fatalf("o guarda achou só %d ouvintes de janela na árvore: o padrão do atributo parou de casar", listeners)
	}
	if len(withListener) < 3 {
		t.Fatalf("só %d componentes penduram ouvinte de janela: o padrão de `templ Nome(` parou de casar", len(withListener))
	}
}
