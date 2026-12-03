import { describe, expect, it } from 'vitest';
import { widgetDataProp, widgetFilterData } from './widgets.js';

describe('widgetDataProp', () => {
  it('names the prop that holds a widget data', () => {
    expect(widgetDataProp({ id: 'widget.a', type: 'widget.stats', props: { widgetId: 'a', lazy: true } })).toBe('data.widgets.a');
    expect(widgetDataProp({ id: 'widget.t', type: 'widget.table', props: { widgetId: 't', lazy: true } })).toBe('data.tables.t');
  });
});

describe('widgetFilterData', () => {
  it('puts the value where Go reads it', () => {
    expect(widgetFilterData('by_status', 'published')).toEqual({ widgets: { by_status: { filter: 'published' } } });
  });
});
