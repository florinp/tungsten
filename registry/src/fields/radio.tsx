import { useFieldProps, type Node, type RadioProps } from '@tungsten-admin/core';
import { Field, FieldContent, FieldDescription, FieldLabel } from '@/components/ui/field';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { FieldShell } from '@/components/tungsten/lib/field';
import { radioProps } from '@/components/tungsten/lib/slot';

export function RadioField({ node }: { node: Node }) {
  const field = useFieldProps<RadioProps, string | null>(node);
  const props = field.node.props;

  return (
    <FieldShell field={field} labelFor={false}>
      <RadioGroup
        {...radioProps(field.value ?? '', field.onChange, field.readOnly)}
        name={field.path}
        disabled={field.disabled}
        aria-invalid={field.invalid}
        aria-describedby={field.describedBy}
        onBlur={field.onBlur}
        className={props.inline ? 'flex flex-wrap gap-x-6 gap-y-2' : undefined}
      >
        {props.options.map((option) => {
          const id = `${field.id}-${option.value}`;
          return (
            <Field key={option.value} orientation="horizontal">
              <RadioGroupItem id={id} value={option.value} disabled={option.disabled} />
              <FieldContent>
                <FieldLabel htmlFor={id} className="font-normal">
                  {option.label}
                </FieldLabel>
                {option.description && <FieldDescription>{option.description}</FieldDescription>}
              </FieldContent>
            </Field>
          );
        })}
      </RadioGroup>
    </FieldShell>
  );
}
