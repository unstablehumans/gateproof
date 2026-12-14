import React from 'react';
import TOCItems from '@theme/TOCItems';
import { useMessages } from '../../messages';

// Close before fragment navigation so a reload restores the same article offset.
function choose(event) {
  if (event.button || event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
  const link = event.target.closest('a[href^="#"]');
  if (!link) return;
  const heading = document.getElementById(link.hash.slice(1));
  if (!heading) return;
  event.currentTarget.open = false;
  heading.tabIndex = -1;
  heading.focus({ preventScroll: true });
}

export default function Outline({ className, ...props }) {
  const { text } = useMessages();
  return (
    <details className={className} onClickCapture={choose}>
      <summary>{text.outline}</summary>
      <TOCItems {...props} />
    </details>
  );
}
