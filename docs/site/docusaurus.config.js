/** @type {import('@docusaurus/types').Config} */
export default {
  title: 'GateProof',
  favicon: 'mark.svg',
  url: 'http://localhost',
  baseUrl: process.env.GATEPROOF_DOCS_PACKAGE === '1' ? '/docs/' : '/',
  trailingSlash: true,
  onBrokenLinks: 'throw',
  onBrokenAnchors: 'throw',
  onDuplicateRoutes: 'throw',
  markdown: { hooks: { onBrokenMarkdownLinks: 'throw' } },
  i18n: { defaultLocale: 'en', locales: ['en', 'ru'] },
  presets: [
    ['classic', {
      docs: {
        routeBasePath: '/',
        sidebarPath: false,
        breadcrumbs: false,
        showLastUpdateTime: false,
        showLastUpdateAuthor: false,
      },
      blog: false,
      pages: false,
      sitemap: false,
      theme: { customCss: './src/site.css' },
    }],
  ],
  themeConfig: {
    colorMode: { respectPrefersColorScheme: true },
  },
};
