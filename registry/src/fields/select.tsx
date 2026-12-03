import { useFieldProps, useT, type Node, type SelectProps } from '@tungsten-admin/core';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';
import { selectRoot } from '@/components/tungsten/lib/slot';

export function SelectField({ node }: { node: Node }) {
  const field = useFieldProps<SelectProps, string | null>(node);
  const props = field.node.props;
  const t = useT();
  const { disabled, ...control } = controlProps(field);

  return (
    <FieldShell field={field}>
      <Select
        {...selectRoot(props.options)}
        name={field.path}
        value={field.value ?? ''}
        onValueChange={(value: unknown) => field.onChange(typeof value === 'string' && value !== '' ? value : null)}
        disabled={disabled || field.readOnly}
      >
        <SelectTrigger {...control} className="w-full">
          <SelectValue placeholder={props.placeholder || t('forms.select.placeholder')} />
        </SelectTrigger>
        <SelectContent>
          {props.options.map((option) => (
            <SelectItem key={option.value} value={option.value} disabled={option.disabled}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </FieldShell>
  );
}
