import { expect, test } from '@playwright/test'
import { expectOneFocusRing } from './support/focus'
import { expectDentroDaJanela, expectNadaRolaDeLado } from './support/geometry'
import { expectNoHorizontalOverflow, VIEWPORTS } from './support/viewports'
import { tidyUp } from './support/tidy'

/**
 * A FICHA — o que só o navegador mede: LEIAUTE REAL nos seis formatos.
 *
 * O que o servidor escreve está preso em Go, que é mais barato: endereço das
 * abas, posse, degrau de nível, faixa dos vitais. Sobra para cá a geometria: no
 * celular a ficha empilha o cabeçalho, a faixa dos vitais (PV e PM, cada um com
 * −1, o número e +1) e a barra de baixo, e no desktop troca as duas últimas pela
 * coluna e pela fileira de sete abas — um controle que sai da janela não é feio,
 * é inalcançável.
 */
test.use({ storageState: '.auth/user.json' })

/** O conjurador da semente, o mesmo que o spec do Grimório usa. */
const CONJURADOR = 'Necromante Nv12 Magias'

/** O herói de mochila cheia: armadura vestida, machado e escudo nas mãos. */
const TANQUE = 'Tanque Placas Nv10'

/** O primeiro herói do elenco, pelo endereço da ficha nova. */
async function aFichaDoPrimeiro(page: import('@playwright/test').Page) {
  await page.goto('/personagens')
  const href = await page.locator('a[aria-label^="Abrir ficha de"]').first().getAttribute('href')
  const id = href?.match(/\d+/)?.[0]
  expect(id, 'não achei um herói no elenco: o resto do caso não mediria nada').toBeTruthy()
  await page.goto(`/personagens/${id}`)
  return id as string
}

test('a ficha cabe nos seis formatos, e nenhum botão do crachá sai da janela', async ({ page }) => {
  await aFichaDoPrimeiro(page)
  await expect(page.getByRole('navigation', { name: 'Seções da ficha' })).toBeVisible()

  // O CABEÇALHO e a FAIXA DOS VITAIS são o que mais aperta: retrato, nome,
  // Defesa e ⋯ numa fileira, e seis botões de vital na outra. No telefone em pé
  // é onde a conta estoura, e o `expectNoHorizontalOverflow` passa por ele.
  await expectNoHorizontalOverflow(page, VIEWPORTS)
})

/**
 * O MESMO OLHAR, EM TODA ABA — e ele caminha pela barra em vez de ter uma lista.
 *
 * Ler os `href` da barra é AMOSTRAGEM; uma lista escrita à mão é ENUMERAÇÃO, e
 * nasce incompleta na primeira vez que alguém acrescenta um painel e esquece de
 * vir aqui. Cobertura é função de onde o teste NAVEGA, não de quantas asserções
 * ele tem.
 */
test('nenhum painel da ficha transborda o telefone', async ({ page }) => {
  await aFichaDoPrimeiro(page)
  // DUAS navegações se chamam "Seções da ficha" — a fileira de abas e a barra de
  // baixo —, e a largura decide qual está desenhada. Lidas na largura do
  // desktop, são as sete abas; a barra de baixo, com cinco e o Mais, está
  // escondida e o `getByRole` não a vê.
  const addresses = await page
    .getByRole('navigation', { name: 'Seções da ficha' })
    .getByRole('link')
    .evaluateAll((links) => links.map((l) => (l as HTMLAnchorElement).href))
  expect(addresses, 'a barra de abas veio vazia: este caso não mediria nada').toHaveLength(7)

  await page.setViewportSize({ width: 390, height: 844 })
  for (const address of addresses) {
    await page.goto(address)
    await expect(page.getByRole('navigation', { name: 'Seções da ficha' })).toBeVisible()
    await expectDentroDaJanela(page)
    // AS DUAS, e a segunda não é redundância — foi medida.
    //
    // O `expectDentroDaJanela` ignora, DE PROPÓSITO, quem tem um eixo rolável
    // acima: pela definição dele, há como chegar lá. O painel da ficha rola na
    // vertical, e `overflow-y: auto` faz o navegador computar o `overflow-x`
    // como `auto` junto — então um bloco de 500px numa janela de 390 passa
    // por ele em silêncio. Provado por sabotagem: o caso ficou VERDE com o
    // bloco largo no ar, e só o `expectNadaRolaDeLado` o viu.
    await expectNadaRolaDeLado(page)

    // O CONTRASTE e o piso de texto (12px) são do `appearance.spec`, que passa
    // pelas abas da ficha registradas no `appearance_scenes.json`. Contraste é
    // cor, e a cor não muda com a largura: medi-lo de novo aqui só repetia.

    // E O ANEL DE FOCO entra no MESMO caminhar, pela terceira vez e pela mesma
    // razão: à parte ele seria enumeração.
    await expectOneFocusRing(page, `em ${address}`, 10)
  }
})

