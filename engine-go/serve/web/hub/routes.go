package hub

import (
	"net/http"

	"t20engine/serve/web/ds"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"
)

// As rotas do HUB (ALE-231). Atrás de `requireAuth`: o menu principal é de quem
// entrou, e quem não entrou é mandado à porta pelo próprio middleware.

// Routes monta o hub no roteador de quem o hospeda.
//
// Os endereços moram AQUI (ALE-278): a cena é a dona do que ela atende.
func Routes(r chi.Router, s Scene) {
	r.Get("/", s.handleHub)
	r.Post("/sair", s.handleHubSignOut)
	r.Post("/convites", s.handleHubInvite)
}

func (s Scene) handleHub(w http.ResponseWriter, r *http.Request) {
	view, err := s.loadHub(r.Context(), s.deps.CurrentViewer(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	view.ColorMode = ui.ColorModeOf(r)
	s.deps.WritePage(w, r, http.StatusOK, ui.Page{
		Title: "Tormenta 20",
		Shape: ui.ShellTitled,
		// Sem `data-voltar`: o Hub é a cena raiz e o Esc não tem para onde ir.
	}, hub(view))
}

// handleHubSignOut apaga os cookies da conta e devolve à porta.
//
// POST e não GET, e isso é a regra de CSRF desta migração inteira: o cookie é
// `SameSite=Lax`, e Lax NÃO manda cookie em POST cross-site — então formulário
// autenticado está protegido pela política do cookie, sem token. O que Lax
// permite é navegação de topo por GET, e é por isso que nenhuma ação com efeito
// pode viver num GET. Um `<a href="/sair">` seria dispensável por qualquer
// imagem de terceiro.
func (s Scene) handleHubSignOut(w http.ResponseWriter, r *http.Request) {
	for _, expired := range s.deps.SignOutCookies() {
		http.SetCookie(w, expired)
	}
	http.Redirect(w, r, "/entrar", http.StatusSeeOther)
}

// handleHubInvite cunha o link de conta, derrubando o anterior, e devolve o remendo com ele.
func (s Scene) handleHubInvite(w http.ResponseWriter, r *http.Request) {
	sse := datastar.NewSSE(w, r)
	if !s.deps.CurrentViewer(r).IsAdmin {
		// A tela não oferece o botão para quem não é admin, mas a trava é aqui:
		// a UI decide o que MOSTRAR, o servidor decide o que ACONTECE.
		_ = sse.MarshalAndPatchSignals(map[string]string{"error": "Só quem administra pode convidar."})
		return
	}
	invite, err := s.accounts.RotateInvite(r.Context(), s.deps.CurrentViewer(r).ID)
	if err != nil {
		_ = sse.MarshalAndPatchSignals(map[string]string{"error": internalNotice})
		return
	}
	// Só o CAMINHO: quem prefixa a origem é o navegador. Ver `ds.InviteLink`.
	fragment, err := ui.RenderFragment(r.Context(), ds.InviteLink(routes.AccountInvite(invite.Token)))
	if err != nil {
		_ = sse.MarshalAndPatchSignals(map[string]string{"error": internalNotice})
		return
	}
	_ = sse.PatchElements(fragment)
}

// internalNotice é a frase que a pessoa lê quando algo do servidor falhou.
//
// CÓPIA da porta de entrada, e consciente: é texto de tela, e cada cena é dona
// do que ela escreve. Uma constante compartilhada obrigaria as duas a mudarem
// juntas para sempre por causa de uma frase de dez palavras.
const internalNotice = "Não consegui completar agora. Tente de novo."
