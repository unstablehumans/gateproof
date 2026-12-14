import React from 'react';
import TOC from '@theme-original/TOC';
import { useMessages } from '../../messages';

export default function Outline(props) {
  const { text } = useMessages();
  return (
    <nav className="docs-outline" aria-label={text.outline}>
      <strong>{text.outline}</strong>
      <TOC {...props} />
    </nav>
  );
}
