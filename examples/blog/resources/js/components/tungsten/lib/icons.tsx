import {
  CalendarIcon,
  CheckIcon,
  CircleIcon,
  ClockIcon,
  EyeIcon,
  FileTextIcon,
  GlobeIcon,
  ImageIcon,
  LayoutDashboardIcon,
  LinkIcon,
  LockIcon,
  MailIcon,
  MapPinIcon,
  PencilIcon,
  PhoneIcon,
  PlusIcon,
  SearchIcon,
  SettingsIcon,
  StarIcon,
  TagIcon,
  Trash2Icon,
  UserIcon,
  UsersIcon,
  XIcon,
  type LucideIcon,
} from 'lucide-react';

// The icons Go can name (package icon), by Lucide name. Add entries here to
// use more icons from Go.
const icons: Record<string, LucideIcon> = {
  calendar: CalendarIcon,
  check: CheckIcon,
  clock: ClockIcon,
  eye: EyeIcon,
  'file-text': FileTextIcon,
  globe: GlobeIcon,
  image: ImageIcon,
  'layout-dashboard': LayoutDashboardIcon,
  link: LinkIcon,
  lock: LockIcon,
  mail: MailIcon,
  'map-pin': MapPinIcon,
  pencil: PencilIcon,
  phone: PhoneIcon,
  plus: PlusIcon,
  search: SearchIcon,
  settings: SettingsIcon,
  star: StarIcon,
  tag: TagIcon,
  trash: Trash2Icon,
  user: UserIcon,
  users: UsersIcon,
  x: XIcon,
};

export function Icon({ name, className }: { name?: string; className?: string }) {
  if (!name) return null;
  const Component = icons[name] ?? CircleIcon;

  return <Component className={className} aria-hidden="true" />;
}
