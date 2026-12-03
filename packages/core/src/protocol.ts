import { PROTOCOL } from './wire.gen.js';

/** The version of this package, which matches the Go module's. */
export const VERSION = '0.1.0';

export interface ProtocolCheck {
  status: 'ok' | 'warning' | 'error';
  message: string;
}

interface Versioned {
  protocol: number;
  version: string;
}

/**
 * checkProtocol compares the server's protocol and version with this
 * package's. A different protocol can't render pages correctly, so it is an
 * error; a different version only warns (ADR-003).
 */
export function checkProtocol(server: Versioned, client: Versioned = { protocol: PROTOCOL, version: VERSION }): ProtocolCheck {
  if (server.protocol !== client.protocol) {
    return {
      status: 'error',
      message: `The admin UI speaks protocol ${client.protocol}, but the server speaks protocol ${server.protocol}. Run \`laravel tungsten:upgrade\` to update the installed UI.`,
    };
  }
  if (server.version !== client.version) {
    return {
      status: 'warning',
      message: `The server runs Tungsten ${server.version} and the admin UI ${client.version}. Run \`laravel tungsten:upgrade\` to match them.`,
    };
  }

  return { status: 'ok', message: '' };
}
