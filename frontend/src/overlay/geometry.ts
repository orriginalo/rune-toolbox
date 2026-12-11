export interface Rect {
  x: number;
  y: number;
  width: number;
  height: number;
}
export interface Viewport {
  width: number;
  height: number;
}
export type Handle = "move" | "n" | "ne" | "e" | "se" | "s" | "sw" | "w" | "nw";

export function clampRect(rect: Rect, viewport: Viewport): Rect {
  const width = Math.min(viewport.width, Math.max(180, rect.width));
  const height = Math.min(viewport.height, Math.max(100, rect.height));
  return {
    width,
    height,
    x: Math.max(0, Math.min(rect.x, viewport.width - width)),
    y: Math.max(0, Math.min(rect.y, viewport.height - height)),
  };
}

export function transformRect(
  start: Rect,
  dx: number,
  dy: number,
  handle: Handle,
  viewport: Viewport,
): Rect {
  if (handle === "move")
    return clampRect({ ...start, x: start.x + dx, y: start.y + dy }, viewport);
  let { x, y, width, height } = start;
  const right = x + width,
    bottom = y + height;
  if (handle.includes("e"))
    width = Math.min(viewport.width - x, Math.max(180, width + dx));
  if (handle.includes("s"))
    height = Math.min(viewport.height - y, Math.max(100, height + dy));
  if (handle.includes("w")) {
    x = Math.max(0, Math.min(right - Math.min(180, viewport.width), x + dx));
    width = right - x;
  }
  if (handle.includes("n")) {
    y = Math.max(0, Math.min(bottom - Math.min(100, viewport.height), y + dy));
    height = bottom - y;
  }
  return clampRect({ x, y, width, height }, viewport);
}
