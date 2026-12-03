import { useFieldProps, type Node, type TextareaProps } from '@tungsten-admin/core';
import { Textarea } from '@/components/ui/textarea';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';

export function TextareaField({ node }: { node: Node }) {
  const field = useFieldProps<TextareaProps, string | null>(node);
  const props = field.node.props;

  return (
    <FieldShell field={field}>
      <Textarea
        {...controlProps(field)}
        name={field.path}
        rows={props.rows}
        placeholder={props.placeholder}
        maxLength={props.maxLength || undefined}
        readOnly={field.readOnly}
        autoFocus={props.autofocus}
        className={props.autosize ? undefined : '[field-sizing:fixed]'}
        value={field.value ?? ''}
        onChange={(event) => field.onChange(event.target.value)}
      />
    </FieldShell>
  );
}
