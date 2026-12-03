import { useFieldProps, useT, type ColorPickerProps, type Node } from '@tungsten-admin/core';
import { Input } from '@/components/ui/input';
import { formatColor, parseColor } from '@/components/tungsten/lib/color';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';

export function ColorPickerField({ node }: { node: Node }) {
  const field = useFieldProps<ColorPickerProps, string | null>(node);
  const props = field.node.props;
  const t = useT();
  const parsed = field.value ? parseColor(field.value) : undefined;

  return (
    <FieldShell field={field}>
      <div className="flex items-center gap-2">
        <input
          type="color"
          aria-label={t('forms.color.swatch', { label: props.label })}
          className="h-8 w-10 shrink-0 cursor-pointer rounded-md border border-input bg-transparent p-0.5 disabled:cursor-not-allowed disabled:opacity-50"
          disabled={field.disabled || field.readOnly}
          value={parsed ? formatColor(parsed, 'hex') : '#000000'}
          onChange={(event) => field.onChange(formatColor(parseColor(event.target.value)!, props.format))}
          onBlur={field.onBlur}
        />
        <Input
          {...controlProps(field)}
          name={field.path}
          readOnly={field.readOnly}
          placeholder={props.format === 'hex' ? '#000000' : `${props.format}(…)`}
          value={field.value ?? ''}
          onChange={(event) => field.onChange(event.target.value)}
          onBlur={() => {
            const color = field.value ? parseColor(field.value) : undefined;
            if (color) field.onChange(formatColor(color, props.format));
            field.onBlur();
          }}
        />
      </div>
    </FieldShell>
  );
}
