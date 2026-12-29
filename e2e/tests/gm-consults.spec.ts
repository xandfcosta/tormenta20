import { expect, type Page } from '@playwright/test'
import { boxOf, headOf, moduleOf } from './support/desk'
import { setTheTable, test } from './support/table'

/**
 * AS CONSULTAS como módulos da mesa do mestre (ver GLOSSARY, **páginas à parte**): Grupo, Elenco, Notas, Bestiário e
 * Perigos abrem da borda, e cada um vai para outra janela e volta.
 *
 * E2E porque é o que o navegador faz: sinais de cinco páginas num documento só, e duas janelas que se falam.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })

/** O botão FECHA a janela dele, às vezes antes de o clique responder: quem prova que ele valeu é a janela sumir. */
async function goBackToDesk(apart: Page): Promise<void> {
  const back = apart.getByRole('button', { name: 'Voltar para a mesa' })
  await expect(back).toBeVisible()
  const closed = apart.waitForEvent('close')
  await back.click().catch(() => undefined)
  await closed
}

test('o Bestiário aberto na mesa filtra, abre a criatura dentro dele e a põe na fila', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Bestiário', exact: true }).click()
  const bestiary = moduleOf(page, 'Bestiário')
  // A BUSCA redesenha o painel e fecharia a criatura aberta antes de a resposta dela chegar.
  const filtered = page.waitForResponse((response) => response.url().includes('/bestiario'))
  await bestiary.getByRole('searchbox').fill('ogro')
  await filtered
  await bestiary.getByRole('link', { name: /^Ogro\b/ }).first().click()
  const sheet = bestiary.getByRole('dialog', { name: 'Ogro', exact: true })
  await expect(sheet).toBeVisible()
  const [outer, inner] = [await bestiary.boundingBox(), await sheet.boundingBox()]
  expect((inner?.width ?? 0) <= (outer?.width ?? 0), 'a criatura saiu do módulo').toBe(true)
  await sheet.getByRole('button', { name: 'Pôr 1 na fila' }).click()
  await expect(page.getByRole('button', { name: 'Abrir Ogro' })).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(sheet, 'o primeiro Esc fecha a criatura').toBeHidden()
  await expect(bestiary).toBeVisible()
})

test('as Notas têm uma caixa só: o que se digita atravessa a ida e a volta, e não viaja nos outros gestos', async ({ page, context, table }) => {
  await setTheTable(page, table)
  const icon = page.getByRole('button', { name: 'Notas', exact: true })
  await icon.click()
  const notes = moduleOf(page, 'Notas')
  const here = notes.getByRole('textbox', { name: 'Notas da sessão' })
  await here.pressSequentially('A ponte caiu.')

  // SEM esperar a pausa que salva: é nela que a troca de janela perderia a frase.
  const opening = context.waitForEvent('page')
  await notes.getByRole('button', { name: 'Abrir em outra janela: Notas' }).click()
  const apart = await opening
  const there = apart.getByRole('textbox', { name: 'Notas da sessão' })
  await expect(there).toHaveValue('A ponte caiu.')
  await icon.click()
  await expect(notes, 'as notas abriram em dois lugares').toBeHidden()

  await there.press('End')
  await there.pressSequentially(' O ogro fugiu.')
  await goBackToDesk(apart)
  await expect(here).toHaveValue('A ponte caiu. O ogro fugiu.')
  await expect(notes.getByText('Salvo', { exact: true })).toBeVisible()

  const gesture = page.waitForRequest((request) => request.url().includes('/cena/iniciar/'))
  await page.getByRole('button', { name: 'Iniciar uma cena de Exploração' }).click()
  expect((await gesture).postData(), 'o texto das notas foi junto de um gesto da mesa').not.toContain('ponte')
})

test('o Elenco vai para outra janela e volta para a mesa', async ({ page, context, table }) => {
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Elenco', exact: true }).click()
  const cast = moduleOf(page, 'Elenco')
  await cast.getByRole('button', { name: 'Pôr na mesa: Elenco' }).click()
  await expect(headOf(page, 'Elenco')).toBeInViewport()

  const opening = context.waitForEvent('page')
  await cast.getByRole('button', { name: 'Abrir em outra janela: Elenco' }).click()
  const apart = await opening
  await expect(apart.getByRole('heading', { name: /^Elenco/ })).toBeVisible()
  await expect(cast, 'o módulo ficou nos dois lugares').toBeHidden()

  await goBackToDesk(apart)
  await expect(headOf(page, 'Elenco'), 'o módulo não voltou').toBeInViewport()
})

