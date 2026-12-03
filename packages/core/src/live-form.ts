import type { State } from './paths.js';
import type { ActionCall, EvalRequest, EvalResult, Node, PageRef } from './wire.gen.js';

export interface LiveFormOptions {
  page: PageRef;
  /** The schema's ID, such as "form". */
  schema: string;
  /** state returns the form's state as the server reads it. */
  state(): State;
  /** mounted names the action whose modal holds the form, if any. */
  mounted?: () => ActionCall;
  /** request posts an eval request and returns the server's answer. */
  request(body: EvalRequest): Promise<EvalResult>;
  /** set writes a value the server computed, at a server state path. */
  set(path: string, value: unknown): void;
  /** patch replaces rendered nodes by ID. */
  patch(nodes: Node[]): void;
  onError?(error: unknown): void;
}

/**
 * LiveForm sends a form's live changes to the server's eval endpoint and
 * applies the answers (ADR-002). Answers can arrive out of order: one older
 * than an answer already applied is dropped, and a value the user edited
 * after the request left is not overwritten.
 */
export class LiveForm {
  private sent = 0;
  private applied = 0;
  private edits = new Map<string, number>();
  private pending = 0;
  private listeners = new Set<() => void>();

  constructor(private readonly options: LiveFormOptions) {}

  /** edited records that the user changed path. */
  edited(path: string): void {
    this.edits.set(path, this.sent);
  }

  /** busy reports whether a request is in flight. */
  get busy(): boolean {
    return this.pending > 0;
  }

  /** subscribe calls fn when busy changes. */
  subscribe(fn: () => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  /** changed sends a change of the field at the concrete path. */
  async changed(path: string): Promise<void> {
    const seq = ++this.sent;
    this.track(1);
    try {
      const result = await this.options.request({
        ...this.options.page,
        schema: this.options.schema,
        changed: path,
        state: this.options.state(),
        ...(this.options.mounted ? { mounted: this.options.mounted() } : {}),
      });
      if (seq < this.applied) return;
      this.applied = seq;
      if (result.patch?.length) this.options.patch(result.patch);
      for (const [key, value] of Object.entries(result.set ?? {})) {
        if ((this.edits.get(key) ?? -1) >= seq) continue;
        this.options.set(key, value);
      }
    } catch (error) {
      this.options.onError?.(error);
    } finally {
      this.track(-1);
    }
  }

  private track(delta: number) {
    this.pending += delta;
    this.listeners.forEach((fn) => fn());
  }
}
