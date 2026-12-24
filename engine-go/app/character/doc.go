// Package character são os CASOS DE USO de um herói: nascer, e depois jogar.
//
// # Ele tem DOIS chamadores, e isso não é novidade — estava escrito na porta
//
// A `forge.Deps` já dizia, antes desta camada existir, sobre a entrada que
// criava o personagem: *"fica no hospedeiro porque criar personagem é caminho
// compartilhado: a forja é uma entrada dele, não a dona. Ela recebe CONTEXTO e
// não o `*http.Request`: pedir a requisição inteira obrigaria quem chama a ter
// uma, e o gerador da seed não tem."*
//
// A forja é uma entrada; a seed é a outra. O que faltava era o endereço.
//
// # Quatro tipos, e a linha entre eles é QUEM PEDE e QUANDO
//
// O `Births` faz nascer: a forja, a cópia para a campanha e a seed. O `Commands` é o que acontece com um herói que
// já existe — conjurar, beber, subir de nível, ligar um efeito —, e cada método é o caso de uso inteiro (ADR 0017).
// O `SeedCommands` são os gestos que só o gerador do elenco faz, e o `Boot` é o passo de subida. Eles moram no mesmo
// pacote porque dividem o AGREGADO: a linha de `characters`, os poços dela, as classes, os itens e os efeitos.
//
// # Ler, refazer e gravar a ficha moram aqui
//
// O `domain/sheet` monta o agregado e decide, sem banco (ADR 0017). A ficha (`sheet.CharacterState`) ele recebe
// daqui: das tabelas, para a tela (`Reads.Sheet`), ou da linha do tempo, para o comando (`DecideOnSheet`). Os fatos que ele
// decide se gravam aqui (`RecordDecision`), e só o `sheet_tables.go` sabe em que coluna mora cada campo dela. A mesa, o combate e a campanha usam as mesmas portas.
//
// # Por que `character` e não um `app/sheet`
//
// A ALE-344 escolheu `app/boards` no plural para não colidir com
// `domain/board`; o plural de `sheet` já é o nome da coisa, então o truque não
// serve. E a colisão seria real: MEDIDO em três arquivos que precisariam dos
// dois pacotes ao mesmo tempo — `serve/web/sheetui/deps.go`,
// `serve/api/seeder.go` e `serve/api/sheetui_scene_deps.go` —, todos os três
// obrigados a apelidar um import. O glossário fecha a escolha: *ficha* e
// *personagem* traduzem os DOIS para `character`.
//
// # E aqui a TRANSAÇÃO é do caso de uso
//
// Nascer é uma escrita só em cinco tabelas; beber uma dose é a linha do efeito,
// a baixa do item e os poços juntos. Metade gravada é uma ficha que abre
// quebrada, e o dono da transação é quem sabe onde o gesto começa e acaba. É o
// que a Mesa não pôde provar enquanto o estado dela vivia em memória e a
// gravação era assíncrona.
//
// # QUEM ALCANÇA a ficha é conferido AQUI, uma vez
//
// Todo comando recebe o `app.Caller` e passa pelo `decideOnSheet`, que recusa quem não é o dono nem o mestre da
// campanha da cópia (`sheet.Reaches`) antes de a regra decidir. A rota não confere nada: duas conferências dariam
// duas opiniões sobre quem pode.
package character
