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

// Pagefind 1.6.0 suppresses a rejected loadChunk promise. A successful
// preflight cannot guarantee the subsequent read succeeds without a cache.
// Limit this workaround to the pinned output and fail closed on upgrades.
export function propagateErrors(bundle) {
  const call = '"load_index_chunk"))';
  const suppressed = call + '.catch(()=>{});';
  if (bundle.split(suppressed).length !== 2) {
    throw new Error('Check Pagefind index error handling before changing the search bundle');
  }
  return bundle.replace(suppressed, call + ';');
}

if (import.meta.main) {
  const dir = process.argv.includes('--package') ? 'build-package/pagefind' : 'build/pagefind';
  for (const file of ['pagefind.js', 'pagefind-worker.js']) {
    const path = dir + '/' + file;
    writeFileSync(path, propagateErrors(readFileSync(path, 'utf8')));
  }
  const segments = groupSegments(readdirSync(dir + '/index'), file => readFileSync(`${dir}/index/${file}`));
  writeFileSync(dir + '/segments.json', JSON.stringify(segments));
}
