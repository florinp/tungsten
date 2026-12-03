import { RenderNode, RenderNodes, useCondition, useErrorCount, useT, type Node, type TabProps, type TabsProps } from '@tungsten-admin/core';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { Icon } from '@/components/tungsten/lib/icons';
import { keepMounted, tabsProps } from '@/components/tungsten/lib/slot';

function Trigger({ tab }: { tab: Node }) {
  const props = tab.props as TabProps;
  const visible = useCondition(tab.visible, true);
  const errors = useErrorCount(tab);
  const t = useT();
  if (tab.hidden || !visible) return null;

  return (
    <TabsTrigger value={tab.id}>
      <Icon name={props.icon} />
      {props.label}
      {errors > 0 ? (
        <Badge variant="destructive" aria-label={t.choice('forms.tabs.errors', errors)}>
          {errors}
        </Badge>
      ) : (
        props.badge && <Badge variant="secondary">{props.badge}</Badge>
      )}
    </TabsTrigger>
  );
}

/** TabsLayout shows one tab's components at a time; the others stay in the form. */
export function TabsLayout({ node }: { node: Node }) {
  const props = node.props as TabsProps;
  const tabs = node.children ?? [];
  const [active, setActive] = useState(tabs[0]?.id ?? '');

  return (
    <Tabs {...tabsProps(active, setActive)} orientation={props.vertical ? 'vertical' : 'horizontal'} className="gap-4">
      <TabsList>
        {tabs.map((tab) => (
          <Trigger key={tab.id} tab={tab} />
        ))}
      </TabsList>
      {tabs.map((tab) => (
        <TabsContent key={tab.id} value={tab.id} {...keepMounted} className="data-[hidden]:hidden data-[state=inactive]:hidden">
          <RenderNode node={tab} />
        </TabsContent>
      ))}
    </Tabs>
  );
}

/** TabLayout is one tab's grid of components. */
export function TabLayout({ node }: { node: Node }) {
  const props = node.props as TabProps;

  return (
    <div className={gridClasses(props.columns)}>
      <RenderNodes nodes={node.children} wrap={gridItem} />
    </div>
  );
}
