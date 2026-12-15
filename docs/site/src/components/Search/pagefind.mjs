// Pagefind 1.6 can silently skip missing segments or fall back to a different locale.
async function checkIndex(locale, root) {
  const [manifest, entry] = await Promise.all([
    fetch(root + 'pagefind/segments.json'),
    fetch(root + 'pagefind/pagefind-entry.json'),
  ]);
  if (!manifest.ok || !entry.ok || !(await entry.json()).languages[locale]) {
    throw new Error('Missing locale index');
  }
  const files = Object.entries((await manifest.json())[locale] ?? {});
  if (!files.length) throw new Error('Missing search segments');

  await Promise.all(files.map(async ([file, integrity]) => {
    if (!file.startsWith(`${locale}_`) || !/^\w+\.pf_index$/.test(file) ||
        !/^sha256-[A-Za-z0-9+/]{43}=$/.test(integrity)) {
      throw new Error('Invalid search segment');
    }
    const response = await fetch(`${root}pagefind/index/${file}`, { cache: 'force-cache', integrity });
    if (!response.ok) throw new Error('Missing search segment');
  }));
}

const checks = new Map();

// A native ES module keeps the server Babel pass from rewriting import() to require().
export async function findSections(query, locale, root) {
  if (!checks.has(locale)) {
    checks.set(locale, checkIndex(locale, root).catch(error => {
      checks.delete(locale);
      throw error;
    }));
  }
  await checks.get(locale);
  const pagefind = await import(/* webpackIgnore: true */ root + 'pagefind/pagefind.js');
  const { results } = await pagefind.search(query);
  const articles = await Promise.all(results.map(result => result.data()));
  const sections = articles.flatMap(article => article.sub_results);
  for (const section of sections) {
    const target = new URL(section.url, location.href);
    const language = target.pathname.startsWith(root + 'ru/') ? 'ru' : 'en';
    if (target.origin !== location.origin || !target.pathname.startsWith(root) || language !== locale) {
      throw new Error('Unexpected search destination');
    }
  }
  return sections;
}
