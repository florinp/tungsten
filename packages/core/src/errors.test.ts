import { describe, expect, it } from 'vitest';
import { normalizeErrors } from './errors.js';

describe('normalizeErrors', () => {
  it('passes flat messages through', () => {
    expect(normalizeErrors({ title: 'Required.' })).toEqual({ title: 'Required.' });
  });

  it('takes the first message when all errors are sent', () => {
    expect(normalizeErrors({ title: ['Required.', 'Too short.'] })).toEqual({ title: 'Required.' });
  });

  it('selects a named error bag', () => {
    const errors = { 'action:table.main.record.publish': { reason: 'Required.' }, title: 'x' };
    expect(normalizeErrors(errors, 'action:table.main.record.publish')).toEqual({ reason: 'Required.' });
  });

  it('ignores bags when reading the default bag', () => {
    expect(normalizeErrors({ 'action:x': { reason: 'Required.' }, title: 'x' })).toEqual({ title: 'x' });
  });

  it('reads missing errors as none', () => {
    expect(normalizeErrors(undefined)).toEqual({});
  });
});
