# 0016 — O comando que cria devolve o id do que criou

- **Status:** Aceita
- **Data:** 2026-12-22

## Contexto

Os comandos que criam respondiam de formas diferentes. Abrir a campanha, abrir
a sessão e guardar o NPC devolviam o id. Gravar a regra da mesa e gravar a
melhoria da mesa devolviam só as fichas carimbadas, porque a tela não precisa
do id: depois de gravar, ela relê a aba inteira.

O preço apareceu no primeiro chamador que precisava do id. A bancada de testes
passou a montar a campanha pelos comandos e teve de reler a lista para achar a
regra nova, de dois jeitos: "a última da lista" na regra e "a que não estava
antes" na melhoria. Os dois casos adivinham uma coisa que o comando sabia e não
disse.

## Decisão

**O comando que cria devolve o id do que criou**, sempre, mesmo quando o
chamador de hoje não o usa. O comando que grava "novo ou reescrito" (o
rascunho com id vazio é novo) devolve o id nos dois casos: o que a criação deu,
ou o do rascunho reescrito.

O id vem junto do que o comando já devolvia, e não no lugar: a regra e a
melhoria da mesa devolvem o id **e** as fichas carimbadas.

## Consequências

- Quem precisa do que acabou de criar não relê a lista nem adivinha qual é o
  novo. A tela que relê a aba ignora o id.
- O id não sai de uma leitura feita depois do commit. Ele é o que o comando
  gravou, então não depende de ordem de listagem nem de outra aba ter criado
  algo no mesmo instante.
- **Onde o código ainda não segue:**
  - sentar à mesa (`campaign.Commands.Seat`) cria a cópia do personagem e não
    devolve o id dela;
  - os itens da ficha (`AddCatalogItem`, `AddCustomItem`) não devolvem o id do
    item;
  - a mesa e o tabuleiro (`AddToken`, `AddInitiativeEntry`, `OpenExtendedTest`,
    entre outros) devolvem o estado inteiro, e o novo se acha dentro dele.

  Cada um segue quando a fatia daquela superfície passar por ele.

## Caminhos não tomados

- **Devolver o id só quando um chamador precisa**: cada novo chamador abriria
  uma mudança de assinatura, e até lá teria de adivinhar o id pela leitura,
  como a bancada adivinhava.
- **Devolver o objeto criado inteiro**: o chamador que quer o objeto o lê pelo
  id, do pool de leitura (ADR 0003). O comando teria de montar uma resposta que
  a leitura já monta.
- **O chamador gerar o id e mandá-lo no rascunho**: tira do comando a decisão
  de como o id nasce (o relógio, na regra e na melhoria; o banco, no NPC), e o
  "id vazio é novo" do rascunho deixaria de funcionar.
