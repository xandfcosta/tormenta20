import { expect, type Page } from '@playwright/test'
import { boxOf, dragBy, headOf, moduleOf } from './support/desk'
import { sendGesture } from './support/gesture'
import { setTheTable, test } from './support/table'

/**
 * A MESA INFINITA do mestre (ver GLOSSARY): os módulos se movem, mudam de tamanho e voltam, e a mesa anda e muda de
 * zoom sem tomar os gestos do tabuleiro.
 *
 * E2E porque tudo aqui é ponteiro e caixa pintada, e porque o arranjo tem de sobreviver ao remendo do servidor e a
 * uma página recarregada.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })

/** Onde a Fila está em relação ao Tabuleiro: a mesa anda sozinha para manter a cabeça de quem foi solto à vista. */
async function queueFromBoard(page: Page): Promise<{ x: number; y: number }> {
  const [queue, board] = [await boxOf(moduleOf(page, 'Fila')), await boxOf(moduleOf(page, 'Tabuleiro'))]
  return { x: Math.round(queue.x - board.x), y: Math.round(queue.y - board.y) }
}

const zoomOf = (page: Page) => page.getByRole('button', { name: /^Zoom da mesa/ })

test('mover a Fila pela aba dura até recarregar, aguenta o remendo e volta com desfazer', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 } })
  const board = await boxOf(moduleOf(page, 'Tabuleiro'))
  expect((await queueFromBoard(page)).x, 'a mesa não abriu com a Fila à esquerda do Tabuleiro').toBeLessThan(0)

  // Do outro lado do Tabuleiro: solta no meio dele, a vaga mais perto seria a de onde ela saiu.
  await dragBy(page, headOf(page, 'Fila'), board.width, 0)
  const moved = await queueFromBoard(page)
  expect(moved.x, 'a Fila não foi para o outro lado, ou ficou por cima do Tabuleiro').toBeGreaterThanOrEqual(Math.floor(board.width))

  // O REMENDO do servidor redesenha a Fila por dentro, e o lugar dela não é dele.
  await sendGesture(page, `${table}/iniciativa/adicionar`, { new_name: 'Lobo do E2E', new_initiative: 3, new_hp: 5, new_type: 'npc' })
  await expect(moduleOf(page, 'Fila').getByText('Lobo do E2E').first()).toBeVisible()
  expect(await queueFromBoard(page)).toEqual(moved)

  await page.reload()
  expect(await queueFromBoard(page), 'o arranjo não foi guardado').toEqual(moved)

  await dragBy(page, headOf(page, 'Fila'), 0, 132)
  expect((await queueFromBoard(page)).y - moved.y).toBe(132)
  await page.getByRole('button', { name: 'Desfazer' }).click()
  expect(await queueFromBoard(page), 'desfazer não devolveu o lugar').toEqual(moved)
})

test('mudar o tamanho empurra o vizinho, e as setas fazem o mesmo na alça', async ({ page, table }) => {
  await setTheTable(page, table)
  const [queue, board] = [moduleOf(page, 'Fila'), moduleOf(page, 'Tabuleiro')]
  const [before, neighbour] = [await boxOf(queue), await boxOf(board)]
  const [corner, zoom] = [await boxOf(board.locator('.ds-desk-size')), await boxOf(page.getByRole('group', { name: 'Vista da mesa' }))]
  const free = corner.x >= zoom.x + zoom.width || corner.y >= zoom.y + zoom.height
  expect(free, 'o controle de zoom cobre o canto que redimensiona o Tabuleiro').toBe(true)
  await dragBy(page, queue.locator('.ds-desk-size'), 132, 0, { x: 8, y: 8 })
  expect((await boxOf(queue)).width - before.width).toBeCloseTo(132, 0)
  expect((await boxOf(board)).x - neighbour.x, 'o vizinho não abriu espaço').toBeCloseTo(132, 0)

  await queue.getByRole('button', { name: /^Mover Fila/ }).focus()
  await page.keyboard.press('Shift+ArrowLeft')
  expect((await boxOf(queue)).width - before.width).toBeCloseTo(88, 0)
  await page.keyboard.press('Control+z')
  expect((await boxOf(queue)).width - before.width, 'Ctrl+Z não desfez').toBeCloseTo(132, 0)

  // Pela seta, a Fila PULA o Tabuleiro: na vaga mais perto ela voltaria sempre para onde estava.
  await page.keyboard.press('ArrowRight')
  expect((await queueFromBoard(page)).x, 'a seta não levou a Fila para o outro lado').toBeGreaterThan(0)
})

