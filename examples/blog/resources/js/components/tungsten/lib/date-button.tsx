import { CalendarIcon } from 'lucide-react';
import { useState, type ComponentProps } from 'react';
import { Button } from '@/components/ui/button';
import { Calendar } from '@/components/ui/calendar';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { slot } from '@/components/tungsten/lib/slot';
import { cn } from '@/lib/utils';

// Days are ISO-8601 text, such as "2026-12-03", read and written in the
// browser's calendar so the day picked is the day shown.
const toDate = (iso: string) => (iso ? new Date(Number(iso.slice(0, 4)), Number(iso.slice(5, 7)) - 1, Number(iso.slice(8, 10))) : undefined);
const fromDate = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

export interface DateButtonProps extends Omit<ComponentProps<typeof Button>, 'value' | 'onChange' | 'children'> {
  /** value is the day picked, such as "2026-12-03", or "". */
  value: string;
  /** onChange gets the day picked, or "" when it is cleared. */
  onChange(value: string): void;
  placeholder: string;
  /** min and max are the first and last days that may be picked. */
  min?: string;
  max?: string;
  /** weekStartsOn is the first day of the calendar's weeks: 0 is Sunday. */
  weekStartsOn?: number;
}

/**
 * DateButton picks a day from a calendar that opens from a button showing
 * the day. Date fields and date filters share it, so they look alike.
 */
export function DateButton({ value, onChange, placeholder, min, max, weekStartsOn, className, ...button }: DateButtonProps) {
  const [open, setOpen] = useState(false);
  const before = toDate(min?.slice(0, 10) ?? '');
  const after = toDate(max?.slice(0, 10) ?? '');

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        {...slot(
          <Button type="button" variant="outline" {...button} className={cn('justify-start font-normal', !value && 'text-muted-foreground', className)} />,
          <>
            <CalendarIcon />
            {value || placeholder}
          </>,
        )}
      />
      <PopoverContent className="w-auto p-0" align="start">
        <Calendar
          mode="single"
          selected={toDate(value)}
          defaultMonth={toDate(value)}
          weekStartsOn={weekStartsOn as 0 | 1 | 2 | 3 | 4 | 5 | 6 | undefined}
          disabled={[...(before ? [{ before }] : []), ...(after ? [{ after }] : [])]}
          onSelect={(day: Date | undefined) => {
            onChange(day ? fromDate(day) : '');
            setOpen(false);
          }}
        />
      </PopoverContent>
    </Popover>
  );
}
