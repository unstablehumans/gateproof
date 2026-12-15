import React, { useEffect, useRef } from 'react';
import { useLocation } from '@docusaurus/router';
import { useMessages } from '../../messages';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import { groups, guidePath } from '../../navigation.mjs';
import './guides.css';

function revealCurrent(menu) {
  const current = menu?.querySelector('[aria-current="page"]');
  current?.scrollIntoView({ block: 'nearest', behavior: 'instant' });
  return current;
}

export function Guides({ desktop = false, onChoose }) {
  const { locale, text } = useMessages();
  const { pathname } = useLocation();
  const { i18n: { localeConfigs } } = useDocusaurusContext();
  const menu = useRef(null);

  useEffect(() => {
    if (!desktop) return;
    revealCurrent(menu.current);
  }, [desktop, pathname]);

  return (
    <nav ref={menu} aria-label={text.guides} className={desktop ? 'guide-menu guide-sidebar' : 'guide-menu'}>
      {groups.map(group => (
        <div key={group.label} className="guide-group">
          <div className="guide-label">{text[group.label]}</div>
          <ul>
            {group.pages.map(({ path, label }) => {
              const href = localeConfigs.en.baseUrl + guidePath(locale, path).slice(1);
              return (
                <li key={path}>
                  <a href={href} aria-current={pathname === href ? 'page' : undefined} onClick={onChoose}>
                    {text[label]}
                  </a>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </nav>
  );
}

export function GuideDrawer() {
  const { text } = useMessages();
  const trigger = useRef(null);
  const panel = useRef(null);

  useEffect(() => {
    const wide = window.matchMedia('(min-width: 997px)');
    function onResize() {
      if (!wide.matches) return;
      const active = revealCurrent(document.querySelector('.guide-sidebar'));
      if (!panel.current.open) return;
      panel.current.close();
      active?.focus({ preventScroll: true });
    }
    wide.addEventListener('change', onResize);
    return () => wide.removeEventListener('change', onResize);
  }, []);

  function open() {
    panel.current.showModal();
    revealCurrent(panel.current);
  }

  function restoreFocus() {
    if (trigger.current.getClientRects().length) trigger.current.focus({ preventScroll: true });
  }

  function dismiss(event) {
    if (event.target === panel.current && event.clientX >= panel.current.getBoundingClientRect().right) {
      panel.current.close();
    }
  }

  return (
    <>
      <button ref={trigger} type="button" className="clean-btn guide-toggle"
        aria-label={text.openGuides} aria-haspopup="dialog" onClick={open}>
        <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24"
          stroke="currentColor" strokeWidth="2" strokeLinecap="round">
          <path d="M3 5h18M3 12h18M3 19h18"/>
        </svg>
      </button>
      <dialog className="guide-drawer" aria-label={text.guides} ref={panel}
        onClose={restoreFocus} onClick={dismiss}>
        <div className="guide-bar">
          <strong>{text.guides}</strong>
          <button type="button" className="clean-btn guide-close" aria-label={text.closeGuides}
            onClick={() => panel.current.close()}>
            <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24"
              stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <path d="m5 5 14 14M19 5 5 19"/>
            </svg>
          </button>
        </div>
        <Guides onChoose={() => panel.current.close()} />
      </dialog>
    </>
  );
}
