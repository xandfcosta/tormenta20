import { expect, test } from '@playwright/test'
import { expectNoHorizontalOverflow, VIEWPORTS } from './support/viewports'

test.describe('A carta de convite', () => {
  test.use({ storageState: '.auth/user.json' })

  test('a carta cabe nos seis formatos', async ({ page }) => {
    await page.goto('/campanhas/entrar')
    await expect(page.getByRole('group', { name: /qual herói/i })).toBeVisible()

    await expectNoHorizontalOverflow(page, VIEWPORTS)
  })
})
