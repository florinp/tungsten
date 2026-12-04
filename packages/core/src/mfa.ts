/**
 * recoveryCodesFile returns the text of the file recovery codes download
 * as: a heading line, then one code per line.
 */
export function recoveryCodesFile(heading: string, codes: string[]): string {
  return [heading, '', ...codes, ''].join('\n');
}

/**
 * normalizeCode keeps the characters of a typed or pasted one-time code
 * that its pattern allows, up to length: digits only, or letters and
 * digits in upper case.
 */
export function normalizeCode(text: string, pattern: string, length: number): string {
  const kept = pattern === 'alphanumeric' ? text.toUpperCase().replace(/[^A-Z0-9]/g, '') : text.replace(/\D/g, '');

  return kept.slice(0, length);
}
