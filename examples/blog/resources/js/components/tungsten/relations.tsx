import { RenderNode, useT, type RelationTab } from '@tungsten-admin/core';
import { Deferred } from '@inertiajs/react';
import { useState } from 'react';
import { Skeleton } from '@/components/ui/skeleton';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { tabsProps } from '@/components/tungsten/lib/slot';

/**
 * Relations shows a record's relation managers under its form: one table
 * of related records per tab. Their rows load after the page, as deferred
 * props (ADR-006).
 */
export function Relations({ relations }: { relations: RelationTab[] }) {
  const [active, setActive] = useState(relations[0]?.name ?? '');
  const t = useT();
  if (relations.length === 0) return null;

  return (
    <section aria-label={t('resources.relations')} className="flex flex-col gap-4">
      <Tabs {...tabsProps(active, setActive)} className="gap-4">
        <TabsList>
          {relations.map((r) => (
            <TabsTrigger key={r.name} value={r.name}>
              {r.label}
            </TabsTrigger>
          ))}
        </TabsList>
        {relations.map((r) => (
          <TabsContent key={r.name} value={r.name}>
            <Deferred data={`data.tables.${r.name}`} fallback={<Skeleton className="h-48 w-full" />}>
              <RenderNode node={r.table} />
            </Deferred>
          </TabsContent>
        ))}
      </Tabs>
    </section>
  );
}
