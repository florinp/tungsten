import { describe, expect, it } from 'vitest';
import { belongsTo, dehydrate, errorPaths, formPath, hydrate, hydrateAt, simpleRepeaters } from './form-state.js';
import type { Node } from './wire.gen.js';

const nodes: Node[] = [
  { id: 'form.title', type: 'field.text-input', path: 'title', props: {} },
  {
    id: 'form.aliases',
    type: 'field.repeater',
    path: 'aliases',
    props: { simple: true },
    children: [{ id: 'form.aliases.*', type: 'field.text-input', path: 'aliases.*', props: {} }],
  },
  {
    id: 'form.items',
    type: 'field.repeater',
    path: 'items',
    props: { simple: false },
    children: [{ id: 'form.items.*.tags', type: 'field.repeater', path: 'items.*.tags', props: { simple: true } }],
  },
];

describe('form state', () => {
  const simple = simpleRepeaters(nodes);

  it('finds simple repeaters at any depth', () => {
    expect([...simple]).toEqual(['aliases', 'items.*.tags']);
  });

  it('wraps simple items for the form and unwraps them for the server', () => {
    const state = { title: 'x', aliases: ['a', 'b'], items: [{ tags: ['t'] }], tags: ['not', 'a', 'repeater'] };
    const values = hydrate(state, simple);
    expect(values).toEqual({
      title: 'x',
      aliases: [{ value: 'a' }, { value: 'b' }],
      items: [{ tags: [{ value: 't' }] }],
      tags: ['not', 'a', 'repeater'],
    });
    expect(dehydrate(values, simple)).toEqual(state);
  });

  it('maps server paths and values into the form', () => {
    expect(formPath('aliases.1', simple)).toBe('aliases.1.value');
    expect(formPath('items.0.tags.2', simple)).toBe('items.0.tags.2.value');
    expect(formPath('items.0.tags', simple)).toBe('items.0.tags');
    expect(formPath('title', simple)).toBe('title');
    expect(hydrateAt('items.0.tags', ['a'], simple)).toEqual([{ value: 'a' }]);
  });
});

describe('belongsTo', () => {
  it('matches a field and the paths inside it, not fields that share a prefix', () => {
    const fields = ['price', 'links'];
    expect(belongsTo('price', fields)).toBe(true);
    expect(belongsTo('links.2.url', fields)).toBe(true);
    expect(belongsTo('aliases.1.value', ['aliases'])).toBe(true);
    expect(belongsTo('price_note', fields)).toBe(false);
    expect(belongsTo('linkset', fields)).toBe(false);
  });
});

describe('errorPaths', () => {
  it("lists the paths of react-hook-form's nested errors", () => {
    const errors = {
      title: { type: 'server', message: 'Required.' },
      links: [undefined, { url: { type: 'server', message: 'Bad.', ref: { name: 'links.1.url' } } }],
      aliases: { root: { type: 'server', message: 'Too many.' } },
    };
    expect(errorPaths(errors)).toEqual(['title', 'links.1.url', 'aliases.root']);
  });
});
