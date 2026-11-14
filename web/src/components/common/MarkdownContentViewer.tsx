import React from 'react';
import { Button, Segmented } from 'antd';
import clsx from 'clsx';
import { useI18n } from '../../i18n';
import { CopyButton } from './CopyButton';
import styles from './MarkdownContentViewer.module.css';

export type DocumentViewMode = 'rendered' | 'markdown';

export interface MarkdownContentViewerProps {
  content?: string | null;
  contentType?: string | null;
  title?: React.ReactNode;
  meta?: React.ReactNode;
  defaultMode?: DocumentViewMode;
  maxHeight?: number | string;
  emptyText?: string;
  variant?: 'default' | 'thinking';
  className?: string;
}

const DEFAULT_DISPLAY_CHAR_LIMIT = 180_000;

function isSafeExternalHref(href: string): boolean {
  const trimmed = href.trim();
  return /^https?:\/\//i.test(trimmed) || trimmed.startsWith('/') || trimmed.startsWith('#');
}

function escapePipeCell(text: string): string {
  return text
    .replace(/\r?\n+/g, '<br/>')
    .replace(/\s+/g, ' ')
    .replace(/\|/g, '\\|')
    .trim();
}

function htmlTableElementToMarkdown(tableEl: Element): string {
  const rows: string[][] = [];
  const trList = Array.from(tableEl.querySelectorAll('tr'));
  for (const tr of trList) {
    const cells = Array.from(tr.querySelectorAll(':scope > th, :scope > td'));
    if (cells.length === 0) continue;
    const rowCells: string[] = [];
    for (const cell of cells) {
      // Preserve explicit <br> inside table cells
      const clone = cell.cloneNode(true) as Element;
      clone.querySelectorAll('br').forEach((br) => br.replaceWith('\n'));
      const rawText = clone.textContent || '';
      const colspan = Math.min(Math.max(Number(cell.getAttribute('colspan')) || 1, 1), 8);
      const cleaned = escapePipeCell(rawText) || '—';
      for (let i = 0; i < colspan; i += 1) {
        rowCells.push(i === 0 ? cleaned : cleaned);
      }
    }
    if (rowCells.some((c) => c && c !== '—')) {
      rows.push(rowCells);
    }
  }
  if (rows.length === 0) return '';
  const colCount = rows.reduce((max, r) => Math.max(max, r.length), 0);
  if (colCount === 0) return '';
  const normalized = rows.map((r) => {
    const padded = [...r];
    while (padded.length < colCount) padded.push('');
    return padded;
  });
  const head = normalized[0];
  const sep = head.map(() => '---');
  const body = normalized.slice(1);
  const lines = [
    `| ${head.join(' | ')} |`,
    `| ${sep.join(' | ')} |`,
    ...body.map((r) => `| ${r.join(' | ')} |`),
  ];
  return `\n${lines.join('\n')}\n`;
}

function inlineDomToMarkdown(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) {
    return (node.nodeValue || '').replace(/\s+/g, ' ');
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return '';
  const el = node as Element;
  const tag = el.tagName.toLowerCase();
  if (tag === 'script' || tag === 'style' || tag === 'noscript' || tag === 'svg') return '';
  if (tag === 'br') return '<br/>';
  const inner = Array.from(el.childNodes).map(inlineDomToMarkdown).join('');
  const trimmed = inner.trim();
  if (!trimmed) return '';
  if (tag === 'code') return `\`${trimmed.replace(/`/g, "'")}\``;
  if (tag === 'strong' || tag === 'b') return `**${trimmed}**`;
  if (tag === 'em' || tag === 'i') return `*${trimmed}*`;
  if (tag === 'a') {
    const href = el.getAttribute('href') || '';
    if (href && isSafeExternalHref(href) && !href.startsWith('#')) {
      return `[${trimmed}](${href})`;
    }
    return trimmed;
  }
  return inner;
}

