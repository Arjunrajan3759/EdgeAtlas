import { build } from "vite";
await build({
  configFile: false,
  build: {
    outDir: ".probe",
    lib: {
      entry: "tests/probe.ts",
      formats: ["es"],
      fileName: () => "probe.js",
    },
  },
});
