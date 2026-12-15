import React, { useEffect, useRef, useState } from 'react';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import { findSections } from './pagefind.mjs';
import en from './en.json';
import ru from './ru.json';
import styles from './styles.module.css';

export default function Search() {
  const { i18n: { currentLocale, localeConfigs } } = useDocusaurusContext();
  const root = localeConfigs.en.baseUrl;
  const labels = { en, ru }[currentLocale];
  const dialog = useRef(null);
  const input = useRef(null);
  const [query, setQuery] = useState('');
  const [hits, setHits] = useState([]);
  const [status, setStatus] = useState('');

  useEffect(() => {
    setHits([]);
    const term = query.trim();
    setStatus(term ? labels.loading : labels.hint);
    if (!term) return;

    let cancelled = false;
    const timer = setTimeout(async () => {
      try {
        const sections = await findSections(term, currentLocale, root);
        if (cancelled) return;
        setHits(sections);
        setStatus(sections.length ? `${labels.results} · ${sections.length}. ${labels.tabs}` : labels.empty);
      } catch {
        if (!cancelled) setStatus(labels.unavailable);
      }
    }, 150);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [currentLocale, labels, query, root]);

  function open() {
    dialog.current.showModal();
    input.current.focus();
  }

  function close() {
    dialog.current.close();
  }

  function onKeyDown(event) {
    if (event.key === 'Escape') {
      event.preventDefault();
      close();
    }
  }

  return (
    <>
      <button type="button" className={styles.trigger} aria-label={labels.title}
        aria-haspopup="dialog" onClick={open}>
        <svg width="19" height="19" viewBox="0 0 24 24" fill="none" stroke="currentColor"
          strokeWidth="2" strokeLinecap="round" aria-hidden="true">
          <circle cx="10.5" cy="10.5" r="7.5" />
          <path d="m16 16 5 5" />
        </svg>
        <span>{labels.open}</span>
      </button>
      <dialog ref={dialog} aria-label={labels.title} className={styles.dialog}
        onKeyDown={onKeyDown} onClose={() => setQuery('')}>
        <div className={styles.header}>
          <strong>{labels.title}</strong>
          <button type="button" aria-label={labels.close} className={styles.close} onClick={close}>
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
              strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M5 5l14 14M5 19 19 5" />
            </svg>
          </button>
        </div>
        <input type="search" ref={input} aria-label={labels.title} className={styles.field}
          autoComplete="off" spellCheck={false} value={query} onChange={event => setQuery(event.target.value)} />
        <div role="status" className={styles.status}>{status}</div>
        {hits.map(hit => (
          <a key={hit.url} className={styles.hit} href={hit.url} onClick={close}>
            <strong>{hit.title}</strong>
            <span>{hit.plain_excerpt}</span>
          </a>
        ))}
      </dialog>
    </>
  );
}
