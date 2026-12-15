package campaigns

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"t20engine/infra/httpio"

	"t20engine/app"
	"t20engine/app/campaign"
	rules "t20engine/domain/campaign"
	"t20engine/infra/wire"

	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"
)

// A rota da cena de CAMPANHAS.
//
// UMA rota serve os dois casos, e é isso que a mantém pequena: a carga fria
// devolve a página inteira, e a busca — que chega pelo mesmo `GET` com os
// sinais do Datastar — devolve só o remendo da cena. Quem distingue os dois é o
// cabeçalho `datastar-request`, que o cliente põe.

// Routes registra os endereços das quatro telas desta cena.
func Routes(r chi.Router, s Scene) {
	r.Get("/campanhas", s.handleList)
	r.Get("/campanhas/nova", s.handleNew)
	r.Post("/campanhas/nova", s.handleNewPost)
	r.Get("/campanhas/entrar", s.handleJoin)
	r.Post("/campanhas/entrar", s.handleJoinPost)
	r.Get("/campanhas/{id}", s.handleOne)
	r.Post("/campanhas/{id}/editar", s.handleEdit)
	r.Post("/campanhas/{id}/excluir", s.handleDelete)
	r.Post("/campanhas/{id}/convite", s.handleRotateInvite)
	r.Post("/campanhas/{id}/nova-sessao", s.handleNewSession)
	r.Post("/campanhas/{id}/regras/{regra}", s.handleToggleRule)
	// As REGRAS DA MESA têm endereço próprio: as de cima são as opcionais do livro.
	r.Post("/campanhas/{id}/regras-da-mesa/editor", s.handleTableRuleEditor)
	r.Post("/campanhas/{id}/regras-da-mesa/rascunho", s.handleTableRuleDraft)
	r.Post("/campanhas/{id}/regras-da-mesa/gravar", s.handleTableRuleSave)
	r.Post("/campanhas/{id}/regras-da-mesa/{regra}/ligar", s.handleTableRuleFlip)
	r.Post("/campanhas/{id}/regras-da-mesa/{regra}/excluir", s.handleTableRuleRemove)
	r.Post("/campanhas/{id}/melhorias-da-mesa/editor", s.handleTableImprovementEditor)
	r.Post("/campanhas/{id}/melhorias-da-mesa/rascunho", s.handleTableImprovementDraft)
	r.Post("/campanhas/{id}/melhorias-da-mesa/gravar", s.handleTableImprovementSave)
	r.Post("/campanhas/{id}/melhorias-da-mesa/{melhoria}/excluir", s.handleTableImprovementRemove)
	// O ACERVO DE LUGARES. A cena LISTA, CRIA e APAGA; quem MONTA a cena
	// guardada é o tabuleiro, num endereço vizinho
	// (`/campanhas/{id}/lugares/{placeId}`) servido pela cena da Mesa — é lá que
	// o mapa mora, e uma segunda superfície de montagem aqui seria a que diverge.
	r.Post("/campanhas/{id}/lugares/novo", s.handleNewPlace)
	r.Post("/campanhas/{id}/lugares/{placeId}/excluir", s.handleRemovePlace)
}

func (s Scene) handleList(w http.ResponseWriter, r *http.Request) {
	search, role := filterFromRequest(r)
	view, err := s.LoadList(r.Context(), s.deps.CurrentUserID(r), s.deps.RequesterIsAdmin(r), search, role)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Pedido do Datastar: remendo. A cena inteira, e não só a lista, porque a
	// barra também muda — o chip de papel aceso e o texto da busca.
	if r.Header.Get("datastar-request") != "" {
		sse := datastar.NewSSE(w, r)
		fragment, err := ui.RenderFragment(r.Context(), SceneBody(view))
		if err != nil {
			return
		}
		_ = sse.PatchElements(fragment)
		return
	}

	s.deps.WritePage(w, r, http.StatusOK, ui.Page{
		Title:         "Campanhas · Tormenta 20",
		Shape:         ui.ShellDenseEdge,
		VisibleTitle:  "Campanhas",
		Back:          "/",
		BackLabel:     "o início",
		HeaderActions: listActions(),
	}, SceneBody(view))
}

