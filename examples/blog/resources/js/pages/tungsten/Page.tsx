// Every admin page renders this one component (ADR-011). It is installed by
// `laravel tungsten:install`; edit the components it imports instead.
import { AdminLayout, AdminPage } from '@/components/tungsten/page';
// A relative import: the shadcn CLI rewrites `@/` paths outside its aliases.
import config from '../../tungsten';

export default function Page() {
  return <AdminPage />;
}

Page.layout = [AdminLayout, { config }];
