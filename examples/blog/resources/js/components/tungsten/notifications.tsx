import { useDatabaseNotifications, useLocale, useT, type DatabaseNotification, type NotificationAction } from '@tungsten-admin/core';
import { BellIcon, CheckCheckIcon, CircleAlertIcon, CircleCheckIcon, CircleXIcon, InfoIcon, XIcon } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia } from '@/components/ui/empty';
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import { linkSlot } from '@/components/tungsten/lib/slot';
import { cn } from '@/lib/utils';

/**
 * NotificationsBell is the bell in the shell's header: the unread count,
 * and a sheet listing the user's database notifications (ADR-014). It
 * renders nothing for a panel without DatabaseNotifications.
 */
export function NotificationsBell() {
  const t = useT();
  const [open, setOpen] = useState(false);
  const inbox = useDatabaseNotifications(open);
  if (!inbox.enabled) return null;

  const label = t('notifications.bell.label');

  return (
    <>
      <Button type="button" variant="ghost" size="icon" className="relative" aria-label={inbox.unread > 0 ? `${label} (${t('notifications.bell.unread', { count: inbox.unread })})` : label} title={label} onClick={() => setOpen(true)}>
        <BellIcon />
        {inbox.unread > 0 && (
          <Badge className="absolute -end-1 -top-1 h-4 min-w-4 rounded-full px-1 text-[10px] tabular-nums">{inbox.unread > 99 ? '99+' : inbox.unread}</Badge>
        )}
      </Button>
      <Sheet open={open} onOpenChange={(next: boolean) => setOpen(next)}>
        <SheetContent side="right" className="flex w-full flex-col gap-0 sm:max-w-md">
          <SheetHeader className="border-b">
            <SheetTitle>{label}</SheetTitle>
            <SheetDescription>{t('notifications.bell.unread', { count: inbox.unread })}</SheetDescription>
            {inbox.unread > 0 && (
              <div>
                <Button type="button" variant="outline" size="sm" onClick={() => void inbox.markAllRead()}>
                  <CheckCheckIcon />
                  {t('notifications.bell.mark-all-read')}
                </Button>
              </div>
            )}
          </SheetHeader>
          <div className="flex-1 overflow-y-auto">
            {inbox.status === 'loading' && inbox.items.length === 0 && (
              <div className="flex flex-col gap-3 p-4">
                <Skeleton className="h-14" />
                <Skeleton className="h-14" />
              </div>
            )}
            {inbox.status === 'error' && <p className="text-destructive p-4 text-sm">{t('notifications.bell.load-failed')}</p>}
            {inbox.status === 'ready' && inbox.items.length === 0 && (
              <Empty>
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <BellIcon />
                  </EmptyMedia>
                  <EmptyDescription>{t('notifications.bell.empty')}</EmptyDescription>
                </EmptyHeader>
              </Empty>
            )}
            <ul className="divide-y">
              {inbox.items.map((n) => (
                <NotificationItem key={n.id} notification={n} onRead={() => void inbox.markRead(n.id)} onDelete={() => void inbox.remove(n.id)} />
              ))}
            </ul>
            {inbox.hasMore && (
              <div className="p-4">
                <Button type="button" variant="ghost" size="sm" className="w-full" onClick={() => void inbox.loadMore()}>
                  {t('notifications.bell.load-more')}
                </Button>
              </div>
            )}
          </div>
        </SheetContent>
      </Sheet>
    </>
  );
}

const statusIcons = {
  success: { icon: CircleCheckIcon, className: 'text-success' },
  warning: { icon: CircleAlertIcon, className: 'text-warning' },
  danger: { icon: CircleXIcon, className: 'text-destructive' },
  info: { icon: InfoIcon, className: 'text-info' },
} as const;

function NotificationItem({ notification: n, onRead, onDelete }: { notification: DatabaseNotification; onRead: () => void; onDelete: () => void }) {
  const t = useT();
  const locale = useLocale();
  const { icon: StatusIcon, className } = statusIcons[n.status] ?? statusIcons.info;
  const unread = !n.readAt;

  return (
    <li className={cn('flex gap-3 p-4', unread && 'bg-muted/50')}>
      <StatusIcon className={cn('mt-0.5 size-4 shrink-0', className)} aria-hidden />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className={cn('text-sm', unread ? 'font-semibold' : 'font-medium')}>{n.title}</p>
        {n.body && <p className="text-muted-foreground text-sm">{n.body}</p>}
        <time className="text-muted-foreground text-xs" dateTime={n.createdAt}>
          {formatTime(n.createdAt, locale.code)}
        </time>
        {(n.actions?.length ?? 0) > 0 && (
          <div className="flex flex-wrap gap-2 pt-1">
            {n.actions!.map((a) => (
              <NotificationLink key={a.url} action={a} onFollow={unread ? onRead : undefined} />
            ))}
          </div>
        )}
      </div>
      <div className="flex shrink-0 flex-col gap-1">
        {unread && (
          <Button type="button" variant="ghost" size="icon" className="size-7" aria-label={t('notifications.bell.mark-read')} title={t('notifications.bell.mark-read')} onClick={onRead}>
            <CheckCheckIcon />
          </Button>
        )}
        <Button type="button" variant="ghost" size="icon" className="size-7" aria-label={t('notifications.bell.delete')} title={t('notifications.bell.delete')} onClick={onDelete}>
          <XIcon />
        </Button>
      </div>
    </li>
  );
}

/**
 * NotificationLink is a link on a notification, such as an export's
 * download: a plain link, since a file download is no Inertia visit.
 */
export function NotificationLink({ action, onFollow }: { action: NotificationAction; onFollow?: () => void }) {
  return (
    <Button
      variant="outline"
      size="sm"
      {...linkSlot(<a href={action.url} target={action.newTab ? '_blank' : undefined} rel={action.newTab ? 'noreferrer' : undefined} onClick={onFollow} />, action.label)}
    />
  );
}

function formatTime(iso: string, locale: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  try {
    return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(date);
  } catch {
    return date.toLocaleString();
  }
}
