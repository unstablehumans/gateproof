import React from 'react';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import useIsBrowser from '@docusaurus/useIsBrowser';
import { useColorMode } from '@docusaurus/theme-common';
import { useLocation } from '@docusaurus/router';
import { useMessages } from '../../messages';
import { Guides, GuideDrawer } from '../../components/Guides';
import Search from '../../components/Search';

export default function Navbar() {
  const { locale, text } = useMessages();
  const browser = useIsBrowser();
  const { pathname, hash, search } = useLocation();
  const { colorMode, setColorMode } = useColorMode();
  const dark = colorMode === 'dark';
  const { i18n: { localeConfigs } } = useDocusaurusContext();
  const home = localeConfigs[locale].baseUrl;
  const other = locale === 'ru' ? 'en' : 'ru';
  const route = pathname.endsWith('/404') ? '' : pathname.slice(home.length);
  const translated = localeConfigs[other].baseUrl + route;
  const context = search === '?interface=web' ? search : '';

  return (
    <>
      <header className="navbar navbar--fixed-top">
        <nav className="docs-nav" aria-label={text.docs}>
          <GuideDrawer />
          <a href={home} className="docs-home" aria-current={pathname === home ? 'page' : undefined}>
            <img src={home + 'mark.svg'} width="30" height="30" alt="" />
            GateProof <span>{text.docs}</span>
          </a>
          <Search />
          <a href={translated + (browser ? context + hash : '')} hrefLang={other} className="docs-locale" title={text.switchLanguage}>
            <span lang={other}>{other === 'ru' ? 'Русский' : 'English'}</span>
            <b lang={other}>{other.toUpperCase()}</b>
            <span className="sr-only">{text.switchLanguage}</span>
          </a>
          <button type="button" className="clean-btn docs-theme" aria-label={text.dark}
            title={text.dark} aria-pressed={dark} onClick={() => setColorMode(dark ? 'light' : 'dark')}>
            <svg width="21" height="21" aria-hidden="true" viewBox="0 0 24 24"
              fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
              {dark ? <><circle cx="12" cy="12" r="4" /><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5" /></>
                : <path d="M21 13A9 9 0 0 1 11 3a9 9 0 1 0 10 10Z" />}
            </svg>
          </button>
        </nav>
      </header>
      <Guides desktop />
    </>
  );
}
