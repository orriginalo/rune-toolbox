import type { ModuleManifest } from "./types";

export type ModuleTab = "Overlay" | "View" | "Actions" | "Settings" | "Console";
export function hasOverlayWidget(module: ModuleManifest) {
  return !!(
    module.overlay?.entry ||
    module.overlay?.quick_toggle ||
    module.overlay?.quick_actions?.length
  );
}

export function moduleTabs(module?: ModuleManifest): ModuleTab[] {
  if (!module) return [];
  const tabs: ModuleTab[] = [];
  if (hasOverlayWidget(module)) tabs.push("Overlay");
  if (module.ui) tabs.push("View");
  if (module.actions.length) tabs.push("Actions");
  if (
    module.settings_schema.length ||
    ["service", "hybrid"].includes(module.type)
  )
    tabs.push("Settings");
  tabs.push("Console");
  return tabs;
}
