import { useEffect, useRef, useState } from 'react';
import { useFieldEndpoints } from './endpoints.js';
import { useFieldProps, type FieldProps } from './field.js';
import { useSchemaFormState } from './schema-form.js';
import type { FileUploadProps, Node, UploadedFile } from './wire.gen.js';

/** PendingUpload is a file on its way to the server, or one it refused. */
export interface PendingUpload {
  id: string;
  name: string;
  /** progress is the fraction sent, from 0 to 1. */
  progress: number;
  /** error is set when the upload failed; "" when the server sent no message. */
  error?: string;
}

/** addFile returns files with file added: appended, or replacing the one file of a single upload. */
export function addFile(files: UploadedFile[], file: UploadedFile, multiple: boolean): UploadedFile[] {
  return multiple ? [...files, file] : [file];
}

/** moveFile returns files with the file at from moved to to. */
export function moveFile(files: UploadedFile[], from: number, to: number): UploadedFile[] {
  if (to < 0 || to >= files.length || from === to) return files;
  const next = [...files];
  const [moved] = next.splice(from, 1);
  next.splice(to, 0, moved!);

  return next;
}

/** room is how many more files the field takes. */
export function room(files: number, pending: number, props: Pick<FileUploadProps, 'multiple' | 'maxFiles'>): number {
  if (!props.multiple) return 1;
  if (!props.maxFiles) return Infinity;

  return Math.max(0, props.maxFiles - files - pending);
}

let next = 0;

/**
 * useFileUpload holds a file upload field (ADR-015): picked files go to the
 * panel's uploads endpoint at once, with their progress shown, and the
 * field's state holds the staged files' tokens beside the saved files'
 * paths. The form submits only those, as JSON. Removing a staged file
 * deletes it on the server.
 */
export function useFileUpload(node: Node) {
  const field = useFieldProps<FileUploadProps, UploadedFile[] | null>(node);
  const ctx = useSchemaFormState();
  const endpoints = useFieldEndpoints(node.id);
  const props = field.node.props;
  const files = Array.isArray(field.value) ? field.value : [];
  const [pending, setPending] = useState<PendingUpload[]>([]);
  const controllers = useRef(new Map<string, AbortController>());
  const editable = !field.disabled && !field.readOnly;

  useEffect(() => {
    const running = controllers.current;
    return () => running.forEach((c) => c.abort());
  }, []);

  // current reads the value at completion time: other uploads may have
  // finished since this one started.
  const current = (): UploadedFile[] => {
    const value = ctx?.form.getValues(field.path) as unknown;
    return Array.isArray(value) ? (value as UploadedFile[]) : [];
  };
  const update = (id: string, change: Partial<PendingUpload> | null) =>
    setPending((list) => (change === null ? list.filter((p) => p.id !== id) : list.map((p) => (p.id === id ? { ...p, ...change } : p))));

  const upload = async (file: File) => {
    const id = `upload-${++next}`;
    const controller = new AbortController();
    controllers.current.set(id, controller);
    setPending((list) => [...(props.multiple ? list : []), { id, name: file.name, progress: 0 }]);
    try {
      const staged = await endpoints.upload(file, (progress) => update(id, { progress }), controller.signal);
      const before = current();
      field.onChange(addFile(before, staged, props.multiple ?? false));
      if (!props.multiple) discardStaged(before);
      update(id, null);
    } catch (error) {
      if (controller.signal.aborted) return update(id, null);
      update(id, { error: error instanceof Error ? error.message : '' });
    } finally {
      controllers.current.delete(id);
    }
  };

  const discardStaged = (removed: UploadedFile[]) => {
    for (const f of removed) if (f.token) void endpoints.discard(f.token).catch(() => undefined);
  };

  return {
    field,
    props,
    files,
    pending,
    editable,
    /** canAdd reports whether the field takes another file. */
    canAdd: editable && room(files.length, pending.filter((p) => !p.error).length, props) > 0,
    /** add uploads the picked or dropped files, as many as the field takes. */
    add: (picked: File[]) => {
      const take = room(files.length, pending.filter((p) => !p.error).length, props);
      for (const file of picked.slice(0, take === Infinity ? picked.length : take)) void upload(file);
    },
    remove: (index: number) => {
      const removed = files[index];
      field.onChange(files.filter((_, i) => i !== index));
      if (removed) discardStaged([removed]);
    },
    move: (from: number, to: number) => field.onChange(moveFile(files, from, to)),
    /** cancel stops an upload in flight, or dismisses a failed one. */
    cancel: (id: string) => {
      controllers.current.get(id)?.abort();
      update(id, null);
    },
  };
}

export type FileUploadHandle = ReturnType<typeof useFileUpload> & { field: FieldProps<FileUploadProps, UploadedFile[] | null> };