/**
 * O id de um herói, pelo NOME e pela busca da cena. O elenco é ordenado por
 * última alteração, então "o primeiro do elenco" muda conforme o spec que rodou
 * antes — buscar pelo nome é o que torna os casos abaixo independentes.
 */
async function oIdDoHeroi(page: import('@playwright/test').Page, label: string) {
  await page.goto('/personagens')
  await page.getByRole('searchbox', { name: 'Buscar personagem' }).fill(label)
  const openLink = page.getByRole('link', { name: `Abrir ficha de ${label}` })
  await expect(openLink, `a semente não tem ${label}`).toBeVisible()
  const href = await openLink.getAttribute('href')
  return href?.match(/\d+/)?.[0] as string
}

const oIdDoConjurador = (page: import('@playwright/test').Page) => oIdDoHeroi(page, CONJURADOR)

/**
 * O GRIMÓRIO ABERTO — e os dois diálogos que só existem para quem conjura.
 *
 * Sem classe conjuradora o painel é uma frase, então o caminhar pelas abas do
 * guerreiro não vê nada disto. E os diálogos justificam o navegador por conta
 * própria: o de aprender leva as ~198 magias do Capítulo 4 numa caixa que rola
 * dentro de si, que o jsdom mede como zero.
 */
test('o grimório e os diálogos de conjurar e aprender cabem no telefone', async ({ page }) => {
  const id = await oIdDoConjurador(page)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/personagens/${id}?tab=spells`)

  // O CONTROLE do painel: sem magia na tela o resto mede um grimório vazio.
  await expect(
    page.getByRole('button', { name: 'Conjurar Bola de Fogo' }),
    'o grimório do conjurador não desenhou as magias: nada abaixo mediria a fatia 6',
  ).toBeVisible()
  await expectNadaRolaDeLado(page)

  // O DENOMINADOR DE UM DIÁLOGO NÃO É COMPARATIVO: `medidos` dá o mesmo número
  // com o diálogo fechado e com ele aberto, porque o medidor descarta o nó que
  // ESCONDE A SI MESMO e não o que está debaixo de um ancestral escondido — e o
  // `<dialog>` fechado esconde a si, não aos filhos. Quem prova que o diálogo
  // abriu é o `toBeVisible` de dentro dele; o que os dois blocos abaixo
  // acrescentam é LEIAUTE REAL com a caixa no ar.

  // O DIÁLOGO DE CONJURAR é onde mora o contador de pilha e o cadeado do
  // aprimoramento fora de alcance — o Necromante é nível 12, alcança o 3º
  // círculo, e a Invisibilidade tem aprimoramento de 4º. Abre pela LINHA, e não
  // pelo Conjurar: o Necromante é mago, a Invisibilidade não está memorizada, e o
  // Conjurar dela fica trancado (p37).
  await page.locator('button.ds-action-row-open', { hasText: 'Invisibilidade' }).click()
  const cast = page.getByRole('dialog', { name: 'Invisibilidade' })
  await expect(cast.getByText(/exige o 4º círculo/)).toBeVisible()
  await expectDentroDaJanela(page)
  await expectNadaRolaDeLado(page)
  await page.keyboard.press('Escape')
  await expect(cast).toBeHidden()

  // O DIÁLOGO DE APRENDER leva o Capítulo 4 inteiro.
  await page.getByRole('button', { name: 'Aprender', exact: true }).click()
  const crate = page.getByRole('dialog', { name: 'Aprender magia' })
  await expect(crate).toBeVisible()
  await expectDentroDaJanela(page)
  await expectNadaRolaDeLado(page)
})

/**
 * O TRUQUE na tela, e o navegador é a única testemunha: a prévia do custo é uma
 * EXPRESSÃO do Datastar avaliada no cliente, e a exclusão mútua entre os
 * aprimoramentos é uma atribuição de sinal no clique. Nenhum teste de Go vê o
 * número que sai no lugar — eles veem a expressão que foi MONTADA.
 *
 * É a fatura da ALE-339 do lado da tela. O servidor passou a cobrar zero por uma
 * conjuração com truque, que é o que a p171 manda ("reduz seu custo em PM para
 * zero"), e a prévia continuava somando `base + 0` e anunciando 1 PM: os dois
 * discordando dentro do mesmo gesto, que é o defeito da ALE-319 de novo.
 *
 * Nenhum herói da semente conhece uma das catorze magias com truque, então o
 * caso aprende uma — e isso é parte do que ele prova, porque o diálogo de
 * aprender é o único caminho até lá.
 */
test('ligar o truque zera o custo na tela e apaga o aprimoramento ligado', async ({ page }) => {
  const id = await oIdDoConjurador(page)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/personagens/${id}?tab=spells`)

  try {
    await page.getByRole('button', { name: 'Aprender', exact: true }).click()
    const learn = page.getByRole('dialog', { name: 'Aprender magia' })
    await learn.getByRole('searchbox').fill('Explosão de Chamas')
    await learn.getByRole('button', { name: 'Aprender Explosão de Chamas' }).click()
    await expect(
      page.getByRole('button', { name: 'Conjurar Explosão de Chamas' }),
      'a magia com truque não entrou no grimório: não há o que medir abaixo',
    ).toBeVisible()
    await learn.getByRole('button', { name: 'Fechar' }).click()

    // Pela LINHA, e não pelo Conjurar: o Necromante é mago, a magia recém-aprendida
    // não está memorizada, e o Conjurar dela fica trancado (p37). A prévia do custo
    // não depende de conjurar.
    await page.locator('button.ds-action-row-open', { hasText: 'Explosão de Chamas' }).click()
    const cast = page.getByRole('dialog', { name: 'Explosão de Chamas' })
    // A prévia é o `<b>` do "Custo … · você tem … PM": o rodapé repete o número
    // no botão de conjurar, e um `getByText` de "N PM" casaria os dois.
    const cost = cast.locator('p', { hasText: /^Custo/ }).locator('b')
    const moreDamage = cast.getByRole('button', { name: 'Mais de Aumenta o dano em +1d6.' })
    // Pelo NOME, e não pelo primeiro: o mago tem o "Memorizada" antes dos
    // aprimoramentos, e ele também é um interruptor.
    const cantrip = cast.getByRole('switch', { name: /^Truque:/ })

    // O CONTROLE em duas medidas: o mostrador tem de MUDAR antes do que eu vim
    // medir, senão um repouso igual ao sucesso não testemunha nada (ALE-218).
    await expect(cost, 'a Explosão de Chamas é de 1º círculo: 1 PM de base').toHaveText('1 PM')
    await moreDamage.click()
    await expect(cost, 'o aprimoramento de +1 PM não entrou na prévia').toHaveText('2 PM')

    await cantrip.click()
    await expect(cost, 'o truque não zerou a prévia: a tela cobra o que o servidor não cobra (p171)').toHaveText('0 PM')
    await expect(cantrip, 'o truque não ficou ligado').toBeChecked()
    // E o aprimoramento que estava ligado tem de ter SUMIDO da escolha: a tela não
    // pode oferecer uma combinação que o servidor recusa.
    await expect(
      cast.getByText('0', { exact: true }),
      'o contador do aprimoramento comum não voltou a zero ao ligar o truque',
    ).toBeVisible()
  } finally {
    // A magia aprendida é para sempre na semente: sem esquecê-la, o próximo caso
    // que abre o grimório deste herói acha uma magia que ninguém lhe deu.
    await tidyUp('a Explosão de Chamas no grimório do conjurador', async () => {
      await page.goto(`/personagens/${id}?tab=spells`)
      const row = page.locator('button.ds-action-row-open', { hasText: 'Explosão de Chamas' })
      if ((await row.count()) === 0) return
      await row.click()
      await page.getByRole('button', { name: 'Esquecer Explosão de Chamas' }).click()
      await expect(row).toHaveCount(0, { timeout: 5000 })
    })
  }
})

