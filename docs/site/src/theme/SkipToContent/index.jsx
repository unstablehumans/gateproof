import React from 'react';
import { useMessages } from "../../messages";

function focusArticle(event) {
  const main = document.querySelector('main');
  if (!main) return;
  event.preventDefault();
  // Removing tabindex immediately after focus makes Chromium drop focus.
  main.tabIndex = -1;
  main.focus();
}

export default function SkipToContent() {
  const { text } = useMessages();
  return <a href="#__docusaurus_skipToContent_fallback" className="docs-skip" onClick={focusArticle}>{text.skip}</a>;
}
