import { expect } from '@playwright/test'
import { boxOf, dragBy, headOf, moduleOf } from './support/desk'
import { setTheTable, test } from './support/table'

/**
 * AS BORDAS E BARRAS da mesa do mestre (ver GLOSSARY): o módulo fora da mesa é um ícone numa delas, abre ali ao lado
 * sem mexer no arranjo, e entra e sai arrastado ou pelo menu.
 *
 * E2E porque tudo aqui é ponteiro, caixa pintada e o que o aparelho guarda.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })

test('a Cena mora na borda: abre sem mexer no mapa, fecha com Esc e vai para a mesa', async ({ page, table }) => {
  await setTheTable(page, table)
  const [scene, icon, board] = [moduleOf(page, 'Cena'), page.getByRole('button', { name: 'Cena', exact: true }), moduleOf(page, 'Tabuleiro')]
  const before = await boxOf(board)
  expect((await boxOf(icon)).x, 'a borda direita não está à direita da mesa').toBeGreaterThan(before.x + before.width)
  await icon.click()
  await expect(scene.getByText('Fora de cena')).toBeVisible()
  await expect(scene.locator('[data-desk-size]'), 'na borda o módulo não muda de tamanho').toBeHidden()
  await expect(icon).toHaveAttribute('aria-expanded', 'true')
  expect(await boxOf(board), 'abrir a Cena mexeu no Tabuleiro').toEqual(before)

  // O REMENDO do servidor chega ao módulo aberto na borda.
  await scene.getByRole('button', { name: 'Exploração', exact: true }).click()
  await expect(scene.getByText('Cena de exploração')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(scene).toBeHidden()

  await icon.click()
  await scene.getByRole('button', { name: 'Pôr na mesa: Cena' }).click()
  await expect(icon, 'a Cena está na mesa e o ícone dela continua na borda').toBeHidden()
  await expect(scene).toBeInViewport()
})

test('tirar a Fila da mesa dá o espaço dela ao Tabuleiro, dura até recarregar e volta', async ({ page, table }) => {
  await setTheTable(page, table)
  const [queue, board, icon] = [moduleOf(page, 'Fila'), moduleOf(page, 'Tabuleiro'), page.getByRole('button', { name: 'Fila', exact: true })]
  const before = await boxOf(board)
  await queue.getByRole('button', { name: 'Tirar da mesa: Fila' }).click()
  await expect(queue).toBeHidden()
  await expect(icon).toBeVisible()
  expect((await boxOf(board)).width, 'o Tabuleiro não ganhou o espaço da Fila').toBeGreaterThan(before.width + 200)

  await page.reload()
  await expect(icon, 'a Fila voltou sozinha para a mesa').toBeVisible()
  await icon.click()
  await queue.getByRole('button', { name: 'Pôr na mesa: Fila' }).click()
  await expect.poll(() => boxOf(board), { message: 'a mesa não voltou a ser como abre' }).toEqual(before)
  await page.getByRole('button', { name: 'Desfazer' }).click()
  await expect(queue).toBeHidden()
})

test('arrastar tira o módulo da borda, prende numa barra e o põe onde foi solto', async ({ page, table }) => {
  await setTheTable(page, table)
  const icon = page.getByRole('button', { name: 'Cena', exact: true })
  const at = { x: 20, y: 20 }
  await dragBy(page, icon, -500, 300, at)
  const scene = moduleOf(page, 'Cena')
  await expect(scene, 'o ícone solto na mesa não pôs o módulo nela').toBeVisible()
  await expect(icon).toBeHidden()

  // A barra de cima abre vazia e só aparece durante o arrasto: ela começa ao lado do botão dos módulos.
  const [head, menu] = [await boxOf(headOf(page, 'Cena')), await boxOf(page.getByRole('button', { name: 'Módulos' }))]
  await dragBy(page, headOf(page, 'Cena'), menu.x + menu.width + 40 - (head.x + 90), menu.y + 12 - (head.y + 16))
  await expect(scene).toBeHidden()
  await page.reload()
  await expect(page.locator('[data-dock="top"]').getByRole('button', { name: 'Cena', exact: true }), 'a Cena não ficou na barra de cima').toBeVisible()
})

test('o sino muda de borda pelo menu, e continua contando e abrindo o painel', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true, inTurn: true })
  await page.getByRole('button', { name: 'Módulos' }).click()
  await page.getByRole('button', { name: 'Pôr Notificações na borda direita' }).click()
  const bell = page.locator('[data-dock="right"]').getByRole('button', { name: /^Notificações:/ })
  await expect(bell).toHaveAccessibleName('Notificações: nada esperando')
  await bell.click()
  await expect(page.getByText('Nada esperando você.')).toBeInViewport()
  const [panel, at] = [await boxOf(moduleOf(page, 'Notificações')), await boxOf(bell)]
  expect(Math.abs(panel.x + panel.width - at.x), 'o painel não abriu encostado na borda do sino').toBeLessThan(at.width)
  // As notificações são um módulo como os outros: abrir a Cena fecha o painel delas.
  await page.getByRole('button', { name: 'Cena', exact: true }).click()
  await expect(moduleOf(page, 'Notificações')).toBeHidden()
  await expect(bell).toHaveAttribute('aria-expanded', 'false')
  await page.keyboard.press('Escape')

  await dragBy(page, page.locator('.board-token').first(), 88, 0, { x: 20, y: 20 })
  await expect(bell, 'o pedido novo não chegou ao sino mudado de lugar').toHaveAccessibleName('Notificações: 1 esperando')
})
