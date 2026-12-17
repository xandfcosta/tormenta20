# 0001 — As decisões de arquitetura moram em ADR, e o guia só aponta

- **Status:** Aceita
- **Data:** 2026-12-17

## Contexto

O `CLAUDE.md` carrega três coisas misturadas: regras de trabalho (o fluxo do
escopo, os commits, o idioma), princípios de produto ("o sistema informa, o
mestre decide") e decisões contadas com o caminho que não se tomou (os guardas
de idioma apagados, o limite de linhas por função que saiu, a rota em
português, o teste oposto cortado). As decisões são o que mais engorda o
arquivo, e o arquivo é lido inteiro em toda sessão.

A regra antiga já tirava o CASO do guia e o mandava ao APRENDIZADOS.md, mas a
DECISÃO ficava: sem o porquê, a regra lê como arbitrária e o próximo autor a
derruba. Então o porquê ficava no guia, e o guia só crescia.

## Decisão

- A **regra** mora no guia que a possui, em uma linha, com o gatilho (o que
  fazer, e quando) e o apontador para o ADR.
- A **decisão** mora em `adr/`: o contexto, o que se decidiu, o que custa e os
  caminhos não tomados. A forma está no [README](README.md).
- O **caso** (o episódio que ensinou) continua no
  [APRENDIZADOS.md](../APRENDIZADOS.md).
- O princípio de produto que se lê antes de toda fatia fica no guia, inteiro:
  ele é regra que se aplica a cada proposta, e não registro do passado.

## Consequências

- O guia encolhe sem perder o porquê: quem precisa dele segue o apontador.
- Decisão nova de arquitetura nasce como ADR, junto do PR que a aplica ou
  antes dele.
- O risco que a regra antiga já nomeava continua: uma lição de uma linha pode
  não disparar reconhecimento no momento em que se está dentro da armadilha. O
  conserto continua o mesmo: não é devolver a narrativa ao guia, é escrever o
  guarda que torna a lição desnecessária.
- ADR não tem guarda de forma. A releitura do `.md` tocado vale para ele como
  para qualquer guia.

## Caminhos não tomados

- **Deixar a decisão no guia**: é o que fazia o guia crescer monotonicamente,
  porque tirar história parece apagar lição.
- **Decisão no APRENDIZADOS.md**: ele guarda o caso, que é revisado e podado
  com o dono; a decisão precisa de um lugar que não se poda, e que diga quando
  foi substituída.
- **Decisão no Linear**: as issues são apagadas pelo limite do plano, e a
  citação vira ponteiro morto.
- **`docs/adr/` ou `engine-go/docs/adr/`**: o dono escolheu `adr/` na raiz.
  As decisões atravessam os pacotes, e a do `engine-go/` deixaria de fora as de
  fluxo e de produto.
