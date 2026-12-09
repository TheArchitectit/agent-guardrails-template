// Vitest config — the Pi peer dependencies are optional peers the Pi host
// provides at runtime; the fixture resolves them to stubs (the TUI panel's
// two value imports: truncateToWidth/visibleWidth).
import { defineConfig } from "vitest/config";
import { fileURLToPath } from "node:url";

export default defineConfig({
  resolve: {
    alias: {
      "@earendil-works/pi-tui": fileURLToPath(new URL("./tests/peers/pi-tui-stub.ts", import.meta.url)),
    },
  },
});