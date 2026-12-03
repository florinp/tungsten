import { useEffect, useMemo, useRef, useState } from 'react';
import { send, type Progress } from './http.js';
import { useShared, useWirePage } from './page.js';
import { useSchemaFormState } from './schema-form.js';
import type { ActionCall, Option, OptionsRequest, OptionsResult, PageRef, UploadedFile, UploadRequest } from './wire.gen.js';
import type { State } from './paths.js';

/**
 * FieldEndpoints are the panel endpoints a field calls for itself: the
 * options search of a select and the uploads of a file upload. Each request
 * names the page, the form and the field, and carries the form's state, so
 * the server checks the page's signature and that the field is visible
 * (ADR-006, ADR-015).
 */
export interface FieldEndpoints {
  searchOptions(search: string, signal?: AbortSignal): Promise<OptionsResult>;
  upload(file: File, onProgress?: (fraction: number) => void, signal?: AbortSignal): Promise<UploadedFile>;
  /** discard deletes a staged file that the form no longer holds. */
  discard(token: string): Promise<void>;
}

/** EndpointContext is what field requests are made from. */
export interface EndpointContext {
  panelPath: string;
  page: PageRef;
  schema: string;
  state(): State;
  mounted?: () => ActionCall;
}

/** UploadError is a refused upload, with the server's message when it sent one. */
export class UploadError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

/** uploadBody is the multipart body of an upload: the request as JSON and the file. */
export function uploadBody(request: UploadRequest, file: Blob, name?: string): FormData {
  const body = new FormData();
  body.append('request', JSON.stringify(request));
  if (name === undefined) body.append('file', file);
  else body.append('file', file, name);

  return body;
}

/** fieldEndpoints returns the endpoints of the field with node ID field. */
export function fieldEndpoints(ctx: EndpointContext, field: string): FieldEndpoints {
  const base = () => ({
    ...ctx.page,
    schema: ctx.schema,
    field,
    state: ctx.state(),
    ...(ctx.mounted ? { mounted: ctx.mounted() } : {}),
  });

  return {
    async searchOptions(search, signal) {
      const body: OptionsRequest = { ...base(), search };
      const res = await send<OptionsResult>({ method: 'post', url: `${ctx.panelPath}/-/options`, data: body, signal });
      if (res.status !== 200 || !res.data) throw new Error(`Tungsten: the options search answered ${res.status}.`);
      return res.data;
    },
    async upload(file, onProgress, signal) {
      const res = await send<UploadedFile & { errors?: Record<string, string[] | string>; message?: string }>({
        method: 'post',
        url: `${ctx.panelPath}/-/uploads`,
        data: uploadBody(base(), file),
        signal,
        onUploadProgress: (p: Progress) => onProgress?.(p.total ? Math.min(1, p.loaded / p.total) : 0),
      });
      if (res.status === 200 && res.data?.token) return res.data;
      throw new UploadError(firstError(res.data) ?? '', res.status);
    },
    async discard(token) {
      await send({ method: 'delete', url: `${ctx.panelPath}/-/uploads/${encodeURIComponent(token)}` });
    },
  };
}

function firstError(data: { errors?: Record<string, string[] | string>; message?: string } | undefined): string | undefined {
  for (const messages of Object.values(data?.errors ?? {})) {
    const first = Array.isArray(messages) ? messages[0] : messages;
    if (first) return first;
  }

  return undefined;
}

/**
 * useFieldEndpoints returns the endpoints of the field with node ID field,
 * in the surrounding schema form.
 */
export function useFieldEndpoints(field: string): FieldEndpoints {
  const ctx = useSchemaFormState();
  const shared = useShared();
  const page = useWirePage();
  const ref = useRef(ctx);
  ref.current = ctx;

  return useMemo(
    () =>
      fieldEndpoints(
        {
          panelPath: shared.panel.path,
          page: { route: page.route, pageKey: page.recordKey ?? '', signature: page.signature },
          schema: ctx?.schema ?? 'form',
          state: () => ref.current?.state() ?? {},
          mounted: ctx?.mounted ? () => ref.current!.mounted!() : undefined,
        },
        field,
      ),
    // The page and form are fixed for the field's life.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [shared.panel.path, page.route, page.recordKey, page.signature, field],
  );
}

export interface OptionsSearchState {
  options: Option[];
  hasMore: boolean;
  loading: boolean;
  failed: boolean;
}

/**
 * OptionsSearch runs a select's server-side search as the user types: one
 * request once typing pauses for delay ms, with older requests aborted, so
 * a slow answer never replaces a newer one.
 */
export class OptionsSearch {
  private timer: ReturnType<typeof setTimeout> | undefined;
  private controller: AbortController | undefined;
  private seq = 0;

  constructor(
    private readonly request: (search: string, signal: AbortSignal) => Promise<OptionsResult>,
    private readonly update: (state: OptionsSearchState) => void,
    private readonly delay = 250,
  ) {}

  /** search searches for term after the delay; now searches at once. */
  search(term: string, now = false): void {
    this.stop();
    const seq = ++this.seq;
    const run = async () => {
      this.controller?.abort();
      const controller = new AbortController();
      this.controller = controller;
      this.update({ options: [], hasMore: false, loading: true, failed: false });
      try {
        const result = await this.request(term, controller.signal);
        if (seq !== this.seq) return;
        this.update({ options: result.options ?? [], hasMore: result.hasMore, loading: false, failed: false });
      } catch {
        if (seq !== this.seq || controller.signal.aborted) return;
        this.update({ options: [], hasMore: false, loading: false, failed: true });
      }
    };
    if (now) void run();
    else this.timer = setTimeout(run, this.delay);
  }

  /** dispose cancels the pending search and the request in flight. */
  dispose(): void {
    this.stop();
    this.seq++;
    this.controller?.abort();
  }

  private stop() {
    if (this.timer !== undefined) clearTimeout(this.timer);
    this.timer = undefined;
  }
}

/**
 * useOptionsSearch searches the options of the select with node ID field
 * on the server while enabled, such as while its popup is open: at once
 * for the empty term, then as term changes.
 */
export function useOptionsSearch(field: string, term: string, enabled: boolean): OptionsSearchState {
  const endpoints = useFieldEndpoints(field);
  const [state, setState] = useState<OptionsSearchState>({ options: [], hasMore: false, loading: false, failed: false });
  const search = useMemo(() => new OptionsSearch((t, signal) => endpoints.searchOptions(t, signal), setState), [endpoints]);
  const first = useRef(true);

  useEffect(() => () => search.dispose(), [search]);
  useEffect(() => {
    if (!enabled) {
      first.current = true;
      return;
    }
    search.search(term, first.current);
    first.current = false;
  }, [search, term, enabled]);

  return state;
}
