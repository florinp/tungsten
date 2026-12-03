import { useT, type CustomLayoutProps, type Node } from '@tungsten-admin/core';
import { InfoIcon, TriangleAlertIcon, XIcon } from 'lucide-react';
import { useState } from 'react';
import { Alert, AlertAction, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

type Banner = {
  announcements: { id: number; title: string; body: string; level: 'info' | 'warning' }[];
};

/**
 * AnnouncementsBanner shows the panel's active announcements at the top of
 * every page. The announcements plugin places it in the content.start
 * render hook, and Go passes the announcements as props.config.
 */
export function AnnouncementsBanner({ node }: { node: Node }) {
  const { announcements } = (node.props as CustomLayoutProps).config as Banner;
  const [dismissed, setDismissed] = useState<number[]>([]);
  const t = useT();
  const shown = announcements.filter((a) => !dismissed.includes(a.id));
  if (shown.length === 0) return null;

  return (
    <div className="mb-4 flex flex-col gap-2">
      {shown.map((a) => {
        const LevelIcon = a.level === 'warning' ? TriangleAlertIcon : InfoIcon;
        return (
          <Alert key={a.id} className={a.level === 'warning' ? 'border-amber-500/50 text-amber-700 dark:text-amber-400' : undefined}>
            <LevelIcon />
            <AlertTitle>{a.title}</AlertTitle>
            {a.body && <AlertDescription>{a.body}</AlertDescription>}
            <AlertAction>
              <Button variant="ghost" size="icon-sm" aria-label={t('announcements.banner.dismiss')} onClick={() => setDismissed([...dismissed, a.id])}>
                <XIcon />
              </Button>
            </AlertAction>
          </Alert>
        );
      })}
    </div>
  );
}
