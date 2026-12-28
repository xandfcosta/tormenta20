package table

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"t20engine/domain/book"

	"t20engine/domain/creature"

	"github.com/a-h/templ"
)

// As expressões e as listas do EDITOR DE BLOCO.
//
// O RASCUNHO inteiro é do navegador — cada caixa escreve num pedaço de `$draft`
// — e o servidor só entra onde o navegador não sabe ir sozinho, que é mudar o
// NÚMERO DE LINHAS de uma lista: o Datastar não tem laço no cliente.

// Os nomes das três listas de tamanho variável. Constantes porque cada uma
// aparece na rota, no fragmento e no `data-bind` de cada campo: escritas à mão, a
// quarta ocorrência é a que erra a letra e liga uma linha a um sinal que ninguém
// lê.
const (
	listaDeAtaques     = "ataque"
	listaDePericias    = "pericia"
	listaDeHabilidades = "habilidade"
)

// As três abas do editor.
//
// Uma coluna só com os ~25 campos mais as três listas rola demais num diálogo de
// 40rem; as abas cortam por PERGUNTA e não por tamanho — "quais são os números
// dele", "como ele bate", "o que ele sabe e o que ele carrega".
const (
	abaDosNumeros = "numeros"
	abaDosAtaques = "ataques"
	abaDasPosses  = "posses"
)

type editorTab struct {
	ID    string
	Label string
}

var editorTabs = []editorTab{
	{abaDosNumeros, "Números"},
	{abaDosAtaques, "Ataques"},
	{abaDasPosses, "Perícias e posses"},
}

// blocoEmBranco é a semente de "criar do zero", e ela NÃO é o zero de tudo.
//
// Um bloco todo em zero seria recusado pelo `creature.Validate` (PV precisa de 1)
// e, pior, ensinaria errado: os padrões do humano médio (Defesa 10, 9m de
// deslocamento, PV 10) são o ponto de partida do livro e poupam seis campos.
func blocoEmBranco() creature.Block {
	return creature.Block{
		ND: 1, Kind: "humanoide", Size: "medio",
		Defense: 10, HP: 10, Speed: "9m (6q)",
		Attacks: []creature.Attack{}, Skills: []creature.Skill{}, SpecialAbilities: []string{},
	}
}

// blankDraft é a FORMA do rascunho para a semente da página.
//
// A forma INTEIRA e não um objeto vazio, e a razão é uma armadilha do Datastar:
// `data-bind` num caminho que ainda não existe cria um sinal NOVO em vez de
// escrever no de baixo, e a caixa nasceria muda até o primeiro `@post`.
//
// Sai como JSON e não como texto escrito à mão: uma segunda grafia dos vinte e
// cinco campos seria a que envelhece.
func blankDraft() string {
	raw, err := json.Marshal(paraOFormulario(0, "", blocoEmBranco()))
	if err != nil {
		// Um `CreatureBlock` de campos simples não tem como falhar aqui, e cair
		// num objeto vazio deixaria a página sem sinal em vez de sem servidor.
		return "{}"
	}
	return string(raw)
}

// draftLists são os três fragmentos que o servidor redesenha.
//
// Uma lista e não três chamadas soltas: os três são a MESMA resposta a qualquer
// gesto de forma, e mandar só o que mudou exigiria saber qual mudou — informação
// que o handler tem e que não vale o acoplamento. Três fragmentos por clique é
// HTML de meia dúzia de linhas.
func draftLists(c commandCtx, draft npcDraft) []templ.Component {
	v := c.sessionView()
	return []templ.Component{
		draftAttacks(v, draft.Block.Attacks),
		draftExpertises(v, draft.Block.Skills),
		draftAbilities(v, draft.Block.SpecialAbilities),
	}
}

// sessionView é a `View` mínima que um fragmento precisa para saber PARA ONDE
// postar: os dois ids, de onde o `SessionBase` deriva o endereço.
//
// Ela é parcial de propósito e isso não repete o defeito da prévia das notas: o
// que envenenou aquela foi nascer com os ids em ZERO, e estes vêm do pedido que
// o chi acabou de casar. O fragmento não desenha fila, grupo nem tabuleiro, e
// carregar a view inteira até aqui obrigaria o manipulador a recomputá-la para
// redesenhar três listas.
func (c commandCtx) sessionView() View {
	return View{CampaignID: c.CampaignID, SessionID: c.SessionID}
}

