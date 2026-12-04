import { useFilter } from './table-filters.js';
import type { Node, QueryBuilderFilterProps, QueryConstraint, QueryNode, QueryOperator } from './wire.gen.js';

/**
 * A query builder filter's state is a tree of groups and rules, sent as
 * JSON text in filters[<name>]. Paths address nodes in the tree: [] is the
 * outer group, [1] its second node, [1, 0] the first node of that.
 */
export type QueryPath = number[];

/** emptyGroup is a group with no rules. */
export function emptyGroup(type: 'and' | 'or' = 'and'): QueryNode {
  return { type, rules: [] };
}

/** isGroup reports whether node is a group rather than a rule. */
export function isGroup(node: QueryNode): boolean {
  return Boolean(node.type);
}

/** parseQuery reads the filter's state, or an empty group when it has none. */
export function parseQuery(value: unknown): QueryNode {
  if (typeof value !== 'string' || value === '') return emptyGroup();
  try {
    const parsed = JSON.parse(value) as QueryNode;
    return parsed && isGroup(parsed) ? { ...parsed, rules: parsed.rules ?? [] } : emptyGroup();
  } catch {
    return emptyGroup();
  }
}

/** serializeQuery is the state of a tree, or "" when it has no rules. */
export function serializeQuery(root: QueryNode): string {
  return countRules(root) === 0 ? '' : JSON.stringify(root);
}

/** countRules counts the rules in the tree, in every group. */
export function countRules(node: QueryNode): number {
  if (!isGroup(node)) return 1;

  return (node.rules ?? []).reduce((n, child) => n + countRules(child), 0);
}

/** nodeAt returns the node at path, or undefined. */
export function nodeAt(root: QueryNode, path: QueryPath): QueryNode | undefined {
  let node: QueryNode | undefined = root;
  for (const i of path) node = node?.rules?.[i];

  return node;
}

/** updateAt returns the tree with the node at path replaced by fn's result. */
export function updateAt(root: QueryNode, path: QueryPath, fn: (node: QueryNode) => QueryNode): QueryNode {
  if (path.length === 0) return fn(root);
  const [i, ...rest] = path;
  const rules = [...(root.rules ?? [])];
  if (rules[i!] === undefined) return root;
  rules[i!] = updateAt(rules[i!]!, rest, fn);

  return { ...root, rules };
}

/** removeAt returns the tree without the node at path. */
export function removeAt(root: QueryNode, path: QueryPath): QueryNode {
  if (path.length === 0) return emptyGroup(root.type === 'or' ? 'or' : 'and');
  const parent = path.slice(0, -1);
  const index = path[path.length - 1]!;

  return updateAt(root, parent, (group) => ({ ...group, rules: (group.rules ?? []).filter((_, i) => i !== index) }));
}

/** appendAt returns the tree with child added at the end of the group at path. */
export function appendAt(root: QueryNode, path: QueryPath, child: QueryNode): QueryNode {
  return updateAt(root, path, (group) => ({ ...group, rules: [...(group.rules ?? []), child] }));
}

/**
 * newRule is a rule on the constraint, with its first operator and no
 * value yet.
 */
export function newRule(constraint: QueryConstraint): QueryNode {
  return { constraint: constraint.name, operator: constraint.operators[0]?.name ?? '' };
}

/**
 * withConstraint returns rule switched to another constraint. The operator
 * stays if the new constraint has it with the same input; else the rule
 * starts over.
 */
export function withConstraint(rule: QueryNode, constraints: QueryConstraint[], name: string): QueryNode {
  const next = constraints.find((c) => c.name === name);
  if (!next) return rule;
  const current = operatorOf(constraints, rule);
  const same = next.operators.find((o) => o.name === rule.operator && o.input === current?.input);

  return same ? { ...rule, constraint: name } : { ...newRule(next), not: rule.not };
}

/** withOperator returns rule with another operator; the value goes when the input changes. */
export function withOperator(rule: QueryNode, constraints: QueryConstraint[], name: string): QueryNode {
  const current = operatorOf(constraints, rule);
  const constraint = constraints.find((c) => c.name === rule.constraint);
  const next = constraint?.operators.find((o) => o.name === name);
  if (!next) return rule;
  const { value, ...rest } = rule;

  return next.input === current?.input ? { ...rest, operator: name, value } : { ...rest, operator: name };
}

/** operatorOf returns the operator a rule uses, or undefined. */
export function operatorOf(constraints: QueryConstraint[], rule: QueryNode): QueryOperator | undefined {
  return constraints.find((c) => c.name === rule.constraint)?.operators.find((o) => o.name === rule.operator);
}

/**
 * useQueryBuilder holds a query builder filter's tree in the filters'
 * form. Changes wait for the filters' Apply button, like other filters.
 */
export function useQueryBuilder(node: Node) {
  const { props, value, setValue } = useFilter<QueryBuilderFilterProps, string>(node);
  const root = parseQuery(value);
  const rules = countRules(root);
  const set = (next: QueryNode) => setValue(serializeQuery(next));

  return {
    props,
    root,
    rules,
    /** full reports whether the filter holds as many rules as it takes. */
    full: rules >= props.maxRules,
    /** canNest reports whether a group may be added inside the group at path. */
    canNest: (path: QueryPath) => path.length < props.maxDepth,
    setType: (path: QueryPath, type: 'and' | 'or') => set(updateAt(root, path, (g) => ({ ...g, type }))),
    addRule: (path: QueryPath) => {
      const first = props.constraints[0];
      if (first && rules < props.maxRules) set(appendAt(root, path, newRule(first)));
    },
    addGroup: (path: QueryPath) => {
      const first = props.constraints[0];
      if (first && rules < props.maxRules && path.length < props.maxDepth) {
        set(appendAt(root, path, { type: root.type === 'and' ? 'or' : 'and', rules: [newRule(first)] }));
      }
    },
    remove: (path: QueryPath) => set(removeAt(root, path)),
    setConstraint: (path: QueryPath, name: string) => set(updateAt(root, path, (r) => withConstraint(r, props.constraints, name))),
    setOperator: (path: QueryPath, name: string) => set(updateAt(root, path, (r) => withOperator(r, props.constraints, name))),
    setNot: (path: QueryPath, not: boolean) => set(updateAt(root, path, (r) => ({ ...r, not }))),
    setValue: (path: QueryPath, v: string | string[]) => set(updateAt(root, path, (r) => ({ ...r, value: v }))),
    operatorOf: (rule: QueryNode) => operatorOf(props.constraints, rule),
  };
}