// filterFromRequest lê a busca e o papel, venham de onde vierem.
//
// Da URL na carga fria (`?busca=...`), e dos SINAIS quando o Datastar chama —
// ele os manda no `?datastar=` como JSON. Ler os dois no mesmo lugar é o que
// deixa a tela filtrada ser um endereço que se guarda: recarregar `?busca=anao`
// devolve exatamente o que estava.
func filterFromRequest(r *http.Request) (search, role string) {
	q := r.URL.Query()
	search, role = q.Get("busca"), q.Get("papel")
	signals := struct {
		Search string `json:"search"`
		Role   string `json:"role"`
	}{}
	if err := datastar.ReadSignals(r, &signals); err == nil {
		if signals.Search != "" || signals.Role != "" {
			search, role = signals.Search, signals.Role
		}
	}
	return search, role
}

// ── a folha em branco: abrir campanha ────────────────────────────────────────

// handleNew desenha o formulário vazio.
func (s Scene) handleNew(w http.ResponseWriter, r *http.Request) {
	s.writeNewPage(w, r, http.StatusOK, newView{})
}

// handleNewPost cria e vai para a crônica recém-aberta.
//
// A recusa REDESENHA a folha com o que foi digitado e o erro no campo — não
// redireciona. Redirecionar perderia o texto, e a descrição é o campo caro de
// reescrever. Status 422 e não 200 porque a resposta É uma recusa, e o
// navegador não trata os dois igual no histórico.
func (s Scene) handleNewPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.writeNewPage(w, r, http.StatusBadRequest, newView{Notice: ui.NoticeInternal})
		return
	}
	v := newView{
		Name:        r.PostFormValue("name"),
		Description: r.PostFormValue("description"),
		Errors:      wire.FieldErrorMap{},
	}
	// A MESMA regra da rota JSON, e não uma cópia dela — ver `campaign/rules.go`.
	name, descriptionText, errs := rules.ValidateText(v.Name, &v.Description)
	for field, sentences := range errs {
		v.Errors[field] = sentences
	}
	if len(v.Errors) > 0 {
		s.writeNewPage(w, r, http.StatusUnprocessableEntity, v)
		return
	}

	id, err := s.life.Open(r.Context(), s.deps.CurrentUserID(r), name, descriptionText)
	if err != nil {
		v.Notice = ui.NoticeInternal
		httpio.RecordCause(w, err)
		s.writeNewPage(w, r, http.StatusInternalServerError, v)
		return
	}
	// 303 e não 302: depois de um POST, o `See Other` é o que garante que o
	// navegador siga com GET. Sem ele, recarregar a crônica reenviaria o
	// formulário e abriria uma segunda campanha igual.
	http.Redirect(w, r, "/campanhas/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s Scene) writeNewPage(w http.ResponseWriter, r *http.Request, status int, v newView) {
	s.deps.WritePage(w, r, status, ui.Page{
		Title: "Nova campanha",
		// `ui.ShellDense`: o cabeçalho compacto traz a seta de voltar, e sem ele a
		// folha nasce sem saída visível — o Esc existe, mas atalho não é a única
		// porta.
		Shape:        ui.ShellDense,
		Back:         "/campanhas",
		BackLabel:    "Campanhas",
		VisibleTitle: "Nova campanha",
	}, newBody(v))
}

// ── a carta de convite: entrar na mesa ───────────────────────────────────────

