import { Head } from '@inertiajs/react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { AdminLayout, PageHeader } from '@/components/tungsten/page';
import { useWirePage } from '@tungsten-admin/core';
import config from '@/tungsten';

/**
 * Reports is a React page of the blog's own, rendered from Go with
 * tungsten.Render(r, "admin/Reports", props) by the "reports" custom page.
 * AdminLayout keeps it inside the panel's shell.
 */
export default function Reports({ counts }: { counts: Record<string, number> }) {
  const page = useWirePage();
  const total = Object.values(counts).reduce((sum, n) => sum + n, 0);

  return (
    <>
      <Head title={page.title} />
      <PageHeader title={page.title} subheading="Rendered by a React page of the app's own." />
      <div className="grid gap-4 md:grid-cols-3">
        {[['All posts', total], ['Drafts', counts.draft ?? 0], ['Published', counts.published ?? 0]].map(([label, value]) => (
          <Card key={label}>
            <CardHeader>
              <CardTitle className="text-sm font-medium text-muted-foreground">{label}</CardTitle>
            </CardHeader>
            <CardContent className="text-3xl font-semibold tabular-nums">{value}</CardContent>
          </Card>
        ))}
      </div>
    </>
  );
}

Reports.layout = [AdminLayout, { config }];
