# 0008 — A função se divide por razão para mudar, e o arquivo tem teto de linhas

- **Status:** Aceita
- **Data:** registrada em 2026-12-17, a partir do `CLAUDE.md`; a decisão é anterior

## Contexto

O guia de estilo dizia "funções de 4 a 20 linhas". Na prática, uma tarefa que é
uma coisa só, picada em dez funções para caber no teto, obrigava quem lê a
remontar a sequência saltando pelo arquivo, e cada nome inventado no caminho
era um nome a mais que não identificava nada.

O teto de arquivo tem outra natureza: arquivo é unidade de RESPONSABILIDADE e
de conflito de merge, e não de leitura.

## Decisão

- **Uma função se divide quando tem mais de uma razão para mudar**, nunca por
  contagem de linhas. Um passo a passo linear e longo se lê de cima para baixo.
- **Extrair é certo quando o pedaço tem sentido sozinho**: outro chamador,
  outro motivo para mudar, ou um nome que explica o que o corpo não explicava.
- **Arquivo fica abaixo de 500 linhas**, com CATRACA
  (`TestNoNewFileGoesOverTheLineCeiling`): arquivo novo acima do teto reprova
  com o nome dele, e a dívida antiga mora numa linha de base que só pode
  encolher. Arquivo baselinado que encolheu sai da lista, e não sair também
  reprova.

## Consequências

- Picar por picar produz módulo raso; o teste da deleção, na revisão de fim de
  escopo, é o que pega.
- O teto de arquivo força a pergunta de responsabilidade quando o arquivo
  cresce, sem cobrar o tamanho de cada função.

## Caminhos não tomados

- **"Funções de 4 a 20 linhas"**: tirada por atrapalhar mais do que ajudava;
  cinco chamadas com nome genérico se leem pior que um passo a passo.
- **Teto de arquivo sem catraca**: a dívida antiga reprovaria tudo, ou o teto
  viraria sugestão.
