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

describe('checkProtocol messages', () => {
  it('uses the server messages when it sends them', () => {
    const result = checkProtocol(
      { protocol: 1, version: '0.2.0', messages: { 'protocol.version': 'Server :server, UI :client.' } },
      { protocol: 1, version: '0.1.0' },
    );
    expect(result.message).toBe('Server 0.2.0, UI 0.1.0.');
  });

  it('falls back to English without messages', () => {
    expect(checkProtocol({ protocol: 2, version: '0.2.0' }, { protocol: 1, version: '0.1.0' }).message).toBe(
      'The admin UI speaks protocol 1, but the server speaks protocol 2. Run `laravel tungsten:upgrade` to update the installed UI.',
    );
  });
});
