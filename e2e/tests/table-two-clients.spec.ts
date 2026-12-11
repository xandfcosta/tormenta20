import { type Browser, type Page, expect, test } from '@playwright/test'
import { putACombatantInTheTracker } from './support/table'

/**
 * O REALTIME COM DOIS CLIENTES na Mesa.
 *
 * Por que e2e: o que o Go não vê é o REMENDO POUSANDO na outra tela — o
 * Datastar morfando o quadro do fluxo no DOM do jogador, e a ficha que se repede
 * pelo sinal. Se o gesto chega ao fluxo certo, redigido pelo papel, é pergunta
 * do servidor, e mora em `serve/api/table_two_clients_test.go`: a condição, o
 * fim da cena e a cortina estão lá, e não aqui.
 *
 * SERIAL, e numa sessão só destes casos: eles escrevem uns sobre os outros, e a
 * 5 não é a das outras suítes.
 */
test.describe.configure({ mode: 'serial' })

const MESA = '/campanhas/1/sessoes/5'

/** As duas telas da mesma mesa, uma por papel. */
async function asDuasTelas(browser: Browser) {
  const gm = await browser.newContext({ storageState: '.auth/user.json' })
  const player = await browser.newContext({ storageState: '.auth/player.json' })
  const gmScreen = await gm.newPage()
  const playerScreen = await player.newPage()
  await gmScreen.goto(MESA)
  await playerScreen.goto(MESA)
  // OS DOIS CONECTADOS ANTES DE AGIR. Sem isto o caso mede uma corrida: o
  // mestre agiria antes de o stream do jogador existir, e a ausência do eco
  // seria lida como "não propagou".
  await expect(gmScreen.getByRole('button', { name: 'Adicionar à fila' })).toBeVisible()
  await expect(playerScreen.getByRole('navigation', { name: 'Superfícies da sessão' })).toBeVisible()
  return {
    telaDoMestre: gmScreen,
    telaDoJogador: playerScreen,
    // `catch` na limpeza, sempre: fechar contexto pode lançar e SUBSTITUIR o
    // erro de verdade do caso.
    fecha: async () => {
      await gm.close().catch(() => {})
      await player.close().catch(() => {})
    },
  }
}

/** Põe um combatente na fila pelo Adicionar do mestre (ALE-522). */
async function poeNaFila(page: Page, displayName: string) {
  await putACombatantInTheTracker(page, displayName)
  await expect(page.locator('#table-tracker').getByText(displayName).first()).toBeVisible()
}

/** Tira pela folha do combatente, onde mora o Remover. */
async function tiraDaFila(page: Page, displayName: string) {
  await page.getByRole('button', { name: `Abrir ${displayName}` }).click()
  await page.locator('dialog[open]').getByRole('button', { name: 'Remover da fila' }).click()
  await expect(page.locator('#table-tracker').getByText(displayName)).toHaveCount(0)
}

/**
 * A cena precisa estar EM CURSO: sem ela o servidor não manda fila à mesa.
 * Fora de cena, a fila do mestre oferece as três cenas do livro (p252), e a
 * fila só anda na de AÇÃO.
 */
async function garanteACena(page: Page) {
  const start = page.getByRole('button', { name: 'Iniciar uma cena de Ação' })
  if (await start.count()) await start.click()
  await expect(start, 'a cena não começou').toHaveCount(0)
}

test('o que o mestre põe na fila aparece na tela do jogador', async ({ browser }) => {
  const echo = `Eco de teste ${Date.now()}`
  const { telaDoMestre: gmScreen, telaDoJogador: playerScreen, fecha: closes } = await asDuasTelas(browser)
  try {
    await garanteACena(gmScreen)
    // O jogador olha a MESA — é onde a fila mora para ele.
    await playerScreen.getByRole('button', { name: 'Mesa', exact: true }).click()

    await poeNaFila(gmScreen, echo)

    // A tela do jogador não recarrega: o combatente chega pelo stream.
    //
    // ESCOPADO À FILA, e não um `getByText` de página inteira com `.first()`:
    // desde a ALE-423 o nome de um combatente aparece em DOIS lugares na tela
    // do jogador — a linha da fila e a `<option>` da barra de alvo da vez. O
    // `.first()` passou a cair na opção, que o navegador esconde dentro de um
    // `<select>` fechado, e o caso reprovava dizendo "não visível" sobre um nó
    // que nunca deveria estar visível. O que este caso mede é a FILA.
    const fila = playerScreen.locator('#table-tracker')
    await expect(fila.getByText(echo).first()).toBeVisible()

    await tiraDaFila(gmScreen, echo)
    await expect(fila.getByText(echo)).toHaveCount(0)
  } finally {
    await closes()
  }
})

