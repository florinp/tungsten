import { describe, expect, it } from 'vitest';
import { normalizeCode, recoveryCodesFile } from './mfa.js';

describe('recoveryCodesFile', () => {
  it('lists one code per line under the heading', () => {
    expect(recoveryCodesFile('Blog recovery codes', ['abcde-fghij', 'klmno-pqrst'])).toBe('Blog recovery codes\n\nabcde-fghij\nklmno-pqrst\n');
  });
});

describe('normalizeCode', () => {
  it('keeps the digits of a pasted code', () => {
    expect(normalizeCode(' 123 456 ', 'digits', 6)).toBe('123456');
    expect(normalizeCode('12345678', 'digits', 6)).toBe('123456');
  });

  it('keeps letters and digits in upper case', () => {
    expect(normalizeCode('ab-3d', 'alphanumeric', 6)).toBe('AB3D');
  });
});
