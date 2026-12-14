import { createHash } from 'node:crypto';
import { readFileSync, readdirSync, writeFileSync } from 'node:fs';

// Pagefind can report zero hits when an index segment is unavailable.
// Give the client an integrity value for each segment in the selected locale.
export function groupSegments(files, read) {
  const segments = { en: {}, ru: {} };
  for (const lang of Object.keys(segments)) {
    for (const file of files) {
      if (!file.startsWith(lang + '_') || !file.endsWith('.pf_index')) continue;
      const sha = createHash('sha256').update(read(file)).digest('base64');
      segments[lang][file] = 'sha256-' + sha;
    }
    if (!Object.keys(segments[lang]).length) throw new Error(`Missing ${lang} search index`);
  }
  return segments;
}

if (import.meta.main) {
  const dir = 'build/pagefind/index';
  const segments = groupSegments(readdirSync(dir), file => readFileSync(`${dir}/${file}`));
  writeFileSync('build/pagefind/segments.json', JSON.stringify(segments));
}
