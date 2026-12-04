import { chartConfig, chartRows, isRound, seriesColor, sparkline, type ChartData } from '@tungsten-admin/core';
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  Pie,
  PieChart,
  PolarAngleAxis,
  PolarGrid,
  Radar,
  RadarChart,
  Scatter,
  ScatterChart,
  XAxis,
  YAxis,
} from 'recharts';
import { ChartContainer, ChartLegend, ChartLegendContent, ChartTooltip, ChartTooltipContent, type ChartConfig } from '@/components/ui/chart';

// This module is loaded lazily (widgets.tsx), so Recharts is only
// downloaded by pages that draw a chart.
//
// Series draw without Recharts' entrance animation: a chart replaces its
// placeholder with its data, not with empty axes the data then grows into.

/** ChartView draws chart data with shadcn's chart parts and Recharts (S4). */
export default function ChartView({ type, data, height }: { type: string; data: ChartData; height: number }) {
  const config: ChartConfig = chartConfig(data, type);
  const rows = chartRows(data, type);
  const legend = data.datasets.length > 1 || isRound(type);
  const style = { height };
  const className = 'aspect-auto w-full';
  const axes = (
    <>
      <CartesianGrid vertical={false} />
      <XAxis dataKey="label" tickLine={false} axisLine={false} tickMargin={8} />
      <YAxis tickLine={false} axisLine={false} width={32} allowDecimals={false} />
    </>
  );
  const tooltip = <ChartTooltip content={<ChartTooltipContent />} />;
  const legendNode = legend ? <ChartLegend content={<ChartLegendContent />} /> : null;

  switch (type) {
    case 'bar':
      return (
        <ChartContainer config={config} className={className} style={style}>
          <BarChart data={rows} accessibilityLayer>
            {axes}
            {tooltip}
            {legendNode}
            {data.datasets.map((ds) => (
              <Bar key={ds.key} isAnimationActive={false} dataKey={ds.key} fill={`var(--color-${ds.key})`} radius={4} />
            ))}
          </BarChart>
        </ChartContainer>
      );
    case 'area':
      return (
        <ChartContainer config={config} className={className} style={style}>
          <AreaChart data={rows} accessibilityLayer>
            {axes}
            {tooltip}
            {legendNode}
            {data.datasets.map((ds) => (
              <Area key={ds.key} isAnimationActive={false} dataKey={ds.key} type="monotone" fill={`var(--color-${ds.key})`} fillOpacity={0.3} stroke={`var(--color-${ds.key})`} />
            ))}
          </AreaChart>
        </ChartContainer>
      );
    case 'pie':
    case 'doughnut':
      return (
        <ChartContainer config={config} className={className} style={style}>
          <PieChart>
            <ChartTooltip content={<ChartTooltipContent nameKey="slice" hideLabel />} />
            <ChartLegend content={<ChartLegendContent nameKey="slice" />} />
            <Pie isAnimationActive={false} data={rows} dataKey="value" nameKey="slice" innerRadius={type === 'doughnut' ? '55%' : 0} />
          </PieChart>
        </ChartContainer>
      );
    case 'radar':
      return (
        <ChartContainer config={config} className={className} style={style}>
          <RadarChart data={rows}>
            <PolarGrid />
            <PolarAngleAxis dataKey="label" />
            {tooltip}
            {legendNode}
            {data.datasets.map((ds) => (
              <Radar key={ds.key} isAnimationActive={false} dataKey={ds.key} fill={`var(--color-${ds.key})`} fillOpacity={0.4} stroke={`var(--color-${ds.key})`} />
            ))}
          </RadarChart>
        </ChartContainer>
      );
    case 'scatter':
      return (
        <ChartContainer config={config} className={className} style={style}>
          <ScatterChart accessibilityLayer>
            <CartesianGrid />
            <XAxis type="number" dataKey="x" tickLine={false} axisLine={false} />
            <YAxis type="number" dataKey="y" tickLine={false} axisLine={false} width={32} />
            {tooltip}
            {legendNode}
            {data.datasets.map((ds) => (
              <Scatter key={ds.key} isAnimationActive={false} name={ds.key} data={ds.points ?? []} fill={`var(--color-${ds.key})`} />
            ))}
          </ScatterChart>
        </ChartContainer>
      );
  }

  return (
    <ChartContainer config={config} className={className} style={style}>
      <LineChart data={rows} accessibilityLayer>
        {axes}
        {tooltip}
        {legendNode}
        {data.datasets.map((ds) => (
          <Line key={ds.key} isAnimationActive={false} dataKey={ds.key} type="monotone" stroke={`var(--color-${ds.key})`} strokeWidth={2} dot={false} />
        ))}
      </LineChart>
    </ChartContainer>
  );
}

/** Sparkline draws a stat's trend as a small area without axes. */
export function Sparkline({ points, color }: { points: number[]; color?: string }) {
  const config: ChartConfig = { value: { label: 'value', color: seriesColor(color, 0) } };

  return (
    <ChartContainer config={config} className="aspect-auto h-10 w-full" aria-hidden="true">
      <AreaChart data={sparkline(points)} margin={{ top: 2, right: 0, bottom: 0, left: 0 }}>
        <Area dataKey="value" type="monotone" fill="var(--color-value)" fillOpacity={0.2} stroke="var(--color-value)" strokeWidth={2} isAnimationActive={false} />
      </AreaChart>
    </ChartContainer>
  );
}
