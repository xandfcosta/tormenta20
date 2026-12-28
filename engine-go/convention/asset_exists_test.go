package convention

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TODO ESTÁTICO PEDIDO EXISTE NA PASTA (ALE-301).
//
// O `assets.URL` monta o endereço por CONCATENAÇÃO — `"/static/" + arquivo +
// "?v=" + digito` —, então um nome que não existe produz uma URL de aparência
// perfeita e um 404 só na hora do pedido. O modo de falhar é o pior
// desta casa: a ilha de JS não instala, a cena funciona QUASE toda (sem a
// animação, sem o leitor, sem o deslize da peça) e nada no Go acusa. O
// `go:embed static/*` é curinga e compila do mesmo jeito; o
// `TestEveryStaticAddressOnThePageIsVersioned` mede a VERSÃO no endereço e
// passaria verde sobre um 404.
//
// Ele nasceu ao renomear as quatro entradas do bundle (`cena`→`scene`,
// `leitor`→`reader`, `mesa`→`table`, `pecas-solid`→`tokens-solid`): a corrente
// tem cinco elos — fonte, chave do `vite.config.ts`, artefato commitado,
// chamada de `Asset` e o `<script src>` da cena — e nada liga um ao outro. A
// suíte de e2e inteira passa verde com um elo faltando, porque só o caso que
// exercita AQUELA ilha percebe.
var assetCall = regexp.MustCompile(`Asset\("([^"]+)"\)`)

func TestEveryAssetAskedForExists(t *testing.T) {
	t.Parallel()
	staticDir := filepath.Join("..", "serve", "web", "assets", "static")
	if _, err := os.Stat(staticDir); err != nil {
		t.Fatalf("a pasta dos estáticos não está em %s: %v", staticDir, err)
	}

	asked := map[string][]string{}
	for _, source := range writtenTexts(t, "*.go", "*.templ") {
		for _, m := range assetCall.FindAllStringSubmatch(source.text, -1) {
			asked[m[1]] = append(asked[m[1]], source.path)
		}
	}

	// O DENOMINADOR, porque "nenhum pedido quebrado" e "nenhum pedido achado"
	// são a mesma cor no terminal. O piso é folgado de propósito.
	if len(asked) < 5 {
		t.Fatalf("a varredura achou só %d estáticos pedidos: o padrão parou de casar", len(asked))
	}

	var missing []string
	for name, where := range asked {
		if _, err := os.Stat(filepath.Join(staticDir, name)); err != nil {
			sort.Strings(where)
			missing = append(missing, name+" — pedido em "+strings.Join(where, ", "))
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("estático pedido que NÃO existe em serve/web/assets/static — %d de %d:\n  %s\n"+
			"O endereço sai montado do mesmo jeito e o navegador leva 404: a ilha de JS não "+
			"instala e a cena funciona quase toda, em silêncio. Se o nome mudou, mude os CINCO "+
			"elos — fonte, `vite.config.ts`, artefato, `Asset(…)` e o `<script src>` — e "+
			"rode `scripts/build-js.sh` ANTES de tirar o artefato velho.",
			len(missing), len(asked), strings.Join(missing, "\n  "))
	}
	t.Logf("estáticos pedidos: %d, %d sem arquivo", len(asked), len(missing))
}
