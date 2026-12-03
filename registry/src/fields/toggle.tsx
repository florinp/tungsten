import { useFieldProps, type Node, type ToggleProps } from '@tungsten-admin/core';
import { Switch } from '@/components/ui/switch';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';
import { checkedProps } from '@/components/tungsten/lib/slot';

export function ToggleField({ node }: { node: Node }) {
  const field = useFieldProps<ToggleProps, boolean | null>(node);

  return (
    <FieldShell field={field} inline>
      <Switch {...controlProps(field)} name={field.path} {...checkedProps(field.value === true, field.onChange, field.readOnly)} />
    </FieldShell>
  );
}
