import { describe, expect, it } from 'vitest';
import { appendAt, countRules, emptyGroup, parseQuery, removeAt, serializeQuery, updateAt, withConstraint, withOperator } from './query-builder.js';
import type { QueryConstraint } from './wire.gen.js';

const constraints: QueryConstraint[] = [
  {
    name: 'title',
    label: 'Title',
    operators: [
      { name: 'contains', label: 'contains', notLabel: 'does not contain', input: 'text' },
      { name: 'equals', label: 'equals', notLabel: 'does not equal', input: 'text' },
    ],
  },
  { name: 'body', label: 'Body', operators: [{ name: 'contains', label: 'contains', notLabel: 'does not contain', input: 'text' }] },
  { name: 'views', label: 'Views', operators: [{ name: 'greater_than', label: 'is greater than', notLabel: 'is not greater than', input: 'number' }] },
];

describe('query builder trees', () => {
  it('parses the filter state, or starts empty', () => {
    expect(parseQuery(undefined)).toEqual(emptyGroup());
    expect(parseQuery('{nope')).toEqual(emptyGroup());
    expect(parseQuery('{"type":"or"}')).toEqual({ type: 'or', rules: [] });
  });

  it('adds, changes and removes nodes by path', () => {
    let root = appendAt(emptyGroup(), [], { constraint: 'title', operator: 'contains', value: 'go' });
    root = appendAt(root, [], { type: 'or', rules: [] });
    root = appendAt(root, [1], { constraint: 'views', operator: 'greater_than', value: '10' });
    expect(countRules(root)).toBe(2);
    root = updateAt(root, [1, 0], (r) => ({ ...r, not: true }));
    expect(root.rules?.[1]?.rules?.[0]?.not).toBe(true);
    root = removeAt(root, [0]);
    expect(root.rules).toHaveLength(1);
    expect(serializeQuery(root)).toBe('{"type":"and","rules":[{"type":"or","rules":[{"constraint":"views","operator":"greater_than","value":"10","not":true}]}]}');
    expect(serializeQuery(removeAt(root, [0]))).toBe('');
  });

  it('keeps what still fits when the constraint or operator changes', () => {
    const rule = { constraint: 'title', operator: 'contains', value: 'go', not: true };
    expect(withConstraint(rule, constraints, 'body')).toEqual({ ...rule, constraint: 'body' });
    expect(withConstraint(rule, constraints, 'views')).toEqual({ constraint: 'views', operator: 'greater_than', not: true });
    expect(withOperator(rule, constraints, 'equals')).toEqual({ ...rule, operator: 'equals' });
  });
});
