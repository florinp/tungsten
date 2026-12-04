import {
  RenderNode,
  RenderNodes,
  useT,
  useWidget,
  useWidgetFilter,
  widgetDataProp,
  type ChartData,
  type ChartWidgetProps,
  type Node,
  type StatsData,
  type StatsWidgetProps,
  type WidgetProps,
  type WidgetsProps,
} from '@tungsten-admin/core';
import { Deferred } from '@inertiajs/react';
import { lazy, Suspense, useCallback, useEffect, useRef, type ReactNode } from 'react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { gridClasses, gridItem } from '@/components/tungsten/lib/grid';
import { Icon } from '@/components/tungsten/lib/icons';
import { selectRoot } from '@/components/tungsten/lib/slot';
import { textColor } from '@/components/tungsten/lib/theme';
import { cn } from '@/lib/utils';

// Recharts is loaded only when a page shows a chart or a sparkline, so
// pages without one don't download it (R12).
const ChartView = lazy(() => import('@/components/tungsten/widgets/chart-view'));
const Sparkline = lazy(() => import('@/components/tungsten/widgets/chart-view').then((m) => ({ default: m.Sparkline })));

/** WidgetsGrid lays out a dashboard's widgets, or a resource page's. */
export function WidgetsGrid({ node }: { node: Node }) {
  const props = node.props as WidgetsProps;

  return (
    <div className={gridClasses(props.columns)}>
      <RenderNodes nodes={node.children} wrap={gridItem} />
    </div>
  );
}

const HEIGHTS = 'tungsten.widget-heights';

// A widget's height is kept by page and widget ID: pages can reuse an ID.
const heightKey = (id: string) => `${window.location.pathname}#${id}`;

function storedHeights(): Record<string, number> {
  try {
    return JSON.parse(window.sessionStorage.getItem(HEIGHTS) ?? '{}') as Record<string, number>;
  } catch {
    return {};
  }
}

/**
 * WidgetData shows a widget's data once its deferred group has loaded: a
 * skeleton until then, and an error when it failed. The skeleton takes the
 * height the data took on the last visit in this tab, so the page doesn't
 * jump when the data arrives: a skeleton can't know, say, whether a stat
 * will have a sparkline.
 */
export function WidgetData({ node, fallback, children }: { node: Node; fallback: ReactNode; children: () => ReactNode }) {
  const t = useT();

  // The height is set after rendering, so the server's HTML still matches.
  const reserve = useCallback(
    (el: HTMLDivElement | null) => {
      const height = el && storedHeights()[heightKey(node.id)];
      if (el && height) el.style.height = `${height}px`;
    },
    [node.id],
  );

  return (
    <Deferred
      data={widgetDataProp(node)}
      fallback={
        <div ref={reserve} className="overflow-hidden">
          {fallback}
        </div>
      }
      rescue={
        <Alert variant="destructive">
          <AlertDescription>{t('widgets.error')}</AlertDescription>
        </Alert>
      }
    >
      {() => <Measured id={node.id}>{children()}</Measured>}
    </Deferred>
  );
}