// handleJoin desenha a carta, com o convite JÁ RESOLVIDO.
func (s Scene) handleJoin(w http.ResponseWriter, r *http.Request) {
	v, err := s.LoadJoin(r.Context(), s.deps.CurrentUserID(r), r.URL.Query().Get("token"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.writeJoinPage(w, r, http.StatusOK, v)
}

// handleJoinPost senta o herói à mesa.
//
// As sete travas são do `joinTable` e não daqui — a mesma função que a rota
// JSON usa. O que este manipulador faz é TRADUZIR cada recusa para uma frase em
// português no campo certo, que é trabalho de tela e não de regra.
func (s Scene) handleJoinPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.writeJoinPage(w, r, http.StatusBadRequest, joinView{Notice: ui.NoticeInternal})
		return
	}
	eu := s.deps.CurrentUserID(r)
	token := r.PostFormValue("token")
	v, err := s.LoadJoin(r.Context(), eu, token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	v.TypedNumber = r.PostFormValue("campaignId")

	// O id da campanha vem do CONVITE quando há um, e do campo quando não há.
	// Nunca dos dois: com convite na mão, um número digitado seria uma segunda
	// fonte para a mesma coisa, e a tela nem mostra o campo.
	campaignID := v.CampaignID
	if !v.HasInvite {
		n, numErr := strconv.ParseInt(strings.TrimSpace(v.TypedNumber), 10, 64)
		if numErr != nil || n <= 0 {
			v.Errors["campaignId"] = []string{"Informe o número da campanha."}
			s.writeJoinPage(w, r, http.StatusUnprocessableEntity, v)
			return
		}
		campaignID = n
	}

	heroID, heroErr := strconv.ParseInt(r.PostFormValue("characterId"), 10, 64)
	if heroErr != nil {
		v.Errors["characterId"] = []string{"Escolha o herói que entra na mesa."}
		s.writeJoinPage(w, r, http.StatusUnprocessableEntity, v)
		return
	}
	v.ChosenID = heroID

	if err := s.seats.Seat(r.Context(), s.deps.CurrentUserID(r), campaignID, heroID, token); err != nil {
		v.Errors, v.Notice = joinRefusalPhrase(err)
		s.writeJoinPage(w, r, http.StatusUnprocessableEntity, v)
		return
	}
	// 303, como a folha em branco: depois de um POST, recarregar a crônica não
	// pode reenviar o formulário.
	http.Redirect(w, r, "/campanhas/"+strconv.FormatInt(campaignID, 10), http.StatusSeeOther)
}

// joinRefusalPhrase traduz cada recusa de sentar à mesa na frase que a pessoa lê.
//
// Uma frase por recusa, e não um "não foi possível entrar" para tudo: cada uma
// destas tem uma AÇÃO diferente do outro lado — pedir link novo, conferir o
// número, escolher outro herói, ou nada, porque já está lá dentro.
//
// Ela lê os SENTINELAS do caso de uso, e isso é novo: antes eles moravam no
// hospedeiro, a cena não podia alcançá-los, e o adaptador os traduzia num enum
// declarado aqui só para atravessar. Com as recusas no `app/`, que está ABAIXO
// desta cena, o enum do meio deixou de existir (ALE-348).
//
// Quem CLASSIFICA continua sendo quem conhece o banco; quem escolhe a FRASE
// continua sendo a tela. O que mudou é que a classificação não precisa mais de
// um tipo para viajar.
func joinRefusalPhrase(err error) (wire.FieldErrorMap, string) {
	switch {
	case errors.Is(err, campaign.ErrNoSuchCampaign):
		return wire.FieldErrorMap{"campaignId": {"Não existe campanha com esse número."}}, ""
	case errors.Is(err, campaign.ErrNeedsInvite):
		return wire.FieldErrorMap{}, "Esta mesa é fechada. Peça um link de convite ao mestre."
	case errors.Is(err, campaign.ErrNotYourHero):
		return wire.FieldErrorMap{"characterId": {"Escolha um herói seu."}}, ""
	case errors.Is(err, campaign.ErrAlreadyHasHero):
		return wire.FieldErrorMap{"characterId": {"Você já tem um herói nesta mesa."}}, ""
	case errors.Is(err, campaign.ErrHeroAlreadyThere):
		return wire.FieldErrorMap{"characterId": {"Esse herói já está nesta mesa."}}, ""
	default:
		return wire.FieldErrorMap{}, ui.NoticeInternal
	}
}

func (s Scene) writeJoinPage(w http.ResponseWriter, r *http.Request, status int, v joinView) {
	if v.Errors == nil {
		v.Errors = wire.FieldErrorMap{}
	}
	s.deps.WritePage(w, r, status, ui.Page{
		Title:        "Entrar numa mesa",
		Shape:        ui.ShellDense,
		Back:         "/campanhas",
		BackLabel:    "Campanhas",
		VisibleTitle: "Entrar numa mesa",
	}, JoinBody(v))
}

// ── a crônica: a página de uma campanha ──────────────────────────────────────

// handleOne desenha a crônica inteira, com a aba escolhida pelo `?tab=`.
//
// UMA resposta, e não três: consultas separadas para campanha, sessões e
// membros dariam três estados de carregando, e a visão geral mostra números que
// só existem depois que as três voltam.
func (s Scene) handleOne(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}
	v, err := s.LoadOne(r.Context(), s.deps.CurrentUserID(r), s.deps.RequesterIsAdmin(r), id, r.URL.Query().Get("tab"))
	if errors.Is(err, errNoSuchCampaign) {
		http.Error(w, "Campanha não encontrada", http.StatusNotFound)
		return
	}
	if err != nil {
		// O `Access.RoleIn` recusa quem não é da mesa, e a recusa dele é 403. Aqui ela
		// vira página e não JSON, mas continua sendo a MESMA regra.
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	s.writeOnePage(w, r, http.StatusOK, v)
}

// ── as ações da crônica ──────────────────────────────────────────────────────

// handleRotateInvite cunha o link da mesa, e é o MESMO gesto para duas coisas:
// gerar o primeiro, para a mesa que nasceu sem, e derrubar o atual para cortar
// quem já o tem na mão.
//
// Formulário e 303, e não Datastar: o link muda a URL que a pessoa vai COPIAR,
// e um remendo de fragmento deixaria a página com o endereço novo no campo e o
// antigo em qualquer outro lugar que o mostrasse. Recarregar é o que garante
// que a tela inteira fale do mesmo token.
//
// A trava é a do CASO DE USO, a mesma de editar: gerar link é dar acesso à
// mesa, então quem não é dono não gera. A tela nem oferece o botão a um jogador
// — mas isso é UX, e a fronteira é o `Access.OwnedCampaign`.
func (s Scene) handleRotateInvite(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	if _, err := s.life.RotateInvite(r.Context(), who, id); err != nil {
		refuse(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/campanhas/%d?tab=config", id), http.StatusSeeOther)
}

// handleNewSession abre a próxima sessão, com o nome do diálogo, e leva o mestre
// à mesa dela, onde mora o "Iniciar sessão". Formulário e 303, como o convite: o
// gesto troca de página.
func (s Scene) handleNewSession(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	sessionID, err := s.life.NewSession(r.Context(), who, id, r.PostFormValue("title"))
	if err != nil {
		refuse(w, err)
		return
	}
	http.Redirect(w, r, routes.Session(id, sessionID), http.StatusSeeOther)
}

// handleEdit grava nome e descrição.
//
// A recusa REDESENHA a aba de configuração com o que foi digitado, como a folha
// em branco — e pela mesma razão: a descrição é o campo caro de reescrever.
func (s Scene) handleEdit(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulário inválido", http.StatusBadRequest)
		return
	}
	rawName, rawDescription := r.PostFormValue("name"), r.PostFormValue("description")

	// A MESMA regra da folha em branco e da rota JSON: três telas, uma função. E
	// uma FRASE também — as mensagens moram no `campaign`, porque quem lê é o
	// mestre e não o programa.
	name, descriptionText, errs := rules.ValidateText(rawName, &rawDescription)
	if len(errs) > 0 {
		v, readErr := s.LoadOne(r.Context(), who.ID, who.IsAdmin, id, "config")
		if readErr != nil {
			http.Error(w, readErr.Error(), http.StatusInternalServerError)
			return
		}
		// O que a pessoa digitou vence o que está no banco: ela está olhando
		// para o próprio texto, e devolver o antigo apagaria a edição dela.
		v.Name, v.Description = rawName, rawDescription
		for field, sentences := range errs {
			v.Errors[field] = sentences
		}
		s.writeOnePage(w, r, http.StatusUnprocessableEntity, v)
		return
	}

	// A GRAVAÇÃO é uma pergunta e não um SQL montado aqui: cena que compõe SQL é
	// cena com o banco dentro. O hospedeiro sabe que a coluna se chama
	// `description`, que vazio é NULL e que a linha tem um `updatedAt` a tocar;
	// a cena sabe que o mestre renomeou a mesa.
	if err := s.life.Rename(r.Context(), who, id, name, descriptionText); err != nil {
		refuse(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/campanhas/%d?tab=config", id), http.StatusSeeOther)
}

// handleDelete apaga a crônica e devolve ao livro.
func (s Scene) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	// A TRAVA e a ORDEM são do caso de uso: esquecer o estado em memória das
	// sessões tem de acontecer ANTES de a linha sumir, e essa sequência morava
	// aqui entre dois comentários. Uma invariante que depende de quem chama
	// lembrar dela se perde na segunda vez (ALE-359).
	if err := s.life.Delete(r.Context(), who, id); err != nil {
		refuse(w, err)
		return
	}
	http.Redirect(w, r, "/campanhas", http.StatusSeeOther)
}

// handleToggleRule liga ou desliga UMA regra opcional e devolve só o
// painel dela.
//
// Remendo e não navegação, e essa é a diferença desta ação para as outras duas:
// alternar um interruptor no meio de uma lista de ajustes e recarregar a página
// perderia a posição de quem está lendo. Excluir e salvar LEVAM embora a
// página, então lá o formulário de verdade é o certo.
func (s Scene) handleToggleRule(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	// A TRAVA VEM ANTES DO ESCRITOR DE SSE, e a ordem é o caso inteiro: o
	// `NewSSE` escreve o cabeçalho na hora em que existe, e depois disso o
	// status não muda mais — um `http.Error` depois dele sai como 200 com o
	// texto no corpo do fluxo. Medido: com a recusa depois, o jogador recebia
	// 200 e o guarda que exige 403 reprovava.
	//
	// Perguntar aqui NÃO é uma segunda opinião: é o mesmo `Access` que o caso de
	// uso pergunta, e ele continua perguntando lá — o que muda é só o INSTANTE,
	// porque esta rota perde o direito de responder quando o fluxo abre.
	if _, err := s.access.OwnedCampaign(r.Context(), who, id); err != nil {
		refuse(w, err)
		return
	}
	rule := chi.URLParam(r, "regra")
	sse := datastar.NewSSE(w, r)

	current := s.life.IgnoredRules(r.Context(), id)
	var desired []string
	if slices.Contains(current, rule) {
		// Estava DESLIGADA: religar é tirá-la do conjunto de exceções.
		for _, x := range current {
			if x != rule {
				desired = append(desired, x)
			}
		}
	} else {
		desired = append(append([]string{}, current...), rule)
	}
	// A validação é a MESMA da rota JSON: regra que o motor não conhece é
	// recusada mesmo vindo de um caminho de tela.
	normalized, msg := rules.NormalizeIgnoredRules(desired)
	if msg != "" {
		_ = sse.MarshalAndPatchSignals(map[string]string{"rule_error": msg})
		return
	}
	// A carga muda a CONTA de cada ficha da campanha sem tocar na linha dela, como a regra da mesa: o
	// carimbo é o que faz a ficha aberta na Mesa se reler, e ele sai no mesmo commit que a regra.
	if err := s.deps.GestureTx().Do(r.Context(), "ligar a regra opcional", func(ctx context.Context) error {
		if err := s.life.SaveIgnoredRules(ctx, who, id, normalized); err != nil {
			return err
		}
		if err := s.wakeTableSheets(ctx, id); err != nil {
			return err
		}
		return nil
	}); err != nil {
		_ = sse.MarshalAndPatchSignals(map[string]string{"rule_error": ui.NoticeInternal})
		return
	}

	v, err := s.LoadOne(r.Context(), who.ID, who.IsAdmin, id, "regras")
	if err != nil {
		_ = sse.MarshalAndPatchSignals(map[string]string{"rule_error": ui.NoticeInternal})
		return
	}
	fragment, err := ui.RenderFragment(r.Context(), rulesPanel(v))
	if err != nil {
		_ = sse.MarshalAndPatchSignals(map[string]string{"rule_error": ui.NoticeInternal})
		return
	}
	_ = sse.PatchElements(fragment)
	_ = sse.MarshalAndPatchSignals(map[string]string{"rule_error": ""})
}

// requesterOf resolve o id da campanha e diz QUEM está pedindo.
//
// As três ações desta aba são de mestre, e quem trava é o CASO DE USO: esta
// função não autoriza nada.
//
// Ela TINHA a trava, e a trava era uma segunda opinião: comparava o id do dono
// com o de quem pede, sem a condição do administrador que o
// `Access.OwnedCampaign` tem. O efeito era a cena MOSTRAR a aba de configuração
// ao admin — porque o papel dele é `gm` em qualquer mesa — e devolver 403 quando
// ele salvava. Duas cópias de uma regra de autorização divergem em silêncio
// (ALE-348).
func (s Scene) requesterOf(w http.ResponseWriter, r *http.Request) (int64, app.Caller, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return 0, app.Caller{}, false
	}
	return id, app.Caller{ID: s.deps.CurrentUserID(r), IsAdmin: s.deps.RequesterIsAdmin(r)}, true
}

// refuse traduz a recusa TIPADA do caso de uso no número que o navegador
// entende, e na frase que o mestre lê.
//
// A tradução mora aqui porque ela é do TRANSPORTE: o `app/` não conhece HTTP, e
// é isso que o deixa ser chamado de outro lugar.
func refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, app.ErrNotFound):
		http.Error(w, "Campanha não encontrada", http.StatusNotFound)
	case errors.Is(err, app.ErrForbidden):
		http.Error(w, "Só quem mestra pode mudar a crônica.", http.StatusForbidden)
	default:
		httpio.RecordCause(w, err)
		http.Error(w, ui.NoticeInternal, http.StatusInternalServerError)
	}
}

