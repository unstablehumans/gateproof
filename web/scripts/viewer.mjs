// Build in memory. Normal SPA builds never write into the Go tree.
import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { build } from "vite";

const path = new URL("../../internal/report/viewer.html", import.meta.url);
const { output } = await build({
  publicDir: false,
  build: {
    write: false,
    license: true,
    cssCodeSplit: false,
    rolldownOptions: {
      input: "src/offline.tsx",
      output: { format: "iife" },
    },
  },
});
const script = output.find((file) => file.type === "chunk")?.code;
const css = output.find((file) => file.fileName.endsWith(".css"))?.source;
const license = output.find((file) =>
  file.fileName.endsWith("license.md"),
)?.source;
if (
  output.length !== 3 ||
  !script ||
  !css ||
  !license ||
  /<\/script/i.test(script) ||
  /<\/style/i.test(css)
) {
  throw Error(
    `Unexpected viewer assets: ${output.map((file) => file.fileName)}`,
  );
}

// The published validator package omits its repository's MIT text.
const cfworker = readFileSync(
  new URL("./cfworker-LICENSE.md", import.meta.url),
  "utf8",
);
const notices = license.replace(
  "## @cfworker/json-schema - 4.1.8 (MIT)",
  (heading) => `${heading}\n\n${cfworker.trim()}`,
);
if (notices === license) throw Error("Review the bundled validator license");

function hash(text) {
  return `'sha256-${createHash("sha256").update(text).digest("base64")}'`;
}

const html = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src ${hash(script)}; style-src ${hash(css)}; base-uri 'none'; form-action 'none'">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>GateProof</title>
<style>${css}</style>
</head>
<body>
<div id="root"></div>
<script type="application/json" id="report">{{REPORT}}</script>
<script>${script}</script>
<template id="licenses">${notices.replaceAll("&", "&amp;").replaceAll("<", "&lt;").trimEnd()}</template>
</body>
</html>
`;
if (html.split("{{REPORT}}").length !== 2) throw Error("Ambiguous report slot");
if (process.argv.includes("--write")) writeFileSync(path, html);
else if (readFileSync(path, "utf8") !== html)
  throw Error("Stale CLI viewer. Run pnpm viewer:refresh from web/.");
