import type { ChartData } from './wire.gen.js';

/** ChartSeries is one entry of a shadcn ChartConfig: a series or a slice. */
export interface ChartSeries {
  label: string;
  color: string;
}

/** ChartRow is one row of a Recharts data array. */
export type ChartRow = Record<string, string | number>;

const themeColors: Record<string, string> = {
  primary: 'var(--primary)',
  success: 'var(--success)',
  warning: 'var(--warning)',
  danger: 'var(--destructive)',
  info: 'var(--info)',
  gray: 'var(--muted-foreground)',
};

/**
 * seriesColor returns the CSS colour of the series at index: its theme
 * colour, or the theme's chart colours --chart-1 to --chart-5 in turn.
 */
export function seriesColor(color: string | undefined, index: number): string {
  return (color && themeColors[color]) || `var(--chart-${(index % 5) + 1})`;
}

/** isRound reports whether a chart type draws slices: pie and doughnut. */
export function isRound(type: string): boolean {
  return type === 'pie' || type === 'doughnut';
}

/** sliceKey is the config key of a pie's slice: "s" and its index. */
export function sliceKey(index: number): string {
  return `s${index}`;
}

/**
 * chartRows turns chart data into Recharts rows. Line, bar, area and radar
 * charts get one row per label, with a value per series key; pies and
 * doughnuts one row per slice of the first series, filled with the slice's
 * colour variable. Scatter charts take their points per series instead.
 */
export function chartRows(data: ChartData, type: string): ChartRow[] {
  if (isRound(type)) {
    const series = data.datasets[0];
    return data.labels.map((label, i) => ({
      slice: sliceKey(i),
      label,
      value: series?.data?.[i] ?? 0,
      fill: `var(--color-${sliceKey(i)})`,
    }));
  }

  return data.labels.map((label, i) => {
    const row: ChartRow = { label };
    for (const ds of data.datasets) row[ds.key] = ds.data?.[i] ?? 0;
    return row;
  });
}

/**
 * chartConfig returns the shadcn ChartConfig of chart data: each series'
 * label and colour by key, or for a pie or doughnut, each slice's.
 */
export function chartConfig(data: ChartData, type: string): Record<string, ChartSeries> {
  const config: Record<string, ChartSeries> = {};
  if (isRound(type)) {
    data.labels.forEach((label, i) => {
      config[sliceKey(i)] = { label, color: seriesColor(undefined, i) };
    });
    return config;
  }
  data.datasets.forEach((ds, i) => {
    config[ds.key] = { label: ds.label, color: seriesColor(ds.color, i) };
  });

  return config;
}

/** sparkline returns a stat's chart points as Recharts rows. */
export function sparkline(points: number[] | undefined): ChartRow[] {
  return (points ?? []).map((value, i) => ({ i, value }));
}
