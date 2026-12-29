import { expect } from '@playwright/test'
import { test } from './support/attack'
import { sendGesture } from './support/gesture'

/**
 * O CARTÃO DO ATAQUE FLUTUA na mesa do JOGADOR, no desktop, e se arrasta pela cabeça (ALE-536).
 *
 * E2E porque os dois mecanismos só existem num navegador: o gesto de ponteiro,
 * e o REMENDO do Datastar, que reescreve os atributos do cartão a cada mudança
 * e apaga o `style` onde mora a posição: quem a devolve é o observador do
 * `float-card.ts`, e sem ele o cartão voltaria ao canto no primeiro toque do
 * mestre — nenhum teste de Go veria.
 *
 * Quem olha é o jogador (`duel.player`), e o mestre julga pela API.
 */

test.describe.configure({ mode: 'default' })
test.use({ attacker: 45 })

test('o cartão do ataque flutua e se arrasta no desktop, e no celular mostra só a cabeça', async ({ page: gm, duel }) => {
  const page = duel.player
  await duel.attack()
  await page.goto(duel.table)
  const card = page.locator('#table-attack')
  await expect(card.getByText('Rascunho')).toBeVisible()
  expect(await card.evaluate((el) => getComputedStyle(el).position)).toBe('fixed')

  const head = card.locator('[data-float-handle]')
  const before = await card.boundingBox()
  const grip = await head.boundingBox()
  if (!before || !grip) throw new Error('o cartão não tem caixa')
  await page.mouse.move(grip.x + 30, grip.y + grip.height / 2)
  await page.mouse.down()
  // PARA A ESQUERDA E PARA CIMA: o cartão nasce encostado embaixo, à direita
  // (ver o `float-card.ts`), e para o outro lado ele bateria na borda da janela.
  await page.mouse.move(grip.x + 30 - 200, grip.y + grip.height / 2 - 150, { steps: 10 })
  await page.mouse.up()
  const dragged = await card.boundingBox()
  expect(Math.round((dragged?.x ?? 0) - before.x)).toBe(-200)
  expect(Math.round((dragged?.y ?? 0) - before.y)).toBe(-150)

  // NO INSTANTE DO REMENDO, e não só depois: um observador da página, posto
  // DEPOIS do do app, roda logo após o dele a cada remendo e anota onde o
  // cartão está. O remendo apaga o `style`, e o app tem de devolver o lugar ali
  // mesmo — esperar o quadro seguinte deixava a posição errada legível nesse
  // intervalo, e a CI leu. Determinístico: não depende da máquina
  // ser lenta para cair no intervalo.
  await page.evaluate(() => {
    const log: { x: number; y: number }[] = []
    ;(window as unknown as { __attackSpots: typeof log }).__attackSpots = log
    new MutationObserver(() => {
      const box = document.getElementById('table-attack')?.getBoundingClientRect()
      if (box) log.push({ x: Math.round(box.x), y: Math.round(box.y) })
    }).observe(document.body, { subtree: true, childList: true })
  })

  // O REMENDO QUE MUDA O PRÓPRIO CARTÃO: o crachá trocar é o controle de que
  // ele chegou — sem isso, "ficou no lugar" pode ser "nada foi remendado".
  expect(await sendGesture(gm, `${duel.table}/ataque/julgar/acertou`)).toBe('')
  await expect(card.getByText('Role o dano')).toBeVisible()
  const atPatch = await page.evaluate(() => (window as unknown as { __attackSpots: { x: number; y: number }[] }).__attackSpots)
  const draggedAt = { x: Math.round(dragged?.x ?? 0), y: Math.round(dragged?.y ?? 0) }
  expect(atPatch.length, 'o observador não viu remendo nenhum').toBeGreaterThan(0)
  expect(atPatch.filter((s) => s.x !== draggedAt.x || s.y !== draggedAt.y), 'no instante do remendo o cartão saiu de onde foi posto').toEqual([])
  // A POSIÇÃO, e não a caixa: o cartão muda de altura com o botão do dano.
  const spot = async () => {
    const box = await card.boundingBox()
    return { x: Math.round(box?.x ?? -1), y: Math.round(box?.y ?? -1) }
  }
  const placed = { x: Math.round(dragged?.x ?? 0), y: Math.round(dragged?.y ?? 0) }
  expect(await spot()).toEqual(placed)

  // E VOLTA para onde foi posto quando a página recarrega.
  await page.reload()
  await expect(card.getByText('Role o dano')).toBeVisible()
  expect(await spot()).toEqual(placed)

  // NO CELULAR ele fica no fluxo e mostra SÓ A CABEÇA: o corpo é um diálogo
  // que ela abre, para o cartão não comer a tela da mesa.
  await page.setViewportSize({ width: 390, height: 844 })
  expect(await card.evaluate((el) => getComputedStyle(el).position)).toBe('relative')
  const sheet = page.locator('#attack-sheet')
  await expect(sheet).toBeHidden()
  expect((await card.boundingBox())?.height ?? 0).toBeLessThan(100)
  await card.getByRole('button', { name: 'Abrir o ataque' }).click()
  await expect(sheet).toBeVisible()
  await expect(sheet.getByRole('button', { name: /^Rolar / })).toBeVisible()
})

// O RECOLHIDO DO ATAQUE vale só para aquele golpe: cada ataque é uma
// decisão nova, e nascer recolhido o faria passar despercebido (decisão do dono).
test('o ataque recolhido não deixa o próximo nascer recolhido', async ({ page: gm, duel }) => {
  await duel.attack()
  const page = duel.player
  await page.goto(duel.table)
  const card = page.locator('#table-attack')
  const body = card.locator('.ds-dialog-body')
  await expect(body).toBeVisible()
  await card.getByRole('button', { name: 'Recolher ou abrir o ataque' }).click()
  await expect(body).toBeHidden()
  // O CONTROLE: recolhido, ele continua recolhido no recarregar — é o mesmo golpe.
  await page.reload()
  await expect(card.getByText('Rascunho')).toBeVisible()
  await expect(body).toBeHidden()

  expect(await sendGesture(gm, `${duel.table}/ataque/cancelar`)).toBe('')
  await expect(card).toBeHidden()
  await duel.attack()
  await page.goto(duel.table)
  await expect(body, 'o ataque novo nasceu recolhido').toBeVisible()
})
