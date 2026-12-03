import { useFieldProps, type Node, type ToggleButtonsProps } from '@tungsten-admin/core';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { FieldShell } from '@/components/tungsten/lib/field';
import { Icon } from '@/components/tungsten/lib/icons';
import { toggleGroupProps } from '@/components/tungsten/lib/slot';

const active: Record<string, string> = {
  primary: 'data-[pressed]:bg-primary data-[pressed]:text-primary-foreground data-[state=on]:bg-primary data-[state=on]:text-primary-foreground',
  success: 'data-[pressed]:bg-emerald-600 data-[pressed]:text-white data-[state=on]:bg-emerald-600 data-[state=on]:text-white',
  warning: 'data-[pressed]:bg-amber-500 data-[pressed]:text-white data-[state=on]:bg-amber-500 data-[state=on]:text-white',
  danger: 'data-[pressed]:bg-destructive data-[pressed]:text-white data-[state=on]:bg-destructive data-[state=on]:text-white',
  info: 'data-[pressed]:bg-sky-600 data-[pressed]:text-white data-[state=on]:bg-sky-600 data-[state=on]:text-white',
};

export function ToggleButtonsField({ node }: { node: Node }) {
  const field = useFieldProps<ToggleButtonsProps, string | string[] | null>(node);
  const props = field.node.props;
  const value = Array.isArray(field.value) ? field.value : field.value ? [field.value] : [];

  return (
    <FieldShell field={field} labelFor={false}>
      <ToggleGroup
        variant="outline"
        spacing={props.grouped ? 0 : 1}
        disabled={field.disabled || field.readOnly}
        aria-invalid={field.invalid}
        aria-describedby={field.describedBy}
        className="flex-wrap"
        {...toggleGroupProps(props.multiple, value, (next) => {
          field.onChange(props.multiple ? next : (next[0] ?? null));
          field.onBlur();
        })}
      >
        {props.options.map((option) => (
          <ToggleGroupItem key={option.value} value={option.value} disabled={option.disabled} className={active[option.color ?? 'primary']}>
            <Icon name={option.icon} />
            {option.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
    </FieldShell>
  );
}