/**
 * A MOCHILA ABERTA, com a ficha de um item e o catálogo do Capítulo 3.
 *
 * O caminhar pelas sete abas cobre as listas, mas nenhum dos DIÁLOGOS —
 * equipar, usar, melhorias e as ~200 linhas do catálogo. Eles justificam o
 * navegador por conta própria: são caixas que rolam dentro de si numa tela de
 * 390px.
 */
test('a mochila abre a ficha do item e o catálogo sem estourar o telefone', async ({ page }) => {
  const id = await oIdDoHeroi(page, TANQUE)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/personagens/${id}?tab=bag`)

  // O CONTROLE do painel: sem a lista das mãos desenhada, o resto mede uma
  // mochila vazia. O ⋯ da linha só existe para o que está em uso.
  await expect(
    page.getByRole('button', { name: 'Ações de Machado de batalha' }),
    'a mochila do tanque não desenhou os equipados: nada abaixo mediria a fatia 7',
  ).toBeVisible()
  await expectNadaRolaDeLado(page)

  // A FICHA DO ITEM, aberta pelo ⋯ da linha.
  await page.getByRole('button', { name: 'Ações de Machado de batalha' }).click()
  const sheet = page.getByRole('dialog', { name: 'Machado de batalha' })
  await expect(sheet).toBeVisible()
  await expect(sheet.getByRole('button', { name: 'Melhorias de Machado de batalha' })).toBeVisible()
  await expectDentroDaJanela(page)
  await expectNadaRolaDeLado(page)
  await page.keyboard.press('Escape')
  await expect(sheet).toBeHidden()

  // O CATÁLOGO leva o Capítulo 3 inteiro numa caixa que rola dentro de si.
  await page.getByRole('button', { name: 'Adicionar item' }).click()
  const catalog = page.getByRole('dialog', { name: 'Adicionar item' })
  await expect(catalog).toBeVisible()
  await expect(catalog.getByRole('button', { name: 'Adicionar Adaga' })).toBeVisible()
  await expectDentroDaJanela(page)
  await expectNadaRolaDeLado(page)
})

/**
 * NA FOLHA DO ITEM, O REMOVER FICA NA PONTA ESQUERDA DO PÉ, longe do resto.
 *
 * É o outro formato da regra do destrutivo no pé do diálogo: aqui ele é ação de
 * LADO e vem primeiro, e o Editar fecha a ponta direita. O irmão dele, no
 * `admin.spec.ts`, mede a confirmação, em que o destrutivo é a ação principal e
 * fica junto do Cancelar, à direita. Os dois juntos prendem a regra nos dois
 * sentidos.
 */
test('na folha do item, o Remover fica na ponta esquerda do pé e o Editar na direita', async ({ page }) => {
  const id = await oIdDoHeroi(page, TANQUE)
  await page.goto(`/personagens/${id}?tab=bag`)
  await page.getByRole('button', { name: 'Ações de Machado de batalha' }).click()
  const sheet = page.getByRole('dialog', { name: 'Machado de batalha' })
  await expect(sheet).toBeVisible()

  const edges = await sheet.locator('.ds-dialog-foot').evaluate((el) => {
    const box = el.getBoundingClientRect()
    const style = getComputedStyle(el)
    const edge = (name: string) => {
      const button = el.querySelector(`[aria-label="${name}"]`)
      return button ? button.getBoundingClientRect() : null
    }
    const remove = edge('Remover Machado de batalha')
    const editar = edge('Editar Machado de batalha')
    return {
      removeLeftGap: remove ? remove.left - box.left - Number.parseFloat(style.paddingLeft) : null,
      editRightGap: editar ? box.right - Number.parseFloat(style.paddingRight) - editar.right : null,
    }
  })
  expect(edges.removeLeftGap, 'a folha do Machado de batalha não desenhou o Remover').not.toBeNull()
  expect(edges.removeLeftGap, 'o Remover tem de encostar na borda esquerda do pé').toBeLessThanOrEqual(1)
  expect(edges.editRightGap, 'a folha do Machado de batalha não desenhou o Editar').not.toBeNull()
  expect(edges.editRightGap, 'o Editar tem de encostar na borda direita do pé').toBeLessThanOrEqual(1)
})

/**
 * AS QUATRO VAGAS DE MELHORIA (p164), com o material ocupando uma (p165). A
 * recusa é do servidor, e quem a prende é o teste de handler. O navegador é a
 * única testemunha da CONTA VIVA e da TRAVA: o servidor as responde em sinal a
 * cada escolha, e um pedido que não sai não deixa rastro.
 *
 * Nada é gravado: o diálogo fecha sem o Aplicar, e a semente fica como estava.
 */
test('o diálogo de melhorias trava a quinta vaga, contando o material', async ({ page }) => {
  const id = await oIdDoHeroi(page, TANQUE)
  await page.goto(`/personagens/${id}?tab=bag`)
  await page.getByRole('button', { name: 'Ações de Machado de batalha' }).click()
  await page.getByRole('button', { name: 'Melhorias de Machado de batalha' }).click()
  const dialog = page.getByRole('dialog', { name: 'Melhorias de Machado de batalha' })
  await expect(dialog).toBeVisible()
  const switches = dialog.getByRole('switch')
  const material = dialog.getByLabel('Material')

  // DO ZERO: o que a semente já pôs no machado sai, só nos sinais.
  for (const toggle of await switches.all()) {
    if (await toggle.isChecked()) await toggle.click()
  }
  await material.selectOption('')
  await expect(dialog.getByText('0 de 4 melhorias')).toBeVisible()
  await expect(dialog.getByText('Preço a mais no item: T$ 0', { exact: true })).toBeVisible()
  expect(await switches.count(), 'o machado oferece menos de cinco melhorias: a quinta vaga não seria medida').toBeGreaterThanOrEqual(5)

  for (let i = 0; i < 3; i++) await switches.nth(i).click()
  // O CONTROLE: com três, a quarta ainda liga. Sem ele, "travou" se explicaria
  // por o interruptor nascer desabilitado.
  await expect(switches.nth(3)).toBeEnabled()
  await material.selectOption({ index: 1 })
  await expect(dialog.getByText('4 de 4 melhorias')).toBeVisible()
  // Quatro melhorias (T$ 18000, p164) e o adamante numa arma (T$ 3000, p167), antes do Aplicar.
  await expect(dialog.getByText('Preço a mais no item: T$ 21000', { exact: true })).toBeVisible()
  await expect(switches.nth(3), 'com três e o material, a quarta melhoria ainda liga').toBeDisabled()
  await expect(switches.nth(0), 'a ligada travou junto, e ela precisa poder sair').toBeEnabled()

  await material.selectOption('')
  await switches.nth(3).click()
  await expect(material, 'com quatro melhorias, o material ainda escolhe').toBeDisabled()
  await page.keyboard.press('Escape')
})

/**
 * A ABA PODERES ABERTA, com o diálogo de escolher.
 *
 * O caminhar pelas sete abas mede a lista; o que ele não alcança é o DIÁLOGO,
 * que leva os ~93 poderes eletivos de uma classe numa caixa que rola dentro de
 * si — e o contador de degraus da postura, que só existe para quem tem uma.
 */
test('os poderes abrem o diálogo de escolher sem estourar o telefone', async ({ page }) => {
  const id = await oIdDoHeroi(page, TANQUE)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/personagens/${id}?tab=abilities`)

  // O CONTROLE da lista: sem poderes na tela o resto mede uma aba vazia. O nome
  // do botão leva as pendências junto ("Escolher 2 escolhas pendentes"), então
  // o casamento é pelo começo.
  const choose = page.getByRole('region', { name: 'Poderes' }).getByRole('button', { name: /^Escolher/ })
  await expect(
    choose,
    'a aba Poderes não desenhou o gesto de escolher: nada abaixo mediria a fatia 8',
  ).toBeVisible()
  await expectNadaRolaDeLado(page)

  await choose.click()
  const dialog = page.getByRole('dialog', { name: 'Escolher' })
  await expect(dialog).toBeVisible()
  // O PASSO DA CLASSE é o que leva a lista longa; o Tanque é Guerreiro.
  await dialog.getByRole('navigation', { name: 'Escolhas' }).getByRole('button', { name: /^Guerreiro \d/ }).click()
  // O `:visible` não é preciosismo: os passos são desenhados de uma vez e
  // alternados por `data-show`, então o primeiro `switch` do DOM pode ser de um
  // passo escondido — e esperar por ele é esperar para sempre.
  await expect(dialog.locator('[role="switch"]:visible').first()).toBeVisible()
  await expectDentroDaJanela(page)
  await expectNadaRolaDeLado(page)
})