test('o Grupo e os Perigos respondem de dentro da mesa', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Grupo', exact: true }).click()
  await expect(moduleOf(page, 'Grupo').getByText('Nenhum personagem na campanha')).toBeVisible()
  await expect(moduleOf(page, 'Grupo').getByText('Descanso de dia')).toBeVisible()
  await page.getByRole('button', { name: 'Perigos', exact: true }).click()
  const hazards = moduleOf(page, 'Perigos')
  await hazards.getByRole('searchbox').fill('ácido')
  await hazards.getByRole('button', { name: /^Expor/ }).first().click()
  await expect(page.locator('#table-hazard'), 'a faixa do disparo não apareceu na mesa').toBeVisible()
})

test('um módulo se arrasta para fora da janela, e o que vem de outra cai onde for solto', async ({ page, context, table }) => {
  await setTheTable(page, table)
  const opening = context.waitForEvent('page')
  const icon = (await page.getByRole('button', { name: 'Perigos', exact: true }).boundingBox())!
  await page.mouse.move(icon.x + 10, icon.y + 10)
  await page.mouse.down()
  await page.mouse.move(700, 300, { steps: 4 })
  await page.mouse.move(700, -60, { steps: 4 })
  await expect(page.getByText('Solte para abrir em outra janela')).toBeVisible()
  await page.mouse.up()
  const apart = await opening
  await expect(apart.getByRole('heading', { name: /^Perigos/ })).toBeVisible()

  // O ARRASTO ENTRE JANELAS o Playwright não faz: a página diz o que carrega, e a mesa o recebe na mão.
  await expect(apart.getByRole('button', { name: 'Voltar para a mesa' })).toBeVisible()
  const carried = await apart.locator('[data-apart]').evaluate((head) => {
    const dataTransfer = new DataTransfer()
    head.dispatchEvent(new DragEvent('dragstart', { dataTransfer, bubbles: true }))
    return { draggable: (head as HTMLElement).draggable, types: [...dataTransfer.types] }
  })
  expect(carried.draggable, 'a barra da página não se arrasta').toBe(true)
  const closed = apart.waitForEvent('close')
  await page.locator('[data-desk]').evaluate((desk, types) => {
    const dataTransfer = new DataTransfer()
    for (const type of types) dataTransfer.setData(type, '')
    for (const name of ['dragover', 'drop']) desk.dispatchEvent(new DragEvent(name, { dataTransfer, clientX: 800, clientY: 500, bubbles: true, cancelable: true }))
  }, carried.types)
  await closed
  await expect(headOf(page, 'Perigos')).toBeInViewport()
})

test('a criatura arrastada do Bestiário entra na fila e pousa na casa em que foi solta', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Bestiário', exact: true }).click()
  const filtered = page.waitForResponse((response) => response.url().includes('/bestiario'))
  await moduleOf(page, 'Bestiário').getByRole('searchbox').fill('ogro')
  await filtered
  const row = moduleOf(page, 'Bestiário').getByRole('link', { name: /^Ogro\b/ })
  const scene = page.locator('.board-scene')
  const at = { x: 420, y: 330 }
  await row.dragTo(scene, { targetPosition: at })

  await expect(page.getByRole('button', { name: 'Abrir Ogro' }), 'não entrou na fila').toBeVisible()
  const [token, map] = [await boxOf(page.locator('.board-token')), await boxOf(scene)]
  const dropped = { x: map.x + at.x, y: map.y + at.y }
  // A casa em que caiu é a do alto à esquerda da peça, que é Grande e ocupa duas de lado.
  expect(dropped.x >= token.x - 2 && dropped.x <= token.x + token.width / 2 + 2, `a peça está em x=${token.x}, solta em ${dropped.x}`).toBe(true)
  expect(dropped.y >= token.y - 2 && dropped.y <= token.y + token.height / 2 + 2, `a peça está em y=${token.y}, solta em ${dropped.y}`).toBe(true)
  await expect(page.locator('[data-creature-mark]')).toBeHidden()
})
