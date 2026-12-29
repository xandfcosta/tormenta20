import { expect, test } from '@playwright/test'
import { sheetOf } from './support/characters'
import { expectDentroDaJanela, expectNadaRolaDeLado } from './support/geometry'
import { tidyUp } from './support/tidy'

/**
 * A FICHA — o que só o navegador mede: diálogos, faixa dos vitais e o que a tela mostra quando o gesto é recusado.
 * A largura de cada seção é do `appearance.spec`, que abre todas pelo registro.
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

/** O herói com mais poderes de ação, com e sem degraus. */
const PALADINO = 'Paladino Sagrado Nv11'

/** O herói de mochila cheia: armadura vestida, machado e escudo nas mãos. */
const TANQUE = 'Tanque Placas Nv10'

/**
 * O GRIMÓRIO ABERTO — e os dois diálogos que só existem para quem conjura.
 *
 * Os diálogos justificam o navegador: o de aprender leva as ~198 magias do Capítulo 4 numa caixa que rola
 * dentro de si, que o jsdom mede como zero.
 */
test('o grimório e os diálogos de conjurar e aprender cabem no telefone', async ({ page }) => {
  const address = await sheetOf(page, CONJURADOR)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`${address}?tab=spells`)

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
  const address = await sheetOf(page, CONJURADOR)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`${address}?tab=spells`)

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
      await page.goto(`${address}?tab=spells`)
      const row = page.locator('button.ds-action-row-open', { hasText: 'Explosão de Chamas' })
      if ((await row.count()) === 0) return
      await row.click()
      await page.getByRole('button', { name: 'Esquecer Explosão de Chamas' }).click()
      await expect(row).toHaveCount(0, { timeout: 5000 })
    })
  }
})

/**
 * A PRÉVIA DO DADO, e o navegador é a única testemunha: quem pergunta ao servidor é um ouvinte de sinal, que nenhum
 * teste de Go dispara. Fechar a folha tem de voltar ao dado sem escolha, ou a próxima abertura mostraria o de antes.
 */
test('o dado da magia acompanha o aprimoramento, e fechar a folha o devolve', async ({ page }) => {
  const address = await sheetOf(page, CONJURADOR)
  await page.goto(`${address}?tab=spells`)
  const row = page.locator('button.ds-action-row-open', { hasText: 'Bola de Fogo' })
  await row.click()
  const cast = page.getByRole('dialog', { name: 'Bola de Fogo' })
  await expect(cast.getByText('Rola 6d6 de fogo')).toBeVisible()
  await expect(cast.getByRole('spinbutton'), 'só a parcela que rola tem campo da mão').toHaveCount(1)

  await cast.getByRole('button', { name: /^Mais de Aumenta o dano/ }).click()
  await expect(cast.getByText('Rola 8d6 de fogo'), 'a folha não perguntou o dado do aprimoramento').toBeVisible()

  await page.keyboard.press('Escape')
  await expect(cast).toBeHidden()
  await row.click()
  await expect(cast.getByText('Rola 6d6 de fogo'), 'a folha reabriu com o dado da vez anterior').toBeVisible()
})

/**
 * A ESCOLHA RECUSADA NÃO TEM PREÇO, e não se conjura. A tela já impede as combinações de aprimoramento que o livro não aceita, e a recusa que
 * ainda se alcança é a do catalisador que não corta nada: a Queda Suave custa 1 PM, e o custo não desce disso (p226).
 */
test('o catalisador que não baixa o custo tira o preço e tranca o Conjurar', async ({ page }) => {
  const address = await sheetOf(page, CONJURADOR)
  const command = (path: string) =>
    page.evaluate(async (url) => {
      const headers = { 'Content-Type': 'application/json', 'Datastar-Request': 'true' }
      const answer = await fetch(url, { method: 'POST', headers, body: '{}' })
      if (!answer.ok) throw new Error(`${url} respondeu ${answer.status}`)
    }, `${address}${path}`)
  const row = page.locator('button.ds-action-row-open', { hasText: 'Queda Suave' })
  const cast = page.getByRole('dialog', { name: 'Queda Suave' })
  // Pelo id: a folha fechada não tem papel acessível, e o item se lê antes de abri-la.
  const pebble = page.locator('#catalyst-queda-suave option', { hasText: 'Seixo de âmbar' })
  // TRÊS magias: o mago memoriza metade das que conhece (p37), e as outras duas abrem a vaga da Queda Suave. Sem
  // memorizá-la, o Conjurar já nasceria trancado, e o caso não mediria nada.
  const learned = ['queda-suave', 'alarme', 'hipnotismo']
  await page.goto(`${address}?tab=spells`)
  let item: string | null = null

  try {
    for (const spell of learned) await command(`/magias/aprende/${spell}`)
    await command('/magias/memoriza/queda-suave')
    await command('/itens/adiciona/seixo-ambar')
    await page.goto(`${address}?tab=spells`)
    item = await pebble.getAttribute('value')
    await command(`/itens/${item}/equipa/wielded`)
    await page.goto(`${address}?tab=spells`)
    await expect(pebble, 'o seixo não foi para a mão: a recusa abaixo não teria como acontecer').toBeEnabled()

    await row.click()
    const cost = cast.locator('p', { hasText: /^Custo/ }).locator('b')
    const confirm = cast.getByRole('button', { name: 'Confirmar Queda Suave' })
    await expect(cost).toHaveText('1 PM')
    await expect(confirm, 'a magia não foi memorizada: o cadeado do mago esconderia o caso').toBeEnabled()
    await cast.getByLabel('Catalisador').selectOption(item)
    await expect(cost, 'a folha sugere um preço para o que não se pode conjurar').toHaveText('—')
    await expect(cast.getByText(/não baixa o custo/), 'a folha não diz por que o custo sumiu').toBeVisible()
    await expect(confirm).toHaveText('Conjurar')
    await expect(confirm, 'o Conjurar segue de pé numa escolha que o servidor recusa').toBeDisabled()
    await expect(cast.getByText('Conjurar gasta 1 Seixo de âmbar'), 'a folha promete gastar o que não vai').toBeHidden()

    await cast.getByLabel('Catalisador').selectOption('')
    await expect(cost, 'desfazer a escolha tem de devolver o preço').toHaveText('1 PM')
    await expect(confirm).toBeEnabled()
  } finally {
    await tidyUp('a Queda Suave e o Seixo de âmbar do conjurador', async () => {
      if (item) await command(`/itens/${item}/remover`)
      for (const spell of learned) await command(`/magias/esquece/${spell}`)
      await page.goto(`${address}?tab=spells`)
      await expect(row).toHaveCount(0)
    })
  }
})

