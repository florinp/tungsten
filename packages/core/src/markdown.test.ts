import { describe, expect, it } from 'vitest';
import { applyMarkdown } from './markdown.js';

const at = (text: string, start: number, end = start) => ({ text, start, end });

describe('applyMarkdown', () => {
  it('wraps and unwraps the selection', () => {
    const bold = applyMarkdown(at('make this bold', 5, 9), 'bold');
    expect(bold).toEqual({ text: 'make **this** bold', start: 7, end: 11 });
    expect(applyMarkdown(bold, 'bold')).toEqual({ text: 'make this bold', start: 5, end: 9 });
    expect(applyMarkdown(at('x', 1), 'code')).toEqual({ text: 'x``', start: 2, end: 2 });
  });

  it('prefixes and unprefixes each selected line', () => {
    const list = applyMarkdown(at('one\ntwo\nthree', 1, 6), 'orderedList');
    expect(list.text).toBe('1. one\n2. two\nthree');
    expect(applyMarkdown(list, 'orderedList').text).toBe('one\ntwo\nthree');
    expect(applyMarkdown(at('title', 2), 'heading').text).toBe('## title');
    expect(applyMarkdown(at('a\nquote', 3), 'blockquote').text).toBe('a\n> quote');
  });

  it('fences lines as a code block and links the selection', () => {
    expect(applyMarkdown(at('x = 1', 0, 5), 'codeBlock').text).toBe('```\nx = 1\n```');
    expect(applyMarkdown(at('see docs', 4, 8), 'link', 'https://example.com')).toEqual({
      text: 'see [docs](https://example.com)',
      start: 5,
      end: 9,
    });
    expect(applyMarkdown(at('', 0), 'link', 'https://a.b').text).toBe('[https://a.b](https://a.b)');
  });
});
