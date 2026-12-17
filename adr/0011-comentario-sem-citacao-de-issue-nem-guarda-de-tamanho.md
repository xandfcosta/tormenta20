# 0011 — O comentário não cita issue, e não há guarda de tamanho de comentário

- **Status:** Aceita
- **Data:** registrada em 2026-12-17, a partir do `CLAUDE.md`; a decisão é anterior

## Contexto

O comentário que mais paga é o do caminho não tomado, e um cabeçalho de guarda
longo se justifica assim: o que ele protege é o ESCOPO da varredura. Duas
tentações rondam esse tipo de comentário: explicar o porquê apontando para a
issue em que ele foi decidido, e limitar o tamanho do comentário.

## Decisão

- **O comentário não cita issue do Linear para explicar o porquê.** A DECISÃO
  mora no comentário (ou no ADR, se for de arquitetura); o CASO mora no
  [APRENDIZADOS.md](../APRENDIZADOS.md).
- **Não existe guarda de tamanho de comentário, e não deve existir.**

## Consequências

- Quem quer a história tem onde buscá-la, e ela deixa de custar contexto a cada
  leitura do arquivo.
- Comentário longo se julga na revisão, pela releitura, e não por limiar.

## Caminhos não tomados

- **Citar a issue**: o Linear tem limite de issues, elas são apagadas, e a
  citação vira ponteiro morto.
- **Guarda de tamanho de comentário**: reprovaria os cabeçalhos de guarda, que
  são os melhores comentários do repositório.
