# 0009 — A rota é em português, exceto a sonda de saúde e os estáticos

- **Status:** Aceita
- **Data:** registrada em 2026-12-17, a partir do `CLAUDE.md`; a decisão é anterior

## Contexto

A regra de idioma passa a linha entre o que o compilador consome (inglês) e o
que uma pessoa consome (português). A fronteira — tabela, coluna, campo JSON,
evento SSE — é identificador e fica em inglês. A rota é fronteira também, mas é
a única parte dela que o cliente VÊ: está na barra de endereço, no link
compartilhado, no histórico.

## Decisão

A rota fica em **português** (`/campanhas/{campanha}/sessoes/{sessao}`),
por decisão do dono. Duas exceções ficam em inglês: `/health` e `/static/*`,
porque são a sonda de saúde e a pasta dos estáticos, convenção que ferramenta
de fora reconhece.

## Consequências

- O parâmetro da rota segue a rota (`{poder}`, `{campanha}`), e o código que o
  lê o chama pelo nome português da rota.
- O resto da fronteira continua em inglês.

## Caminhos não tomados

- **Rota em inglês, como o resto da fronteira**: a pessoa leria inglês na barra
  de endereço de um app todo em português.
- **`/saude` e `/estaticos`**: ferramenta de fora procura os nomes
  convencionais.
