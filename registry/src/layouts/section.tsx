import { RenderNodes, useT, type Node, type SectionProps } from '@tungsten-admin/core';
import { ChevronDownIcon } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { Icon } from '@/components/tungsten/lib/icons';
import { slot } from '@/components/tungsten/lib/slot';

export function Section({ node }: { node: Node }) {
  const props = node.props as SectionProps;
  const [open, setOpen] = useState(!props.collapsed);
  const t = useT();
  const content = (
    <div className={gridClasses(props.columns)}>
      <RenderNodes nodes={node.children} wrap={gridItem} />
    </div>
  );
  const heading = props.heading && (
    <span className="flex items-center gap-2">
      <Icon name={props.icon} className="size-4 text-muted-foreground" />
      {props.heading}
    </span>
  );

  if (props.aside) {
    return (
      <section className="grid gap-4 lg:grid-cols-3 lg:gap-8">
        <div className="flex flex-col gap-1">
          {heading && <h2 className="font-heading text-base font-medium">{heading}</h2>}
          {props.description && <p className="text-sm text-muted-foreground">{props.description}</p>}
        </div>
        <Card size={props.compact ? 'sm' : 'default'} className="lg:col-span-2">
          <CardContent>{content}</CardContent>
        </Card>
      </section>
    );
  }

  const header = (heading || props.description) && (
    <CardHeader>
      {heading && <CardTitle>{heading}</CardTitle>}
      {props.description && <CardDescription>{props.description}</CardDescription>}
    </CardHeader>
  );

  if (props.collapsible) {
    return (
      <Card size={props.compact ? 'sm' : 'default'}>
        <Collapsible open={open} onOpenChange={setOpen}>
          <div className="flex items-start gap-2 pe-(--card-spacing)">
            <div className="flex-1">{header}</div>
            <CollapsibleTrigger
              {...slot(
                <Button type="button" variant="ghost" size="icon-sm" aria-label={t(open ? 'forms.section.collapse' : 'forms.section.expand', { heading: props.heading ?? '' })} />,
                <ChevronDownIcon className={open ? 'rotate-180 transition-transform' : 'transition-transform'} />,
              )}
            />
          </div>
          <CollapsibleContent>
            <CardContent className="pt-(--card-spacing)">{content}</CardContent>
          </CollapsibleContent>
        </Collapsible>
      </Card>
    );
  }

  return (
    <Card size={props.compact ? 'sm' : 'default'}>
      {header}
      <CardContent>{content}</CardContent>
    </Card>
  );
}
