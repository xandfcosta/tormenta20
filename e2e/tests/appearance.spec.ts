import { expect, test } from '@playwright/test'
import { medeOContraste } from './support/contrast'
import { expectTextIsDrawnWithAShippedFace } from './support/fonts'
import { measureSidewaysClipping } from './support/geometry'
import { expectKeyboardReachesEveryScroller } from './support/keyboard-scroll'
import { MEASURED_SCENES, SESSION_FILE } from './support/measured-scenes'
import { expectOneFocusRing } from './support/focus'
import { expectNothingIsPaintedAndThenHidden, recordNodesBornShown } from './support/born-visible'
import { expectNoHorizontalOverflow, PHONES, SCREENS } from './support/viewports'
import { DS_TEXT_FLOOR, DS_TOUCH_FLOOR, measureDsText, measureDsTouchTargets } from './support/ds-floors'

/**
 * A APARÊNCIA DE TODA CENA QUE DESENHA PÁGINA.
 *
 * E2E porque não há outra testemunha: contraste exige converter oklch para sRGB,
 * e o piso de texto exige saber em que tamanho a letra foi DESENHADA — herança de
 * CSS, não o que está escrito na `class=`. Em jsdom o `getComputedStyle` devolve
 * o oklch cru e todo elemento mede zero.
 *
 * # AMOSTRAGEM, e não uma lista de endereços
 *
 * O laço é sobre o REGISTRO, e quem força o registro a estar completo é o
 * `convention.TestEveryPageSceneIsMeasuredForAppearance`, em Go. Cena nova sem
 * linha no registro é vermelho lá, com o nome dela na mensagem.
 *
 * # O denominador, e por que ele não é cerimônia
 *
 * Os dois medidores devolvem `{falhas, medidos}`, e o caso afirma os DOIS. "Nada
 * reprovou" e "o seletor não casou com nada" se parecem no terminal, e a segunda
 * é o que acontece quando a cena não carregou — uma página de erro tem pouco
 * texto e nenhum deles reprova.
 *
 * # O que ele NÃO mede
 *
 * A cena em UM estado: a que abre no endereço, sem diálogo aberto nem dado que
 * ramifique. As telas que RAMIFICAM pelo dado continuam precisando do caso
 * próprio, ou de mais uma visita no registro. Este arquivo é o PISO, não o teto.
 */

// O PISO DE TEXTO MEDIDO, e ele é MEDIDO e não escolhido.
//
// O controle existe para separar "a cena desenhou" de "o medidor olhou uma
// página de erro" — as duas devolvem uma lista de falhas vazia, e no terminal se
// parecem. Então o número tem de cair ENTRE as duas, e os dois lados foram
// contados no navegador:
//
//   /personagens          441 textos
//   /campanhas/nova         6 textos
//   /livro/ler              3 textos   ← a cena mais enxuta do app
//   qualquer 404            1 texto
//
// Dois fica abaixo da cena mais magra, o leitor do livro, que tem três textos e é só a
// barra e a página, e acima da página de erro, que tem um. Um número cravado por palpite
// reprova cena que está perfeita, e ruído é o que faz um guarda ser desligado na segunda
// semana.
//
// Ele é GLOBAL de propósito. Um número por cena seria uma segunda lista para
// envelhecer, e o que este controle precisa pegar é a página que não carregou —
// não "esta tela tem pouco texto".
const MEASURED_TEXT_FLOOR = 2

// A FACE MAIS LARGA, e o passo é MEDIDO e não escolhido.
//
// A folha pede a face com `font-display: swap`: até o `.woff2` chegar, TODA
// primeira pintura é desenhada com a fonte da máquina de quem abriu. Então um
// leiaute que só cabe com a face entregue corta de verdade, na vida real, em
// todo carregamento frio — e corta de novo no dia em que a face mudar.
//
// O passo de letra é a forma de perguntar isso com um número que não depende da
// máquina: ele perturba a face ENTREGUE em uma quantidade conhecida, enquanto
// medir com a face do sistema devolveria a resposta do computador que rodou a
// suíte — que é o defeito que esta fatia veio consertar.
//
// 0,2em é o que a face do runner do GitHub custou, medida no caso que derrubou
// a CI: o número do atributo pedia 27px nesta bancada e 37px lá, e 0,2em leva
// os 27 a exatamente 37 (ALE-362).
const WIDER_FACE_STEP = '0.2em'

/**
 * Roda os medidores de UMA navegação, um `test.step` cada, e reprova no fim com
 * a lista de quem reprovou. Os medidores usam `expect` duro por dentro, e o
 * primeiro vermelho calaria os seguintes; aqui cada um fala, com a mensagem
 * dele e o nome do medidor na frente.
 */
type Measure = [string, () => Promise<void>]

