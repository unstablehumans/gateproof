import { readdirSync, writeFileSync } from 'node:fs';

// Pagefind can return zero matches when an index segment is unavailable.
// Give the client a local inventory so it can distinguish these states.
export function groupSegments(files) {
  const segments = {};
  for (const lang of ['en', 'ru']) {
    segments[lang] = files.filter(file => file.startsWith(lang + '_') && file.endsWith('.pf_index'));
    if (!segments[lang].length) throw new Error(`Missing ${lang} search index`);
  }
  return segments;
}

if (import.meta.main) {
  const segments = groupSegments(readdirSync('build/pagefind/index'));
  writeFileSync('build/pagefind/segments.json', JSON.stringify(segments));
}