/**
 * A RECUSA DEVOLVE A CHAVE. O navegador vira a chave no toque, antes de o servidor responder, e o redesenho da recusa
 * traz o mesmo HTML de antes: sem quem a devolva, a tela mostra uma escolha que a ficha não tem. O poder já escolhido
 * só se troca, então o toque nele é recusado e não muda nada na semente.
 */
test('a chave volta ao que a ficha guarda quando o gesto é recusado', async ({ page }) => {
  const id = await oIdDoHeroi(page, 'Inventor Genial Nv6')
  await page.goto(`/personagens/${id}?tab=abilities`)
  await page.getByRole('region', { name: 'Poderes' }).getByRole('button', { name: /^Escolher/ }).click()
  const dialog = page.getByRole('dialog', { name: 'Escolher' })
  await dialog.getByRole('navigation', { name: 'Escolhas' }).getByRole('button', { name: /^Inventor \d/ }).click()
  const gunsmith = dialog.getByRole('switch', { name: 'Armeiro', exact: true })
  await expect(gunsmith, 'a semente perdeu o Armeiro escolhido: o toque não seria recusado').toBeChecked()

  await gunsmith.click()
  await expect(dialog.getByText('para mudar, use Trocar').filter({ visible: true }), 'o gesto não foi recusado').toBeVisible()
  await expect(gunsmith, 'a chave ficou desligada, e a ficha ainda tem o poder').toBeChecked()
})

