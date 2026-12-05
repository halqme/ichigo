import { defineConfig } from "mygo-cli";
import pkg from "./package.json" with { type: "json" };

// Release builds are signed with a Developer ID and notarized when the
// environment names them; otherwise they are signed ad hoc, for this Mac.
const notaryProfile = process.env.MACOS_NOTARY_PROFILE;

export default defineConfig({
  name: "ichigo",
  identifier: "io.github.halqme.ichigo",
  version: pkg.version,
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  macos: {
    signingIdentity: process.env.MACOS_SIGNING_IDENTITY ?? "-",
    ...(notaryProfile ? { notarize: { keychainProfile: notaryProfile } } : {}),
  },
});
