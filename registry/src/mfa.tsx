import { recoveryCodesFile, useShared, useT, type MFAMethodsProps, type Node, type QRCodeProps, type RecoveryCodesProps } from '@tungsten-admin/core';
import { CheckIcon, CopyIcon, DownloadIcon } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { LinkButton } from '@/components/tungsten/link';

function useCopy(text: string) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    void navigator.clipboard?.writeText(text).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    });
  };

  return { copied, copy };
}

/** QRCodeNode shows the code an authenticator app scans, and the key to type in instead. */
export function QRCodeNode({ node }: { node: Node }) {
  const props = node.props as QRCodeProps;
  const t = useT();
  const { copied, copy } = useCopy(props.secret.replaceAll(' ', ''));

  return (
    <div className="flex flex-col items-center gap-3">
      <img src={props.image} alt={props.label} className="size-48 rounded-md bg-white p-2" />
      <div className="flex items-center gap-2 text-sm">
        <span className="text-muted-foreground">{t('mfa.secret')}</span>
        <code className="rounded bg-muted px-2 py-1 font-mono text-xs">{props.secret}</code>
        <Button type="button" variant="ghost" size="icon-xs" onClick={copy} aria-label={t(copied ? 'mfa.copied' : 'mfa.copy')}>
          {copied ? <CheckIcon /> : <CopyIcon />}
        </Button>
      </div>
    </div>
  );
}

/** RecoveryCodesNode lists new recovery codes, shown once, with buttons to copy and download them. */
export function RecoveryCodesNode({ node }: { node: Node }) {
  const props = node.props as RecoveryCodesProps;
  const t = useT();
  const brand = useShared().panel.brand;
  const text = recoveryCodesFile(brand, props.codes);
  const { copied, copy } = useCopy(text);
  const download = () => {
    const url = URL.createObjectURL(new Blob([text], { type: 'text/plain' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = props.filename;
    link.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="flex flex-col gap-3">
      <ul className="grid grid-cols-2 gap-2 rounded-md bg-muted p-3 font-mono text-sm">
        {props.codes.map((code) => (
          <li key={code}>{code}</li>
        ))}
      </ul>
      <div className="flex gap-2">
        <Button type="button" variant="outline" size="sm" onClick={copy}>
          {copied ? <CheckIcon /> : <CopyIcon />}
          {t(copied ? 'mfa.copied' : 'mfa.copy')}
        </Button>
        <Button type="button" variant="outline" size="sm" onClick={download}>
          <DownloadIcon />
          {t('mfa.download')}
        </Button>
      </div>
    </div>
  );
}

/** MFAMethodsNode lists the user's two-factor methods, each with links to set it up or turn it off. */
export function MFAMethodsNode({ node }: { node: Node }) {
  const props = node.props as MFAMethodsProps;
  const t = useT();

  return (
    <ul className="flex flex-col divide-y rounded-md border">
      {props.methods.map((method) => (
        <li key={method.id} className="flex flex-col gap-2 p-3">
          <div className="flex items-center gap-2">
            <span className="font-medium">{method.label}</span>
            {method.enabled && <Badge variant="secondary">{t('mfa.on')}</Badge>}
          </div>
          {method.description && <p className="text-sm text-muted-foreground">{method.description}</p>}
          {method.actions.length > 0 && (
            <div className="flex flex-wrap gap-2">
              {method.actions.map((action) => (
                <LinkButton key={action.url} link={action} />
              ))}
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}
