// Paths are relative to the locale root. Both layouts use the same order.
export const groups = [
  { label: 'startGroup', pages: [
    { label: 'overview', path: '/' },
    { label: 'webStart', path: '/web-start/' },
    { label: 'quickStart', path: '/quick-start/' },
    { label: 'concepts', path: '/concepts/' },
  ] },
  { label: 'workflowGroup', pages: [
    { label: 'assessment', path: '/assessment/' },
    { label: 'gateRecipes', path: '/gates/' },
    { label: 'reports', path: '/reports/' },
    { label: 'webFilters', path: '/web-filters/' },
    { label: 'ci', path: '/ci/' },
  ] },
  { label: 'referenceGroup', pages: [
    { label: 'cli', path: '/cli/' },
    { label: 'configuration', path: '/configuration/' },
    { label: 'catalog', path: '/catalog/' },
    { label: 'safety', path: '/safety/' },
    { label: 'troubleshooting', path: '/troubleshooting/' },
  ] },
];

export function guidePath(locale, path) {
  return locale === 'ru' ? '/ru' + path : path;
}
