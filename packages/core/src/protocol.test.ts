import { describe, expect, it } from 'vitest';
import { checkProtocol } from './protocol.js';

describe('checkProtocol', () => {
  it('accepts the same protocol and version', () => {
    expect(checkProtocol({ protocol: 1, version: '0.1.0' }, { protocol: 1, version: '0.1.0' }).status).toBe('ok');
  });

  it('blocks on a protocol mismatch and names the fix', () => {
    const result = checkProtocol({ protocol: 2, version: '0.2.0' }, { protocol: 1, version: '0.1.0' });
    expect(result.status).toBe('error');
    expect(result.message).toContain('laravel tungsten:upgrade');
  });

  it('warns when only the version differs', () => {
    expect(checkProtocol({ protocol: 1, version: '0.1.1' }, { protocol: 1, version: '0.1.0' }).status).toBe('warning');
  });
});