/**
 * O DANO DO MESTRE CHEGA NA FICHA QUE O JOGADOR ESTÁ OLHANDO.
 *
 * A superfície "Ficha" não é região do stream — a ficha é sete painéis
 * computados, e recomputá-los a cada tique custaria o preço mais caro da página
 * para descobrir que nada mudou. O que o servidor manda é um SINAL de uma linha
 * (`sheet_version`), e quem repede a ficha é o cliente.
 *
 * As duas metades importam, e a segunda é a que o desenho podia ter perdido:
 * a ficha atualiza, E o jogador continua na seção em que estava. O servidor não
 * sabe qual é — ela viaja na query dos comandos da ficha, e este stream abriu
 * antes de qualquer clique —, então quem a guarda é o sinal `sheet_tab`. Sem ele
 * o repedido devolveria a aba padrão, e quem estivesse lendo Combate no meio de
 * um turno seria jogado de volta para a primeira seção a cada golpe recebido.
 */
test('o dano do mestre chega na ficha do jogador, na seção em que ele está', async ({
  browser,
}) => {
  test.setTimeout(90_000)
  const { telaDoMestre: gmScreen, telaDoJogador: playerScreen, fecha: closes } = await asDuasTelas(browser)
  try {
    await garanteACena(gmScreen)
    await gmScreen.getByRole('button', { name: 'Adicionar à fila' }).click()
    await gmScreen.locator('#gm-add').getByRole('button', { name: 'Grupo', exact: true }).click()
    const added = gmScreen.waitForResponse((reply) => reply.url().includes('/iniciativa/por-no-mapa'))
    await gmScreen.locator('#gm-add').getByRole('button', { name: 'Adicionar o grupo' }).click()
    await added
    // A FILA INTEIRA antes de ler os nomes: o grupo entra uma linha por vez, e o
    // fluxo do jogador desenha cada passo. Lidos no meio, os nomes eram metade da
    // fila — e o personagem da Ficha embutida às vezes ficava de fora, sem levar
    // o golpe, e o caso reprovava dizendo que a ficha não soube do dano.
    // Recarregar desenha a fila do servidor, já completa; o fluxo que leva o dano
    // à ficha abre depois disso, e é ele que o caso mede.
    await playerScreen.reload()

    // OS NOMES dos personagens deste jogador, lidos na superfície MESA — as
    // linhas que dizem "você". São TODOS, e não o primeiro: o jogador da semente
    // tem mais de um na fila, e a Ficha embutida é a de um deles só.
    const mine = playerScreen.locator('#table-tracker .ds-queue-row[data-mine] .ds-row-title')
    await expect(mine.first()).toBeVisible()
    const pcNames = (await mine.allInnerTexts()).map((text) =>
      text.split('\n')[0].replace(/\s*(agora|você)\s*/g, ' ').trim(),
    )
    expect(pcNames.length, 'não achei o personagem do jogador na fila').toBeGreaterThan(0)

    await playerScreen.getByRole('button', { name: 'Ficha', exact: true }).click()
    // Uma seção que NÃO é a que abre: é ela que prova que o remendo respeita
    // onde a pessoa está.
    const combat = playerScreen.getByRole('navigation', { name: 'Seções da ficha' }).getByRole('link', { name: 'Combate' })
    await combat.click()
    await expect(combat).toHaveAttribute('aria-current', 'page')

    // A barra da ficha é `aria-hidden` de propósito — o que se LÊ é a fração.
    const sheetHP = async () => {
      const text = await playerScreen.locator('#sheet-scene').innerText()
      return text.match(/\d+\s*\/\s*\d+/)?.[0] ?? ''
    }
    await expect.poll(sheetHP).toMatch(/\d+\s*\/\s*\d+/)
    const earlier = await sheetHP()

    // O mestre fere OS PERSONAGENS DESTE JOGADOR, e não o primeiro da fila: a
    // ordem sai de um d20, então mirar "o primeiro" editaria a ficha de outra
    // pessoa e o caso passaria a afirmar nada.
    for (const pcName of pcNames) {
      await gmScreen
        .locator('#table-tracker')
        .getByRole('button', { name: `Tirar 1 PV de ${pcName}` })
        .first()
        .click()
    }

    await expect
      .poll(sheetHP, { timeout: 8000, message: 'a ficha do jogador não soube do dano' })
      .not.toBe(earlier)
    // E ele continua em Combate: o remendo trouxe a seção dele, não a padrão.
    await expect(
      combat,
      'o remendo devolveu a ficha na aba padrão e tirou o jogador de onde ele estava',
    ).toHaveAttribute('aria-current', 'page')

    for (const pcName of pcNames) {
      await tiraDaFila(gmScreen, pcName)
    }
  } finally {
    await closes()
  }
})
