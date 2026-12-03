import { RenderNodes, ScopeProvider, useRepeater, useT, type Node } from '@tungsten-admin/core';
import { ArrowDownIcon, ArrowUpIcon, ChevronDownIcon, CopyIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { slot } from '@/components/tungsten/lib/slot';

export function RepeaterField({ node }: { node: Node }) {
  const repeater = useRepeater(node);
  const { props, items } = repeater;
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  const t = useT();
  const id = `field-${repeater.path.replaceAll('.', '-')}`;

  return (
    <Field data-invalid={repeater.error ? true : undefined}>
      <FieldLabel id={id} className={props.hiddenLabel ? 'sr-only' : undefined}>
        {props.label}
        {props.required && (
          <span aria-hidden="true" className="text-destructive">
            *
          </span>
        )}
      </FieldLabel>
      <ol aria-labelledby={id} className="flex flex-col gap-3">
        {items.map((item) => {
          const title = repeater.label(item.index) ?? t('forms.repeater.item', { position: item.index + 1 });
          const open = !collapsed[item.key];
          return (
            <li key={item.key} className="rounded-lg border">
              <Collapsible open={open} onOpenChange={(o: boolean) => setCollapsed({ ...collapsed, [item.key]: !o })}>
                <div className="flex items-center gap-1 border-b px-3 py-1.5 text-sm">
                  {props.collapsible ? (
                    <CollapsibleTrigger
                      {...slot(
                        <Button type="button" variant="ghost" size="sm" className="-ms-2 font-medium" />,
                        <>
                          <ChevronDownIcon className={open ? '' : '-rotate-90 rtl:rotate-90'} />
                          {title}
                        </>,
                      )}
                    />
                  ) : (
                    <span className="font-medium">{title}</span>
                  )}
                  <span className="ms-auto flex items-center">
                    {repeater.canReorder && (
                      <>
                        <Button type="button" variant="ghost" size="icon-sm" aria-label={t('forms.repeater.move-up', { item: title })} disabled={item.index === 0} onClick={() => repeater.move(item.index, item.index - 1)}>
                          <ArrowUpIcon />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon-sm"
                          aria-label={t('forms.repeater.move-down', { item: title })}
                          disabled={item.index === items.length - 1}
                          onClick={() => repeater.move(item.index, item.index + 1)}
                        >
                          <ArrowDownIcon />
                        </Button>
                      </>
                    )}
                    {repeater.canClone && (
                      <Button type="button" variant="ghost" size="icon-sm" aria-label={t('forms.repeater.clone', { item: title })} onClick={() => repeater.clone(item.index)}>
                        <CopyIcon />
                      </Button>
                    )}
                    {repeater.canDelete && (
                      <Button type="button" variant="ghost" size="icon-sm" aria-label={t('forms.repeater.delete', { item: title })} onClick={() => repeater.remove(item.index)}>
                        <Trash2Icon />
                      </Button>
                    )}
                  </span>
                </div>
                <CollapsibleContent>
                  <div className={`p-3 ${gridClasses(props.columns)}`}>
                    <ScopeProvider scope={item.scope}>
                      <RenderNodes nodes={node.children} wrap={gridItem} />
                    </ScopeProvider>
                  </div>
                </CollapsibleContent>
              </Collapsible>
            </li>
          );
        })}
      </ol>
      {repeater.canAdd && (
        <Button type="button" variant="outline" size="sm" className="self-start" onClick={repeater.add}>
          <PlusIcon />
          {props.addLabel || t('forms.repeater.add')}
        </Button>
      )}
      {props.helperText && <FieldDescription>{props.helperText}</FieldDescription>}
      <FieldError>{repeater.error}</FieldError>
    </Field>
  );
}
