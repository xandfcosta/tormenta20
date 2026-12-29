import type { SavedDesk } from '@/lib/desk-layout'

/**
 * OS PRESETS da mesa do mestre (ver GLOSSARY). A lista é do servidor, que a guarda na conta: cada cartão traz o arranjo
 * dele, e o formulário leva o de agora, que só a ilha sabe.
 */
export type PresetDesk = {
  readonly arrangement: SavedDesk
  /** A mesa do desktop está à vista: no celular não há o que arrumar. */
  wide: { readonly matches: boolean }
  takePreset(layout: string, name: string, adding: boolean): void
}

/** Liga a lista e os atalhos de Alt com o número, na ordem dos cartões. */
export function listenForPresets(desk: PresetDesk): void {
  const menu = document.getElementById('gm-presets')
  const form = menu?.querySelector<HTMLFormElement>('[data-preset-form]')
  if (!menu || !form) return
  const take = (card: HTMLElement | null, adding: boolean) => {
    if (!card?.dataset.preset || !desk.wide.matches) return false
    if (menu.matches(':popover-open')) menu.hidePopover()
    desk.takePreset(card.dataset.preset, card.dataset.presetName ?? '', adding)
    return true
  }
  menu.addEventListener('click', (event) => {
    const button = (event.target as Element).closest<HTMLElement>('[data-preset-do]')
    if (button) take(button.closest<HTMLElement>('[data-preset]'), button.dataset.presetDo === 'add')
  })
  document.addEventListener('keydown', (event) => {
    const digit = event.altKey && !event.ctrlKey && !event.metaKey ? /^Digit([1-9])$/.exec(event.code) : null
    if (digit && take(menu.querySelectorAll<HTMLElement>('[data-preset]')[Number(digit[1]) - 1] ?? null, false)) event.preventDefault()
  })
  form.addEventListener('submit', (event) => {
    event.preventDefault()
    const { modules, docks } = desk.arrangement
    form.dispatchEvent(new CustomEvent('preset-kept', { detail: { modules, docks } }))
  })
}
