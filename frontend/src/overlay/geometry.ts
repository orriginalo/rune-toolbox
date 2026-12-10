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
  const width = Math.max(180, Math.min(rect.width, 1600, viewport.width - 24));
  const height = Math.max(
    100,
    Math.min(rect.height, 1200, viewport.height - 96),
  );
  return {
    width,
    height,
    x: Math.max(12, Math.min(rect.x, viewport.width - width - 12)),
    y: Math.max(80, Math.min(rect.y, viewport.height - height - 12)),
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
    width = Math.max(180, Math.min(1600, width + dx, viewport.width - x - 12));
  if (handle.includes("s"))
    height = Math.max(
      100,
      Math.min(1200, height + dy, viewport.height - y - 12),
    );
  if (handle.includes("w")) {
    x = Math.max(12, Math.min(right - 180, Math.max(right - 1600, x + dx)));
    width = right - x;
  }
  if (handle.includes("n")) {
    y = Math.max(80, Math.min(bottom - 100, Math.max(bottom - 1200, y + dy)));
    height = bottom - y;
  }
  return clampRect({ x, y, width, height }, viewport);
}
