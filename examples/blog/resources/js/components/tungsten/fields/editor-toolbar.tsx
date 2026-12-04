import { useT } from '@tungsten-admin/core';
import {
  BoldIcon,
  CodeIcon,
  Heading2Icon,
  Heading3Icon,
  HeadingIcon,
  ItalicIcon,
  LinkIcon,
  ListIcon,
  ListOrderedIcon,
  QuoteIcon,
  Redo2Icon,
  SquareCodeIcon,
  StrikethroughIcon,
  UnderlineIcon,
  Undo2Icon,
  type LucideIcon,
} from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Separator } from '@/components/ui/separator';
import { Toggle } from '@/components/ui/toggle';
import { slot } from '@/components/tungsten/lib/slot';

const icons: Record<string, LucideIcon> = {
  bold: BoldIcon,
  italic: ItalicIcon,
  underline: UnderlineIcon,
  strike: StrikethroughIcon,
  code: CodeIcon,
  h2: Heading2Icon,
  h3: Heading3Icon,
  heading: HeadingIcon,
  bulletList: ListIcon,
  orderedList: ListOrderedIcon,
  blockquote: QuoteIcon,
  codeBlock: SquareCodeIcon,
  link: LinkIcon,
  undo: Undo2Icon,
  redo: Redo2Icon,
};

export interface EditorToolbarProps {
  /** buttons are the toolbar's button names from the server, with "|" between groups. */
  buttons: string[];
  isActive(name: string): boolean;
  run(name: string): void;
  disabled?: boolean;
  /** link is the current link's URL, for the link button's popover. */
  link?: { active: boolean; href: string; apply(url: string): void; remove(): void };
}

/**
 * EditorToolbar draws a rich or markdown editor's formatting buttons. On a
 * phone they keep to one row that scrolls sideways, rather than taking two.
 */
export function EditorToolbar({ buttons, isActive, run, disabled, link }: EditorToolbarProps) {
  const t = useT();

  return (
    <div role="toolbar" aria-label={t('forms.editor.toolbar')} className="flex flex-wrap items-center gap-0.5 border-b p-1 max-sm:flex-nowrap max-sm:overflow-x-auto max-sm:[scrollbar-width:thin] max-sm:*:shrink-0">
      {buttons.map((name, i) => {
        if (name === '|') return <Separator key={i} orientation="vertical" className="mx-1 h-5" />;
        const Icon = icons[name];
        if (!Icon) return null;
        const label = t(`forms.editor.${name}`);
        if (name === 'link' && link) return <LinkButton key={i} label={label} disabled={disabled} {...link} />;
        return (
            <Toggle
              key={i}
              size="sm"
              aria-label={label}
              title={label}
              pressed={isActive(name)}
              disabled={disabled}
              // Keep the editor's selection: the button takes no focus on press.
              onMouseDown={(event) => event.preventDefault()}
              onPressedChange={() => run(name)}
            >
              <Icon />
            </Toggle>
        );
      })}
    </div>
  );
}

function LinkButton({ label, disabled, active, href, apply, remove }: { label: string; disabled?: boolean } & NonNullable<EditorToolbarProps['link']>) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [url, setUrl] = useState('');
  const submit = (event: FormEvent) => {
    event.preventDefault();
    event.stopPropagation();
    if (url.trim()) apply(url.trim());
    setOpen(false);
  };

  return (
    <Popover
      open={open}
      onOpenChange={(next: boolean) => {
        if (next) setUrl(href);
        setOpen(next);
      }}
    >
      <PopoverTrigger
        {...slot(
          <Button type="button" variant={active ? 'secondary' : 'ghost'} size="icon-sm" aria-label={label} title={label} aria-pressed={active} disabled={disabled} />,
          <LinkIcon />,
        )}
      />
      <PopoverContent align="start" className="w-80">
        {/* Not a <form>: the editor sits inside the page's form. */}
        <div className="flex flex-col gap-2" onKeyDown={(event) => event.key === 'Enter' && submit(event)}>
          <Input type="url" aria-label={t('forms.editor.link-url')} placeholder="https://" value={url} onChange={(event) => setUrl(event.target.value)} autoFocus />
          <div className="flex justify-end gap-2">
            {active && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={() => {
                  remove();
                  setOpen(false);
                }}
              >
                {t('forms.editor.link-remove')}
              </Button>
            )}
            <Button type="button" size="sm" onClick={submit}>
              {t('forms.editor.link-apply')}
            </Button>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