// draftField é o caminho de um pedaço do rascunho, para o `data-bind`.
//
// O caminho é montado aqui e nunca escrito à mão no `.templ`: `draft.bloco.hp`
// digitado errado não dá erro em lugar nenhum — a caixa liga um sinal NOVO, o
// servidor lê o antigo para sempre vazio, e o número some ao salvar.
//
// @example draftField("hp") // "draft.bloco.hp"
func draftField(field string) string { return "draft.bloco." + field }

// rowField é o mesmo para um item de lista, com o índice no meio.
//
// @example rowField(listaDeAtaques, 0, "name") // "draft.bloco.attacks.0.name"
func rowField(list string, index int, field string) string {
	path := fmt.Sprintf("draft.bloco.%s.%d", blockName(list), index)
	if field == "" {
		return path
	}
	return path + "." + field
}

// blockName traduz o nome da ROTA para o nome do campo no JSON do bloco.
//
// Os dois divergem e é deliberado: a rota fala a língua do usuário ("ataque") e
// o bloco fala a do fio, que é inglês ("attacks"). Traduzir num lugar só é o que
// impede a terceira grafia de aparecer num `data-bind`.
func blockName(list string) string {
	switch list {
	case listaDeAtaques:
		return "attacks"
	case listaDePericias:
		return "skills"
	default:
		return "specialAbilities"
	}
}

// openEditor é o gesto que troca a lista do elenco pelo formulário.
//
// O `npcID` zero abre em branco; com id, o servidor semeia do banco. Quem faz a
// troca é o SERVIDOR devolvendo `$draft_open`, e não o clique: assim o
// formulário nunca aparece antes de ter conteúdo — um editor que abre vazio e
// preenche meio segundo depois mostra os números de outro NPC no meio do
// caminho.
func openEditor(v View, npcID int64) string {
	if npcID == 0 {
		return fmt.Sprintf("@post('%s/elenco/npc/novo')", v.SessionBase())
	}
	return fmt.Sprintf("@post('%s/elenco/npc/%d/editar')", v.SessionBase(), npcID)
}

// closeEditor é o Cancelar, e ele não fala com o servidor: o rascunho mora no
// navegador e NADA foi escrito.
const closeEditor = "$draft_open = false; $draft_error = ''; $draft_guide = ''"

// listCommand escreve o gesto que acrescenta ou tira uma linha.
//
// Ela recebe a VIEW e não os dois ids: o endereço da sessão tem um dono, e
// passar os ids soltos seria reconstruí-lo aqui.
func listCommand(v View, list string, index int) string {
	base := fmt.Sprintf("%s/elenco/npc/rascunho/%s", v.SessionBase(), list)
	if index < 0 {
		return fmt.Sprintf("@post('%s/nova')", base)
	}
	return fmt.Sprintf("@post('%s/%d/remover')", base, index)
}

// fillByNDCommand é o "Preencher pelo ND", que não grava.
func fillByNDCommand(v View) string {
	return fmt.Sprintf("@post('%s/elenco/npc/rascunho/preencher-pelo-nd')", v.SessionBase())
}

// ndInTheTable é a condição do botão: o ND do rascunho tem linha na Tabela 7-2. Os NDs saem da PRÓPRIA tabela, e não
// de uma faixa escrita aqui, para a tela e a recusa do servidor lerem a mesma fonte.
func ndInTheTable() string {
	var nds []string
	for _, nd := range book.ThreatNDs() {
		nds = append(nds, strconv.FormatFloat(nd, 'f', -1, 64))
	}
	return fmt.Sprintf("[%s].includes(Number($draft.bloco.nd))", strings.Join(nds, ","))
}

// threatGuide é a linha de GUIA do preenchimento: o que a Tabela 7-2 diz e o bloco não tem onde guardar, porque é
// escolha do mestre (p322) — quais perícias são focadas, a CD das habilidades, como distribuir os atributos.
//
// @example threatGuide(nd5) // "Pela Tabela 7-2 (p323), ND 5 · Veterano: perícias +14 nas focadas e +5 nas outras · CD 20 · atributos 4, 3, 2, 1, 0, 0 para distribuir"
func threatGuide(s book.ThreatStats) string {
	attributes := make([]string, len(s.Tier.Attributes))
	for i, a := range s.Tier.Attributes {
		attributes[i] = strconv.Itoa(a)
	}
	return fmt.Sprintf("Pela Tabela 7-2 (p323), ND %s · %s: perícias %+d nas focadas e %+d nas outras · CD %d · atributos %s para distribuir",
		book.CRWritten(s.ND), s.Tier.Name, s.FocusedSkills, s.OtherSkills, s.DC, strings.Join(attributes, ", "))
}

