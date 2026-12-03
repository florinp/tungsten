import { describe, expect, it, vi } from 'vitest';
import { createRegistry, defineAdmin } from './registry.js';

const TextInput = () => null;
const MyToggle = () => null;
const Toggle = () => null;
const Rating = () => null;

describe('createRegistry', () => {
  const registry = createRegistry(
    { 'field.text-input': TextInput, 'field.toggle': Toggle },
    defineAdmin({ components: { 'app.rating': { kind: 'field', component: Rating } }, overrides: { 'field.toggle': MyToggle } }),
  );

  it('finds built-in renderers by node type', () => {
    expect(registry.resolve({ id: 'form.title', type: 'field.text-input', props: {} })).toBe(TextInput);
  });

  it('lets the app override a built-in renderer', () => {
    expect(registry.resolve({ id: 'form.featured', type: 'field.toggle', props: {} })).toBe(MyToggle);
  });

  it('finds custom components by key', () => {
    expect(registry.resolve({ id: 'form.score', type: 'field.custom', component: 'app.rating', props: {} })).toBe(Rating);
  });

  it('returns undefined for unknown types', () => {
    expect(registry.resolve({ id: 'x', type: 'field.rich-editor', props: {} })).toBeUndefined();
  });

  it('warns once when the server uses a key as another kind', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const node = { id: 'hook.x', type: 'custom', component: 'app.rating', props: { kind: 'layout' } };
    expect(registry.resolve(node)).toBe(Rating);
    registry.resolve(node);
    expect(warn).toHaveBeenCalledTimes(1);
    expect(warn.mock.calls[0]?.[0]).toContain('registered as a field');
    warn.mockRestore();
  });
});
