import { RenderNodes, ScopeProvider, useBuilder, useT, type Node } from '@tungsten-admin/core';
import { ArrowDownIcon, ArrowUpIcon, ChevronDownIcon, CopyIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { Icon } from '@/components/tungsten/lib/icons';
import { slot } from '@/components/tungsten/lib/slot';

/** BuilderField edits a list of blocks, each with the fields of its kind. */
export function BuilderField({ node }: { node: Node }) {
  const builder = useBuilder(node);
  const { props, items } = builder;
  const t = useT();
  // Saved blocks start folded when the builder is Collapsed; new ones open.
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>(() =>
    props.collapsed ? Object.fromEntries(items.map((item) => [item.key, true])) : {},
  );
  const id = `field-${builder.path.replaceAll('.', '-')}`;

  return (
    <Field data-invalid={builder.error ? true : undefined}>
      <FieldLabel id={id} className={props.hiddenLabel ? 'sr-only' : undefined}>
        {props.label}
        {props.required && (
          <span aria-hidden="true" className="text-destructive">
            *
          </span>
        )}
      </FieldLabel>
      {items.length === 0 && <p className="text-sm text-muted-foreground">{t('forms.builder.empty')}</p>}
      <ol aria-labelledby={id} className="flex flex-col gap-3">
        {items.map((item) => {
          const title = builder.label(item.index);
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
                          <Icon name={item.block?.props.icon} />
                          {title}
                        </>,
                      )}
                    />
                  ) : (
                    <span className="inline-flex items-center gap-1.5 font-medium">
                      <Icon name={item.block?.props.icon} className="size-4" />
                      {title}
                    </span>
                  )}
                  <span className="ms-auto flex items-center">
                    {builder.canReorder && (
                      <>
                        <Button type="button" variant="ghost" size="icon-sm" aria-label={t('forms.repeater.move-up', { item: title })} disabled={item.index === 0} onClick={() => builder.move(item.index, item.index - 1)}>
                          <ArrowUpIcon />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon-sm"
                          aria-label={t('forms.repeater.move-down', { item: title })}
                          disabled={item.index === items.length - 1}
                          onClick={() => builder.move(item.index, item.index + 1)}
                        >
                          <ArrowDownIcon />
                        </Button>
                      </>
                    )}
                    {builder.canClone(item.index) && (
                      <Button type="button" variant="ghost" size="icon-sm" aria-label={t('forms.repeater.clone', { item: title })} onClick={() => builder.clone(item.index)}>
                        <CopyIcon />
                      </Button>
                    )}
                    {builder.canDelete && (
                      <Button type="button" variant="ghost" size="icon-sm" aria-label={t('forms.repeater.delete', { item: title })} onClick={() => builder.remove(item.index)}>
                        <Trash2Icon />
                      </Button>
                    )}
                  </span>
                </div>
                <CollapsibleContent>
                  {item.block ? (
                    <div className={`p-3 ${gridClasses(item.block.props.columns)}`}>
                      <ScopeProvider scope={item.scope}>
                        <RenderNodes nodes={item.block.children} wrap={gridItem} />
                      </ScopeProvider>
                    </div>
                  ) : (
                    <p className="p-3 text-sm text-destructive">{t('forms.builder.unknown', { type: item.type })}</p>
                  )}
                </CollapsibleContent>
              </Collapsible>
            </li>
          );
        })}
      </ol>
      {builder.addable.length > 0 && (
        <DropdownMenu>
          <DropdownMenuTrigger
            {...slot(
              <Button type="button" variant="outline" size="sm" className="self-start" />,
              <>
                <PlusIcon />
                {props.addLabel || t('forms.builder.add')}
              </>,
            )}
          />
          <DropdownMenuContent align="start">
            {builder.addable.map((block) => (
              <DropdownMenuItem key={block.props.name} onClick={() => builder.add(block.props.name)}>
                <Icon name={block.props.icon} />
                {block.props.label}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      {props.helperText && <FieldDescription>{props.helperText}</FieldDescription>}
      <FieldError>{builder.error}</FieldError>
    </Field>
  );
}

/**
 * BuilderBlock draws one kind of block's fields. The builder renders each
 * item's block itself; this renderer is for a block node met elsewhere.
 */
export function BuilderBlock({ node }: { node: Node }) {
  return <RenderNodes nodes={node.children} />;
}