/** Measured keeps the height of its children under id, for WidgetData. */
function Measured({ id, children }: { id: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const observer = new ResizeObserver(() => {
      try {
        window.sessionStorage.setItem(HEIGHTS, JSON.stringify({ ...storedHeights(), [heightKey(id)]: Math.round(el.getBoundingClientRect().height) }));
      } catch {
        // Storage can be full or off; the skeleton then keeps its own height.
      }
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, [id]);

  return <div ref={ref}>{children}</div>;
}

function WidgetCard({ props, action, children }: { props: WidgetProps; action?: ReactNode; children: ReactNode }) {
  return (
    <Card className="h-full">
      {(props.heading || props.description || action) && (
        <CardHeader>
          {props.heading && <CardTitle>{props.heading}</CardTitle>}
          {props.description && <CardDescription>{props.description}</CardDescription>}
          {action && <CardAction>{action}</CardAction>}
        </CardHeader>
      )}
      <CardContent className="min-w-0">{children}</CardContent>
    </Card>
  );
}

const statColumns: Record<number, string> = {
  1: 'md:grid-cols-1',
  2: 'md:grid-cols-2',
  3: 'md:grid-cols-3',
  4: 'md:grid-cols-4',
  5: 'md:grid-cols-5',
  6: 'md:grid-cols-6',
};

/** StatsWidget shows a row of stat cards, each with an optional sparkline. */
export function StatsWidget({ node }: { node: Node }) {
  const { props, data } = useWidget<StatsData>(node);
  const stats = node.props as StatsWidgetProps;
  // Two to a row on a phone, so four stats don't fill the first screen.
  const grid = cn('grid gap-4', stats.columns > 1 && 'grid-cols-2', statColumns[Math.min(stats.columns, 6)]);

  return (
    <section aria-label={props.heading} className="flex flex-col gap-3">
      {props.heading && <h2 className="font-heading text-base font-medium">{props.heading}</h2>}
      <WidgetData
        node={node}
        fallback={
          <div className={grid}>
            {Array.from({ length: stats.columns }, (_, i) => (
              <Skeleton key={i} className="h-28" />
            ))}
          </div>
        }
      >
        {() => (
          <div className={grid}>
            {(data?.stats ?? []).map((stat) => {
              const card = (
                <Card size="sm" className="h-full">
                  <CardHeader>
                    <CardDescription>{stat.label}</CardDescription>
                    <CardTitle className="text-2xl font-semibold tabular-nums">{stat.value}</CardTitle>
                    {stat.icon && (
                      <CardAction>
                        <Icon name={stat.icon} className="size-4 text-muted-foreground" />
                      </CardAction>
                    )}
                  </CardHeader>
                  {(stat.description || (stat.chart && stat.chart.length > 1)) && (
                    <CardContent className="flex flex-col gap-2">
                      {stat.description && (
                        <p className={cn('flex items-center gap-1 text-xs', textColor(stat.color) || 'text-muted-foreground')}>
                          <Icon name={stat.descriptionIcon} className="size-3.5" />
                          {stat.description}
                        </p>
                      )}
                      {stat.chart && stat.chart.length > 1 && (
                        <Suspense fallback={<div className="h-10" />}>
                          <Sparkline points={stat.chart} color={stat.color} />
                        </Suspense>
                      )}
                    </CardContent>
                  )}
                </Card>
              );
              return stat.url ? (
                <a key={stat.label} href={stat.url} className="rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-ring">
                  {card}
                </a>
              ) : (
                <div key={stat.label}>{card}</div>
              );
            })}
          </div>
        )}
      </WidgetData>
    </section>
  );
}

/** ChartWidget shows a chart in a card. Recharts loads with the first chart. */
export function ChartWidget({ node }: { node: Node }) {
  const { props, data } = useWidget<ChartData>(node);
  const chart = node.props as ChartWidgetProps;
  const t = useT();
  const placeholder = <Skeleton className="w-full" style={{ height: chart.maxHeight }} />;

  return (
    <WidgetCard props={props} action={<ChartFilter node={node} />}>
      <WidgetData node={node} fallback={placeholder}>
        {() =>
          data && data.datasets.length > 0 ? (
            <Suspense fallback={placeholder}>
              <ChartView type={chart.chartType} data={data} height={chart.maxHeight} />
            </Suspense>
          ) : (
            <p className="text-sm text-muted-foreground">{t('widgets.empty')}</p>
          )
        }
      </WidgetData>
    </WidgetCard>
  );
}

/** ChartFilter is a chart's filter select, when Go gave it options. */
function ChartFilter({ node }: { node: Node }) {
  const filter = useWidgetFilter(node);
  const t = useT();
  if (filter.options.length === 0) return null;

  return (
    <Select {...selectRoot(filter.options)} value={filter.value} onValueChange={(value: unknown) => filter.setFilter(String(value))}>
      <SelectTrigger size="sm" aria-label={t('widgets.filter')}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {filter.options.map((o) => (
          <SelectItem key={o.value} value={o.value} disabled={o.disabled}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}

/**
 * TableWidget shows a table of records in a card. The card is the table's
 * frame, so the table drops its own border.
 */
export function TableWidget({ node }: { node: Node }) {
  const props = node.props as WidgetProps;
  const table = node.children?.[0];

  return (
    <WidgetCard props={props}>
      <WidgetData node={node} fallback={<Skeleton className="h-48 w-full" />}>
        {() => (table ? <div className="**:data-[slot=table-frame]:rounded-none **:data-[slot=table-frame]:border-0"><RenderNode node={table} /></div> : null)}
      </WidgetData>
    </WidgetCard>
  );
}
