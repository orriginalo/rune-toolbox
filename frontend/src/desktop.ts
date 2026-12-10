import { Clipboard, Window as DesktopWindowApi } from '@wailsio/runtime'
import { ModuleManager } from '../bindings/changeme'

export async function minimizeWindow() {
  await DesktopWindowApi.Minimise()
}
export async function toggleMaximizeWindow() {
  await DesktopWindowApi.ToggleMaximise()
}
export async function hideWindow() {
  await DesktopWindowApi.Hide()
}
export async function openPathPicker(directory: boolean) {
  return ModuleManager.PickPath(directory ? 'dir' : 'file')
}
export async function copyText(text: string) {
  await Clipboard.SetText(text)
}
