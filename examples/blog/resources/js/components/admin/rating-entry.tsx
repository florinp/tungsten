import type { CustomEntryProps, Node } from '@tungsten-admin/core';
import { StarIcon } from 'lucide-react';
import { EntryFrame } from '@/components/tungsten/entries/entries';

/**
 * RatingEntry is the blog's custom infolist entry, registered as
 * "app.rating-entry" and used from Go as entry.Custom("app.rating-entry",
 * "rating"). It receives the entry's raw value as props.state.
 */
export function RatingEntry({ node }: { node: Node }) {
  const props = node.props as CustomEntryProps;
  const max = (props.config as { max?: number } | undefined)?.max ?? 5;
  const value = typeof props.state === 'number' ? props.state : 0;

  return (
    <EntryFrame props={props} blank={value === 0}>
      <span className="flex gap-0.5 text-amber-500" role="img" aria-label={`${value} of ${max}`}>
        {Array.from({ length: max }, (_, i) => (
          <StarIcon key={i} className="size-5" fill={i < value ? 'currentColor' : 'none'} />
        ))}
      </span>
    </EntryFrame>
  );
}
