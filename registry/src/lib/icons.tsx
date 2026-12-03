import {
  CircleIcon,
  FileTextIcon,
  LayoutDashboardIcon,
  PencilIcon,
  PlusIcon,
  Trash2Icon,
  UsersIcon,
  type LucideIcon,
} from 'lucide-react';

// The icons Go can name (package icon), by Lucide name. Add entries here to
// use more icons from Go.
const icons: Record<string, LucideIcon> = {
  'file-text': FileTextIcon,
  'layout-dashboard': LayoutDashboardIcon,
  pencil: PencilIcon,
  plus: PlusIcon,
  trash: Trash2Icon,
  users: UsersIcon,
};

export function Icon({ name, className }: { name?: string; className?: string }) {
  if (!name) return null;
  const Component = icons[name] ?? CircleIcon;

  return <Component className={className} aria-hidden="true" />;
}
