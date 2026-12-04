import { describe, expect, it } from 'vitest';
import { choose, createTranslator, fill, formatDateTime } from './i18n.js';

describe('fill', () => {
  it('replaces placeholders as given, upper-first and upper case', () => {
    expect(fill('Create :label', { label: 'post' })).toBe('Create post');
    expect(fill(':Label created', { label: 'post' })).toBe('Post created');
    expect(fill('NEW :LABEL', { label: 'post' })).toBe('NEW POST');
  });

  it('replaces longer names first', () => {
    expect(fill(':count of :co', { co: 'x', count: 3 })).toBe('3 of x');
  });

  it('leaves unknown placeholders and text without args alone', () => {
    expect(fill('Hello :name', { other: 'x' })).toBe('Hello :name');
    expect(fill('Hello :name')).toBe('Hello :name');
  });

  it('fills null as empty text', () => {
    expect(fill('[:value]', { value: null })).toBe('[]');
  });
});

describe('choose', () => {
  const ranged = '{0} No posts|{1} One post|[2,*] :count posts';

  it('picks the form whose count matches', () => {
    expect(choose(ranged, 0)).toBe('No posts');
    expect(choose(ranged, 1)).toBe('One post');
    expect(choose(ranged, 7)).toBe(':count posts');
  });

  it('matches closed ranges and lists', () => {
    expect(choose('[1,3] few|[4,*] many', 3)).toBe('few');
    expect(choose('{1,2} small|[3,*] big', 2)).toBe('small');
  });

  it('picks plain forms by the locale plural rules', () => {
    expect(choose('one post|many posts', 1)).toBe('one post');
    expect(choose('one post|many posts', 2)).toBe('many posts');
    expect(choose('one post|many posts', 0)).toBe('many posts');
    // French counts 0 as singular.
    expect(choose('un article|des articles', 0, 'fr')).toBe('un article');
  });

  it('returns text with no forms unchanged', () => {
    expect(choose('Posts', 4)).toBe('Posts');
  });

  it('falls back to the last form when no condition matches', () => {
    expect(choose('{1} one|{2} two', 5)).toBe('{2} two');
  });
});

describe('createTranslator', () => {
  const t = createTranslator({
    'actions.create.label': 'New :label',
    'tables.selection.count': '{1} 1 record selected|[2,*] :count records selected',
  });

  it('looks up and fills messages', () => {
    expect(t('actions.create.label', { label: 'post' })).toBe('New post');
  });

  it('falls back to the key', () => {
    expect(t('missing.key')).toBe('missing.key');
    expect(createTranslator(undefined)('forms.save')).toBe('forms.save');
  });

  it('chooses a form and fills :count', () => {
    expect(t.choice('tables.selection.count', 1)).toBe('1 record selected');
    expect(t.choice('tables.selection.count', 12)).toBe('12 records selected');
  });
});

describe('formatDateTime', () => {
  it('formats a time with a medium date and a short time in the locale', () => {
    const iso = '2026-12-04T14:05:00Z';
    const want = new Intl.DateTimeFormat('de', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso));
    expect(formatDateTime(iso, 'de')).toBe(want);
  });

  it('returns text that is not a time as it is', () => {
    expect(formatDateTime('soon', 'en')).toBe('soon');
  });

  it('falls back to the default locale for an invalid one', () => {
    expect(formatDateTime('2026-12-04T14:05:00Z', 'not a locale!')).toBe(new Date('2026-12-04T14:05:00Z').toLocaleString());
  });
});