/**
 * O SELETOR TAMBÉM VOLTA. A lista só oferece os seis atributos, e a ficha aceita todos; a recusa aqui sai do servidor
 * porque o pedido é desviado para um atributo que não existe, e a semente fica como estava.
 */
test('o seletor do atributo volta ao que a ficha guarda quando a troca é recusada', async ({ page }) => {
  const id = await oIdDoHeroi(page, 'Inventor Genial Nv6')
  await page.goto(`/personagens/${id}?tab=expertises`)
  await page.route('**/pericias/atributo/**', (route) =>
    route.continue({ url: route.request().url().replace('/charisma?', '/sorte?') }),
  )
  await page.locator('summary', { hasText: 'Furtividade' }).click()
  const attribute = page.getByRole('combobox', { name: 'Furtividade atributo' })
  await expect(attribute, 'a Furtividade da semente não usa Destreza: a troca não mediria a volta').toHaveValue('dexterity')

  await attribute.selectOption('charisma')
  await expect(page.getByText('"sorte" não é um atributo').filter({ visible: true }), 'a troca não foi recusada').toBeVisible()
  await expect(attribute, 'o campo mostra o atributo recusado').toHaveValue('dexterity')
})

// O endereço das abas, o alias `inventory`/`equipment`, o nome inválido caindo
// na primeira, as sete abas desenhando painel e o `aria-current` na aba pedida
// NÃO têm caso aqui de propósito: nenhum usa mecanismo que só um navegador
// tenha, e todos estão presos em Go (`TestTheSheetTabAddressSurvives`,
// `TestEverySheetTabDrawsSomething`).

