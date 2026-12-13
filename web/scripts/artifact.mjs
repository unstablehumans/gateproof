import { lstatSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

export function checkArtifact(dir, revision) {
  if (!/^[a-f0-9]{40}$/.test(revision) || !lstatSync(dir).isDirectory())
    throw Error("Invalid preview source");
  const required = new Set(["index.html", "js", "css"]);
  for (const name of readdirSync(dir, { recursive: true })) {
    const file = join(dir, name);
    const stat = lstatSync(file);
    if (name === "assets" && stat.isDirectory()) continue;
    const key =
      name === "index.html"
        ? name
        : /^assets\/index-[\w-]+\.(css|js)$/.exec(name)?.[1];
    if (
      !stat.isFile() ||
      stat.nlink !== 1 ||
      !stat.size ||
      !required.delete(key)
    )
      throw Error(`Unexpected preview file: ${name}`);
  }
  if (required.size) throw Error("Missing preview files");
  const html = readFileSync(join(dir, "index.html"), "utf8");
  if (!html.includes(`<meta name="revision" content="${revision}"`))
    throw Error("Stale preview");
}
if (import.meta.main) checkArtifact("dist-preview", process.env.GITHUB_SHA);
