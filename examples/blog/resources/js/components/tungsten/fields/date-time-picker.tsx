import { useFieldProps, useT, type DateTimePickerProps, type Node } from '@tungsten-admin/core';
import { Input } from '@/components/ui/input';
import { DateButton } from '@/components/tungsten/lib/date-button';
import { controlProps, FieldShell } from '@/components/tungsten/lib/field';

// Values are ISO-8601 text: "2026-12-03" for dates, "14:30" or "14:30:00"
// for times, and UTC timestamps such as "2026-12-03T14:30:00Z". Timestamps
// are picked and shown in UTC, so the value saved is the value shown.

type Parts = { date: string; time: string };

function split(value: string | null, mode: string): Parts {
  if (!value) return { date: '', time: '' };
  if (mode === 'date') return { date: value.slice(0, 10), time: '' };
  if (mode === 'time') return { date: '', time: value };
  const at = new Date(value);
  if (Number.isNaN(at.getTime())) return { date: '', time: '' };
  const iso = at.toISOString();

  return { date: iso.slice(0, 10), time: iso.slice(11, 19) };
}

function join({ date, time }: Parts, mode: string, seconds: boolean): string | null {
  const t = seconds ? (time.length === 5 ? `${time}:00` : time.slice(0, 8)) : time.slice(0, 5);
  if (mode === 'date') return date || null;
  if (mode === 'time') return t || null;
  if (!date) return null;

  return `${date}T${(seconds ? t : `${t}:00`) || '00:00:00'}Z`;
}

export function DateTimePickerField({ node }: { node: Node }) {
  const field = useFieldProps<DateTimePickerProps, string | null>(node);
  const props = field.node.props;
  const t = useT();
  const parts = split(field.value, props.mode);
  const set = (next: Parts) => field.onChange(join(next, props.mode, props.seconds));
  const step = props.seconds ? 1 : 60;

  if (props.native || props.mode === 'time') {
    const type = props.mode === 'date' ? 'date' : props.mode === 'time' ? 'time' : 'datetime-local';
    const value = props.mode === 'datetime' ? (parts.date ? `${parts.date}T${parts.time.slice(0, props.seconds ? 8 : 5)}` : '') : props.mode === 'date' ? parts.date : parts.time;

    return (
      <FieldShell field={field}>
        <Input
          {...controlProps(field)}
          type={type}
          step={step}
          name={field.path}
          readOnly={field.readOnly}
          min={props.min || undefined}
          max={props.max || undefined}
          value={value}
          onChange={(event) => {
            const text = event.target.value;
            if (props.mode === 'datetime') set({ date: text.slice(0, 10), time: text.slice(11) });
            else if (props.mode === 'date') set({ date: text, time: '' });
            else set({ date: '', time: text });
          }}
        />
      </FieldShell>
    );
  }

  return (
    <FieldShell field={field}>
      <div className="flex gap-2">
        {/* The button shows the date; a timestamp's time has its own input beside it. */}
        <DateButton
          {...controlProps(field)}
          disabled={field.disabled || field.readOnly}
          className="flex-1"
          value={parts.date}
          onChange={(date) => set({ date, time: parts.time || '00:00:00' })}
          placeholder={props.placeholder || t('forms.date.placeholder')}
          min={props.min || undefined}
          max={props.max || undefined}
          weekStartsOn={props.firstDayOfWeek}
        />
        {props.mode === 'datetime' && (
          <Input
            type="time"
            step={step}
            aria-label={t('forms.date.time', { label: props.label })}
            className="w-32"
            disabled={field.disabled || !parts.date}
            readOnly={field.readOnly}
            value={parts.time.slice(0, props.seconds ? 8 : 5)}
            onChange={(event) => set({ date: parts.date, time: event.target.value })}
            onBlur={field.onBlur}
          />
        )}
        {props.mode === 'datetime' && <span className="self-center text-xs text-muted-foreground">{t('forms.date.zone')}</span>}
      </div>
    </FieldShell>
  );
}
