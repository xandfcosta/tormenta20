# Registros de decisão de arquitetura

Cada arquivo aqui guarda UMA decisão: o que se decidiu, por quê, o que ela
custa e o que ficou de fora. O guia ([CLAUDE.md](../CLAUDE.md) e os de cada
pacote) carrega a REGRA, em uma linha que aponta para cá; o ADR carrega a
DECISÃO; o [APRENDIZADOS.md](../APRENDIZADOS.md) carrega o CASO que a produziu.
Por que é assim está no [0001](0001-decisoes-de-arquitetura-moram-em-adr.md).

## Quando escrever um

- O dono decidiu algo que muda como o código se organiza, e o próximo autor
  precisaria saber POR QUE para não desfazer.
- Uma candidata de revisão foi recusada por um motivo que vale guardar e que é
  de arquitetura (o motivo que é caso, e não decisão, vai para o
  APRENDIZADOS.md).
- Uma decisão antiga cai: escreve-se um ADR novo, e o antigo muda o status para
  "Substituída por NNNN". O texto do antigo não se reescreve — ele é o registro
  do que valia.

Plano, fase e roteiro não são ADR: são issue no Linear. O ADR registra o que
foi decidido, não a ordem em que se vai fazer.

## A forma

O nome é `NNNN-o-que-se-decidiu.md`, numerado em sequência, sem reaproveitar
número. O corpo:

```markdown
# NNNN — O que se decidiu, numa frase

- **Status:** Proposta | Aceita | Recusada | Substituída por NNNN
- **Data:** AAAA-MM-DD

## Contexto
O problema e as forças em jogo, medidas quando houver medida.

## Decisão
O que vale, escrito como regra.

## Consequências
O que fica mais fácil, o que fica mais caro, e onde o código ainda não segue.

## Caminhos não tomados
- **A alternativa**: por que caiu, numa linha.
```

A seção dos caminhos não tomados é obrigatória: "por que não o óbvio" é o que
impede a decisão de ser refeita por quem chegar depois achando que foi
descuido. Quando não houve alternativa séria, a seção diz isso.

O ADR é escrito em português e, como todo `.md`, sem contagem e sem citação de
issue: o número envelhece, e a issue some.

Para ver os que existem, `ls adr/`.
