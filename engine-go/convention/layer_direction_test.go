package convention

import (
	"strings"
	"testing"
)

// A SETA DAS CAMADAS SÓ APONTA PARA BAIXO: `serve/` → `app/` → `domain/` + `infra/` (ADR 0017).
//
//   - **`app/` não conhece `serve/`**: um caso de uso que importasse a borda só serviria a um transporte.
//   - **`domain/` não conhece camada nenhuma, nem o banco**: a regra recebe o estado pronto e devolve o que decidiu. Uma
//     que lesse por conta própria leria dentro da transação do comando sem ninguém ver (ADR 0014). O `context` entra na
//     recusa porque toda leitura e toda gravação pede um: a função que o recebe está a uma linha de tocar o banco.
//   - **`infra/` não conhece quem a usa**: o encanamento que importasse a regra a arrastaria para todo pacote.
//
// Os testes entram: um teste do domínio que abre banco é a mesma dependência por outra porta.
func TestNoLayerImportsUpwards(t *testing.T) {
	t.Parallel()
	refused := map[string][]string{
		"app":    {"t20engine/serve/"},
		"domain": {"t20engine/serve/", "t20engine/app/", "t20engine/infra/", "database/sql", "context"},
		"infra":  {"t20engine/serve/", "t20engine/app/", "t20engine/domain/"},
	}
	for layer, targets := range refused {
		for _, source := range goSources(t, layer) {
			for _, imported := range source.file.Imports {
				path := strings.Trim(imported.Path.Value, `"`)
				for _, target := range targets {
					if path != target && (!strings.HasSuffix(target, "/") || !strings.HasPrefix(path, target)) {
						continue
					}
					t.Errorf("%s importa %q, e o %s/ não pode: a seta das camadas só aponta para baixo (ADR 0017).\n"+
						"Receba por parâmetro o dado já lido, ou declare aqui o tipo que você precisa.",
						source.path, path, layer)
				}
			}
		}
	}
}
