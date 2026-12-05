import { defineConfig } from "mygo-cli";
import pkg from "./package.json" with { type: "json" };

export default defineConfig({
  name: "ichigo",
  identifier: "io.github.halqme.ichigo",
  urlSchemes: ["ichigo"],
  version: pkg.version,
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  fileAssociations: [
    { ext: ["md", "markdown", "txt"], name: "Text Document", role: "Viewer" },
  ],
  bindings: "src/mygo.ts",
  out: "build",
});
