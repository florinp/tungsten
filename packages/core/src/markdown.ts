/** MarkdownEdit is a textarea's text and selection. */
export interface MarkdownEdit {
  text: string;
  start: number;
  end: number;
}

const wraps: Record<string, string> = { bold: '**', italic: '_', strike: '~~', code: '`' };
const prefixes: Record<string, (line: number) => string> = {
  heading: () => '## ',
  bulletList: () => '- ',
  orderedList: (line) => `${line + 1}. `,
  blockquote: () => '> ',
};

/**
 * applyMarkdown runs a markdown editor's toolbar button on the text and
 * selection, and returns the new text and selection. Inline buttons wrap
 * the selection, or unwrap it when it is already wrapped; line buttons
 * prefix each selected line; "codeBlock" fences the selected lines; "link"
 * makes the selection the text of a link to url.
 */
export function applyMarkdown(edit: MarkdownEdit, button: string, url = ''): MarkdownEdit {
  const { text, start, end } = edit;
  const selected = text.slice(start, end);

  const wrap = wraps[button];
  if (wrap) {
    const before = text.slice(start - wrap.length, start);
    const after = text.slice(end, end + wrap.length);
    if (before === wrap && after === wrap) {
      return { text: text.slice(0, start - wrap.length) + selected + text.slice(end + wrap.length), start: start - wrap.length, end: end - wrap.length };
    }
    return { text: text.slice(0, start) + wrap + selected + wrap + text.slice(end), start: start + wrap.length, end: end + wrap.length };
  }

  if (button === 'link') {
    const label = selected || url;
    const link = `[${label}](${url})`;
    return { text: text.slice(0, start) + link + text.slice(end), start: start + 1, end: start + 1 + label.length };
  }

  // Line buttons work on whole lines.
  const lineStart = text.lastIndexOf('\n', start - 1) + 1;
  const nextBreak = text.indexOf('\n', end > start && text[end - 1] === '\n' ? end - 1 : end);
  const lineEnd = nextBreak === -1 ? text.length : nextBreak;
  const lines = text.slice(lineStart, lineEnd).split('\n');

  let block: string;
  if (button === 'codeBlock') {
    block = ['```', ...lines, '```'].join('\n');
  } else {
    const prefix = prefixes[button];
    if (!prefix) return edit;
    const has = lines.every((line, i) => line.startsWith(prefix(i)));
    block = lines.map((line, i) => (has ? line.slice(prefix(i).length) : prefix(i) + line)).join('\n');
  }

  return { text: text.slice(0, lineStart) + block + text.slice(lineEnd), start: lineStart, end: lineStart + block.length };
}
