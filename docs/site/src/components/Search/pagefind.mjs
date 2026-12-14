// Keep the native import in an ES module so the server Babel pass does not rewrite it to require().
export async function findSections(query) {
  // The post-build index selects its language from <html lang>.
  const pagefind = await import(/* webpackIgnore: true */ '/pagefind/pagefind.js');
  const { results } = await pagefind.search(query);
  const articles = await Promise.all(results.map(result => result.data()));
  return articles.flatMap(article => article.sub_results);
}
