import React from 'react';
import TOCItems from '@theme/TOCItems';
import { useMessages } from '../../messages';

export default function Outline({ className, ...props }) {
  const { text } = useMessages();
  return (
    <details className={className}>
      <summary>{text.outline}</summary>
      <TOCItems {...props} />
    </details>
  );
}
