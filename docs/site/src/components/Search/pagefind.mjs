// Pagefind 1.6 can return no matches when an index segment fails to load.
async function checkSegments(locale) {
  const manifest = await fetch('/pagefind/segments.json');
  if (!manifest.ok) throw new Error('Missing search manifest');
  const files = (await manifest.json())[locale];
  if (!Array.isArray(files) || !files.length) throw new Error('Missing search segments');

  await Promise.all(files.map(async file => {
    if (!file.startsWith(`${locale}_`) || !/^\w+\.pf_index$/.test(file)) {
      throw new Error('Invalid search segment');
    }
    const response = await fetch(`/pagefind/index/${file}`, { cache: 'force-cache' });
    if (!response.ok || !(await response.arrayBuffer()).byteLength) throw new Error('Missing search segment');
  }));
}

// A native ES module keeps the server Babel pass from rewriting import() to require().
export async function findSections(query, locale) {
  const pagefind = await import(/* webpackIgnore: true */ '/pagefind/pagefind.js');
  const { results } = await pagefind.search(query);
  if (!results.length) await checkSegments(locale);
  const articles = await Promise.all(results.map(result => result.data()));
  return articles.flatMap(article => article.sub_results);
}
