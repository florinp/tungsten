import { describe, expect, it } from 'vitest';
import { chartConfig, chartRows, seriesColor, sparkline } from './chart.js';
import type { ChartData } from './wire.gen.js';

const data: ChartData = {
  labels: ['Jan', 'Feb'],
  datasets: [
    { key: 'posts', label: 'Posts', data: [1, 2] },
    { key: 'drafts', label: 'Drafts', data: [3], color: 'success' },
  ],
};

describe('chart helpers', () => {
  it('makes one row per label for cartesian charts', () => {
    expect(chartRows(data, 'line')).toEqual([
      { label: 'Jan', posts: 1, drafts: 3 },
      { label: 'Feb', posts: 2, drafts: 0 },
    ]);
    expect(chartConfig(data, 'bar')).toEqual({
      posts: { label: 'Posts', color: 'var(--chart-1)' },
      drafts: { label: 'Drafts', color: 'var(--success)' },
    });
  });

  it('makes one slice per label of the first series for pies', () => {
    expect(chartRows(data, 'doughnut')).toEqual([
      { slice: 's0', label: 'Jan', value: 1, fill: 'var(--color-s0)' },
      { slice: 's1', label: 'Feb', value: 2, fill: 'var(--color-s1)' },
    ]);
    expect(chartConfig(data, 'pie')).toEqual({
      s0: { label: 'Jan', color: 'var(--chart-1)' },
      s1: { label: 'Feb', color: 'var(--chart-2)' },
    });
  });

  it('cycles the theme chart colours', () => {
    expect(seriesColor(undefined, 5)).toBe('var(--chart-1)');
    expect(seriesColor('danger', 0)).toBe('var(--destructive)');
  });

  it('turns sparkline points into rows', () => {
    expect(sparkline([4, 2])).toEqual([{ i: 0, value: 4 }, { i: 1, value: 2 }]);
    expect(sparkline(undefined)).toEqual([]);
  });
});
