# 0010 — O idioma se confere no olho, na revisão, e não tem guarda

- **Status:** Aceita
- **Data:** registrada em 2026-12-17, a partir do `CLAUDE.md`; a decisão é anterior

## Contexto

Houve guardas de idioma para declaração de topo, nome local, nome de teste e
nome de arquivo. Os três primeiros perguntavam "esta palavra está numa lista de
palavras portuguesas que eu conheço?", e a resposta era não para quase toda
palavra portuguesa que ainda não tinha mordido alguém. O de nome de arquivo
invertia o erro: como lista de PERMITIDOS, reprovava toda palavra INGLESA que
ele ainda não conhecesse, e cada uma custava uma linha numa lista que ninguém
lia.

## Decisão

Os guardas de idioma foram apagados, por decisão do dono. A regra continua
valendo inteira — identificador em inglês, texto que uma pessoa lê em
português —; o que mudou é quem a cobra. Ela se confere no OLHO, na revisão,
como a composição de uma tela: a máquina julga LIMIAR e LIGAÇÃO, e "isto é
português?" não é nenhum dos dois.

## Consequências

- A revisão de fim de escopo olha os nomes novos e os renomeados no caminho.
- Nenhuma lista de palavras a manter.

## Caminhos não tomados

- **Lista de palavras proibidas**: subconta em silêncio — é a armadilha que "O
  instrumento mente", em [testing.md](../docs/testing.md), já nomeia —, e aqui
  sem nem ter um denominador para denunciar a subcontagem.
- **Lista de palavras permitidas**: reprova o inglês legítimo que ela ainda não
  conhece, e cresce sem ninguém ler.