test('o gesto é de quem está debaixo do ponteiro: o mapa anda sozinho, e a mesa anda no vão', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true })
  const board = moduleOf(page, 'Tabuleiro')
  const square = () => page.evaluate(() => getComputedStyle(document.querySelector('.board-scene') as Element).getPropertyValue('--quadrado'))
  const start = await boxOf(board)
  const wasSquare = await square()

  await page.mouse.move(start.x + 400, start.y + 300)
  await page.keyboard.down('Control')
  await page.mouse.wheel(0, -100)
  await page.keyboard.up('Control')
  await expect.poll(square, { message: 'o zoom em cima do mapa não foi do mapa' }).not.toBe(wasSquare)
  expect(await boxOf(board), 'o zoom do mapa mexeu na mesa').toEqual(start)

  // A CABEÇA do módulo é da mesa, e a roda anda a mesa. A espera é a do gesto anterior: a inércia dele ainda é do mapa.
  await page.waitForTimeout(300)
  await page.mouse.move(start.x + 200, start.y + 16)
  await page.mouse.wheel(0, 120)
  await expect.poll(async () => (await boxOf(board)).y - start.y).toBeCloseTo(-120, 0)
  await page.waitForTimeout(300)
  const at = await boxOf(board)
  await page.mouse.move(at.x + 200, at.y + 200)
  await page.keyboard.down('Space')
  await page.mouse.down()
  await page.mouse.move(at.x + 260, at.y + 240, { steps: 4 })
  await page.mouse.up()
  await page.keyboard.up('Space')
  const panned = await boxOf(board)
  expect([panned.x - at.x, panned.y - at.y], 'Espaço e arrastar não andou a mesa por cima do mapa').toEqual([60, 40])

  await zoomOf(page).hover()
  await page.getByRole('button', { name: 'Afastar a mesa' }).click()
  await expect(zoomOf(page)).not.toHaveText('100%')
  await page.getByRole('button', { name: 'Ver a mesa toda' }).click()
  const [all, view] = [await boxOf(board), await boxOf(page.locator('[data-desk]'))]
  expect(all.x).toBeGreaterThanOrEqual(view.x)
  expect(all.x + all.width).toBeLessThanOrEqual(view.x + view.width + 1)
  await zoomOf(page).click()
  await expect(zoomOf(page)).toHaveText('100%')
})

test('as notificações vão para a mesa como módulo, e o sino leva até elas', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true, inTurn: true })
  const bell = page.getByRole('button', { name: /^Notificações:/ })
  await bell.click()
  await page.getByRole('button', { name: 'Pôr na mesa: Notificações' }).click()
  const inbox = moduleOf(page, 'Notificações')
  await expect(inbox.getByText('Nada esperando você.')).toBeVisible()

  await page.reload()
  await expect(inbox.getByText('Nada esperando você.'), 'o módulo não voltou com a página').toBeVisible()
  await headOf(page, 'Notificações').hover()
  await page.mouse.wheel(3000, 0)
  await expect(inbox).not.toBeInViewport()
  await bell.click()
  await expect(inbox, 'o sino não levou até o módulo').toBeInViewport()

  await inbox.getByRole('button', { name: 'Tirar da mesa: Notificações' }).click()
  await expect(headOf(page, 'Notificações')).toBeHidden()
  await bell.click()
  await expect(page.getByText('Nada esperando você.'), 'o painel do sino não voltou').toBeVisible()
})

test('no celular não há mesa infinita: a Fila e o Tabuleiro seguem na barra de baixo', async ({ page, table }) => {
  await setTheTable(page, table)
  // SEM recarregar: o que a mesa escreveu nas caixas não pode sobrar quando a janela encolhe.
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(page.locator('.ds-desk-head').first()).toBeHidden()
  await expect(zoomOf(page)).toBeHidden()
  await page.getByRole('navigation', { name: 'Superfícies do mestre' }).getByRole('button', { name: 'Fila' }).click()
  const queue = await boxOf(page.locator('[data-module="queue"]'))
  expect(queue.width).toBe(390)
})

test('pôr um módulo na mesa cheia afasta a vista até caberem o mapa e ele', async ({ page, table }) => {
  await setTheTable(page, table)
  const desk = await boxOf(page.locator('[data-desk]'))
  await page.getByRole('button', { name: 'Bestiário', exact: true }).click()
  await moduleOf(page, 'Bestiário').getByRole('button', { name: 'Pôr na mesa: Bestiário' }).click()
  for (const name of ['Bestiário', 'Tabuleiro']) {
    const box = await boxOf(moduleOf(page, name))
    const inside = box.x >= desk.x - 1 && box.y >= desk.y - 1 && box.x + box.width <= desk.x + desk.width + 1 && box.y + box.height <= desk.y + desk.height + 1
    expect(inside, `${name} ficou fora da vista: ${JSON.stringify(box)} em ${JSON.stringify(desk)}`).toBe(true)
  }
})
