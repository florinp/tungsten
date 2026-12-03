import { describe, expect, it } from 'vitest';
import { applyMask } from './mask.js';

describe('applyMask', () => {
  it('places digits around literals', () => {
    expect(applyMask('(000) 000-0000', '5551234567')).toBe('(555) 123-4567');
    expect(applyMask('(000) 000-0000', '555')).toBe('(555');
    expect(applyMask('(000) 000-0000', '5551')).toBe('(555) 1');
  });

  it('accepts input that already has the literals', () => {
    expect(applyMask('(000) 000-0000', '(555) 123-4567')).toBe('(555) 123-4567');
    expect(applyMask('0000-00-00', '2026-12-03')).toBe('2026-12-03');
  });

  it('skips characters a slot does not accept', () => {
    expect(applyMask('aa-000', '1ab-x22z3')).toBe('ab-223');
    expect(applyMask('***-***', 'a1!b2c3d')).toBe('a1b-2c3');
  });

  it('stops at the end of the pattern', () => {
    expect(applyMask('00', '12345')).toBe('12');
  });

  it('treats an escaped slot character as a literal', () => {
    expect(applyMask('\\a-00', '12')).toBe('a-12');
  });

  it('leaves an empty value empty', () => {
    expect(applyMask('(000)', '')).toBe('');
  });
});