/**
 * O CELULAR DEITADO, e o orçamento da faixa dos vitais.
 *
 * O TETO É A FAIXA e não a lista, e isso é deliberado: ela é a peça de altura
 * VARIÁVEL compartilhada pelas sete abas — o cabeçalho e a barra de baixo têm
 * altura fixa no CSS —, então uma regra presa aqui cobre as sete sem enumerar
 * nenhuma, e a oitava aba já nasce medida.
 *
 * O TETO é ARITMÉTICA e não um número redondo: UMA fileira de alvo de toque,
 * mais o `padding` de 0,5rem em cima e embaixo (16) e a borda de cima (1), com
 * três de folga. Uma fileira e não duas porque PV e PM ficam lado a lado em
 * qualquer largura — a grade é `repeat(auto-fit, minmax(0, 1fr))`, e o mínimo
 * zero não deixa nada descer. O antigo crachá ENROLAVA de propósito em duas;
 * a faixa não precisa, e o dia em que ela enrolar é o defeito que este teto
 * pega. O alvo entra com 44, que é o controle no TOQUE (`pointer: coarse`); o
 * Chromium do e2e aponta fino e desenha 32, então o teto vale para os dois.
 * Escrito como conta para dizer de qual soma ele saiu; um número redondo some
 * no dia em que alguém precisa saber se pode mexer nele.
 *
 * Só um navegador testemunha: é LEIAUTE REAL de uma grade numa janela de 390px
 * de altura, e em jsdom tudo mede zero.
 */