function blockDomToMarkdown(node: Node, out: string[]): void {
  if (node.nodeType === Node.TEXT_NODE) {
    const txt = (node.nodeValue || '').trim();
    if (txt) out.push(txt);
    return;
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return;
  const el = node as Element;
  const tag = el.tagName.toLowerCase();
  if (
    tag === 'script' ||
    tag === 'style' ||
    tag === 'noscript' ||
    tag === 'svg' ||
    tag === 'iframe' ||
    tag === 'nav' ||
    tag === 'footer'
  ) {
    return;
  }

  if (/^h[1-6]$/.test(tag)) {
    const level = Number(tag.slice(1));
    const txt = Array.from(el.childNodes).map(inlineDomToMarkdown).join('').trim();
    if (txt) out.push(`\n${'#'.repeat(level)} ${txt}\n`);
    return;
  }

  if (tag === 'hr') {
    out.push('\n---\n');
    return;
  }

  if (tag === 'table') {
    const mdTable = htmlTableElementToMarkdown(el);
    if (mdTable) out.push(mdTable);
    return;
  }

  if (tag === 'pre') {
    const codeText = (el.textContent || '').replace(/\r\n/g, '\n').trimEnd();
    if (codeText.trim()) {
      out.push(`\n\`\`\`\n${codeText}\n\`\`\`\n`);
    }
    return;
  }

  if (tag === 'ul' || tag === 'ol') {
    const isOrdered = tag === 'ol';
    const items = Array.from(el.querySelectorAll(':scope > li'));
    if (items.length > 0) {
      const lines = items
        .map((li, idx) => {
          const itemText = Array.from(li.childNodes)
            .map(inlineDomToMarkdown)
            .join('')
            .replace(/\s+/g, ' ')
            .trim();
          if (!itemText) return '';
          return isOrdered ? `${idx + 1}. ${itemText}` : `- ${itemText}`;
        })
        .filter(Boolean);
      if (lines.length > 0) out.push(`\n${lines.join('\n')}\n`);
    }
    return;
  }

  if (tag === 'blockquote') {
    const quoteText = (el.textContent || '').replace(/\s+/g, ' ').trim();
    if (quoteText) out.push(`\n> ${quoteText}\n`);
    return;
  }

  if (tag === 'p') {
    const para = Array.from(el.childNodes).map(inlineDomToMarkdown).join('').trim();
    if (para) out.push(`\n${para}\n`);
    return;
  }

  // Container elements (div, section, article, main, dl, etc.):
  // Check if it only contains inline/text nodes without block children
  const hasBlockChild = Array.from(el.children).some((c) =>
    /^(div|section|article|main|p|h[1-6]|table|ul|ol|pre|blockquote|hr|dl|header)$/i.test(
      c.tagName,
    ),
  );
  if (!hasBlockChild) {
    const line = Array.from(el.childNodes).map(inlineDomToMarkdown).join('').trim();
    if (line) out.push(line);
    return;
  }
  for (const child of Array.from(el.childNodes)) {
    blockDomToMarkdown(child, out);
  }
}

function convertHtmlToMarkdown(rawHtml: string): string {
  if (typeof DOMParser === 'undefined') return rawHtml;
  const boundedHtml = rawHtml.length > 1_200_000 ? rawHtml.slice(0, 1_200_000) : rawHtml;
  const doc = new DOMParser().parseFromString(boundedHtml, 'text/html');
  doc.querySelectorAll('script, style, svg, noscript, iframe').forEach((el) => el.remove());

  const root =
    doc.querySelector(
      'main, article, [role="main"], .markdown-body, .doc-content, .rno-markdown',
    ) || doc.body;
  if (!root) return rawHtml;

  const chunks: string[] = [];
  if (doc.title && doc.title.trim()) {
    chunks.push(`# ${doc.title.trim()}\n`);
  }
  for (const child of Array.from(root.childNodes)) {
    blockDomToMarkdown(child, chunks);
  }
  const md = chunks
    .join('\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
  return md || (root.textContent || '').replace(/\n{3,}/g, '\n\n').trim() || rawHtml;
}

function convertInlineHtmlTablesInMarkdown(md: string): string {
  if (!/<table\b/i.test(md) || typeof DOMParser === 'undefined') return md;
  return md.replace(/<table\b[\s\S]*?<\/table>/gi, (match) => {
    const doc = new DOMParser().parseFromString(match, 'text/html');
    const tbl = doc.querySelector('table');
    return tbl ? htmlTableElementToMarkdown(tbl) || match : match;
  });
}

function normalizeDocumentToMarkdown(raw: string, contentType?: string | null): {
  markdown: string;
  detectedKind: 'markdown' | 'html' | 'json';
} {
  const normalizedRaw = raw.replace(/\r\n/g, '\n');
  const trimmed = normalizedRaw.trim();
  const ct = (contentType || '').toLowerCase();

  // Detect JSON
  if (ct.includes('json') || trimmed.startsWith('{') || trimmed.startsWith('[')) {
    try {
      const parsed = JSON.parse(trimmed);
      const pretty = JSON.stringify(parsed, null, 2);
      return {
        markdown: `\`\`\`json\n${pretty}\n\`\`\``,
        detectedKind: 'json',
      };
    } catch {
      // Fall through if not valid JSON
    }
  }

  // Detect HTML
  if (
    ct.includes('text/html') ||
    ct.includes('application/xhtml') ||
    ct.includes('html') ||
    /^<!doctype\s+html/i.test(trimmed) ||
    /^<(?:html|head|body)\b/i.test(trimmed)
  ) {
    return {
      markdown: convertHtmlToMarkdown(normalizedRaw),
      detectedKind: 'html',
    };
  }

  return {
    markdown: convertInlineHtmlTablesInMarkdown(normalizedRaw),
    detectedKind: 'markdown',
  };
}

function splitMarkdownPipeRow(rawLine: string): string[] {
  const trimmed = rawLine.trim().replace(/^\|/, '').replace(/\|$/, '');
  const cells: string[] = [];
  let cur = '';
  for (let i = 0; i < trimmed.length; i += 1) {
    const ch = trimmed[i];
    if (ch === '\\' && i + 1 < trimmed.length && trimmed[i + 1] === '|') {
      cur += '|';
      i += 1;
      continue;
    }
    if (ch === '|') {
      cells.push(cur.trim());
      cur = '';
      continue;
    }
    cur += ch;
  }
  cells.push(cur.trim());
  return cells;
}

type CellAlign = 'left' | 'center' | 'right' | undefined;

function parseSeparatorAlignments(cells: string[]): CellAlign[] | null {
  if (cells.length === 0) return null;
  const aligns: CellAlign[] = [];
  for (const c of cells) {
    const t = c.trim();
    if (!/^:?-{2,}:?$/.test(t)) return null;
    if (t.startsWith(':') && t.endsWith(':')) aligns.push('center');
    else if (t.endsWith(':')) aligns.push('right');
    else if (t.startsWith(':')) aligns.push('left');
    else aligns.push(undefined);
  }
  return aligns;
}

const INLINE_TOKEN_SOURCE =
  '(`[^`\\n]+`|\\*\\*[^*\\n]+\\*\\*|__[^_\\n]+__|~~[^~\\n]+~~|\\[[^\\]\\n]+\\]\\([^)\\s\\n]+\\)|<https?:\\/\\/[^>\\s\\n]+>|<br\\s*\\/?>|<a\\b[^>]*><\\/a>|\\*[^*\\s\\n][^*\\n]*\\*)';

function renderInlineMarkdown(text: string, keyPrefix = 'in', depth = 0): React.ReactNode {
  if (!text) return null;
  if (depth > 4 || text.length > 20_000) return text;

  const tokenRe = new RegExp(INLINE_TOKEN_SOURCE, 'g');
  const parts: React.ReactNode[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let guard = 0;

  while ((match = tokenRe.exec(text)) !== null) {
    guard += 1;
    if (guard > 2000 || match[0].length === 0) break;

    if (match.index > lastIndex) {
      parts.push(text.slice(lastIndex, match.index));
    }
    const token = match[0];
    const k = `${keyPrefix}-${match.index}`;

    if (/^<a\b[^>]*><\/a>$/i.test(token)) {
      // Drop empty HTML anchor markers such as <a id="section"></a> in rendered mode
    } else if (/^<br\s*\/?>$/i.test(token)) {
      parts.push(<br key={k} />);
    } else if (token.startsWith('`') && token.endsWith('`')) {
      parts.push(
        <code key={k} className={styles['inline-code']}>
          {token.slice(1, -1)}
        </code>,
      );
    } else if (
      (token.startsWith('**') && token.endsWith('**')) ||
      (token.startsWith('__') && token.endsWith('__'))
    ) {
      parts.push(<strong key={k}>{renderInlineMarkdown(token.slice(2, -2), k, depth + 1)}</strong>);
    } else if (token.startsWith('~~') && token.endsWith('~~')) {
      parts.push(<del key={k}>{renderInlineMarkdown(token.slice(2, -2), k, depth + 1)}</del>);
    } else if (token.startsWith('*') && token.endsWith('*')) {
      parts.push(<em key={k}>{renderInlineMarkdown(token.slice(1, -1), k, depth + 1)}</em>);
    } else if (token.startsWith('<http') && token.endsWith('>')) {
      const url = token.slice(1, -1);
      parts.push(
        <a
          key={k}
          href={url}
          target="_blank"
          rel="noopener noreferrer"
          className={styles['link']}
        >
          {url}
        </a>,
      );
    } else if (token.startsWith('[')) {
      const closeBracket = token.indexOf('](');
      if (closeBracket > 0) {
        const label = token.slice(1, closeBracket);
        const href = token.slice(closeBracket + 2, -1);
        if (isSafeExternalHref(href)) {
          parts.push(
            <a
              key={k}
              href={href}
              target={href.startsWith('#') ? undefined : '_blank'}
              rel={href.startsWith('#') ? undefined : 'noopener noreferrer'}
              className={styles['link']}
            >
              {renderInlineMarkdown(label, k, depth + 1)}
            </a>,
          );
        } else {
          parts.push(label);
        }
      } else {
        parts.push(token);
      }
    } else {
      parts.push(token);
    }
    lastIndex = match.index + token.length;
  }

  if (lastIndex < text.length) {
    parts.push(text.slice(lastIndex));
  }
  if (parts.length === 0) return null;
  return parts.length === 1 ? parts[0] : parts;
}

function renderMarkdownBlocks(markdownText: string): React.ReactNode {
  const lines = markdownText.split('\n');
  let startIdx = 0;
  const frontmatterEntries: Array<[string, string]> = [];

  // Parse optional leading YAML frontmatter (`--- ... ---`)
  if (lines[0]?.trim() === '---') {
    let endFm = -1;
    for (let i = 1; i < Math.min(lines.length, 35); i += 1) {
      if (lines[i].trim() === '---') {
        endFm = i;
        break;
      }
    }
    if (endFm > 1) {
      for (let i = 1; i < endFm; i += 1) {
        const kv = /^([A-Za-z0-9_-]+):\s*(.+)$/.exec(lines[i].trim());
        if (kv) {
          frontmatterEntries.push([kv[1], kv[2].replace(/^['"]|['"]$/g, '')]);
        }
      }
      startIdx = endFm + 1;
    }
  }

  const elements: React.ReactNode[] = [];
  if (frontmatterEntries.length > 0) {
    elements.push(
      <div key="frontmatter" className={styles['frontmatter']}>
        {frontmatterEntries.map(([k, v]) => (
          <span key={k}>
            <strong>{k}:</strong> {v}
          </span>
        ))}
      </div>,
    );
  }

  let ulItems: string[] = [];
  let olItems: string[] = [];
  let quoteLines: string[] = [];
  let tableLines: string[] = [];
  let fenceMarker: string | null = null;
  let codeLines: string[] = [];

  const flushUl = (key: string) => {
    if (ulItems.length === 0) return;
    elements.push(
      <ul key={`ul-${key}`} className={styles['list']}>
        {ulItems.map((item, idx) => (
          <li key={idx}>{renderInlineMarkdown(item, `ul-${key}-${idx}`)}</li>
        ))}
      </ul>,
    );
    ulItems = [];
  };

  const flushOl = (key: string) => {
    if (olItems.length === 0) return;
    elements.push(
      <ol key={`ol-${key}`} className={styles['list']}>
        {olItems.map((item, idx) => (
          <li key={idx}>{renderInlineMarkdown(item, `ol-${key}-${idx}`)}</li>
        ))}
      </ol>,
    );
    olItems = [];
  };

  const flushQuote = (key: string) => {
    if (quoteLines.length === 0) return;
    elements.push(
      <blockquote key={`bq-${key}`} className={styles['blockquote']}>
        {quoteLines.map((q, idx) => (
          <div key={idx}>{renderInlineMarkdown(q, `bq-${key}-${idx}`)}</div>
        ))}
      </blockquote>,
    );
    quoteLines = [];
  };

  const flushTable = (key: string) => {
    if (tableLines.length === 0) return;
    const parsedRows = tableLines.map(splitMarkdownPipeRow);
    tableLines = [];
    if (parsedRows.length === 1) {
      elements.push(
        <p key={`p-tbl-${key}`} className={styles['paragraph']}>
          {renderInlineMarkdown(parsedRows[0].join(' | '), `pt-${key}`)}
        </p>,
      );
      return;
    }
    const head = parsedRows[0];
    const maybeAlign = parseSeparatorAlignments(parsedRows[1]);
    const bodyRows = maybeAlign
      ? parsedRows.slice(2).filter((r) => !parseSeparatorAlignments(r))
      : parsedRows.slice(1).filter((r) => !parseSeparatorAlignments(r));
    const colCount = Math.max(
      head.length,
      ...bodyRows.map((r) => r.length),
    );

    elements.push(
      <div key={`tbl-${key}`} className={styles['table-wrap']}>
        <table className={styles['table']}>
          <thead>
            <tr>
              {Array.from({ length: colCount }).map((_, cIdx) => (
                <th
                  key={cIdx}
                  style={maybeAlign?.[cIdx] ? { textAlign: maybeAlign[cIdx] } : undefined}
                >
                  {renderInlineMarkdown(head[cIdx] ?? '', `th-${key}-${cIdx}`)}
                </th>
              ))}
            </tr>
          </thead>
          {bodyRows.length > 0 && (
            <tbody>
              {bodyRows.map((row, rIdx) => (
                <tr key={rIdx}>
                  {Array.from({ length: colCount }).map((_, cIdx) => (
                    <td
                      key={cIdx}
                      style={maybeAlign?.[cIdx] ? { textAlign: maybeAlign[cIdx] } : undefined}
                    >
                      {renderInlineMarkdown(row[cIdx] ?? '', `td-${key}-${rIdx}-${cIdx}`)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          )}
        </table>
      </div>,
    );
  };

  const flushAll = (key: string) => {
    flushUl(key);
    flushOl(key);
    flushQuote(key);
    flushTable(key);
  };

  for (let i = startIdx; i < lines.length; i += 1) {
    const line = lines[i];
    const trimmed = line.trim();
    const k = String(i);

    const fenceMatch = /^(```+|~~~+)/.exec(trimmed);
    if (fenceMatch) {
      if (fenceMarker === null) {
        flushAll(k);
        fenceMarker = fenceMatch[1].slice(0, 3);
        codeLines = [];
      } else if (trimmed.startsWith(fenceMarker)) {
        elements.push(
          <pre key={`code-${k}`} className={styles['code-block']}>
            <code>{codeLines.join('\n')}</code>
          </pre>,
        );
        fenceMarker = null;
        codeLines = [];
      } else {
        codeLines.push(line);
      }
      continue;
    }

    if (fenceMarker !== null) {
      codeLines.push(line);
      continue;
    }

    if (!trimmed || /^(?:<a\b[^>]*><\/a>\s*)+$/i.test(trimmed)) {
      flushAll(k);
      continue;
    }

    // GFM Pipe Table line
    if (
      (trimmed.startsWith('|') && trimmed.includes('|', 1)) ||
      (tableLines.length > 0 && trimmed.includes('|'))
    ) {
      flushUl(k);
      flushOl(k);
      flushQuote(k);
      tableLines.push(trimmed);
      continue;
    }
    flushTable(k);

    // Horizontal rule (`---`, `***`, `___`)
    if (/^(?:-{3,}|\*{3,}|_{3,})$/.test(trimmed)) {
      flushAll(k);
      elements.push(<hr key={`hr-${k}`} className={styles['hr']} />);
      continue;
    }

    // Headings
    const headingMatch = /^(#{1,6})\s+(.+)$/.exec(trimmed);
    if (headingMatch) {
      flushAll(k);
      const depth = headingMatch[1].length;
      const headingText = headingMatch[2].replace(/\s+#+\s*$/, '');
      if (depth === 1) {
        elements.push(
          <h1 key={`h1-${k}`} className={styles['h1']}>
            {renderInlineMarkdown(headingText, `h1-${k}`)}
          </h1>,
        );
      } else if (depth === 2) {
        elements.push(
          <h2 key={`h2-${k}`} className={styles['h2']}>
            {renderInlineMarkdown(headingText, `h2-${k}`)}
          </h2>,
        );
      } else if (depth === 3) {
        elements.push(
          <h3 key={`h3-${k}`} className={styles['h3']}>
            {renderInlineMarkdown(headingText, `h3-${k}`)}
          </h3>,
        );
      } else {
        elements.push(
          <h4 key={`h4-${k}`} className={styles['h4']}>
            {renderInlineMarkdown(headingText, `h4-${k}`)}
          </h4>,
        );
      }
      continue;
    }

    // Blockquote
    if (trimmed.startsWith('>')) {
      flushUl(k);
      flushOl(k);
      quoteLines.push(trimmed.replace(/^>\s?/, ''));
      continue;
    }
    flushQuote(k);

    // Unordered list
    const ulMatch = /^[-*+]\s+(.+)$/.exec(trimmed);
    if (ulMatch) {
      flushOl(k);
      ulItems.push(ulMatch[1]);
      continue;
    }
    flushUl(k);

    // Ordered list
    const olMatch = /^\d+\.\s+(.+)$/.exec(trimmed);
    if (olMatch) {
      olItems.push(olMatch[1]);
      continue;
    }
    flushOl(k);

    // Standard paragraph
    elements.push(
      <p key={`p-${k}`} className={styles['paragraph']}>
        {renderInlineMarkdown(trimmed, `p-${k}`)}
      </p>,
    );
  }

  if (fenceMarker !== null && codeLines.length > 0) {
    elements.push(
      <pre key="code-end" className={styles['code-block']}>
        <code>{codeLines.join('\n')}</code>
      </pre>,
    );
  }
  flushAll('end');
  return elements;
}

export const MarkdownContentViewer: React.FC<MarkdownContentViewerProps> = ({
  content,
  contentType,
  title,
  meta,
  defaultMode = 'rendered',
  maxHeight = 460,
  emptyText,
  variant = 'default',
  className,
}) => {
  const { tr } = useI18n();
  const [mode, setMode] = React.useState<DocumentViewMode>(defaultMode);
  const [showFull, setShowFull] = React.useState(false);

  React.useEffect(() => {
    setShowFull(false);
  }, [content]);

  const rawText = content ?? '';
  const hasContent = rawText.trim().length > 0;

  const normalized = React.useMemo(() => {
    if (!hasContent) {
      return { markdown: '', detectedKind: 'markdown' as const };
    }
    return normalizeDocumentToMarkdown(rawText, contentType);
  }, [hasContent, rawText, contentType]);

  const activeText = normalized.markdown;
  const isTruncated = !showFull && activeText.length > DEFAULT_DISPLAY_CHAR_LIMIT;
  const displaySlice = isTruncated
    ? activeText.slice(0, DEFAULT_DISPLAY_CHAR_LIMIT)
    : activeText;

  const renderedNodes = React.useMemo(() => {
    if (!hasContent || mode !== 'rendered') return null;
    return renderMarkdownBlocks(displaySlice);
  }, [hasContent, mode, displaySlice]);

  return (
    <div
      className={clsx(
        styles['viewer'],
        variant === 'thinking' && styles['viewer-thinking'],
        className,
      )}
    >
      <div className={styles['toolbar']}>
        <div className={styles['toolbar-left']}>
          {title && <span className={styles['toolbar-title']}>{title}</span>}
          {meta && <span className={styles['toolbar-meta']}>{meta}</span>}
        </div>
        <div className={styles['toolbar-right']}>
          {hasContent && (
            <>
              <Segmented<DocumentViewMode>
                size="small"
                value={mode}
                onChange={setMode}
                options={[
                  { label: tr('渲染视图', 'Rendered'), value: 'rendered' },
                  { label: tr('Markdown 原文', 'Markdown'), value: 'markdown' },
                ]}
              />
              <CopyButton text={activeText} label={tr('复制原文', 'Copy markdown')} />
            </>
          )}
        </div>
      </div>

      <div
        className={styles['body']}
        style={maxHeight !== 'none' ? { maxHeight } : undefined}
      >
        {!hasContent ? (
          <span className={styles['empty']}>
            {emptyText || tr('暂无内容', 'No content')}
          </span>
        ) : mode === 'rendered' ? (
          <div className={styles['rendered']}>{renderedNodes}</div>
        ) : (
          <pre className={styles['raw-pre']}>{displaySlice}</pre>
        )}

        {isTruncated && (
          <div className={styles['truncate-bar']}>
            <span>
              {tr(
                `当前仅预览前 ${(DEFAULT_DISPLAY_CHAR_LIMIT / 1000).toFixed(0)}K 字符（共 ${activeText.length.toLocaleString()} 字符）`,
                `Previewing first ${(DEFAULT_DISPLAY_CHAR_LIMIT / 1000).toFixed(0)}K of ${activeText.length.toLocaleString()} chars`,
              )}
            </span>
            <Button size="small" type="link" onClick={() => setShowFull(true)}>
              {tr('展开完整内容', 'Show Full Content')}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
};