/**
 * O USAR FECHA A FOLHA DO PODER, e só o navegador vê: aberta, ela cobre no celular a barra de PM, e o toque parece não ter
 * feito nada. O poder de degraus abre o diálogo deles, e a folha não pode ficar embaixo depois do Confirmar.
 */
test('usar um poder pela folha dele a fecha, com e sem degraus', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const address = await sheetOf(page, PALADINO)
  await page.goto(`${address}?tab=combat`)
  // O estado, e não o que se vê: a barra do celular e a coluna do desktop dizem o mesmo número.
  const expectPm = (left: number) => expect(page.locator('body')).toContainText(new RegExp(`${left}\\s*/\\s*38`))
  const open = (power: string) => page.locator('button.ds-action-row-open', { hasText: power }).first().click()

  try {
    await open('Luz Sagrada')
    await page.getByRole('dialog', { name: 'Luz Sagrada' }).getByRole('button', { name: 'Usar Luz Sagrada' }).click()
    await expect(page.locator('dialog[open]'), 'a folha ficou aberta sobre a barra de PM').toHaveCount(0)
    await expectPm(37)

    await open('Cura pelas Mãos')
    await page.getByRole('dialog', { name: 'Cura pelas Mãos' }).getByRole('button', { name: 'Usar Cura pelas Mãos' }).click()
    await expect(page.getByRole('button', { name: 'Confirmar Cura pelas Mãos' })).toBeVisible()
    await page.getByRole('button', { name: 'Confirmar Cura pelas Mãos' }).click()
    await expect(page.locator('dialog[open]'), 'a folha ficou aberta embaixo dos degraus').toHaveCount(0)
    await expectPm(36)
  } finally {
    await tidyUp('os PM do paladino', async () => {
      const raised = await page.evaluate(async (url) => {
        const headers = { 'Content-Type': 'application/json', 'Datastar-Request': 'true' }
        return (await fetch(url, { method: 'POST', headers, body: '{}' })).status
      }, `${address}/vitais/pm/2?tab=combat`)
      expect(raised).toBe(200)
      await page.reload()
      await expectPm(38)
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
  const address = await sheetOf(page, TANQUE)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`${address}?tab=bag`)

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
  const address = await sheetOf(page, TANQUE)
  await page.goto(`${address}?tab=bag`)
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
  const address = await sheetOf(page, TANQUE)
  await page.goto(`${address}?tab=bag`)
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
  const address = await sheetOf(page, TANQUE)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`${address}?tab=abilities`)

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
  const address = await sheetOf(page, 'Inventor Genial Nv6')
  await page.goto(`${address}?tab=abilities`)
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
  const address = await sheetOf(page, 'Inventor Genial Nv6')
  await page.goto(`${address}?tab=expertises`)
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
  const TOUCH_TARGET = 44
  const STRIP_CEILING = TOUCH_TARGET + 8 + 8 + 1 + 3

  // Uma seção basta: a faixa é a mesma peça nas sete, e a largura de cada uma é do `appearance.spec`.
  await page.setViewportSize({ width: 844, height: 390 })
  await page.goto(await sheetOf(page, TANQUE))
  const strip = page.locator('.ds-vitals')
  // `toBeVisible` ANTES de medir: uma caixa escondida devolve zero sem reclamar, e um zero passaria neste teto com
  // folga. O botão do PV prova que é a faixa desenhada, e não um contêiner vazio.
  await expect(strip.getByRole('button', { name: /^PV \d+\/\d+, ajustar$/ })).toBeVisible()
  const box = await strip.boundingBox()
  expect(box?.height, `a faixa dos vitais come ${Math.round(box?.height ?? 0)}px dos 390`).toBeLessThanOrEqual(STRIP_CEILING)
})
