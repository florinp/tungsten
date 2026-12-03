import { useFieldProps, type Node } from '@tungsten-admin/core';

/** HiddenField keeps a value in the form without showing it. */
export function HiddenField({ node }: { node: Node }) {
  const field = useFieldProps<{ label: string; required: boolean }, unknown>(node);

  return <input type="hidden" name={field.path} value={field.value == null ? '' : String(field.value)} />;
}
