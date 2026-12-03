import { useFileUpload, useT, type Node, type UploadedFile } from '@tungsten-admin/core';
import { ArrowDownIcon, ArrowUpIcon, DownloadIcon, ExternalLinkIcon, FileIcon, UploadIcon, XIcon } from 'lucide-react';
import { useRef, useState } from 'react';
import { Button } from '@/components/ui/button';
import { FieldShell } from '@/components/tungsten/lib/field';

/**
 * FileUploadField uploads picked or dropped files at once, with their
 * progress, and lists the field's files with a preview, remove, and
 * up and down buttons to reorder (ADR-015).
 */
export function FileUploadField({ node }: { node: Node }) {
  const upload = useFileUpload(node);
  const { field, props, files, pending } = upload;
  const t = useT();
  const input = useRef<HTMLInputElement>(null);
  const [over, setOver] = useState(false);
  const accept = props.accept?.join(',') || (props.image ? 'image/*' : undefined);

  const pick = (list: FileList | null) => {
    if (list?.length) upload.add([...list]);
    if (input.current) input.current.value = '';
  };

  return (
    <FieldShell field={field}>
      <div className="flex flex-col gap-2">
        {upload.canAdd && (
          <div
            data-over={over || undefined}
            data-invalid={field.invalid || undefined}
            onDragOver={(event) => {
              event.preventDefault();
              setOver(true);
            }}
            onDragLeave={() => setOver(false)}
            onDrop={(event) => {
              event.preventDefault();
              setOver(false);
              pick(event.dataTransfer.files);
            }}
            className="flex flex-col items-center gap-1 rounded-lg border border-dashed border-input px-4 py-6 text-center text-sm text-muted-foreground data-[invalid]:border-destructive data-[over]:border-ring data-[over]:bg-accent/50"
          >
            <UploadIcon className="size-5" />
            <p>
              {t('forms.file-upload.drop')}{' '}
              <button type="button" className="font-medium text-foreground underline-offset-4 hover:underline" onClick={() => input.current?.click()}>
                {t('forms.file-upload.browse')}
              </button>
            </p>
            <input
              ref={input}
              id={field.id}
              type="file"
              className="sr-only"
              tabIndex={-1}
              accept={accept}
              multiple={props.multiple}
              aria-describedby={field.describedBy}
              onChange={(event) => pick(event.target.files)}
            />
          </div>
        )}
        {(files.length > 0 || pending.length > 0) && (
          <ul className="flex flex-col gap-2">
            {files.map((file, index) => (
              <li key={file.token ?? file.path ?? index} className="flex items-center gap-3 rounded-lg border p-2 text-sm">
                <Preview file={file} image={props.image} />
                <span className="min-w-0 flex-1 truncate">{file.name}</span>
                {file.url && props.openable && (
                  <Button size="icon-sm" variant="ghost" aria-label={t('forms.file-upload.open', { name: file.name })} onClick={() => window.open(file.url, '_blank', 'noopener')} type="button">
                    <ExternalLinkIcon />
                  </Button>
                )}
                {file.url && file.path && props.downloadable && (
                  <a className="inline-flex size-7 items-center justify-center rounded-md hover:bg-accent" href={file.url} download={file.name} aria-label={t('forms.file-upload.download', { name: file.name })}>
                    <DownloadIcon className="size-4" />
                  </a>
                )}
                {upload.editable && props.reorderable && props.multiple && (
                  <>
                    <Button size="icon-sm" variant="ghost" type="button" disabled={index === 0} aria-label={t('forms.file-upload.move-up', { name: file.name })} onClick={() => upload.move(index, index - 1)}>
                      <ArrowUpIcon />
                    </Button>
                    <Button size="icon-sm" variant="ghost" type="button" disabled={index === files.length - 1} aria-label={t('forms.file-upload.move-down', { name: file.name })} onClick={() => upload.move(index, index + 1)}>
                      <ArrowDownIcon />
                    </Button>
                  </>
                )}
                {upload.editable && (
                  <Button size="icon-sm" variant="ghost" type="button" aria-label={t('forms.file-upload.remove', { name: file.name })} onClick={() => upload.remove(index)}>
                    <XIcon />
                  </Button>
                )}
              </li>
            ))}
            {pending.map((p) => (
              <li key={p.id} data-failed={p.error !== undefined || undefined} className="flex items-center gap-3 rounded-lg border p-2 text-sm data-[failed]:border-destructive">
                <FileIcon className="size-8 shrink-0 text-muted-foreground" />
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <span className="truncate">{p.name}</span>
                  {p.error === undefined ? (
                    <div
                      role="progressbar"
                      aria-label={t('forms.file-upload.uploading', { name: p.name })}
                      aria-valuemin={0}
                      aria-valuemax={100}
                      aria-valuenow={Math.round(p.progress * 100)}
                      className="h-1 overflow-hidden rounded-full bg-muted"
                    >
                      <div className="h-full bg-primary transition-[width]" style={{ width: `${p.progress * 100}%` }} />
                    </div>
                  ) : (
                    <span role="alert" className="text-destructive">
                      {p.error || t('forms.file-upload.failed', { name: p.name })}
                    </span>
                  )}
                </div>
                <Button size="icon-sm" variant="ghost" type="button" aria-label={t('forms.file-upload.remove', { name: p.name })} onClick={() => upload.cancel(p.id)}>
                  <XIcon />
                </Button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </FieldShell>
  );
}

function Preview({ file, image }: { file: UploadedFile; image?: boolean }) {
  if (file.url && (image || file.mime?.startsWith('image/') || /\.(png|jpe?g|gif|webp|avif|svg)$/i.test(file.path ?? ''))) {
    return <img src={file.url} alt="" className="size-10 shrink-0 rounded-md border object-cover" />;
  }

  return <FileIcon className="size-8 shrink-0 text-muted-foreground" />;
}