async function runMeasures(where: string, measures: Measure[]) {
  const failures: string[] = []
  for (const [name, measure] of measures) {
    await test.step(name, async () => {
      try {
        await measure()
      } catch (error) {
        failures.push(`${name}: ${error instanceof Error ? error.message : String(error)}`)
      }
    })
  }
  expect(failures, `medidores que reprovaram em ${where}`).toEqual([])
}

for (const [label, scene] of Object.entries(MEASURED_SCENES)) {
  for (const visit of scene.visits) {
    // O papel entra no NOME porque a Mesa aparece duas vezes: o mestre e o
    // jogador recebem metades diferentes do mesmo endereço, e um relatório com
    // dois casos de nome igual não diz qual reprovou.
    const where = `${label} · ${visit.address} · ${visit.session}${visit.colorScheme ? ` · ${visit.colorScheme}` : ''}`

    // DUAS NAVEGAÇÕES POR CENA, e não uma por medidor (ALE-322). Cada caso
    // custava 1,1–1,5s quase todo de abrir contexto e navegar, e a cena rodava
    // seis: o arquivo era metade da suíte e crescia com o registro. Os
    // medidores que olham a MESMA página dividem a navegação; o que muda a
    // página (a face mais larga injeta estilo) vem por último.
    test.describe(`aparência: ${where}`, () => {
      test.use({ storageState: SESSION_FILE[visit.session], colorScheme: visit.colorScheme ?? 'light' })

      test(`no desktop: contraste, texto, fonte, foco e largura em ${where}`, async ({ page }) => {
        await recordNodesBornShown(page)
        const response = await page.goto(visit.address)
        expect(response?.status(), `${visit.address} não respondeu`).toBeLessThan(400)
        // Por último, porque os dois mudam o tamanho da janela.
        const geometry: Measure[] = [
          ['cabe no computador e no tablet', () => expectNoHorizontalOverflow(page, SCREENS)],
          ['o teclado alcança o que rola', async () => {
            await page.setViewportSize({ width: 1200, height: 700 })
            await expectKeyboardReachesEveryScroller(page, where)
          }],
        ]
        await runMeasures(where, [
          // O CONTROLE do modo: sem ele, uma visita "escura" que abrisse em claro
          // mediria o claro duas vezes, com a mesma cor de verde.
          ['modo pedido', async () => {
            const dark = await page.evaluate(() => matchMedia('(prefers-color-scheme: dark)').matches)
            expect(dark, `${where}: a visita não abriu no modo pedido`).toBe(visit.colorScheme === 'dark')
          }],
          ['nada pisca ao carregar', () => expectNothingIsPaintedAndThenHidden(page, where)],
          ['contraste AA', async () => {
            const contrast = await medeOContraste(page)
            expect(
              contrast.medidos,
              `${where}: o medidor achou ${contrast.medidos} textos — a cena não carregou, e a asserção seguinte não seria evidência de nada`,
            ).toBeGreaterThan(MEASURED_TEXT_FLOOR)
            expect(contrast.falhas, `texto abaixo do AA em ${where}`).toEqual([])
          }],
          [`texto de ${DS_TEXT_FLOOR}px ou mais`, async () => {
            const report = await measureDsText(page)
            expect(report.medidos, `${where}: nenhum texto medido no escopo .scene-ds`).toBeGreaterThan(MEASURED_TEXT_FLOOR)
            expect(report.falhas, `texto abaixo de ${DS_TEXT_FLOOR}px no sistema Tempestade em ${where}`).toEqual([])
          }],
          // A FACE DESENHADA é o que torna os outros medidores repetíveis: com
          // a face vindo da máquina, eles respondem sobre o computador que rodou
          // a suíte (ALE-362).
          ['fonte entregue', () => expectTextIsDrawnWithAShippedFace(page, where)],
          ['um realce de foco só', () => expectOneFocusRing(page, where)],
          ...(visit.geometryMeasuredBy ? [] : geometry),
        ])
      })

      // A 390px COM TOQUE, que é como um celular é: `hasTouch` liga o `pointer:
      // coarse`, que sobe o controle para 44px. A largura do celular mede aqui pela
      // mesma razão — conteúdo que não cabe a 390px é conteúdo que ninguém
      // alcança (ALE-342), e o celular de verdade desenha os controles de toque.
      // Visita que só troca a cor da irmã não roda o celular: alvo de toque e largura seriam
      // a mesma geometria medida duas vezes.
      if (visit.geometryMeasuredBy) return
      test.describe('no celular', () => {
        test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })

        test(`no celular: alvo de toque, largura e face mais larga em ${where}`, async ({ page }) => {
          await recordNodesBornShown(page)
          const response = await page.goto(visit.address)
          expect(response?.status(), `${visit.address} não respondeu`).toBeLessThan(400)

          await runMeasures(where, [
            [`alvo de ${DS_TOUCH_FLOOR}px ou mais`, async () => {
              const report = await measureDsTouchTargets(page)
              expect(report.medidos, `${where}: nenhum alvo medido no escopo .scene-ds`).toBeGreaterThan(0)
              expect(report.falhas, `alvo menor que ${DS_TOUCH_FLOOR}×${DS_TOUCH_FLOOR} no toque em ${where}`).toEqual([])
            }],
            ['nada pisca ao carregar', () => expectNothingIsPaintedAndThenHidden(page, where)],
            ['cabe no celular em pé e deitado', () => expectNoHorizontalOverflow(page, PHONES)],
            // A FACE MAIS LARGA por último: ela injeta estilo na página, e
            // qualquer medidor depois dela mediria a página perturbada.
            ['face mais larga', async () => {
              await page.addStyleTag({
                content: `body * { letter-spacing: ${WIDER_FACE_STEP} !important }`,
              })
              const { cortados: clipped, medidos: measured } = await measureSidewaysClipping(page, 'body')
              expect(measured, `${where}: a varredura não achou nó nenhum`).toBeGreaterThan(5)
              expect(
                clipped,
                `${where}: com uma face ${WIDER_FACE_STEP} mais larga o conteúdo é cortado. Toda primeira pintura usa a fonte da máquina (\`font-display: swap\`), então isto corta de verdade em carregamento frio`,
              ).toEqual([])
            }],
          ])
        })
      })
    })
  }
}