test('deitado, a faixa dos vitais não come metade da tela', async ({ page }) => {
  await aFichaDoPrimeiro(page)
  // Na largura do desktop a navegação visível é a fileira de sete abas (ver o
  // caso "nenhum painel").
  const addresses = await page
    .getByRole('navigation', { name: 'Seções da ficha' })
    .getByRole('link')
    .evaluateAll((links) => links.map((l) => (l as HTMLAnchorElement).href))
  expect(addresses, 'a barra de abas veio vazia: este caso não mediria nada').toHaveLength(7)

  const TOUCH_TARGET = 44
  const STRIP_CEILING = TOUCH_TARGET + 8 + 8 + 1 + 3

  await page.setViewportSize({ width: 844, height: 390 })
  for (const address of addresses) {
    await page.goto(address)
    // A faixa não tem papel nem nome; o que a identifica na tela é o PV dela.
    const strip = page.locator('.ds-vitals')
    // `toBeVisible` ANTES de medir: uma caixa escondida devolve zero sem
    // reclamar, e um zero passaria neste teto com folga. O botão do PV de
    // dentro dela prova que é a faixa desenhada, e não um contêiner vazio.
    await expect(strip, `a faixa dos vitais sumiu em ${address}: sem ela não há medição`).toBeVisible()
    await expect(strip.getByRole('button', { name: /^PV \d+\/\d+, ajustar$/ })).toBeVisible()
    const box = await strip.boundingBox()
    expect(
      box?.height,
      `a faixa dos vitais come ${Math.round(box?.height ?? 0)}px dos 390 em ${address}`,
    ).toBeLessThanOrEqual(STRIP_CEILING)

    // E o que o corte NÃO pode custar: mexer no PV é o gesto mais frequente da
    // noite, e a faixa existe para que ele não dependa de qual aba está aberta.
    // Um passo de vital fora da janela deitado seria trocar um defeito por
    // outro.
    await expectDentroDaJanela(page)
    await expectNadaRolaDeLado(page)
  }
})
