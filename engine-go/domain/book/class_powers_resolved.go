package book

import (
	"encoding/json"
	"fmt"
	"sync"

	"t20engine/domain/catalog"
)

// O PODER DE CLASSE É UMA COISA; A CONCESSÃO DELE É OUTRA (ALE-403).
//
// O `class-powers.json` guardava as duas na mesma linha, e por isso a regra era
// COPIADA quando mais de uma classe concedia o mesmo poder — "Aumento de
// Atributo" tinha quatorze cópias byte a byte iguais, uma por classe. Elas
// ainda não tinham divergido, e nada as impedia: é o caminho que
// `general-powers` × `origins` percorreu até ter dezenove poderes com duas
// regras (ALE-401).
//
// Agora o arquivo tem duas espécies de linha:
//
//   - o VERBETE, sem `className`, com nome, descrição, página e o que mais a
//     regra tiver;
//   - a CONCESSÃO, com `className`, o nível ou a escolha que a destrava, e um
//     `powerUid` apontando para o verbete.
//
// # Por que a resolução mora AQUI e não num lugar compartilhado
//
// Os dois consumidores que precisam dela — o `PowerCatalogs` e o
// `class_power_details` — são deste pacote. O MOTOR não precisa: nenhuma das
// nove regras duplicadas tem modificador, e o `classActiveItems` pula poder sem
// modificador antes de olhar o nome.
//
// Compartilhar com o motor exigiria uma aresta nova entre `domain/engine` e
// `domain/catalog`, que hoje não se conhecem — e ela pagaria por um problema
// que o motor não tem.
func classPowerRows() []map[string]json.RawMessage {
	raw, ok := catalog.Resource("class-powers")
	if !ok {
		return nil
	}
	var linhas []map[string]json.RawMessage
	if json.Unmarshal(raw, &linhas) != nil {
		return nil
	}

	verbetePorUid := map[string]map[string]json.RawMessage{}
	for _, linha := range linhas {
		if _, éConcessão := linha["className"]; éConcessão {
			continue
		}
		uid := textoDe(linha["uid"])
		if uid != "" {
			verbetePorUid[uid] = linha
		}
	}

	fora := make([]map[string]json.RawMessage, 0, len(linhas))
	for _, linha := range linhas {
		if _, éConcessão := linha["className"]; !éConcessão {
			continue // o verbete não é um poder POSSUÍDO por ninguém
		}
		verbete := verbetePorUid[textoDe(linha["powerUid"])]
		if verbete == nil {
			fora = append(fora, linha) // concessão que carrega a própria regra
			continue
		}
		// A concessão vence sobre o verbete: ela é quem diz o nível e a
		// PÁGINA em que aquela classe imprime o poder — cada classe repete o
		// texto do Aumento de Atributo na sua (ALE-495). A regra não tem como
		// ser sobrescrita porque a concessão não a carrega.
		juntas := make(map[string]json.RawMessage, len(verbete)+len(linha))
		for k, v := range verbete {
			juntas[k] = v
		}
		for k, v := range linha {
			juntas[k] = v
		}
		fora = append(fora, juntas)
	}
	return fora
}

// resolvedClassPowers são os poderes de classe com os apontamentos já expandidos, na ordem do arquivo, lidos
// numa struct só: cada leitor deste pacote deriva o que pergunta dela, e um campo novo não tem como chegar a
// um e faltar a outro. O catálogo é embutido e não muda, e a leitura é feita uma vez: ela custava milhares de
// alocações a cada pergunta (ALE-473). A fatia é só lida.
var resolvedClassPowers = sync.OnceValue(func() []ClassPower {
	linhas := classPowerRows()
	if linhas == nil {
		return nil
	}
	// O catálogo é embutido: uma linha que não decodifica é defeito de quem o escreveu, e calada ela levaria
	// junto todos os poderes de classe da ficha. Falha alto, na primeira página e no `go test`.
	resolved, err := json.Marshal(linhas)
	if err != nil {
		panic(fmt.Sprintf("book: os poderes de classe resolvidos não viram JSON: %v", err))
	}
	var powers []ClassPower
	if err := json.Unmarshal(resolved, &powers); err != nil {
		panic(fmt.Sprintf("book: o class-powers resolvido não cabe na book.ClassPower: %v", err))
	}
	return powers
})

func textoDe(raw json.RawMessage) string {
	if raw == nil {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}
