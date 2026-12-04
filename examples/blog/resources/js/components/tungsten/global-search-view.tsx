import { router } from '@inertiajs/react';
import { useT, type GlobalSearchHandle } from '@tungsten-admin/core';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';

/**
 * GlobalSearchView is the search dialog: the server matches and groups the
 * results, so the command list doesn't filter them again. Choosing a
 * result visits its page.
 */
export default function GlobalSearchView({ search }: { search: GlobalSearchHandle }) {
  const t = useT();
  const { results, term, loading, failed } = search;

  return (
    <Dialog open={search.open} onOpenChange={(open: boolean) => search.setOpen(open)}>
      <DialogContent className="top-1/4 translate-y-0 overflow-hidden p-0 sm:max-w-lg" showCloseButton={false}>
        <DialogHeader className="sr-only">
          <DialogTitle>{t('search.open')}</DialogTitle>
          <DialogDescription>{t('search.hint')}</DialogDescription>
        </DialogHeader>
        <Command shouldFilter={false} className="rounded-none">
          <CommandInput placeholder={t('search.placeholder')} value={term} onValueChange={search.setTerm} />
          <CommandList aria-busy={loading}>
            {term.trim() !== '' && !loading && (
              <CommandEmpty>{failed ? t('search.failed') : t('search.empty')}</CommandEmpty>
            )}
            {loading && results.groups.length === 0 && <div className="py-6 text-center text-sm text-muted-foreground">{t('search.loading')}</div>}
            {results.groups.map((group) => (
              <CommandGroup key={group.resource} heading={group.label}>
                {group.results.map((result) => (
                  <CommandItem
                    key={result.url + result.title}
                    value={`${group.resource}:${result.url}:${result.title}`}
                    onSelect={() => {
                      search.setOpen(false);
                      router.visit(result.url);
                    }}
                  >
                    <div className="flex min-w-0 flex-col">
                      <span className="truncate">{result.title}</span>
                      {result.details && result.details.length > 0 && (
                        <span className="truncate text-xs text-muted-foreground">
                          {result.details.map((d) => `${d.label}: ${d.value}`).join(' · ')}
                        </span>
                      )}
                    </div>
                  </CommandItem>
                ))}
              </CommandGroup>
            ))}
          </CommandList>
        </Command>
      </DialogContent>
    </Dialog>
  );
}
