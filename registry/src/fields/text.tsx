import type { Node, TextProps } from '@tungsten-admin/core';
import { Field, FieldDescription, FieldTitle } from '@/components/ui/field';

/** TextEntry shows a label and read-only text (form.Text in Go). */
export function TextEntry({ node }: { node: Node }) {
  const props = node.props as TextProps;

  return (
    <Field>
      <FieldTitle>{props.label}</FieldTitle>
      <p className="text-sm">{props.content || <span className="text-muted-foreground">—</span>}</p>
      {props.helperText && <FieldDescription>{props.helperText}</FieldDescription>}
    </Field>
  );
}
