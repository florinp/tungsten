import { createTranslator } from './i18n.js';
import { PROTOCOL } from './wire.gen.js';

/** The version of this package, which matches the Go module's. */
export const VERSION = '1.0.0-rc.1';

export interface ProtocolCheck {
  status: 'ok' | 'warning' | 'error';
  message: string;
}

interface Versioned {
  protocol: number;
  version: string;
}

// English text for when the server sends no messages, as an older server
// with a different protocol may not.
const english: Record<string, string> = {
  'protocol.mismatch': 'The admin UI speaks protocol :client, but the server speaks protocol :server. Run `laravel tungsten:upgrade` to update the installed UI.',
  'protocol.version': 'The server runs Tungsten :server and the admin UI :client. Run `laravel tungsten:upgrade` to match them.',
};

/**
 * checkProtocol compares the server's protocol and version with this
 * package's. A different protocol can't render pages correctly, so it is an
 * error; a different version only warns (ADR-003). The message is in the
 * server's messages when it sends them, else in English.
 */
export function checkProtocol(
  server: Versioned & { messages?: Record<string, string> },
  client: Versioned = { protocol: PROTOCOL, version: VERSION },
): ProtocolCheck {
  const t = createTranslator({ ...english, ...server.messages });
  if (server.protocol !== client.protocol) {
    return { status: 'error', message: t('protocol.mismatch', { client: client.protocol, server: server.protocol }) };
  }
  if (server.version !== client.version) {
    return { status: 'warning', message: t('protocol.version', { client: client.version, server: server.version }) };
  }

  return { status: 'ok', message: '' };
}