// ── o ACERVO DE LUGARES ──────────────────────────────────────────────────────

// handleNewPlace abre o lugar e LEVA para ele.
//
// Levar direto é a decisão: quem clicou em "Novo lugar" e digitou um nome quer
// montar a cena, não voltar para a lista e clicar de novo no que acabou de
// criar. É a mesma leitura do "reabrir" do acervo da Mesa, que também leva para
// onde a cena está.
//
// Nome REPETIDO leva ao lugar que já existe, e é o `NewPlace` que decide: o nome
// é a identidade do lugar dentro da campanha. A tela avisa disso antes, no
// diálogo — a surpresa seria descobrir depois de montar meia cripta.
func (s Scene) handleNewPlace(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	if _, err := s.access.OwnedCampaign(r.Context(), who, id); err != nil {
		refuse(w, err)
		return
	}
	place, err := s.places.NewPlace(r.Context(), id, r.PostFormValue("name"), r.PostFormValue("ground"))
	placeID := place.ID
	if err != nil {
		// A RECUSA volta para a aba com a frase no campo, e não numa página de
		// erro: o que ela diz ("dê um nome ao lugar") é sobre o que a pessoa
		// acabou de digitar, e uma tela de erro a faria digitar tudo de novo.
		s.redrawPlacesWithError(w, r, id, err)
		return
	}
	http.Redirect(w, r, routes.PlaceDraft(id, placeID), http.StatusSeeOther)
}

