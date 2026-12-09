// The Pi TUI peer stub (TPL-44 fixture) — the two value imports the TUI
// panel needs; the type imports are erased at compile time.
export function truncateToWidth(s: string, width: number): string {
  return s.length > width ? s.slice(0, width) : s;
}

export function visibleWidth(s: string): number {
  return s.length;
}