// O CONTROLE DOS PISOS: os dois medidores acusam o que reprova de verdade. Sem
// isto, "nada abaixo do piso" e "o seletor não casou com nada" seriam a mesma
// cor no relatório.
test.describe('os pisos do sistema Tempestade', () => {
  test.use({ storageState: SESSION_FILE.gm, viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })

  // O FOCO do sistema novo é UMA cara POR MODO, e é desenhado e não aceso: a
  // folha viva tem toda peça do kit, então é onde uma segunda cara apareceria
  // primeiro. O cabeçalho sai da medição porque leva o seletor, que recarrega a página.
  for (const colorScheme of ['light', 'dark'] as const) {
    test(`o realce de foco é um só na folha viva em ${colorScheme}`, async ({ page }) => {
      await page.emulateMedia({ colorScheme })
      await page.goto('/sistema')
      await page.addStyleTag({ content: '.ds-specimen > .ds-header { display: none }' })
      await expectOneFocusRing(page, `na folha viva em ${colorScheme}`, 20)
    })
  }

  /**
   * O seletor troca a amostra, e isso é o motivo de existir um seletor na folha. A cor
   * do fundo é a testemunha: um mostrador que não muda não testemunha o clique.
   */
  test('o seletor de modo troca a amostra da folha viva', async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light' })
    await page.goto('/sistema')
    const stageBackground = () =>
      page.locator('.ds-specimen-stage').first().evaluate((e) => getComputedStyle(e).backgroundColor)
    const light = await stageBackground()

    await page.getByRole('button', { name: 'Escuro', exact: true }).click()

    // O `aria-pressed` do botão é do `TestTheColorModeSwitchMarksTheModeInForce`, em Go.
    await expect.poll(stageBackground, { message: 'o fundo da amostra não mudou com o modo' }).not.toBe(light)
  })

  test('o medidor da piscada acusa o nó que chega visível e some', async ({ page }) => {
    await page.route('**/sistema', async (route) => {
      const response = await route.fetch()
      const body = (await response.text()).replace(/(<body[^>]*>)/, '$1<p class="blinks" data-show="false">pisca</p>')
      await route.fulfill({ response, body })
    })
    await recordNodesBornShown(page)
    await page.goto('/sistema')
    await expect(expectNothingIsPaintedAndThenHidden(page, 'na folha viva')).rejects.toThrow('blinks')
  })

  test('o medidor do teclado acusa a caixa que rola e ninguém alcança', async ({ page }) => {
    await page.goto('/sistema')
    await page.evaluate(() => {
      const box = document.createElement('div')
      box.className = 'unreachable'
      box.style.cssText = 'height:40px;overflow-y:auto'
      box.innerHTML = '<p style="height:400px">só texto</p>'
      document.querySelector('.scene-ds')?.prepend(box)
    })
    await expect(expectKeyboardReachesEveryScroller(page, 'na folha viva')).rejects.toThrow('unreachable')
  })

  test('os medidores acusam um texto e um alvo que reprovam', async ({ page }) => {
    await page.goto('/sistema')
    await page.evaluate(() => {
      const scope = document.querySelector('.scene-ds') as HTMLElement
      const tiny = document.createElement('span')
      tiny.textContent = 'miúdo'
      tiny.style.fontSize = '10px'
      const small = document.createElement('button')
      small.textContent = 'x'
      small.style.cssText = 'width:20px;height:20px;min-width:0;padding:0'
      scope.prepend(tiny, small)
    })
    const text = await measureDsText(page)
    expect(text.falhas).toEqual(['10px: "miúdo"'])
    const touch = await measureDsTouchTargets(page)
    expect(touch.falhas).toEqual(['<button> «x» 20×20'])
  })
})