// handleRemovePlace tira o lugar do acervo e VOLTA para a lista.
//
// Volta e não leva a lugar nenhum, ao contrário do criar: quem apaga está
// limpando, e limpar é um gesto que se repete — devolver a lista é devolver a
// pessoa ao trabalho dela.
func (s Scene) handleRemovePlace(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	if _, err := s.access.OwnedCampaign(r.Context(), who, id); err != nil {
		refuse(w, err)
		return
	}
	placeID, err := strconv.ParseInt(chi.URLParam(r, "placeId"), 10, 64)
	if err != nil {
		http.Error(w, "id de lugar inválido", http.StatusBadRequest)
		return
	}
	if err := s.places.RemovePlace(r.Context(), id, placeID); err != nil {
		s.redrawPlacesWithError(w, r, id, err)
		return
	}
	http.Redirect(w, r, routes.CampaignTab(id, "lugares"), http.StatusSeeOther)
}

// redrawPlacesWithError redesenha a aba com a recusa no campo do nome.
//
// A view é montada DE NOVO em vez de remendada porque estes dois gestos são
// formulários de verdade — eles levam a página embora quando dão certo, e a
// recusa tem de devolver uma página inteira.
func (s Scene) redrawPlacesWithError(w http.ResponseWriter, r *http.Request, id int64, refusal error) {
	v, err := s.LoadOne(r.Context(), s.deps.CurrentUserID(r), s.deps.RequesterIsAdmin(r), id, "lugares")
	if err != nil {
		httpio.RecordCause(w, err)
		http.Error(w, ui.NoticeInternal, http.StatusInternalServerError)
		return
	}
	v.Errors["place"] = []string{refusal.Error()}
	s.writeOnePage(w, r, http.StatusUnprocessableEntity, v)
}

func (s Scene) writeOnePage(w http.ResponseWriter, r *http.Request, status int, v oneView) {
	s.deps.WritePage(w, r, status, ui.Page{
		Title:        v.Name,
		Shape:        ui.ShellDenseEdge,
		VisibleTitle: "Campanha",
		Back:         "/campanhas",
		BackLabel:    "Campanhas",
		// A barra só diz onde se está: o `<h1>` é o nome da campanha, logo abaixo.
		TitleIsNotTheHeading: true,
		// O sinal é só de INTERAÇÃO — o aviso do interruptor. Nada de estado da
		// aplicação: a aba vem da URL e o resto vem desenhado.
		Signals: "{rule_error: ''}",
	}, oneBody(v))
}