// outsideTheTable é o porquê de o botão se apagar e de o servidor recusar: uma frase só, para a tela e a recusa
// dizerem o mesmo.
const outsideTheTable = "A Tabela 7-2 vai do ND 1/2 ao 20 (p323)."

// salvaOBloco é o único gesto desta tela que grava.
func salvaOBloco(v View) string {
	return fmt.Sprintf("@post('%s/elenco/npc/rascunho/salvar')", v.SessionBase())
}

// onTabExpr é a condição que mostra uma aba. Escrita aqui e não no `.templ` porque o
// id da aba tem de casar com o do botão que a liga, e dois literais divergem.
func onTabExpr(aba string) string { return fmt.Sprintf("$draft_tab === %q", aba) }

// editorTitle diz o que está aberto, e ele vem do SINAL e não do servidor.
//
// Do sinal porque o nome é editável: o cabeçalho tem de acompanhar a caixa
// enquanto o mestre digita "Ogro Capitão", senão ele lê o nome antigo sobre o
// formulário novo. Nome vazio cai em "NPC sem nome", que é o que a validação vai
// recusar — dizê-lo antes é mais barato que recusar depois.
const editorTitle = "$draft.nome || 'NPC sem nome'"

// kindOptions e sizeOptions são as listas do livro, com os rótulos que o
// bestiário já usa — um segundo par faria o mesmo Ogro ser "Humanoide" numa tela
// e "humanoid" na outra.
func kindOptions() []blockOption { return options(creatureTiposNaOrdem, book.TypeName) }
func sizeOptions() []blockOption { return options(creatureSizesNaOrdem, book.SizeName) }

type blockOption struct {
	Value string
	Label string
}

func options(values []string, label func(string) string) []blockOption {
	outside := make([]blockOption, 0, len(values))
	for _, v := range values {
		outside = append(outside, blockOption{Value: v, Label: label(v)})
	}
	return outside
}

// tabSummary é o que o botão da aba diz além do nome: quantas linhas há dentro.
//
// Sem o número, "Ataques" não distingue um bloco com três ataques de um sem
// nenhum, e o mestre precisa abrir a aba para descobrir o que já preencheu — que
// é exatamente o custo que as abas introduzem e este contador devolve.
func tabSummary(aba string) string {
	switch aba {
	case abaDosAtaques:
		return "$draft.bloco.attacks.length"
	case abaDasPosses:
		return "$draft.bloco.skills.length + $draft.bloco.specialAbilities.length"
	default:
		return ""
	}
}

// pickTab liga a aba pedida. Não desliga ao reclicar, ao contrário do trilho
// de ferramentas do mapa: uma aba desligada não deixaria nada na tela.
func pickTab(aba string) string { return fmt.Sprintf("$draft_tab = %q", aba) }

// attackName e expertiseName dizem O QUE o botão de remover vai tirar.
//
// Com cinco linhas na tela, cinco botões chamados "Remover" são cinco botões
// idênticos para quem navega por leitor de tela — e o que se apaga por engano é
// justamente o que se acabou de escrever. A linha em branco (a que acabou de
// nascer) cai no número, que é o que ela tem.
func attackName(a creature.Attack, index int) string {
	return orderOrName(a.Name, "o ataque", index)
}

func expertiseName(p creature.Skill, index int) string {
	return orderOrName(p.Name, "a perícia", index)
}

func orderOrName(name, what string, index int) string {
	if name == "" {
		return fmt.Sprintf("%s %d", what, index+1)
	}
	return name
}

// abilityPlaceholder lembra a FORMA da linha do livro (p289) sem preencher
// nada: habilidade especial é prosa, e uma caixa vazia sem exemplo faz o mestre
// escrever um título quando o livro escreve uma frase.
const abilityPlaceholder = "Faro apurado. Recebe +2 em testes de Percepção baseados em olfato."

// Os TIPOS na ordem do trilho do bestiário, e não a de um mapa de validação:
// mapa não tem ordem, e uma lista de opções que se reordena a cada abertura é
// uma lista que ninguém consegue usar.
var creatureTiposNaOrdem = book.CreatureTypes

// Os TAMANHOS na ordem do livro — do menor para o maior, que é a única ordem que
// alguém procura.
var creatureSizesNaOrdem = []string{"minusculo", "pequeno", "medio", "grande", "enorme", "colossal"}
