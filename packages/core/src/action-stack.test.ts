import { describe, expect, it } from 'vitest';
import { ActionStack, deepLinkIn, findAction, outcomeIn, remainingAfter, withDeepLink } from './action-stack.js';
import type { Node } from './wire.gen.js';

const action = (id: string, modal = true): Node => ({
  id,
  type: 'action',
  props: { name: id.split(/[./]/).pop(), label: 'x', color: 'primary', kind: 'run', requiresConfirmation: !modal, ...(modal ? { modal: { width: 'lg', cancelLabel: 'Cancel' } } : {}) },
});

describe('ActionStack', () => {
  it('names a nested action with its parents and their state', () => {
    const stack = new ActionStack();
    const edit = stack.push({ action: action('table.main.record.edit'), recordKey: '7' });
    const preview = stack.push({ action: action('table.main.record.edit/preview') });
    stack.register(edit, () => ({ title: 'Unsaved' }));

    expect(stack.call(edit)).toEqual({ action: 'table.main.record.edit', recordKey: '7' });
    expect(stack.call(preview)).toEqual({
      action: 'table.main.record.edit/preview',
      recordKey: '7',
      stack: [{ action: 'table.main.record.edit', data: { title: 'Unsaved' } }],
    });
  });

  it('mounts modal forms and not confirmations', () => {
    const stack = new ActionStack();
    const form = stack.push({ action: action('page.announce') });
    const confirm = stack.push({ action: action('page.announce/purge', false) });
    expect(stack.get(form)?.status).toBe('mounting');
    expect(stack.get(confirm)?.status).toBe('ready');
  });

  it('closes an entry with everything above it', () => {
    const stack = new ActionStack();
    const seen: number[] = [];
    stack.subscribe(() => seen.push(stack.snapshot().length));
    const a = stack.push({ action: action('page.a') });
    stack.push({ action: action('page.a/b') });
    stack.push({ action: action('page.a/b/c') });
    stack.close(a + 1);
    expect(stack.snapshot().map((e) => e.action.id)).toEqual(['page.a']);
    stack.update(a + 1, { status: 'ready' });
    expect(seen).toEqual([1, 2, 3, 1]);
    stack.clear();
    expect(stack.snapshot()).toEqual([]);
  });
});

describe('remainingAfter', () => {
  const id = 'table.main.record.edit/preview';
  it('closes on success and cancel, and keeps a halted or failed modal open', () => {
    expect(remainingAfter(1, id, { action: id, status: 'success' })).toBe(1);
    expect(remainingAfter(1, id, { action: id, status: 'success', cancelParents: true })).toBe(0);
    expect(remainingAfter(1, id, { action: id, status: 'cancelled' })).toBe(1);
    expect(remainingAfter(1, id, { action: id, status: 'halted' })).toBe(2);
    expect(remainingAfter(1, id, { action: id, status: 'failed' })).toBe(2);
    expect(remainingAfter(1, id, undefined)).toBe(1);
  });
});

describe('flash and deep links', () => {
  it('reads the outcome from the flash', () => {
    expect(outcomeIn({ tungsten: { notifications: [], action: { action: 'page.a', status: 'halted' } } })).toEqual({ action: 'page.a', status: 'halted' });
    expect(outcomeIn({ tungsten: { notifications: [] } })).toBeUndefined();
    expect(outcomeIn(null)).toBeUndefined();
  });

  it('reads and writes deep links next to other parameters', () => {
    expect(deepLinkIn('?tab=drafts&action=table.main.record.edit&record=4')).toEqual({ action: 'table.main.record.edit', record: '4' });
    expect(deepLinkIn('?tab=drafts')).toBeUndefined();
    expect(withDeepLink('http://x.test/admin/posts?tab=drafts', 'table.main.record.edit', '4')).toBe('/admin/posts?tab=drafts&action=table.main.record.edit&record=4');
    expect(withDeepLink('http://x.test/admin/posts?tab=drafts&action=a&record=4')).toBe('/admin/posts?tab=drafts');
  });

  it('finds an action in slots and children', () => {
    const table: Node = { id: 'table.main', type: 'table', props: {}, slots: { recordActions: [action('table.main.record.edit')] } };
    const form: Node = { id: 'form', type: 'form', props: {}, children: [{ id: 'form.actions.0', type: 'layout.actions', props: {}, children: [action('form.actions.0.go')] }] };
    expect(findAction([table], 'table.main.record.edit')).toMatchObject({ slot: 'recordActions' });
    expect(findAction([form], 'form.actions.0.go')?.node.id).toBe('form.actions.0.go');
    expect(findAction([form], 'missing')).toBeUndefined();
  });
});
