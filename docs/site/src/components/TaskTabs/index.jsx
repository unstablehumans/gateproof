import React, { Children, cloneElement, isValidElement, useSyncExternalStore } from 'react';
import { useHistory, useLocation } from '@docusaurus/router';
import { useScrollPositionBlocker } from '@docusaurus/theme-common/internal';
import './tabs.css';

const key = 'gateproof.docs.interface';
const listeners = new Set();
let current;

function subscribe(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function preference() {
  if (current) return current;
  try {
    return localStorage.getItem(key) === 'cli' ? 'cli' : 'web';
  } catch {
    return 'web';
  }
}

// Keep all steps synchronized in this document even if storage is blocked.
function remember(value) {
  current = value;
  try {
    localStorage.setItem(key, value);
  } catch {
    // The choice will last until the next full page load.
  }
  listeners.forEach(notify => notify());
}

export default function TaskTabs({ section, children }) {
  const history = useHistory();
  const location = useLocation();
  const params = new URLSearchParams(location.search);
  const saved = useSyncExternalStore(subscribe, preference, () => 'web');
  const selected = params.get('interface') === 'web' ? 'web' : saved;
  const { blockElementScrollPositionUntilNextRender } = useScrollPositionBlocker();

  function choose(button, value) {
    if (selected !== value) blockElementScrollPositionUntilNextRender(button);
    remember(value);
    // A contextual link overrides the preference only until an explicit choice.
    if (params.has('interface')) {
      params.delete('interface');
      history.replace({ ...location, search: params.toString() });
    }
  }

  function navigate(event) {
    const [web, cli] = event.currentTarget.children;
    const other = event.target === web ? cli : web;
    const next = { ArrowLeft: other, ArrowRight: other, Home: web, End: cli }[event.key];
    if (!next) return;
    event.preventDefault();
    next.focus();
    next.click();
  }

  return (
    <div className="task-tabs">
      <div role="tablist" aria-labelledby={section} onKeyDown={navigate} data-pagefind-ignore>
        {['web', 'cli'].map(value => (
          <button key={value} type="button" role="tab" id={section + '-tab-' + value}
            aria-selected={selected === value} tabIndex={selected === value ? 0 : -1}
            aria-controls={section + '-panel-' + value}
            onClick={event => choose(event.currentTarget, value)}>
            {value === 'web' ? 'Web' : 'CLI'}
          </button>
        ))}
      </div>
      {Children.map(children, child => {
        if (!isValidElement(child)) return null;
        const value = child.props['data-interface'];
        return cloneElement(child, {
          role: 'tabpanel', tabIndex: 0, hidden: selected !== value,
          id: section + '-panel-' + value, 'aria-labelledby': section + '-tab-' + value,
        });
      })}
    </div>
  );
}
