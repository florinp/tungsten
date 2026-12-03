import { useFieldProps, type CheckboxProps, type Node } from '@tungsten-admin/core';
import { Checkbox } from '@/components/ui/checkbox';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';
import { checkedProps } from '@/components/tungsten/lib/slot';

export function CheckboxField({ node }: { node: Node }) {
  const field = useFieldProps<CheckboxProps, boolean | null>(node);

  return (
    <FieldShell field={field} inline>
      <Checkbox {...controlProps(field)} name={field.path} {...checkedProps(field.value === true, field.onChange, field.readOnly)} />
    </FieldShell>
  );
}
