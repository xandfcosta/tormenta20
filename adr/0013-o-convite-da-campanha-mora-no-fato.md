# 0013 — O convite da campanha mora no fato que o cunhou

- **Status:** Aceita
- **Data:** 2026-12-18

## Contexto

A campanha passou a ser projetada da linha do tempo dela
([0004](0004-o-estado-do-jogo-se-projeta-dos-fatos.md)), e o token do convite
é uma coluna de `campaigns`. Refazer a campanha só dá a mesma linha se o fato
que cunha o convite levar o token. O 0004 tirou as contas do diário justamente
porque o token do convite delas não se apaga de lá.

## Decisão

**O fato `invite-rotated` leva o token**, e a campanha refeita tem o convite
que vale. O token se cunha antes do comando e entra no fato como RESULTADO,
como o id sorteado.

## Consequências

- A campanha refeita é a das tabelas, inclusive no convite, e o comando de
  sentar decide sobre ela.
- O diário guarda todo token que a campanha já teve. Um token velho não abre
  nada — quem confere é o convite da campanha refeita, o último —, mas ele
  continua no banco, e o backup o leva.

## Caminhos não tomados

- **O convite fora da linha do tempo**, como as contas: a campanha refeita
  teria um buraco numa coluna dela, e o sentar teria de ler a projeção para
  decidir.
- **Só um resumo do token no fato** (um hash): o convite que a tela mostra ao
  mestre é o token, e a campanha refeita não o teria.
