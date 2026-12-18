# 0012 — A conta apagada fica marcada, e as campanhas dela passam a quem apagou

- **Status:** Aceita
- **Data:** 2026-12-18

## Contexto

Apagar uma conta tirava a linha de `users`, e a chave estrangeira levava
junto, em cascata, os personagens dela — inclusive os que estavam sentados nas
campanhas de outros mestres. As campanhas que a conta mestrava passavam ao
administrador por um UPDATE em lote, fora da linha do tempo delas.

## Decisão

1. **Apagar MARCA a conta** (`deleted_accounts`), e não tira a linha. A conta
   marcada não entra (`ActiveUserByEmail`, `ActiveUserByID`), e os
   personagens dela continuam nas campanhas.
2. **O e-mail continua tomado**: a conta marcada não libera o endereço para
   outro cadastro.
3. **O administrador restaura** a conta (`accounts.Commands.Restore`), e ela
   volta a entrar com as fichas que tinha.
4. **As campanhas da conta passam a quem apagou**, uma por uma, com o fato
   `campaign-handed-over` na linha do tempo de cada uma, no mesmo comando que
   marca a conta. Restaurar não as devolve: o que a mesa fez com elas desde
   então é de quem as recebeu.

## Consequências

- Nenhum personagem some porque a conta de quem o criou saiu.
- A conta marcada ocupa o e-mail para sempre, até ser restaurada; não há
  apagar definitivo pela tela.
- A conta não conhece a campanha: o comando de apagar recebe a passagem por
  injeção (`accounts.CampaignsHandOver`), e quem grava o fato é a campanha.

## Caminhos não tomados

- **Apagar de verdade, com os personagens**: tiraria fichas das campanhas de
  outros mestres, que não decidiram nada.
- **Liberar o e-mail**: um cadastro novo com o mesmo endereço disputaria a
  conta restaurada.
- **A coluna `deletedAt` em `users`**: o gerador de consultas não propaga
  `ADD COLUMN` entre migrações, e a tabela à parte deixa a marca e o autor
  juntos.
- **Devolver as campanhas ao restaurar**: tiraria a campanha de quem a mestrou
  desde então.
