// Paths are relative to the locale root. Both layouts use the same order.
export const groups = [
  { label: 'startGroup', pages: [
    { label: 'overview', path: '/' },
    { label: 'quickStart', path: '/quick-start/' },
  ] },
  { label: 'workflowGroup', pages: [
    { label: 'assessment', path: '/assessment/' },
    { label: 'gateRecipes', path: '/gates/' },
    { label: 'reports', path: '/reports/' },
  ] },
  { label: 'referenceGroup', pages: [
    { label: 'cli', path: '/cli/' },
    { label: 'configuration', path: '/configuration/' },
    { label: 'catalog', path: '/catalog/' },
  ] },
];

export function guidePath(locale, path) {
  return locale === 'ru' ? '/ru' + path : path;
}
