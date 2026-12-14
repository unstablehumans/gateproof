import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import en from './en.json';
import ru from './ru.json';

export function useMessages() {
  const { i18n: { currentLocale } } = useDocusaurusContext();
  return { locale: currentLocale, text: { en, ru }[currentLocale] };
}
